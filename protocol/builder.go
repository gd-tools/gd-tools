package protocol

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"sort"
	"strings"

	"github.com/gd-tools/gd-tools/layout"
	"github.com/spf13/afero"
)

// Builder collects text lines.
type Builder struct {
	lines []string

	Layout *layout.Layout
	Path   string
}

// NewBuilderFromFile loads a Builder or returns an empty one.
func NewBuilderFromFile(lyt *layout.Layout, path string) *Builder {
	bld := &Builder{
		Layout: lyt,
		Path:   path,
	}

	data, err := afero.ReadFile(lyt.FS, path)
	if err != nil {
		return bld
	}

	if dbld, err := NewBuilderFromBytes(data); err == nil {
		dbld.Layout = lyt
		dbld.Path = path
		return dbld
	}

	return bld
}

// NewBuilderFromBytes takes a byte slice and converts it into lines.
func NewBuilderFromBytes(data []byte) (*Builder, error) {
	bld := &Builder{}

	scanner := bufio.NewScanner(bytes.NewReader(data))
	for scanner.Scan() {
		bld.Add(scanner.Text())
	}

	if err := scanner.Err(); err != nil {
		return nil, err
	}

	return bld, nil
}

// Save writes the lines to the path they were loaded from.
func (bld *Builder) Save() error {
	if bld.Layout == nil {
		bld.Layout = layout.Prod()
	}
	if bld.Path == "" {
		return fmt.Errorf("path is empty")
	}

	if err := afero.WriteFile(bld.Layout.FS, bld.Path, bld.Bytes(), 0644); err != nil {
		return fmt.Errorf("failed to write %s: %w", bld.Path, err)
	}

	return nil
}

// HasLines reports whether the buffer contains any lines.
func (bld *Builder) HasLines() bool {
	return len(bld.lines) > 0
}

// IsEmpty reports whether the buffer contains no lines.
func (bld *Builder) IsEmpty() bool {
	return len(bld.lines) == 0
}

// Len reports the number of lines in the buffer.
func (bld *Builder) Len() int {
	return len(bld.lines)
}

// First returns the first line in the buffer.
func (bld *Builder) First() string {
	if len(bld.lines) == 0 {
		return ""
	}

	return bld.lines[0]
}

// Last returns the last line in the buffer.
func (bld *Builder) Last() string {
	if len(bld.lines) == 0 {
		return ""
	}

	return bld.lines[len(bld.lines)-1]
}

// Find returns the index of the line, or -1 if not found.
func (bld *Builder) Find(line string) int {
	for index, exist := range bld.lines {
		if exist == line {
			return index
		}
	}

	return -1
}

// Add appends a single line.
func (bld *Builder) Add(line string) {
	bld.lines = append(bld.lines, line)
}

// Addf formats and appends a single line.
func (bld *Builder) Addf(format string, args ...any) {
	bld.lines = append(bld.lines, fmt.Sprintf(format, args...))
}

// Insert prepends a single line.
func (bld *Builder) Insert(line string) {
	bld.lines = append([]string{line}, bld.lines...)
}

// Append appends multiple lines.
func (bld *Builder) Append(lines ...string) {
	bld.lines = append(bld.lines, lines...)
}

// DeleteByIndex deletes the addressed line.
func (bld *Builder) DeleteByIndex(index int) {
	if index >= 0 && index < len(bld.lines) {
		bld.lines = append(bld.lines[:index], bld.lines[index+1:]...)
	}
}

// Reset clears the buffer.
func (bld *Builder) Reset() {
	bld.lines = nil
}

// Contains reports whether the line already exists in the buffer.
func (bld *Builder) Contains(line string) bool {
	for _, cmp := range bld.lines {
		if cmp == line {
			return true
		}
	}
	return false
}

// Ensure appends the line only if it is not already present.
func (bld *Builder) Ensure(line string) {
	if bld.Contains(line) {
		return
	}
	bld.lines = append(bld.lines, line)
}

// Lines returns a copy of the internal lines.
func (bld *Builder) Lines() []string {
	out := make([]string, len(bld.lines))
	copy(out, bld.lines)
	return out
}

func (bld *Builder) JoinSpace() string {
	return strings.Join(bld.lines, " ")
}

func (bld *Builder) JoinComma() string {
	return strings.Join(bld.lines, ", ")
}

func (bld *Builder) SortedSpace() string {
	bld.Normalize()

	return strings.Join(bld.lines, " ")
}

func (bld *Builder) SortedComma() string {
	bld.Normalize()

	return strings.Join(bld.lines, ", ")
}

func (bld *Builder) SortedLines() []string {
	bld.Normalize()

	return bld.Lines()
}

// Sort sorts the lines in place.
func (bld *Builder) Sort() {
	sort.Strings(bld.lines)
}

// Unique removes duplicate and empty lines while preserving first occurrence order.
func (bld *Builder) Unique() {
	if len(bld.lines) == 0 {
		return
	}

	seen := make(map[string]struct{}, len(bld.lines))
	out := make([]string, 0, len(bld.lines))

	for _, line := range bld.lines {
		if line == "" {
			continue
		}
		if _, ok := seen[line]; ok {
			continue
		}
		seen[line] = struct{}{}
		out = append(out, line)
	}

	bld.lines = out
}

// Normalize removes duplicate and empty lines and sorts the result.
func (bld *Builder) Normalize() {
	bld.Unique()
	bld.Sort()
}

// NormalizeWithFirst removes duplicate and empty lines, places first at the
// beginning if it is not empty, and sorts all remaining lines behind it.
func (bld *Builder) NormalizeWithFirst(first string) {
	seen := make(map[string]struct{}, len(bld.lines)+1)
	out := make([]string, 0, len(bld.lines)+1)

	if first != "" {
		seen[first] = struct{}{}
		out = append(out, first)
	}

	rest := make([]string, 0, len(bld.lines))
	for _, line := range bld.lines {
		if line == "" {
			continue
		}
		if _, ok := seen[line]; ok {
			continue
		}
		seen[line] = struct{}{}
		rest = append(rest, line)
	}

	sort.Strings(rest)
	bld.lines = append(out, rest...)
}

// IsEqual reports whether both buffers contain exactly the same lines
// in the same order.
func (bld *Builder) IsEqual(cmp *Builder) bool {
	if cmp == nil {
		return false
	}
	if len(bld.lines) != len(cmp.lines) {
		return false
	}
	for i := range bld.lines {
		if bld.lines[i] != cmp.lines[i] {
			return false
		}
	}
	return true
}

// String returns all lines joined by "\n" and terminated by a trailing newline.
// For an empty buffer it returns an empty string.
func (bld *Builder) String() string {
	if len(bld.lines) == 0 {
		return ""
	}
	return strings.Join(bld.lines, "\n") + "\n"
}

// Bytes returns the buffer as byte slice.
func (bld *Builder) Bytes() []byte {
	if len(bld.lines) == 0 {
		return nil
	}
	return []byte(strings.Join(bld.lines, "\n") + "\n")
}

// MarshalJSON encodes Builder as a JSON string array.
func (bld Builder) MarshalJSON() ([]byte, error) {
	return json.Marshal(bld.lines)
}

// UnmarshalJSON decodes Builder from a JSON string array.
func (bld *Builder) UnmarshalJSON(data []byte) error {
	if bld == nil {
		return fmt.Errorf("nil Builder")
	}

	if string(data) == "null" {
		bld.lines = nil
		return nil
	}

	var lines []string
	if err := json.Unmarshal(data, &lines); err != nil {
		return err
	}

	bld.lines = lines

	return nil
}
