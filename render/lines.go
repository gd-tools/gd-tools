package render

import (
	"bufio"
	"bytes"
	"io/fs"
	"strings"
)

// Lines loads a textual list from the gdt binary.
// Where comment is usually something like '#'.
func Lines(name, comment string, data any) []string {
	return linesFromFS(templateFS, "templates/"+name, comment, data)
}

func linesFromFS(files fs.FS, name, comment string, data any) []string {
	content := parseFromFS(files, name, data)

	scanner := bufio.NewScanner(bytes.NewReader(content))

	var lines []string

	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())

		if line == "" {
			continue
		}

		if comment != "" && strings.HasPrefix(line, comment) {
			continue
		}

		lines = append(lines, line)
	}

	if err := scanner.Err(); err != nil {
		panic(err)
	}

	return lines
}
