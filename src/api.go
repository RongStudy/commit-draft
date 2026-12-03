package main

import (
	"bytes"
	"context"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime"
	"net/http"
	"net/url"
	"os"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"
)

//go:embed prompt.txt
var commitPrompt string

var conventionalHeaderWithoutBang = regexp.MustCompile(`^[a-z]+(?:\([^\r\n()]+\))?: `)

const maxResponseBytes = 4 << 20
const maxErrorBodyBytes = 16 << 10

type apiMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type contentBlock struct {
	Type string `json:"type"`
	Text string `json:"text"`
}

type apiReply struct {
	Status     string `json:"status"`
	OutputText string `json:"output_text"`
	Output     []struct {
		Type    string         `json:"type"`
		Content []contentBlock `json:"content"`
	} `json:"output"`
	Choices []struct {
		Message      apiMessage `json:"message"`
		FinishReason string     `json:"finish_reason"`
	} `json:"choices"`
	Content    []contentBlock  `json:"content"`
	StopReason string          `json:"stop_reason"`
	Error      json.RawMessage `json:"error"`
}

func generate(ctx context.Context, cfg config, diff string, truncated bool) (string, error) {
	l := localeFor(cfg.Language)
	prompt, promptErr := loadPrompt(cfg.PromptFile, l)
	if promptErr != nil {
		fmt.Fprintln(os.Stderr, fmt.Sprintf(l.text(msgPromptFallback), cfg.PromptFile, promptErr))
	}
	defaultPrompt := cfg.PromptFile == "" || promptErr != nil

	var input strings.Builder
	fmt.Fprintln(&input, "Commit message language:", cfg.Language)
	if truncated {
		fmt.Fprintln(&input, "The staged diff below is truncated.")
	}
	fmt.Fprintln(&input, "\nStaged Git diff:")
	input.WriteString(diff)

	params, err := json.Marshal(requestPayload(cfg, prompt, input.String()))
	if err != nil {
		return "", fmt.Errorf(l.text(msgPrepareRequest), err)
	}
	request, err := http.NewRequestWithContext(ctx, http.MethodPost, cfg.APIURL, bytes.NewReader(params))
	if err != nil {
		return "", errors.New(l.text(msgCreateRequest))
	}
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("Accept", "application/json")
	if cfg.Stream {
		request.Header.Set("Accept", "text/event-stream, application/json")
	}
	if cfg.APIType == apiAnthropic {
		request.Header.Set("anthropic-version", "2023-06-01")
	}
	if cfg.APIKey != "" {
		if cfg.AuthType == "x-api-key" {
			request.Header.Set("x-api-key", cfg.APIKey)
		} else {
			request.Header.Set("Authorization", "Bearer "+cfg.APIKey)
		}
	}
	if request.URL.Scheme == "http" {
		fmt.Fprintln(os.Stderr, l.text(msgHTTPWarning))
	}
	client := &http.Client{
		Timeout: 100 * time.Second,
		CheckRedirect: func(_ *http.Request, _ []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}
	response, err := client.Do(request)
	if err != nil {
		var requestError *url.Error
		if errors.As(err, &requestError) && requestError.Timeout() {
			return "", errors.New(l.text(msgAPITimeout))
		}
		return "", errors.New(l.text(msgAPIConnection))
	}
	defer func() { _ = response.Body.Close() }()
	if response.StatusCode < 200 || response.StatusCode >= 300 {
		return "", apiStatusError(response.StatusCode, readAPIErrorSummary(response.Body, l), l)
	}

	contentType, _, _ := mime.ParseMediaType(response.Header.Get("Content-Type"))
	if contentType == "text/event-stream" && cfg.APIType == apiResponses {
		reply, err := readResponsesStream(response.Body, l)
		if err != nil {
			return "", err
		}
		return parseAPIReply(cfg.APIType, reply, defaultPrompt, l)
	}
	if contentType == "text/html" {
		return "", errors.New(l.text(msgAPIHTML))
	}

	body, err := io.ReadAll(io.LimitReader(response.Body, maxResponseBytes+1))
	if err != nil {
		return "", errors.New(l.text(msgAPIRead))
	}
	if len(body) > maxResponseBytes {
		return "", errors.New(l.text(msgAPITooLarge))
	}
	if len(bytes.TrimSpace(body)) == 0 {
		return "", errors.New(l.text(msgAPIEmpty))
	}
	var reply apiReply
	if err := json.Unmarshal(body, &reply); err != nil {
		return "", errors.New(l.text(msgAPIFormat))
	}
	return parseAPIReply(cfg.APIType, reply, defaultPrompt, l)
}

func parseAPIReply(apiType string, reply apiReply, defaultPrompt bool, l locale) (string, error) {
	if len(reply.Error) > 0 && string(reply.Error) != "null" {
		var fields apiErrorFields
		if json.Unmarshal(reply.Error, &fields) == nil {
			if summary := fields.summary(l); summary != "" {
				return "", fmt.Errorf(l.text(msgAPIErrorSummary), summary)
			}
		}
		return "", errors.New(l.text(msgAPIError))
	}
	return parseMessage(apiType, reply, defaultPrompt, l)
}

func loadPrompt(path string, l locale) (string, error) {
	if path == "" {
		return commitPrompt, nil
	}
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return commitPrompt, errors.New(l.text(msgPromptMissing))
	}
	if err != nil {
		return commitPrompt, errors.New(l.text(msgPromptUnreadable))
	}
	prompt := strings.TrimPrefix(string(data), "\uFEFF")
	if !utf8.ValidString(prompt) {
		return commitPrompt, errors.New(l.text(msgPromptEncoding))
	}
	if strings.TrimSpace(prompt) == "" {
		return commitPrompt, errors.New(l.text(msgPromptEmpty))
	}
	return prompt, nil
}

