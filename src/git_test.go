package main

import (
	"bytes"
	"io"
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
