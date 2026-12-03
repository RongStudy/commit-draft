package main

import (
	"bytes"
	"context"
	"io"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestDiffBufferBoundsCopiedOutput(t *testing.T) {
	var diff diffBuffer
	input := bytes.Repeat([]byte("x"), maxDiffBytes+1)
	source := struct{ io.Reader }{bytes.NewReader(input)}
	copied, err := io.Copy(&diff, source)
	if err != nil || copied != int64(len(input)) {
		t.Fatalf("io.Copy = (%d, %v), want (%d, nil)", copied, err, len(input))
	}
	if diff.buffer.Len() != maxDiffBytes || !diff.truncated {
		t.Fatalf("buffered %d bytes, truncated = %v", diff.buffer.Len(), diff.truncated)
	}
}

func TestStagedDiffErrors(t *testing.T) {
	dir := t.TempDir()
	_, _, err := stagedDiff(context.Background(), dir, filepath.Join(dir, "missing-git.exe"), simplifiedChinese)
	if err == nil || !strings.Contains(err.Error(), "读取暂存改动失败") {
		t.Fatalf("stagedDiff with missing Git returned %v", err)
	}

	git, err := findGit("", simplifiedChinese)
	if err != nil {
		t.Skip("Git is required to test repository errors")
	}
	_, _, err = stagedDiff(context.Background(), filepath.Join(dir, "missing-repo"), git, simplifiedChinese)
	if err == nil || !strings.Contains(err.Error(), "读取暂存改动失败") {
		t.Fatalf("stagedDiff with missing repository returned %v", err)
	}

	if out, err := exec.Command(git, "-C", dir, "init", "-q").CombinedOutput(); err != nil {
		t.Fatalf("git init: %v, %s", err, out)
	}
	diff, truncated, err := stagedDiff(context.Background(), dir, git, simplifiedChinese)
	if diff != "" || truncated || err == nil || !strings.Contains(err.Error(), "没有已暂存的改动") {
		t.Fatalf("stagedDiff with empty index = %q, %v, %v", diff, truncated, err)
	}
}
