package render

import (
	"html/template"
	"log"
	"path/filepath"
	"strings"
	"sync"
)

type PreloadMapRenderer struct {
	templateDir   string
	templateCache map[string]*template.Template
	once          sync.Once
}

func NewPreloadMapRenderer(templateDir string) *PreloadMapRenderer {
	return &PreloadMapRenderer{
		templateDir:   templateDir,
		templateCache: make(map[string]*template.Template),
	}
}

func (r *PreloadMapRenderer) init(templateDir string) {
	r.once.Do(func() {
		paths, err := DiscoverTemplates(templateDir)
		if err != nil {
			log.Printf("Error discovering templates: %v", err)
			return
		}

		// Build a map of page name to its template bundle
		for _, pagePath := range paths.Pages {
			pageName := GetPageName(pagePath)

			// Create bundle for this page
			bundleFiles := r.getBundleFiles(r.templateDir, pageName, paths)

			tmpl, err := template.New(pageName).ParseFiles(bundleFiles...)
			if err != nil {
				log.Printf("Error parsing template bundle for %s: %v", pageName, err)
				continue
			}

			r.templateCache[pageName] = tmpl
		}

		log.Printf("Preloaded %d page templates into cache", len(r.templateCache))
	})
}

func (r *PreloadMapRenderer) getBundleFiles(templateDir, pageName string, paths *TemplatePaths) []string {
	var bundleFiles []string

	// Always include base layout
	for _, layoutPath := range paths.Layouts {
		if filepath.Base(layoutPath) == "base.html" {
			bundleFiles = append(bundleFiles, layoutPath)
			break
		}
	}

	// Always include common partials that exist
	commonPartials := []string{"header-main", "footer-main", "sidebar-left", "card-user"}
	for _, partialName := range commonPartials {
		for _, partialPath := range paths.Partials {
			if strings.Contains(partialPath, partialName+".html") {
				bundleFiles = append(bundleFiles, partialPath)
				break
			}
		}
	}

	// Include the target page
	for _, pagePath := range paths.Pages {
		if strings.HasSuffix(pagePath, pageName+".html") {
			bundleFiles = append(bundleFiles, pagePath)
			break
		}
	}

	// Add page-specific partials that exist
	switch pageName {
	case "dashboard", "analytics", "reports":
		pageSpecific := []string{"card-stats", "card-chart"}
		for _, partialName := range pageSpecific {
			for _, partialPath := range paths.Partials {
				if strings.Contains(partialPath, partialName+".html") {
					bundleFiles = append(bundleFiles, partialPath)
					break
				}
			}
		}
	case "profile", "settings", "account":
		pageSpecific := []string{"card-form", "component-input"}
		for _, partialName := range pageSpecific {
			for _, partialPath := range paths.Partials {
				if strings.Contains(partialPath, partialName+".html") {
					bundleFiles = append(bundleFiles, partialPath)
					break
				}
			}
		}
	case "projects", "workitems", "tasks":
		pageSpecific := []string{"navigation-pagination", "section-features"}
		for _, partialName := range pageSpecific {
			for _, partialPath := range paths.Partials {
				if strings.Contains(partialPath, partialName+".html") {
					bundleFiles = append(bundleFiles, partialPath)
					break
				}
			}
		}
	}

	return bundleFiles
}

func (r *PreloadMapRenderer) Render(pageName string, data *PageData) (string, error) {
	if r.templateDir == "" {
		return "", &TemplateNotLoadedError{}
	}

	r.init(r.templateDir)

	// Lookup template from cache
	tmpl, exists := r.templateCache[pageName]
	if !exists {
		return "", &PageNotFoundError{Page: pageName}
	}

	// Execute the cached template
	return ExecuteTemplate(tmpl, pageName, data)
}

type PageNotFoundError struct {
	Page string
}

func (e *PageNotFoundError) Error() string {
	return "page not found: " + e.Page
}
