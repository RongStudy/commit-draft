package main

import (
	"errors"
	"strings"
	"testing"
)

func TestDeliverMessageClipboardFailure(t *testing.T) {
	const message = "fix: 保留可手动复制的文案"
	var output strings.Builder
	clipboardErr := errors.New("clipboard unavailable")
	err := deliverMessage(&output, message, false, func(got string) error {
		if got != message {
			t.Errorf("clipboard received %q, want %q", got, message)
		}
		return clipboardErr
	}, simplifiedChinese)
	if !errors.Is(err, clipboardErr) || !strings.Contains(err.Error(), "可手动复制上方文案") {
		t.Fatalf("deliverMessage returned %v", err)
	}
	if output.String() != message+"\n" {
		t.Errorf("stdout = %q, want the original message", output.String())
	}
}

func TestHelpLanguage(t *testing.T) {
	for _, test := range []struct {
		name, configured, override, heading string
	}{
		{"default", "", "", "用法: "},
		{"English config", "en-GB", "", "Usage: "},
		{"Traditional Chinese config", "zh-HK", "", "用法: "},
		{"other draft language", "ja", "", "Usage: "},
		{"CLI override", "zh-CN", "English", "Usage: "},
	} {
		t.Run(test.name, func(t *testing.T) {
			path := writeTestConfig(t, map[string]string{"language": test.configured})
			args := []string{"--help", "--config", path}
			if test.override != "" {
				args = append(args, "--language", test.override)
			}
			var stderr strings.Builder
			if err := run(args, &stderr); err != nil {
				t.Fatal(err)
			}
			if !strings.HasPrefix(stderr.String(), test.heading) {
				t.Fatalf("help output = %q, want heading %q", stderr.String(), test.heading)
			}
			if test.configured == "zh-HK" && !strings.Contains(stderr.String(), "Git 儲存庫路徑") {
				t.Fatalf("expected Traditional Chinese help, got %q", stderr.String())
			}
		})
	}
}
