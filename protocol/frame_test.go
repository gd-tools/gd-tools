package protocol

import (
	"bytes"
	"errors"
	"io"
	"strings"
	"testing"
)

func TestMessageFraming(t *testing.T) {
	var stream bytes.Buffer
	for _, name := range []string{"mail.example.test", "apps.example.test"} {
		if err := EncodeMessage(&stream, Compose{Path: name, Pull: true}); err != nil {
			t.Fatal(err)
		}
	}
	for _, name := range []string{"mail.example.test", "apps.example.test"} {
		var value Compose
		raw, err := DecodeMessage(&stream, &value)
		if err != nil || value.Path != name || !value.Pull || !bytes.Contains(raw, []byte(name)) {
			t.Fatalf("decoded message = %+v, %v", value, err)
		}
	}
	if stream.Len() != 0 {
		t.Error("bytes remain after both frames")
	}
}

func TestDecodeMessageRejectsMalformedFrames(t *testing.T) {
	for _, tc := range []struct{ input, want string }{
		{"123", "read header"},
		{"00000002;{}", "terminator"},
		{"0000-002:{}", "digits"},
		{"00000000:", "invalid message size"},
		{"01048577:", "message too large"},
		{"00000003:{}", "read body"},
		{"00000001:{", "decode message"},
	} {
		var req Request
		if _, err := DecodeMessage(strings.NewReader(tc.input), &req); err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("frame %q returned %v, want %q", tc.input, err, tc.want)
		}
	}
}

type failingFrameWriter struct{ writesBeforeError int }

func (w *failingFrameWriter) Write(p []byte) (int, error) {
	if w.writesBeforeError == 0 {
		return 0, io.ErrClosedPipe
	}
	w.writesBeforeError--
	return len(p), nil
}

func TestEncodeMessageErrors(t *testing.T) {
	for _, tc := range []struct {
		value any
		want  string
	}{
		{make(chan int), "marshal message"},
		{strings.Repeat("x", MaxRequestSize), "message too large"},
	} {
		if err := EncodeMessage(io.Discard, tc.value); err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("EncodeMessage error = %v, want %q", err, tc.want)
		}
	}
	for i, want := range []string{"write header", "write body"} {
		err := EncodeMessage(&failingFrameWriter{writesBeforeError: i}, Compose{})
		if !errors.Is(err, io.ErrClosedPipe) || !strings.Contains(err.Error(), want) {
			t.Errorf("EncodeMessage error = %v, want %q with write cause", err, want)
		}
	}
}
