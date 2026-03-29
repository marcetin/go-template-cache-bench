package render

import (
	"html/template"
	"log"
	"os"
	"path/filepath"
	"strings"
)

type PageData struct {
	Title string
	Body  string
	Items []string
	User  *UserInfo
	Stats map[string]interface{}
}

type UserInfo struct {
	Name  string
	Email string
}

type TemplatePaths struct {
	Layouts  []string
	Partials []string
	Pages    []string
	Nested   []string
	All      []string
}

func NewPageData() *PageData {
	return &PageData{
		Title: "Sample Page",
		Body:  "This is a sample page body with some content to demonstrate template rendering.",
		Items: []string{"Item 1", "Item 2", "Item 3", "Item 4", "Item 5"},
		User: &UserInfo{
			Name:  "John Doe",
			Email: "john.doe@example.com",
		},
		Stats: map[string]interface{}{
			"Count":      42,
			"Total":      100,
			"Percentage": 42.0,
			"Active":     true,
			"Category":   "sample",
		},
	}
}

func DiscoverTemplates(baseDir string) (*TemplatePaths, error) {
	paths := &TemplatePaths{}

	err := filepath.Walk(baseDir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		if !info.IsDir() && strings.HasSuffix(path, ".html") {
			relPath, err := filepath.Rel(baseDir, path)
			if err != nil {
				return err
			}

			paths.All = append(paths.All, path)

			switch {
			case strings.HasPrefix(relPath, "layouts/"):
				paths.Layouts = append(paths.Layouts, path)
			case strings.HasPrefix(relPath, "partials/"):
				paths.Partials = append(paths.Partials, path)
			case strings.HasPrefix(relPath, "pages/"):
				paths.Pages = append(paths.Pages, path)
			case strings.HasPrefix(relPath, "nested/"):
				paths.Nested = append(paths.Nested, path)
			}
		}

		return nil
	})

	return paths, err
}

func GetPageName(path string) string {
	base := filepath.Base(path)
	return strings.TrimSuffix(base, ".html")
}

func LogTemplateStats(paths *TemplatePaths) {
	log.Printf("Template stats:")
	log.Printf("  Total files: %d", len(paths.All))
	log.Printf("  Layouts: %d", len(paths.Layouts))
	log.Printf("  Partials: %d", len(paths.Partials))
	log.Printf("  Pages: %d", len(paths.Pages))
	log.Printf("  Nested: %d", len(paths.Nested))

	var totalSize int64
	for _, path := range paths.All {
		if info, err := os.Stat(path); err == nil {
			totalSize += info.Size()
		}
	}
	log.Printf("  Total size: %d bytes (%.2f MiB)", totalSize, float64(totalSize)/1024/1024)
}

func ExecuteTemplate(tmpl *template.Template, pageName string, data *PageData) (string, error) {
	var buf strings.Builder

	// First execute the layout template which will include the content
	err := tmpl.ExecuteTemplate(&buf, "layouts/base", data)
	if err != nil {
		// If layout execution fails, try executing the content directly
		err = tmpl.ExecuteTemplate(&buf, "content", data)
		if err != nil {
			return "", err
		}
	}

	return buf.String(), err
}