func requestPayload(cfg config, prompt, input string) map[string]any {
	request := map[string]any{"model": cfg.Model, "stream": false}
	switch cfg.APIType {
	case apiResponses:
		request["stream"] = cfg.Stream
		request["instructions"] = prompt
		request["input"] = input
		request["store"] = false
		if cfg.ReasoningEffort != "" {
			request["reasoning"] = map[string]string{"effort": cfg.ReasoningEffort}
		}
	case apiChat:
		request["messages"] = []apiMessage{
			{Role: "system", Content: prompt},
			{Role: "user", Content: input},
		}
		if cfg.ReasoningEffort != "" {
			request["reasoning_effort"] = cfg.ReasoningEffort
		}
	case apiAnthropic:
		request["system"] = prompt
		request["messages"] = []apiMessage{{Role: "user", Content: input}}
		request["max_tokens"] = 8192
		if cfg.ReasoningEffort != "" {
			request["output_config"] = map[string]string{"effort": cfg.ReasoningEffort}
		}
		if cfg.ClaudeAdaptiveThinking {
			request["thinking"] = map[string]string{"type": "adaptive"}
		}
	}
	return request
}

type apiErrorFields struct {
	Code string `json:"code"`
	Type string `json:"type"`
}

func readAPIErrorSummary(body io.Reader, l locale) string {
	data, err := io.ReadAll(io.LimitReader(body, maxErrorBodyBytes+1))
	if err != nil || len(data) > maxErrorBodyBytes {
		return ""
	}
	var payload struct {
		apiErrorFields
		Error apiErrorFields `json:"error"`
	}
	if json.Unmarshal(data, &payload) != nil {
		return ""
	}
	if summary := payload.Error.summary(l); summary != "" {
		return summary
	}
	return payload.summary(l)
}

