package render

import (
	"encoding/json"
	"fmt"
	"io/fs"
)

// JSON renders a template and unmarshals the result into v.
func JSON(name string, data any, v any) {
	jsonFromFS(templateFS, "templates/"+name, data, v)
}

func jsonFromFS(files fs.FS, name string, data any, v any) {
	content := parseFromFS(files, name, data)

	if err := json.Unmarshal(content, v); err != nil {
		panic(fmt.Errorf("unmarshal rendered json %s: %w", name, err))
	}
}
