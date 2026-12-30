package protocol

import (
	"encoding/json"
	"fmt"
	"io"
	"strconv"
	"strings"
)

const (
	MaxRequestSize = 64 << 20 // 64 MB
	HeaderLen      = 8
)

// EncodeMessage writes JSON preceded by its eight-digit byte length and a colon.
func EncodeMessage(w io.Writer, v any) error {
	data, err := json.Marshal(v)
	if err != nil {
		return fmt.Errorf("marshal message: %w", err)
	}
	if len(data) == 0 {
		return fmt.Errorf("empty message")
	}
	if len(data) > MaxRequestSize {
		return fmt.Errorf("message too large: %d", len(data))
	}

	header := fmt.Sprintf("%0*d:", HeaderLen, len(data))
	if _, err := io.WriteString(w, header); err != nil {
		return fmt.Errorf("write header: %w", err)
	}
	if _, err := w.Write(data); err != nil {
		return fmt.Errorf("write body: %w", err)
	}
	return nil
}

// DecodeMessage reads one bounded frame and returns its JSON bytes, including when decoding the payload fails.
func DecodeMessage(r io.Reader, v any) ([]byte, error) {
	header := make([]byte, HeaderLen+1)
	if _, err := io.ReadFull(r, header); err != nil {
		return nil, fmt.Errorf("read header: %w", err)
	}

	if header[HeaderLen] != ':' {
		return nil, fmt.Errorf("invalid header terminator: %q", header[HeaderLen])
	}

	sizeText := string(header[:HeaderLen])
	if strings.TrimLeft(sizeText, "0123456789") != "" {
		return nil, fmt.Errorf("invalid header digits: %q", sizeText)
	}

	n, err := strconv.Atoi(sizeText)
	if err != nil {
		return nil, fmt.Errorf("parse header size %q: %w", sizeText, err)
	}
	if n <= 0 {
		return nil, fmt.Errorf("invalid message size: %d", n)
	}
	if n > MaxRequestSize {
		return nil, fmt.Errorf("message too large: %d", n)
	}

	data := make([]byte, n)
	if _, err := io.ReadFull(r, data); err != nil {
		return nil, fmt.Errorf("read body: %w", err)
	}
	if err := json.Unmarshal(data, v); err != nil {
		return data, fmt.Errorf("decode message: %w", err)
	}

	return data, nil
}
