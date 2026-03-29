package render

import (
	"html/template"
	"path/filepath"
)

type ParseBundleRenderer struct {
	templateDir string
}

func NewParseBundleRenderer(templateDir string) *ParseBundleRenderer {
	return &ParseBundleRenderer{
		templateDir: templateDir,
	}
}

func (r *ParseBundleRenderer) getBundleFiles(pageName string) ([]string, error) {
	var bundleFiles []string

	// Always include base layout
	bundleFiles = append(bundleFiles, filepath.Join(r.templateDir, "layouts", "base.html"))

	// Always include common partials that exist
	bundleFiles = append(bundleFiles,
		filepath.Join(r.templateDir, "partials", "header-main.html"),
		filepath.Join(r.templateDir, "partials", "footer-main.html"),
		filepath.Join(r.templateDir, "partials", "sidebar-left.html"),
		filepath.Join(r.templateDir, "partials", "card-user.html"),
	)

	// Include the target page
	pageFile := filepath.Join(r.templateDir, "pages", pageName+".html")
	bundleFiles = append(bundleFiles, pageFile)

	// For specific pages, include additional relevant partials that exist
	switch pageName {
	case "dashboard", "analytics", "reports":
		bundleFiles = append(bundleFiles,
			filepath.Join(r.templateDir, "partials", "card-stats.html"),
			filepath.Join(r.templateDir, "partials", "card-chart.html"),
		)
	case "profile", "settings", "account":
		bundleFiles = append(bundleFiles,
			filepath.Join(r.templateDir, "partials", "card-form.html"),
			filepath.Join(r.templateDir, "partials", "component-input.html"),
		)
	case "projects", "workitems", "tasks":
		bundleFiles = append(bundleFiles,
			filepath.Join(r.templateDir, "partials", "navigation-pagination.html"),
			filepath.Join(r.templateDir, "partials", "section-features.html"),
		)
	}

	return bundleFiles, nil
}

func (r *ParseBundleRenderer) Render(pageName string, data *PageData) (string, error) {
	// Get only the files needed for this page bundle
	bundleFiles, err := r.getBundleFiles(pageName)
	if err != nil {
		return "", err
	}

	// Parse only the bundle files
	tmpl, err := template.New("bundle").ParseFiles(bundleFiles...)
	if err != nil {
		return "", err
	}

	// Execute the requested page template
	return ExecuteTemplate(tmpl, pageName, data)
}
