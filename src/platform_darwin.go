package main

import (
	"context"
	"os/exec"
	"strings"
	"time"
)

func platformCommand(ctx context.Context, name string, args ...string) *exec.Cmd {
	return exec.CommandContext(ctx, name, args...)
}

func gitCandidates() []string {
	return []string{
		"/Applications/Sourcetree.app/Contents/Resources/git_local/bin/git",
		"/opt/homebrew/bin/git",
		"/usr/local/bin/git",
		"/usr/bin/git",
	}
}

func copyToClipboard(message string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 7*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, "/usr/bin/pbcopy")
	cmd.Env = append(cmd.Environ(), "LC_ALL=en_US.UTF-8")
	cmd.Stdin = strings.NewReader(message)
	return cmd.Run()
}
