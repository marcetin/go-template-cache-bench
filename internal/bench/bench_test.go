package bench

import (
	"testing"

	"go-template-cache-bench/internal/generator"
	"go-template-cache-bench/internal/render"
)

const templateDir = "../../templates"

func init() {
	// Ensure templates exist for benchmarks
	if err := ensureTemplates(); err != nil {
		panic("Failed to ensure templates for benchmarks: " + err.Error())
	}
}

func ensureTemplates() error {
	// Check if templates directory exists
	_, _, err := generator.CountTemplates(templateDir)
	if err != nil {
		// Generate templates
		gen := generator.New(templateDir)
		if err := gen.Generate(); err != nil {
			return err
		}
	}
	return nil
}

func BenchmarkParseAll(b *testing.B) {
	renderer := render.NewParseAllRenderer(templateDir)
	data := render.NewPageData()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, err := renderer.Render("dashboard", data)
		if err != nil {
			b.Fatalf("Render failed: %v", err)
		}
	}
}

func BenchmarkParsePrelisted(b *testing.B) {
	renderer := render.NewParsePrelistedRenderer(templateDir)
	data := render.NewPageData()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, err := renderer.Render("dashboard", data)
		if err != nil {
			b.Fatalf("Render failed: %v", err)
		}
	}
}

func BenchmarkParseBundle(b *testing.B) {
	renderer := render.NewParseBundleRenderer(templateDir)
	data := render.NewPageData()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, err := renderer.Render("dashboard", data)
		if err != nil {
			b.Fatalf("Render failed: %v", err)
		}
	}
}

func BenchmarkPreloadMap(b *testing.B) {
	renderer := render.NewPreloadMapRenderer(templateDir)
	data := render.NewPageData()

	// Initialize the cache
	_, err := renderer.Render("dashboard", data)
	if err != nil {
		b.Fatalf("Cache initialization failed: %v", err)
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, err := renderer.Render("dashboard", data)
		if err != nil {
			b.Fatalf("Render failed: %v", err)
		}
	}
}

func BenchmarkPreloadBig(b *testing.B) {
	renderer := render.NewPreloadBigRenderer(templateDir)
	data := render.NewPageData()

	// Initialize the big template
	_, err := renderer.Render("dashboard", data)
	if err != nil {
		b.Fatalf("Big template initialization failed: %v", err)
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, err := renderer.Render("dashboard", data)
		if err != nil {
			b.Fatalf("Render failed: %v", err)
		}
	}
}

// Benchmark different pages to show variance
func BenchmarkParseAll_DifferentPages(b *testing.B) {
	renderer := render.NewParseAllRenderer(templateDir)
	data := render.NewPageData()
	pages := []string{"dashboard", "profile", "settings", "workitems", "projects"}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		page := pages[i%len(pages)]
		_, err := renderer.Render(page, data)
		if err != nil {
			b.Fatalf("Render failed for %s: %v", page, err)
		}
	}
}

func BenchmarkParsePrelisted_DifferentPages(b *testing.B) {
	renderer := render.NewParsePrelistedRenderer(templateDir)
	data := render.NewPageData()
	pages := []string{"dashboard", "profile", "settings", "workitems", "projects"}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		page := pages[i%len(pages)]
		_, err := renderer.Render(page, data)
		if err != nil {
			b.Fatalf("Render failed for %s: %v", page, err)
		}
	}
}

func BenchmarkParseBundle_DifferentPages(b *testing.B) {
	renderer := render.NewParseBundleRenderer(templateDir)
	data := render.NewPageData()
	pages := []string{"dashboard", "profile", "settings", "workitems", "projects"}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		page := pages[i%len(pages)]
		_, err := renderer.Render(page, data)
		if err != nil {
			b.Fatalf("Render failed for %s: %v", page, err)
		}
	}
}

func BenchmarkPreloadMap_DifferentPages(b *testing.B) {
	renderer := render.NewPreloadMapRenderer(templateDir)
	data := render.NewPageData()
	pages := []string{"dashboard", "profile", "settings", "workitems", "projects"}

	// Initialize the cache for all pages
	for _, page := range pages {
		_, err := renderer.Render(page, data)
		if err != nil {
			b.Fatalf("Cache initialization failed for %s: %v", page, err)
		}
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		page := pages[i%len(pages)]
		_, err := renderer.Render(page, data)
		if err != nil {
			b.Fatalf("Render failed for %s: %v", page, err)
		}
	}
}

func BenchmarkPreloadBig_DifferentPages(b *testing.B) {
	renderer := render.NewPreloadBigRenderer(templateDir)
	data := render.NewPageData()
	pages := []string{"dashboard", "profile", "settings", "workitems", "projects"}

	// Initialize the big template
	_, err := renderer.Render("dashboard", data)
	if err != nil {
		b.Fatalf("Big template initialization failed: %v", err)
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		page := pages[i%len(pages)]
		_, err := renderer.Render(page, data)
		if err != nil {
			b.Fatalf("Render failed for %s: %v", page, err)
		}
	}
}
