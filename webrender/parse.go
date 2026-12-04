package webrender

import (
	"bytes"
	"embed"
	"html/template"
	"io/fs"
)

//go:embed templates
var templateFS embed.FS

// TemplateFS returns the embedded webrender template filesystem.
func TemplateFS() embed.FS {
	return templateFS
}

// Parse loads multiple embedded HTML templates and executes root.
func ParseHTML(root string, data any, names ...string) []byte {
	paths := make([]string, 0, len(names))
	for _, name := range names {
		paths = append(paths, "templates/"+name)
	}

	tmpl := template.New(root).Option("missingkey=error")

	parsed, err := tmpl.ParseFS(templateFS, paths...)
	if err != nil {
		panic(err)
	}

	var result bytes.Buffer

	if err := parsed.ExecuteTemplate(&result, root, data); err != nil {
		panic(err)
	}

	return result.Bytes()
}

// StaticFS returns the embedded static website files.
func StaticFS() fs.FS {
	sub, err := fs.Sub(templateFS, "templates/static")
	if err != nil {
		panic(err)
	}

	return sub
}
