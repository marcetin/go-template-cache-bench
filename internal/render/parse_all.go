package render

import (
	"html/template"
)

type ParseAllRenderer struct {
	templateDir string
}

func NewParseAllRenderer(templateDir string) *ParseAllRenderer {
	return &ParseAllRenderer{
		templateDir: templateDir,
	}
}

func (r *ParseAllRenderer) Render(pageName string, data *PageData) (string, error) {
	// Discover all template files on every request
	paths, err := DiscoverTemplates(r.templateDir)
	if err != nil {
		return "", err
	}

	// Parse all templates
	tmpl, err := template.New("all").ParseFiles(paths.All...)
	if err != nil {
		return "", err
	}

	// Execute the requested page template
	return ExecuteTemplate(tmpl, pageName, data)
}
