package main

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestGenerateResponsesStream(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var request struct {
			Stream bool `json:"stream"`
		}
		if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
			t.Error(err)
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		if !request.Stream || !strings.Contains(r.Header.Get("Accept"), "text/event-stream") {
			t.Error("expected an SSE request")
		}
		w.Header().Set("Content-Type", "text/event-stream; charset=utf-8")
		const stream = "event: response.output_text.delta\r\ndata: {\"delta\":\"fix: 修复\"}\r\n\r\n" +
			"data: {\"type\":\"response.output_text.delta\",\"delta\":\"登录\"}\n\n" +
			"data: {\"type\":\"response.completed\",\n" +
			"data: \"response\":{\"status\":\"completed\"}}\n\n"
		if _, err := io.WriteString(w, stream); err != nil {
			t.Error(err)
		}
	}))
	defer server.Close()
	cfg := config{APIURL: server.URL, APIType: apiResponses, Model: "test-model", Stream: true}
	got, err := generate(context.Background(), cfg, "diff", false)
	if err != nil || got != "fix: 修复登录" {
		t.Fatalf("generate = %q, %v", got, err)
	}
}

func TestReadResponsesStreamCompletion(t *testing.T) {
	const delta = "data: {\"type\":\"response.output_text.delta\",\"delta\":\"fragment\"}\n\n"
	const completed = "data: {\"type\":\"response.completed\",\"response\":{\"status\":\"completed\"}}\n\n"
	for _, tt := range []struct {
		name, events, want string
	}{
		{"prefer final response", delta + "data: {\"type\":\"response.completed\",\"response\":{\"output\":[{\"type\":\"message\",\"content\":[{\"type\":\"output_text\",\"text\":\"complete\"}]}]}}\n\n", "complete"},
		{"done replaces deltas", delta + "data: {\"type\":\"response.output_text.done\",\"text\":\"complete\"}\n\n" + completed, "complete"},
		{"content order", "data: {\"type\":\"response.output_text.delta\",\"content_index\":1,\"delta\":\"second\"}\n\n" + delta + completed, "fragment\nsecond"},
		{"incomplete", delta + "data: {\"type\":\"response.incomplete\"}\n\n", ""},
		{"failed", delta + "data: {\"type\":\"response.failed\"}\n\n", ""},
		{"error", delta + "event: error\ndata: {}\n\n", ""},
		{"disconnect", delta, ""},
		{"done without completion", delta + "data: [DONE]\n\n", ""},
		{"malformed", "data: {invalid}\n\n", ""},
		{"size limit", strings.Repeat(":"+strings.Repeat("x", 1022)+"\n", maxResponseBytes/1024+1) + completed, ""},
	} {
		t.Run(tt.name, func(t *testing.T) {
			reply, err := readResponsesStream(strings.NewReader(tt.events), simplifiedChinese)
			if tt.want == "" {
				if err == nil {
					t.Fatal("expected a stream error")
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			got, err := parseAPIReply(apiResponses, reply, false, simplifiedChinese)
			if err != nil || got != tt.want {
				t.Fatalf("parseAPIReply = %q, %v. Want %q", got, err, tt.want)
			}
		})
	}
}
