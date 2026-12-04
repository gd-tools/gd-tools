package render

import (
	"bufio"
	"bytes"
	"fmt"
	"io/fs"
	"strings"
)

// SQL renders a simple SQL template and splits it into statements.
// A statement is considered complete when a non-empty line ends with ';'.
// Statements may span multiple lines.
// Empty lines and line comments starting with "--" or "#" are ignored.
func SQL(name string, data any) []string {
	return sqlFromFS(templateFS, "templates/"+name, data)
}

func sqlFromFS(files fs.FS, name string, data any) []string {
	content := parseFromFS(files, name, data)

	scanner := bufio.NewScanner(bytes.NewReader(content))

	var (
		stmts []string
		bld   strings.Builder
	)

	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())

		if line == "" ||
			strings.HasPrefix(line, "--") ||
			strings.HasPrefix(line, "#") {
			continue
		}

		if bld.Len() > 0 {
			bld.WriteByte(' ')
		}

		bld.WriteString(line)

		if strings.HasSuffix(line, ";") {
			stmt := strings.TrimSpace(bld.String())
			stmt = strings.TrimSuffix(stmt, ";")
			stmt = strings.TrimSpace(stmt)

			if stmt != "" {
				stmts = append(stmts, stmt)
			}

			bld.Reset()
		}
	}

	if err := scanner.Err(); err != nil {
		panic(err)
	}

	if strings.TrimSpace(bld.String()) != "" {
		panic(fmt.Errorf("unterminated SQL statement in %s", name))
	}

	return stmts
}
