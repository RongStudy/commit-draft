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

func readConfig(path string) (config, error) {
	var cfg config
	data, err := os.ReadFile(path)
	if err != nil {
		return cfg, fmt.Errorf("无法读取配置文件 %q：%w", path, err)
	}
	decoder := json.NewDecoder(bytes.NewReader(bytes.TrimPrefix(data, []byte{0xEF, 0xBB, 0xBF})))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&cfg); err != nil {
		return cfg, fmt.Errorf("配置文件 JSON 有误：%w", err)
	}
	if err := decoder.Decode(new(any)); err != io.EOF {
		return cfg, errors.New("配置文件应只包含一个 JSON 对象")
	}

	cfg.APIURL = strings.TrimSpace(cfg.APIURL)
	cfg.APIType = strings.ToLower(strings.TrimSpace(cfg.APIType))
	cfg.Model = strings.TrimSpace(cfg.Model)
	cfg.Language = strings.TrimSpace(cfg.Language)
	cfg.PromptFile = strings.TrimSpace(cfg.PromptFile)
	if cfg.PromptFile != "" && !filepath.IsAbs(cfg.PromptFile) {
		cfg.PromptFile = filepath.Join(filepath.Dir(path), cfg.PromptFile)
	}
	cfg.GitPath = strings.TrimSpace(cfg.GitPath)
	cfg.APIKeyEnv = strings.TrimSpace(cfg.APIKeyEnv)
	cfg.APIKey = strings.TrimSpace(cfg.APIKey)
	cfg.AuthType = strings.ToLower(strings.TrimSpace(cfg.AuthType))
	cfg.ReasoningEffort = strings.ToLower(strings.TrimSpace(cfg.ReasoningEffort))
	if cfg.Language == "" {
		cfg.Language = "zh-CN"
	}
	if cfg.Model == "" {
		return cfg, errors.New("请在 config.json 的 model 中填写服务商提供的模型 ID")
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
		return cfg, errors.New("api_type 可选 responses、chat_completions 或 anthropic_messages")
	}
	if cfg.Stream && cfg.APIType != apiResponses {
		return cfg, errors.New("stream: true 仅支持 responses 接口")
	}
	endpoint, err := url.Parse(cfg.APIURL)
	if err != nil || endpoint.Hostname() == "" || endpoint.User != nil || endpoint.Fragment != "" ||
		(endpoint.Scheme != "https" && endpoint.Scheme != "http") {
		return cfg, errors.New("api_url 应为完整的 HTTP 或 HTTPS 请求地址")
	}
	if cfg.AuthType == "" {
		cfg.AuthType = "bearer"
		if cfg.APIType == apiAnthropic {
			cfg.AuthType = "x-api-key"
		}
	}
	if cfg.AuthType != "bearer" && cfg.AuthType != "x-api-key" {
		return cfg, errors.New("auth_type 可选 bearer 或 x-api-key")
	}
	if cfg.APIKeyEnv != "" {
		if key := strings.TrimSpace(os.Getenv(cfg.APIKeyEnv)); key != "" {
			cfg.APIKey = key
		} else if cfg.APIKey == "" {
			return cfg, fmt.Errorf("当前进程中未读到环境变量 %q", cfg.APIKeyEnv)
		}
	}
	if strings.ContainsAny(cfg.APIKey, "\r\n") {
		return cfg, errors.New("API Key 应为单行文本")
	}
	return cfg, nil
}
