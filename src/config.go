package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/url"
	"os"
	"path/filepath"
	"strings"
)

const (
	apiResponses = "responses"
	apiChat      = "chat_completions"
	apiAnthropic = "anthropic_messages"
)

type config struct {
	APIURL                 string `json:"api_url"`
	APIType                string `json:"api_type"`
	APIKey                 string `json:"api_key"`
	APIKeyEnv              string `json:"api_key_env"`
	AuthType               string `json:"auth_type"`
	Model                  string `json:"model"`
	Stream                 bool   `json:"stream"`
	ReasoningEffort        string `json:"reasoning_effort"`
	Language               string `json:"language"`
	PromptFile             string `json:"prompt_file"`
	ClaudeAdaptiveThinking bool   `json:"claude_adaptive_thinking"`
	GitPath                string `json:"git_path"`
}

func readConfig(path, languageOverride string) (config, error) {
	var cfg config
	l := localeFor(languageOverride)
	data, err := os.ReadFile(path)
	if err != nil {
		return cfg, fmt.Errorf(l.text(msgConfigRead), path, err)
	}
	decoder := json.NewDecoder(bytes.NewReader(bytes.TrimPrefix(data, []byte{0xEF, 0xBB, 0xBF})))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&cfg); err != nil {
		return cfg, fmt.Errorf(l.text(msgConfigJSON), err)
	}
	cfg.Language = strings.TrimSpace(cfg.Language)
	if languageOverride != "" {
		cfg.Language = languageOverride
	}
	if cfg.Language == "" {
		cfg.Language = "zh-CN"
	}
	l = localeFor(cfg.Language)
	if err := decoder.Decode(new(any)); err != io.EOF {
		return cfg, errors.New(l.text(msgConfigObject))
	}

	cfg.APIURL = strings.TrimSpace(cfg.APIURL)
	cfg.APIType = strings.ToLower(strings.TrimSpace(cfg.APIType))
	cfg.Model = strings.TrimSpace(cfg.Model)
	cfg.PromptFile = strings.TrimSpace(cfg.PromptFile)
	if cfg.PromptFile != "" && !filepath.IsAbs(cfg.PromptFile) {
		cfg.PromptFile = filepath.Join(filepath.Dir(path), cfg.PromptFile)
	}
	cfg.GitPath = strings.TrimSpace(cfg.GitPath)
	cfg.APIKeyEnv = strings.TrimSpace(cfg.APIKeyEnv)
	cfg.APIKey = strings.TrimSpace(cfg.APIKey)
	cfg.AuthType = strings.ToLower(strings.TrimSpace(cfg.AuthType))
	cfg.ReasoningEffort = strings.ToLower(strings.TrimSpace(cfg.ReasoningEffort))
	if cfg.Model == "" {
		return cfg, errors.New(l.text(msgConfigModel))
	}

	if cfg.APIType == "" {
		endpoint, _ := url.Parse(cfg.APIURL)
		path := ""
		if endpoint != nil {
			path = strings.TrimRight(endpoint.Path, "/")
		}
		switch {
		case strings.HasSuffix(path, "/messages"):
			cfg.APIType = apiAnthropic
		case strings.HasSuffix(path, "/chat/completions"):
			cfg.APIType = apiChat
		default:
			cfg.APIType = apiResponses
		}
	}
	switch cfg.APIType {
	case apiResponses:
		if cfg.APIURL == "" {
			cfg.APIURL = "https://api.openai.com/v1/responses"
		}
	case apiChat:
		if cfg.APIURL == "" {
			cfg.APIURL = "https://api.openai.com/v1/chat/completions"
		}
	case apiAnthropic:
		if cfg.APIURL == "" {
			cfg.APIURL = "https://api.anthropic.com/v1/messages"
		}
	default:
		return cfg, errors.New(l.text(msgConfigAPIType))
	}
	if cfg.Stream && cfg.APIType != apiResponses {
		return cfg, errors.New(l.text(msgConfigStream))
	}
	endpoint, err := url.Parse(cfg.APIURL)
	if err != nil || endpoint.Hostname() == "" || endpoint.User != nil || endpoint.Fragment != "" ||
		(endpoint.Scheme != "https" && endpoint.Scheme != "http") {
		return cfg, errors.New(l.text(msgConfigURL))
	}
	if cfg.AuthType == "" {
		cfg.AuthType = "bearer"
		if cfg.APIType == apiAnthropic {
			cfg.AuthType = "x-api-key"
		}
	}
	if cfg.AuthType != "bearer" && cfg.AuthType != "x-api-key" {
		return cfg, errors.New(l.text(msgConfigAuth))
	}
	if cfg.APIKeyEnv != "" {
		if key := strings.TrimSpace(os.Getenv(cfg.APIKeyEnv)); key != "" {
			cfg.APIKey = key
		} else if cfg.APIKey == "" {
			return cfg, fmt.Errorf(l.text(msgConfigKeyEnv), cfg.APIKeyEnv)
		}
	}
	if strings.ContainsAny(cfg.APIKey, "\r\n") {
		return cfg, errors.New(l.text(msgConfigKey))
	}
	return cfg, nil
}
