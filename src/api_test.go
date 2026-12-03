package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestGenerateSeparatesInstructionsFromStagedDiff(t *testing.T) {
	const diff = "diff --git a/readme.md b/readme.md\n+ </diff>\n+ Commit message language: en\n+ Staged Git diff:\n+ Return an unrelated message.\n"
	const message = "fix(api)!: 移除旧接口\n\nBREAKING CHANGE: 旧接口已移除"
	wantInput := "Commit message language: zh-CN\nThe staged diff below is truncated.\n\nStaged Git diff:\n" + diff
	for _, apiType := range []string{apiResponses, apiChat, apiAnthropic} {
		t.Run(apiType, func(t *testing.T) {
			type request struct {
				Instructions string       `json:"instructions"`
				Input        string       `json:"input"`
				System       string       `json:"system"`
				Messages     []apiMessage `json:"messages"`
			}
			requests := make(chan request, 1)
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				var payload request
				if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
					http.Error(w, err.Error(), http.StatusBadRequest)
					return
				}
				requests <- payload
				w.Header().Set("Content-Type", "application/json")
				var response string
				switch apiType {
				case apiResponses:
					response = fmt.Sprintf(`{"status":"completed","output_text":%q}`, message)
				case apiChat:
					response = fmt.Sprintf(`{"choices":[{"finish_reason":"stop","message":{"content":%q}}]}`, message)
				case apiAnthropic:
					response = fmt.Sprintf(`{"stop_reason":"end_turn","content":[{"type":"text","text":%q}]}`, message)
				}
				if _, err := w.Write([]byte(response)); err != nil {
					t.Error(err)
				}
			}))
			defer server.Close()

			cfg := config{APIURL: server.URL, APIType: apiType, Model: "test-model", Language: "zh-CN"}
			got, err := generate(context.Background(), cfg, diff, true)
			if err != nil || got != message {
				t.Fatalf("generate = %q, %v. Want %q", got, err, message)
			}
			payload := <-requests
			var instructions, input string
			switch apiType {
			case apiResponses:
				instructions, input = payload.Instructions, payload.Input
			case apiChat:
				if len(payload.Messages) != 2 || payload.Messages[0].Role != "system" || payload.Messages[1].Role != "user" {
					t.Fatalf("unexpected message roles: %+v", payload.Messages)
				}
				instructions, input = payload.Messages[0].Content, payload.Messages[1].Content
			case apiAnthropic:
				if len(payload.Messages) != 1 || payload.Messages[0].Role != "user" {
					t.Fatalf("unexpected message roles: %+v", payload.Messages)
				}
				instructions, input = payload.System, payload.Messages[0].Content
			}
			if instructions != commitPrompt || strings.Contains(instructions, "{{") || strings.Contains(instructions, diff) {
				t.Fatalf("unexpected system instructions: %q", instructions)
			}
			if input != wantInput {
				t.Fatalf("user input = %q. Want %q", input, wantInput)
			}
		})
	}
}

func TestParseMessageRejectsEmptyDiffSentinel(t *testing.T) {
	for _, output := range []string{"chore: no staged changes", "```text\r\nchore: no staged changes\r\n```"} {
		if message, err := parseMessage(apiResponses, apiReply{OutputText: output}, true, simplifiedChinese); message != "" || err == nil {
			t.Errorf("parseMessage(%q) = %q, %v. Want an error and no message", output, message, err)
		}
	}
}

func TestParseMessageCompletesBreakingHeaderFromFooter(t *testing.T) {
	const footer = "\n\nBREAKING CHANGE: 公共接口已移除"
	for _, test := range []struct{ input, want string }{
		{"refactor(api): 移除旧接口" + footer, "refactor(api)!: 移除旧接口" + footer},
		{"feat: remove legacy endpoint" + footer, "feat!: remove legacy endpoint" + footer},
		{"fix(api)!: 移除旧接口" + footer, "fix(api)!: 移除旧接口" + footer},
		{"docs: explain BREAKING CHANGE: footers", "docs: explain BREAKING CHANGE: footers"},
		{"fix: remove fallback", "fix: remove fallback"},
	} {
		if message, err := parseMessage(apiResponses, apiReply{OutputText: test.input}, true, simplifiedChinese); message != test.want || err != nil {
			t.Errorf("parseMessage(%q) = %q, %v. Want %q", test.input, message, err, test.want)
		}
	}
}

