package resource

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io/fs"
	"path/filepath"

	"github.com/spf13/afero"
)

// LoadFile reads a file from fs.
// No fmt.Errorf, so callers can inspect the original error.
func LoadFile(fs afero.Fs, name string) ([]byte, error) {
	data, err := afero.ReadFile(fs, name)
	if err != nil {
		return nil, err
	}
	return data, nil
}

// LoadJSON reads a JSON file into the provided struct or slice.
func LoadJSON(fs afero.Fs, name string, v any) error {
	data, err := afero.ReadFile(fs, name)
	if err != nil {
		return fmt.Errorf("failed to read %s: %w", name, err)
	}

	if err := json.Unmarshal(data, v); err != nil {
		return fmt.Errorf("failed to decode %s: %w", name, err)
	}

	return nil
}

// SaveFile writes data to name using tmp+rename within the same directory.
// If the existing file already contains identical data, the write is skipped.
func SaveFile(fs afero.Fs, name string, data []byte) (bool, error) {
	return SaveFileMode(fs, name, data, 0o600)
}

// SaveFileMode writes data to name using tmp+rename within the same directory.
// If the existing file already contains identical data, the write is skipped.
func SaveFileMode(fs afero.Fs, name string, data []byte, mode fs.FileMode) (bool, error) {
	old, err := afero.ReadFile(fs, name)
	if err == nil && bytes.Equal(old, data) {
		return false, nil
	}
	if err != nil {
		exists, statErr := afero.Exists(fs, name)
		if statErr != nil {
			return false, fmt.Errorf("failed to read %s: %w", name, statErr)
		}
		if exists {
			return false, fmt.Errorf("failed to load %s: %w", name, err)
		}
	}

	dir := filepath.Dir(name)
	base := filepath.Base(name)

	if dir != "." && dir != "" {
		if err := fs.MkdirAll(dir, 0o700); err != nil {
			return false, fmt.Errorf("failed to mkdir %s: %w", dir, err)
		}
	}

	file, err := afero.TempFile(fs, dir, "."+base+".*.tmp")
	if err != nil {
		return false, fmt.Errorf("failed to create temporary file for %s: %w", name, err)
	}
	tmp := file.Name()
	ok := false
	defer func() {
		if !ok {
			_ = fs.Remove(tmp)
		}
	}()

	_, writeErr := file.Write(data)
	closeErr := file.Close()
	if writeErr != nil {
		return false, fmt.Errorf("failed to write temp %s: %w", tmp, writeErr)
	}
	if closeErr != nil {
		return false, fmt.Errorf("failed to close temp %s: %w", tmp, closeErr)
	}
	if mode != 0o600 {
		if err := fs.Chmod(tmp, mode); err != nil {
			return false, fmt.Errorf("failed to set mode on temp %s: %w", tmp, err)
		}
	}

	if err := fs.Rename(tmp, name); err != nil {
		return false, fmt.Errorf("failed to rename %s to %s: %w", tmp, name, err)
	}

	ok = true
	return true, nil
}

// SaveJSON writes a struct or slice as formatted JSON to a file.
func SaveJSON(fs afero.Fs, name string, v any) (bool, error) {
	data, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return false, fmt.Errorf("encode %s: %w", name, err)
	}

	if len(data) == 0 || data[len(data)-1] != '\n' {
		data = append(data, '\n')
	}

	return SaveFile(fs, name, data)
}
