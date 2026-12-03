package main

import (
	"context"
	"encoding/base64"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"time"
)

func platformCommand(ctx context.Context, name string, args ...string) *exec.Cmd {
	cmd := exec.CommandContext(ctx, name, args...)
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	return cmd
}

func gitCandidates() []string {
	var paths []string
	if parent := os.Getenv("LOCALAPPDATA"); parent != "" {
		paths = append(paths, filepath.Join(parent, "Atlassian", "SourceTree", "git_local", "bin", "git.exe"))
	}
	for _, variable := range []string{"ProgramW6432", "ProgramFiles", "ProgramFiles(x86)"} {
		if parent := os.Getenv(variable); parent != "" {
			paths = append(paths, filepath.Join(parent, "Git", "cmd", "git.exe"))
		}
	}
	return paths
}

func copyToClipboard(message string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	powershell := filepath.Join(os.Getenv("SystemRoot"), "System32", "WindowsPowerShell", "v1.0", "powershell.exe")
	const script = "$ErrorActionPreference = 'Stop'; Add-Type -AssemblyName System.Windows.Forms; " +
		"$bytes = [Convert]::FromBase64String([Console]::In.ReadToEnd()); " +
		"[System.Windows.Forms.Clipboard]::SetText([Text.Encoding]::UTF8.GetString($bytes))"
	cmd := platformCommand(ctx, powershell, "-NoLogo", "-NoProfile", "-NonInteractive", "-STA", "-Command", script)
	// Pass the text on stdin to preserve Unicode and keep it out of the command line.
	cmd.Stdin = strings.NewReader(base64.StdEncoding.EncodeToString([]byte(message)))
	return cmd.Run()
}
