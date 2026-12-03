package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestReadConfigAPIKeyEnvironment(t *testing.T) {
	const env = "COMMITDRAFT_TEST_API_KEY"
	for _, tt := range []struct {
		name, environment, fileKey, want string
	}{
		{"environment overrides file", " from-env ", "from-file", "from-env"},
		{"empty environment uses file", "", "from-file", "from-file"},
		{"empty environment without file key", " ", "", ""},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Setenv(env, tt.environment)
			cfg, err := readConfig(writeTestConfig(t, map[string]string{
				"model": "test-model", "api_key": tt.fileKey, "api_key_env": env,
			}), "")
			if tt.want == "" {
				if err == nil || !strings.Contains(err.Error(), env) {
					t.Fatalf("expected a missing environment variable error, got %v", err)
				}
				return
			}
			if err != nil || cfg.APIKey != tt.want {
				t.Fatalf("API key precedence failed: %v", err)
			}
		})
	}
}

func TestReadConfigAPIEndpoints(t *testing.T) {
	for _, tt := range []struct {
		name, endpoint, wantType string
	}{
		{"responses default", "", apiResponses},
		{"chat suffix", "https://example.net/gateway/v1/chat/completions/?region=one", apiChat},
		{"messages suffix", "https://example.net/v1/messages", apiAnthropic},
		{"responses suffix", "https://example.net/v1/responses", apiResponses},
		{"local HTTP", "http://127.0.0.1:8080/v1/responses", apiResponses},
		{"missing host", "https:///v1/responses", ""},
		{"unsupported protocol", "ftp://example.net/v1/responses", ""},
		{"relative URL", "/v1/responses", ""},
		{"credentials in URL", "https://user:secret@example.net", ""},
		{"URL fragment", "https://example.net/v1/responses#fragment", ""},
	} {
		t.Run(tt.name, func(t *testing.T) {
			cfg, err := readConfig(writeTestConfig(t, map[string]string{"model": "test-model", "api_url": tt.endpoint}), "")
			if tt.wantType == "" {
				if err == nil || !strings.Contains(err.Error(), "api_url") {
					t.Fatalf("expected a URL error, got %v", err)
				}
				return
			}
			if err != nil || cfg.APIType != tt.wantType {
				t.Fatalf("API type = %q, error = %v, want %q", cfg.APIType, err, tt.wantType)
			}
		})
	}
}

func TestConfigErrorsUseEffectiveLanguage(t *testing.T) {
	path := writeTestConfig(t, map[string]string{"language": "zh-Hant-TW"})
	_, err := readConfig(path, "")
	if err == nil || !strings.Contains(err.Error(), "服務商") {
		t.Fatalf("expected a Traditional Chinese model error, got %v", err)
	}
	_, err = readConfig(path, "en")
	if err == nil || !strings.Contains(err.Error(), "the model ID from your provider") {
		t.Fatalf("expected an English model error, got %v", err)
	}
	_, err = readConfig(filepath.Join(t.TempDir(), "missing.json"), "en")
	if err == nil || !strings.Contains(err.Error(), "Could not read configuration file") {
		t.Fatalf("expected an English configuration read error, got %v", err)
	}
}

func writeTestConfig(t *testing.T, fields map[string]string) string {
	t.Helper()
	data, err := json.Marshal(fields)
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "config.json")
	if err := os.WriteFile(path, data, 0600); err != nil {
		t.Fatal(err)
	}
	return path
}
