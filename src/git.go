package main

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

const maxDiffBytes = 80_000

// Keep a bounded prefix while draining Git's output to let it exit normally.
type diffBuffer struct {
	buffer    bytes.Buffer
	truncated bool
}

func (b *diffBuffer) Write(p []byte) (int, error) {
	remaining := maxDiffBytes - b.buffer.Len()
	if len(p) > remaining {
		b.truncated = true
	}
	b.buffer.Write(p[:min(len(p), remaining)])
	return len(p), nil
}

func stagedDiff(ctx context.Context, repo, customGit string, l locale) (string, bool, error) {
	git, err := findGit(customGit, l)
	if err != nil {
		return "", false, err
	}
	cmd := platformCommand(ctx, git, "-C", repo, "-c", "core.quotePath=false", "--no-pager", "diff",
		"--cached", "--ita-invisible-in-index", "--no-ext-diff", "--no-textconv",
		"--no-color", "--no-relative", "--src-prefix=a/", "--dst-prefix=b/",
		"--find-renames", "--submodule=short", "--unified=3",
		"--stat=100,70,100", "--summary", "--patch", "--")
	var diff diffBuffer
	var stderr bytes.Buffer
	cmd.Stdout = &diff
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		if ctx.Err() != nil {
			return "", false, errors.New(l.text(msgGitTimeout))
		}
		detail := strings.TrimSpace(stderr.String())
		if detail != "" {
			return "", false, fmt.Errorf(l.text(msgGitDetail), detail)
		}
		return "", false, fmt.Errorf(l.text(msgGitError), err)
	}
	if diff.buffer.Len() == 0 {
		return "", false, errors.New(l.text(msgGitEmpty))
	}
	return strings.ToValidUTF8(diff.buffer.String(), "�"), diff.truncated, nil
}

func findGit(customGit string, l locale) (string, error) {
	if customGit != "" {
		if !filepath.IsAbs(customGit) {
			return "", errors.New(l.text(msgGitPath))
		}
		return customGit, nil
	}
	if path, err := exec.LookPath("git"); err == nil && filepath.IsAbs(path) {
		return path, nil
	}
	for _, path := range gitCandidates() {
		if info, err := os.Stat(path); err == nil && info.Mode().IsRegular() {
			return path, nil
		}
	}
	return "", errors.New(l.text(msgGitMissing))
}
