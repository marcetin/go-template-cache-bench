package render

import (
	"html/template"
	"sync"
)

type ParsePrelistedRenderer struct {
	templateDir string
	allFiles    []string
	once        sync.Once
}

func NewParsePrelistedRenderer(templateDir string) *ParsePrelistedRenderer {
	return &ParsePrelistedRenderer{
		templateDir: templateDir,
	}
}

func (r *ParsePrelistedRenderer) init() {
	r.once.Do(func() {
		paths, err := DiscoverTemplates(r.templateDir)
		if err != nil {
			panic(err)
		}
		r.allFiles = paths.All
	})
}

func (r *ParsePrelistedRenderer) Render(pageName string, data *PageData) (string, error) {
	r.init()

	// Parse all prelisted templates
	tmpl, err := template.New("prelisted").ParseFiles(r.allFiles...)
	if err != nil {
		return "", err
	}

	// Execute the requested page template
	return ExecuteTemplate(tmpl, pageName, data)
}
