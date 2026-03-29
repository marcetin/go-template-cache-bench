package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"strings"

	"go-template-cache-bench/internal/generator"
	"go-template-cache-bench/internal/render"
)

type Server struct {
	templateDir    string
	parseAll       *render.ParseAllRenderer
	parsePrelisted *render.ParsePrelistedRenderer
	parseBundle    *render.ParseBundleRenderer
	preloadMap     *render.PreloadMapRenderer
	preloadBig     *render.PreloadBigRenderer
}

func main() {
	templateDir := "templates"

	// Ensure templates directory exists and generate templates if needed
	if err := ensureTemplates(templateDir); err != nil {
		log.Fatalf("Failed to ensure templates: %v", err)
	}

	// Initialize renderers
	server := &Server{
		templateDir:    templateDir,
		parseAll:       render.NewParseAllRenderer(templateDir),
		parsePrelisted: render.NewParsePrelistedRenderer(templateDir),
		parseBundle:    render.NewParseBundleRenderer(templateDir),
		preloadMap:     render.NewPreloadMapRenderer(templateDir),
		preloadBig:     render.NewPreloadBigRenderer(templateDir),
	}

	// Initialize preload strategies
	if err := server.initializePreloadStrategies(); err != nil {
		log.Printf("Warning: Preload strategies failed to initialize: %v", err)
	}

	// Setup routes
	http.HandleFunc("/healthz", server.handleHealth)
	http.HandleFunc("/parse-all/", server.handleParseAll)
	http.HandleFunc("/parse-prelisted/", server.handleParsePrelisted)
	http.HandleFunc("/parse-bundle/", server.handleParseBundle)
	http.HandleFunc("/preload-map/", server.handlePreloadMap)
	http.HandleFunc("/preload-big/", server.handlePreloadBig)

	port := ":8080"
	log.Printf("Starting server on %s", port)
	log.Printf("Available routes:")
	log.Printf("  GET /healthz")
	log.Printf("  GET /parse-all/{page}")
	log.Printf("  GET /parse-prelisted/{page}")
	log.Printf("  GET /parse-bundle/{page}")
	log.Printf("  GET /preload-map/{page}")
	log.Printf("  GET /preload-big/{page}")
	log.Printf("  Example pages: dashboard, profile, settings, workitems, projects, reports")

	if err := http.ListenAndServe(port, nil); err != nil {
		log.Fatalf("Server failed: %v", err)
	}
}

func ensureTemplates(templateDir string) error {
	// Check if templates directory exists
	if _, err := os.Stat(templateDir); os.IsNotExist(err) {
		log.Printf("Templates directory not found, generating templates...")

		// Generate templates
		gen := generator.New(templateDir)
		if err := gen.Generate(); err != nil {
			return fmt.Errorf("failed to generate templates: %w", err)
		}

		// Verify generation
		count, size, err := generator.CountTemplates(templateDir)
		if err != nil {
			return fmt.Errorf("failed to count templates: %w", err)
		}

		log.Printf("Template generation complete: %d files, %d bytes (%.2f MiB)",
			count, size, float64(size)/1024/1024)
	} else {
		log.Printf("Templates directory exists, using existing templates")

		// Count existing templates
		count, size, err := generator.CountTemplates(templateDir)
		if err != nil {
			return fmt.Errorf("failed to count templates: %w", err)
		}

		log.Printf("Using existing templates: %d files, %d bytes (%.2f MiB)",
			count, size, float64(size)/1024/1024)
	}

	return nil
}

func (s *Server) initializePreloadStrategies() error {
	log.Printf("Initializing preload strategies...")

	// Initialize preload-map (this will trigger the actual loading)
	_, err := s.preloadMap.Render("dashboard", render.NewPageData())
	if err != nil {
		log.Printf("Preload-map initialization failed: %v", err)
		return err
	}

	// Initialize preload-big (this will trigger the actual loading)
	_, err = s.preloadBig.Render("dashboard", render.NewPageData())
	if err != nil {
		log.Printf("Preload-big initialization failed: %v", err)
		return err
	}

	log.Printf("Preload strategies initialized")
	return nil
}

func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/plain")
	w.WriteHeader(http.StatusOK)
	fmt.Fprint(w, "OK")
}

func (s *Server) handleParseAll(w http.ResponseWriter, r *http.Request) {
	pageName := extractPageName(r.URL.Path)
	s.handleRender(w, r, pageName, s.parseAll.Render)
}

func (s *Server) handleParsePrelisted(w http.ResponseWriter, r *http.Request) {
	pageName := extractPageName(r.URL.Path)
	s.handleRender(w, r, pageName, s.parsePrelisted.Render)
}

func (s *Server) handleParseBundle(w http.ResponseWriter, r *http.Request) {
	pageName := extractPageName(r.URL.Path)
	s.handleRender(w, r, pageName, s.parseBundle.Render)
}

func (s *Server) handlePreloadMap(w http.ResponseWriter, r *http.Request) {
	pageName := extractPageName(r.URL.Path)
	s.handleRender(w, r, pageName, s.preloadMap.Render)
}

func (s *Server) handlePreloadBig(w http.ResponseWriter, r *http.Request) {
	pageName := extractPageName(r.URL.Path)
	s.handleRender(w, r, pageName, s.preloadBig.Render)
}

type renderFunc func(string, *render.PageData) (string, error)

func (s *Server) handleRender(w http.ResponseWriter, r *http.Request, pageName string, renderFn renderFunc) {
	if pageName == "" {
		http.Error(w, "Page name required", http.StatusBadRequest)
		return
	}

	data := render.NewPageData()
	data.Title = strings.Title(pageName) + " Page"

	result, err := renderFn(pageName, data)
	if err != nil {
		if _, isNotFound := err.(*render.PageNotFoundError); isNotFound {
			http.Error(w, "Page not found: "+pageName, http.StatusNotFound)
			return
		}
		http.Error(w, "Render error: "+err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/html")
	w.WriteHeader(http.StatusOK)
	fmt.Fprint(w, result)
}

func extractPageName(path string) string {
	parts := strings.Split(strings.Trim(path, "/"), "/")
	if len(parts) >= 2 {
		return parts[1]
	}
	return ""
}
