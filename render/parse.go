package render

import (
	"bytes"
	"embed"
	htmltemplate "html/template"
	"io/fs"
	"strings"
	"text/template"

	"github.com/carlos7ags/folio/document"
)

//go:embed templates
var templateFS embed.FS

func Load(name string) []byte {
	content, err := loadFromFS(templateFS, "templates/"+name)
	if err != nil {
		panic(err)
	}

	return content
}

func TryLoad(name string) ([]byte, error) {
	content, err := loadFromFS(templateFS, "templates/"+name)
	if err != nil {
		return nil, err
	}

	return content, nil
}

// Parse loads an embedded template and executes it with data.
// Interpolation is handled via the data object, no FuncMap.
func Parse(name string, data any) []byte {
	return parseFromFS(templateFS, "templates/"+name, data)
}

// ParseShell renders an embedded shell template with a shell argument quoting helper.
func ParseShell(name string, data any) []byte {
	return parseFromFS(templateFS, "templates/"+name, data, template.FuncMap{
		"shellQuote": shellQuote,
	})
}

// shellQuote encodes one POSIX shell argument, including embedded single quotes.
func shellQuote(value string) string {
	return "'" + strings.ReplaceAll(value, "'", "'\"'\"'") + "'"
}

func loadFromFS(files fs.FS, name string) ([]byte, error) {
	content, err := fs.ReadFile(files, name)
	if err != nil {
		return nil, err
	}

	return content, nil
}

func parseFromFS(files fs.FS, name string, data any, funcMaps ...template.FuncMap) []byte {
	content, err := loadFromFS(files, name)
	if err != nil {
		panic(err)
	}

	tmpl := template.New(name).Option("missingkey=error")

	for _, fm := range funcMaps {
		tmpl = tmpl.Funcs(fm)
	}

	tmpl, err = tmpl.Parse(string(content))
	if err != nil {
		panic(err)
	}

	var result bytes.Buffer

	if err := tmpl.Execute(&result, data); err != nil {
		panic(err)
	}

	return result.Bytes()
}

// ParseHTML loads an embedded HTML template and executes it with data.
// HTML escaping is handled automatically.
func ParseHTML(name string, data any) []byte {
	content := Load(name)

	tmpl, err := htmltemplate.New(name).
		Option("missingkey=error").
		Parse(string(content))
	if err != nil {
		panic(err)
	}

	var result bytes.Buffer

	if err := tmpl.Execute(&result, data); err != nil {
		panic(err)
	}

	return result.Bytes()
}

// HTMLToPDF converts HTML content into a PDF document.
func HTMLToPDF(content []byte) ([]byte, error) {
	doc := document.NewDocument(document.PageSizeA4)
	doc.AddHTML(string(content), nil)

	return doc.ToBytes()
}
