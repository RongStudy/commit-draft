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
	prompt, defaultPrompt := loadPrompt(cfg.PromptFile)

	var input strings.Builder
	fmt.Fprintln(&input, "Commit message language:", cfg.Language)
	if truncated {
		fmt.Fprintln(&input, "The staged diff below is truncated.")
	}
	fmt.Fprintln(&input, "\nStaged Git diff:")
	input.WriteString(diff)

	params, err := json.Marshal(requestPayload(cfg, prompt, input.String()))
	if err != nil {
		return "", fmt.Errorf("无法准备 API 请求：%w", err)
	}
	request, err := http.NewRequestWithContext(ctx, http.MethodPost, cfg.APIURL, bytes.NewReader(params))
	if err != nil {
		return "", errors.New("无法创建 API 请求，请检查 api_url")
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
			return "", errors.New("API 请求超时")
		}
		return "", errors.New("无法连接 API，请检查 api_url 和网络")
	}
	defer func() { _ = response.Body.Close() }()
	if response.StatusCode < 200 || response.StatusCode >= 300 {
		return "", apiStatusError(response.StatusCode)
	}

	contentType, _, _ := mime.ParseMediaType(response.Header.Get("Content-Type"))
	if contentType == "text/event-stream" && cfg.APIType == apiResponses {
		reply, err := readResponsesStream(response.Body)
		if err != nil {
			return "", err
		}
		return parseAPIReply(cfg.APIType, reply, defaultPrompt)
	}
	if contentType == "text/html" {
		return "", errors.New("API 返回了 HTML 页面，请检查 api_url 是否填写了完整的接口地址")
	}

	body, err := io.ReadAll(io.LimitReader(response.Body, maxResponseBytes+1))
	if err != nil {
		return "", errors.New("读取 API 响应失败")
	}
	if len(body) > maxResponseBytes {
		return "", errors.New("API 响应过大")
	}
	var reply apiReply
	if err := json.Unmarshal(body, &reply); err != nil {
		return "", errors.New("API 响应格式有误，请检查 api_type 和 api_url")
	}
	return parseAPIReply(cfg.APIType, reply, defaultPrompt)
}

func parseAPIReply(apiType string, reply apiReply, defaultPrompt bool) (string, error) {
	if len(reply.Error) > 0 && string(reply.Error) != "null" {
		return "", errors.New("API 返回错误，请检查模型和 reasoning_effort 配置")
	}
	return parseMessage(apiType, reply, defaultPrompt)
}

func loadPrompt(path string) (prompt string, defaultPrompt bool) {
	if path == "" {
		return commitPrompt, true
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return commitPrompt, true
	}
	prompt = strings.TrimPrefix(string(data), "\uFEFF")
	if !utf8.ValidString(prompt) || strings.TrimSpace(prompt) == "" {
		return commitPrompt, true
	}
	return prompt, false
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

func apiStatusError(code int) error {
	var detail string
	switch code {
	case 400, 422:
		detail = "请检查推理力度和接口类型是否受所选模型支持"
	case 401, 403:
		detail = "请检查 API Key、认证方式和模型权限"
	case 404:
		detail = "请检查完整的 API 地址和模型 ID"
	case 429:
		detail = "请求受限，请检查服务商的额度或稍后重试"
	default:
		detail = "请检查 API 地址和服务状态"
	}
	return fmt.Errorf("API 返回 HTTP %d。%s", code, detail)
}

func parseMessage(apiType string, reply apiReply, defaultPrompt bool) (string, error) {
	var text string
	switch apiType {
	case apiResponses:
		if reply.Status != "" && reply.Status != "completed" {
			return "", errors.New("API 未生成完整文案")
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
				return "", errors.New("API 未生成完整文案")
			}
			text = choice.Message.Content
		}
	case apiAnthropic:
		if reply.StopReason == "max_tokens" || reply.StopReason == "refusal" {
			return "", errors.New("API 未生成完整文案")
		}
		text = strings.Join(appendText(nil, reply.Content, "text"), "\n")
	}
	text = strings.TrimSpace(strings.ReplaceAll(text, "\r\n", "\n"))
	if defaultPrompt {
		return normalizeDefaultMessage(text)
	}
	return validateMessage(text)
}

func normalizeDefaultMessage(text string) (string, error) {
	lines := strings.Split(text, "\n")
	const fence = "```"
	if len(lines) > 2 && strings.HasPrefix(lines[0], fence) && lines[len(lines)-1] == fence {
		text = strings.TrimSpace(strings.Join(lines[1:len(lines)-1], "\n"))
	}
	if text == "chore: no staged changes" {
		return "", errors.New("API 未根据暂存改动生成提交文案")
	}
	const breakingFooter = "\n\nBREAKING CHANGE: "
	if _, description, found := strings.Cut(text, breakingFooter); found && strings.TrimSpace(description) != "" {
		if prefix := conventionalHeaderWithoutBang.FindString(text); prefix != "" {
			beforeColon := len(prefix) - len(": ")
			text = text[:beforeColon] + "!" + text[beforeColon:]
		}
	}
	return validateMessage(text)
}

func validateMessage(text string) (string, error) {
	if text == "" || strings.ContainsRune(text, 0) {
		return "", errors.New("API 未返回可用的提交文案")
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