func (fields apiErrorFields) summary(l locale) string {
	// Provider messages and unknown codes can echo request headers or Git data.
	// Only render fixed text for recognized structured error codes and types.
	for _, value := range []string{fields.Code, fields.Type} {
		switch value {
		case "insufficient_quota", "quota_exceeded", "billing_hard_limit_reached":
			return l.text(msgQuota)
		case "rate_limit_exceeded", "rate_limit_error":
			return l.text(msgRateLimit)
		case "model_not_found":
			return l.text(msgModelNotFound)
		case "permission_denied", "permission_error", "insufficient_permissions":
			return l.text(msgPermission)
		case "invalid_api_key", "authentication_error":
			return l.text(msgAuthError)
		case "unsupported_parameter", "unsupported_value":
			return l.text(msgUnsupportedParam)
		case "context_length_exceeded":
			return l.text(msgContextLimit)
		case "overloaded_error":
			return l.text(msgOverload)
		}
	}
	return ""
}

func apiStatusError(code int, summary string, l locale) error {
	if summary != "" {
		return fmt.Errorf(l.text(msgHTTPStatus), code, summary)
	}
	var detail string
	switch code {
	case 400, 422:
		detail = l.text(msgCheckEffort)
	case 401, 403:
		detail = l.text(msgCheckAuth)
	case 404:
		detail = l.text(msgCheckModel)
	case 429:
		detail = l.text(msgCheckQuota)
	default:
		detail = l.text(msgCheckService)
	}
	return fmt.Errorf(l.text(msgHTTPStatus), code, detail)
}

func parseMessage(apiType string, reply apiReply, defaultPrompt bool, l locale) (string, error) {
	var text string
	switch apiType {
	case apiResponses:
		if reply.Status != "" && reply.Status != "completed" {
			return "", errors.New(l.text(msgAPIIncomplete))
		}
		var parts []string
		for _, item := range reply.Output {
			if item.Type == "message" {
				parts = appendText(parts, item.Content, "output_text")
			}
		}
		text = strings.Join(parts, "\n")
		if text == "" {
			text = reply.OutputText
		}
	case apiChat:
		if len(reply.Choices) != 0 {
			choice := reply.Choices[0]
			if choice.FinishReason == "length" || choice.FinishReason == "content_filter" {
				return "", errors.New(l.text(msgAPIIncomplete))
			}
			text = choice.Message.Content
		}
	case apiAnthropic:
		if reply.StopReason == "max_tokens" || reply.StopReason == "refusal" {
			return "", errors.New(l.text(msgAPIIncomplete))
		}
		text = strings.Join(appendText(nil, reply.Content, "text"), "\n")
	}
	text = strings.TrimSpace(strings.ReplaceAll(text, "\r\n", "\n"))
	if defaultPrompt {
		return normalizeDefaultMessage(text, l)
	}
	return validateMessage(text, l)
}

func normalizeDefaultMessage(text string, l locale) (string, error) {
	lines := strings.Split(text, "\n")
	const fence = "```"
	if len(lines) > 2 && strings.HasPrefix(lines[0], fence) && lines[len(lines)-1] == fence {
		text = strings.TrimSpace(strings.Join(lines[1:len(lines)-1], "\n"))
	}
	if text == "chore: no staged changes" {
		return "", errors.New(l.text(msgAPIMissingDiff))
	}
	const breakingFooter = "\n\nBREAKING CHANGE: "
	if _, description, found := strings.Cut(text, breakingFooter); found && strings.TrimSpace(description) != "" {
		if prefix := conventionalHeaderWithoutBang.FindString(text); prefix != "" {
			beforeColon := len(prefix) - len(": ")
			text = text[:beforeColon] + "!" + text[beforeColon:]
		}
	}
	return validateMessage(text, l)
}

func validateMessage(text string, l locale) (string, error) {
	if text == "" || strings.ContainsRune(text, 0) {
		return "", errors.New(l.text(msgAPINoMessage))
	}
	return text, nil
}

func appendText(parts []string, blocks []contentBlock, blockType string) []string {
	for _, block := range blocks {
		if block.Type == blockType && block.Text != "" {
			parts = append(parts, block.Text)
		}
	}
	return parts
}
