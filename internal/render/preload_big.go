package render

import (
	"html/template"
	"log"
	"sync"
)

type PreloadBigRenderer struct {
	templateDir string
	bigTemplate *template.Template
	once        sync.Once
}

func NewPreloadBigRenderer(templateDir string) *PreloadBigRenderer {
	return &PreloadBigRenderer{
		templateDir: templateDir,
	}
}

func (r *PreloadBigRenderer) init(templateDir string) {
	r.once.Do(func() {
		paths, err := DiscoverTemplates(templateDir)
		if err != nil {
			log.Printf("Error discovering templates: %v", err)
			return
		}

		// Parse everything into one big template set
		r.bigTemplate, err = template.New("big").ParseFiles(paths.All...)
		if err != nil {
			log.Printf("Error parsing big template: %v", err)
			return
		}

		log.Printf("Preloaded all %d templates into one big template set", len(paths.All))
	})
}

func (r *PreloadBigRenderer) Render(pageName string, data *PageData) (string, error) {
	r.init(r.templateDir)

	if r.bigTemplate == nil {
		return "", &TemplateNotLoadedError{}
	}

	// Execute the requested page template from the big set
	return ExecuteTemplate(r.bigTemplate, pageName, data)
}

type TemplateNotLoadedError struct{}

func (e *TemplateNotLoadedError) Error() string {
	return "templates not loaded"
}