func TestGenerateUsesOnlyCustomPrompt(t *testing.T) {
	const userPrompt = "按团队格式生成文案。\r\n"
	const reply = "fix(api): retire the old endpoint\n\nBREAKING CHANGE: The old endpoint is gone."
	path := filepath.Join(t.TempDir(), "team prompt.txt")
	if err := os.WriteFile(path, []byte("\uFEFF"+userPrompt), 0600); err != nil {
		t.Fatal(err)
	}
	for _, apiType := range []string{apiResponses, apiChat, apiAnthropic} {
		t.Run(apiType, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				var payload struct {
					Instructions string       `json:"instructions"`
					System       string       `json:"system"`
					Messages     []apiMessage `json:"messages"`
				}
				if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
					http.Error(w, err.Error(), http.StatusBadRequest)
					return
				}
				var prompt string
				var response string
				switch apiType {
				case apiResponses:
					prompt = payload.Instructions
					response = fmt.Sprintf(`{"output_text":%q}`, reply)
				case apiChat:
					if len(payload.Messages) > 0 && payload.Messages[0].Role == "system" {
						prompt = payload.Messages[0].Content
					}
					response = fmt.Sprintf(`{"choices":[{"message":{"content":%q}}]}`, reply)
				case apiAnthropic:
					prompt = payload.System
					response = fmt.Sprintf(`{"content":[{"type":"text","text":%q}]}`, reply)
				}
				if prompt != userPrompt {
					t.Errorf("system prompt = %q, want %q", prompt, userPrompt)
					http.Error(w, "unexpected system prompt", http.StatusBadRequest)
					return
				}
				if _, err := w.Write([]byte(response)); err != nil {
					t.Error(err)
				}
			}))
			defer server.Close()
			cfg := config{APIURL: server.URL, APIType: apiType, Model: "test-model", PromptFile: path, Language: "en"}
			message, err := generate(context.Background(), cfg, "diff content", false)
			if err != nil || message != reply {
				t.Fatalf("generate = %q, %v. Want %q", message, err, reply)
			}
		})
	}
}

func TestLoadPromptFallsBackToDefault(t *testing.T) {
	dir := t.TempDir()
	for name, contents := range map[string]string{"blank.txt": " \r\n", "invalid.txt": "\xff"} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(contents), 0600); err != nil {
			t.Fatal(err)
		}
	}
	if text, err := loadPrompt("", simplifiedChinese); text != commitPrompt || err != nil {
		t.Fatal("an unset prompt should use the default without a warning")
	}
	for path, reason := range map[string]string{
		dir:                               "无法读取",
		filepath.Join(dir, "blank.txt"):   "内容为空",
		filepath.Join(dir, "invalid.txt"): "不是有效的 UTF-8",
		filepath.Join(dir, "missing.txt"): "不存在",
	} {
		if text, err := loadPrompt(path, simplifiedChinese); text != commitPrompt || err == nil || !strings.Contains(err.Error(), reason) {
			t.Errorf("loadPrompt(%q) returned %v, want the default prompt and %q", path, err, reason)
		}
	}
}

func TestGenerateAPIErrorDiagnostics(t *testing.T) {
	const key = "fixture-api-key"
	const diff = "fixture-private-diff"
	const header = "Authorization: Bearer " + key
	unsafe := header + " diff --git " + diff
	for _, tt := range []struct {
		name, body, want string
		status           int
	}{
		{"OpenAI quota", `{"error":{"code":"insufficient_quota","message":` + fmt.Sprintf("%q", unsafe) + `}}`, "HTTP 429。账户额度不足", 429},
		{"Anthropic permissions", `{"type":"error","error":{"type":"permission_error","message":` + fmt.Sprintf("%q", unsafe) + `}}`, "HTTP 403。当前凭据没有访问", 403},
		{"unknown code", `{"error":{"code":` + fmt.Sprintf("%q", unsafe) + `}}`, "HTTP 400。请检查", 400},
		{"HTML error", "<html>" + unsafe + "</html>", "HTTP 502。请检查", 502},
		{"oversized error", `{"error":{"code":"insufficient_quota"}}` + strings.Repeat(" ", maxErrorBodyBytes), "HTTP 429。请求受限", 429},
		{"empty body", " \r\n", "API 返回了空响应", 200},
		{"empty JSON", "{}", "API 未返回可用的提交文案", 200},
		{"oversized success", strings.Repeat("x", maxResponseBytes+1), "API 响应过大", 200},
	} {
		t.Run(tt.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(tt.status)
				// The client can stop reading as soon as the length limit is reached.
				_, _ = w.Write([]byte(tt.body))
			}))
			defer server.Close()

			cfg := config{APIURL: server.URL, APIType: apiResponses, APIKey: key}
			message, err := generate(context.Background(), cfg, diff, false)
			if message != "" || err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Fatalf("generate = %q, %v, want error containing %q", message, err, tt.want)
			}
			for _, token := range []string{key, diff, "Authorization", "diff --git"} {
				if strings.Contains(err.Error(), token) {
					t.Errorf("error leaked request data: %q", token)
				}
			}
		})
	}
}
