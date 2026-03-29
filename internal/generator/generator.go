package generator

import (
	"fmt"
	"io/fs"
	"math/rand"
	"os"
	"path/filepath"
	"strings"
)

type Generator struct {
	baseDir string
	rand    *rand.Rand
}

type TemplateSpec struct {
	Path      string
	Name      string
	Content   string
	Type      string // layout, partial, page, nested
	Defines   []string
	Templates []string
}

func New(baseDir string) *Generator {
	return &Generator{
		baseDir: baseDir,
		rand:    rand.New(rand.NewSource(42)), // Fixed seed for deterministic output
	}
}

func (g *Generator) Generate() error {
	fmt.Printf("Generating templates in %s\n", g.baseDir)

	// Clean existing templates
	if err := os.RemoveAll(g.baseDir); err != nil {
		return err
	}

	// Create directory structure
	dirs := []string{
		"layouts",
		"partials",
		"pages",
		"nested/a",
		"nested/b",
	}

	for _, dir := range dirs {
		if err := os.MkdirAll(filepath.Join(g.baseDir, dir), 0755); err != nil {
			return err
		}
	}

	// Generate templates
	specs := g.generateTemplateSpecs()

	var totalSize int64
	for _, spec := range specs {
		if err := g.writeTemplate(spec); err != nil {
			return err
		}
		totalSize += int64(len(spec.Content))
	}

	fmt.Printf("Generated %d template files, total size: %d bytes (%.2f MiB)\n",
		len(specs), totalSize, float64(totalSize)/1024/1024)

	return nil
}

func (g *Generator) generateTemplateSpecs() []TemplateSpec {
	var specs []TemplateSpec

	// Layout templates (8 files)
	layoutNames := []string{"base", "admin", "minimal", "full", "sidebar", "compact", "wide", "mobile"}
	for i, name := range layoutNames {
		spec := TemplateSpec{
			Path:    fmt.Sprintf("layouts/%s.html", name),
			Name:    fmt.Sprintf("layouts/%s", name),
			Type:    "layout",
			Content: g.generateLayoutContent(name, i),
		}
		specs = append(specs, spec)
	}

	// Partial templates (48 files)
	partialGroups := map[string][]string{
		"header":     {"main", "admin", "minimal", "user", "guest", "brand"},
		"footer":     {"main", "admin", "minimal", "simple", "detailed", "legal"},
		"sidebar":    {"left", "right", "admin", "user", "nav", "menu"},
		"card":       {"user", "product", "stats", "chart", "form", "media"},
		"navigation": {"top", "side", "bottom", "breadcrumb", "tab", "pagination"},
		"widget":     {"clock", "weather", "news", "alerts", "tasks", "calendar"},
		"component":  {"button", "input", "select", "modal", "dropdown", "tooltip"},
		"section":    {"hero", "about", "contact", "features", "pricing", "testimonials"},
	}

	i := 0
	for group, names := range partialGroups {
		for _, name := range names {
			spec := TemplateSpec{
				Path:    fmt.Sprintf("partials/%s-%s.html", group, name),
				Name:    fmt.Sprintf("partials/%s-%s", group, name),
				Type:    "partial",
				Content: g.generatePartialContent(group, name, i),
			}
			specs = append(specs, spec)
			i++
		}
	}

	// Page templates (100 files)
	pageNames := g.generatePageNames(100)
	for i, name := range pageNames {
		spec := TemplateSpec{
			Path:    fmt.Sprintf("pages/%s.html", name),
			Name:    name,
			Type:    "page",
			Content: g.generatePageContent(name, i),
		}
		specs = append(specs, spec)
	}

	// Nested templates (50 files in nested/a, 50 files in nested/b)
	nestedNames := g.generateNestedNames(100)
	for i, name := range nestedNames {
		dir := "a"
		if i >= 50 {
			dir = "b"
		}
		spec := TemplateSpec{
			Path:    fmt.Sprintf("nested/%s/%s.html", dir, name),
			Name:    fmt.Sprintf("nested/%s/%s", dir, name),
			Type:    "nested",
			Content: g.generateNestedContent(name, i),
		}
		specs = append(specs, spec)
	}

	return specs
}

func (g *Generator) generateLayoutContent(name string, index int) string {
	lorem := g.generateLorem(200 + index*20)
	return fmt.Sprintf(`{{define "layouts/%s"}}<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>{{.Title}} - %s Layout</title>
    <style>
        body { font-family: Arial, sans-serif; margin: 0; padding: 20px; }
        .header { background: #f5f5f5; padding: 20px; margin-bottom: 20px; }
        .content { min-height: 400px; }
        .footer { background: #f5f5f5; padding: 20px; margin-top: 20px; }
    </style>
</head>
<body>
    <div class="header">
        {{if .User}}Welcome {{.User.Name}}{{else}}Welcome Guest{{end}}
    </div>
    <div class="content">
        {{template "content" .}}
    </div>
    <div class="footer">
        <p>%s</p>
        {{range .Items}}<span>{{.}} </span>{{end}}
    </div>
</body>
</html>
{{end}}`, name, strings.Title(name), lorem)
}

func (g *Generator) generatePartialContent(group, name string, index int) string {
	lorem := g.generateLorem(100 + index*10)

	switch group {
	case "header":
		return fmt.Sprintf(`{{define "partials/header-%s"}}<header class="header-%s">
    <h1>{{.Title}}</h1>
    <nav>%s</nav>
    {{if .User}}<p>User: {{.User.Name}}</p>{{end}}
</header>{{end}}`, name, name, lorem)
	case "footer":
		return fmt.Sprintf(`{{define "partials/footer-%s"}}<footer class="footer-%s">
    <p>%s</p>
    {{range .Items}}<a href="#">{{.}}</a> {{end}}
</footer>{{end}}`, name, name, lorem)
	case "sidebar":
		return fmt.Sprintf(`{{define "partials/sidebar-%s"}}<aside class="sidebar-%s">
    <h3>%s</h3>
    <ul>{{range .Items}}<li>{{.}}</li>{{end}}</ul>
    {{if .Stats}}<div class="stats">{{.Stats.Count}} items</div>{{end}}
</aside>{{end}}`, name, name, lorem)
	case "card":
		return fmt.Sprintf(`{{define "partials/card-%s"}}<div class="card card-%s">
    <h4>{{.Title}}</h4>
    <p>%s</p>
    {{if .Body}}<div>{{.Body}}</div>{{end}}
    <div class="actions">{{range .Items}}<button>{{.}}</button>{{end}}</div>
</div>{{end}}`, name, name, lorem)
	default:
		return fmt.Sprintf(`{{define "partials/%s-%s"}}<div class="%s-%s">
    <p>%s</p>
    {{if .Title}}<h4>{{.Title}}</h4>{{end}}
    {{if .Body}}<p>{{.Body}}</p>{{end}}
    {{range .Items}}<span>{{.}} </span>{{end}}
</div>{{end}}`, group, name, group, name, lorem)
	}
}

func (g *Generator) generatePageContent(name string, index int) string {
	lorem := g.generateLorem(300 + index*15)
	return fmt.Sprintf(`{{define "content"}}<div class="page page-%s">
    <h1>{{.Title}}</h1>
    <div class="description">
        <p>%s</p>
    </div>
    {{if .Body}}
    <div class="body">
        <p>{{.Body}}</p>
    </div>
    {{end}}
    {{if .Items}}
    <div class="items">
        <h2>Items</h2>
        <ul>{{range .Items}}<li>{{.}}</li>{{end}}</ul>
    </div>
    {{end}}
    {{if .Stats}}
    <div class="stats">
        <h2>Statistics</h2>
        {{range $key, $value := .Stats}}<div>{{$key}}: {{$value}}</div>{{end}}
    </div>
    {{end}}
    {{if .User}}
    <div class="user-info">
        <h2>User Information</h2>
        <p>Name: {{.User.Name}}</p>
        <p>Email: {{.User.Email}}</p>
    </div>
    {{end}}
</div>
{{end}}`, name, lorem)
}

func (g *Generator) generateNestedContent(name string, index int) string {
	lorem := g.generateLorem(150 + index*12)
	return fmt.Sprintf(`{{define "nested/%s/%s"}}<div class="nested nested-%s">
    <h3>{{.Title}} - %s</h3>
    <p>%s</p>
    {{if .Items}}
    <div class="nested-items">
        {{range .Items}}<span class="item">{{.}}</span>{{end}}
    </div>
    {{end}}
    {{if .Stats}}
    <div class="nested-stats">
        {{range $key, $value := .Stats}}<span>{{$key}}: {{$value}}</span>{{end}}
    </div>
    {{end}}
</div>{{end}}`,
		func() string {
			if index < 50 {
				return "a"
			}
			return "b"
		}(), name, strings.ReplaceAll(name, "-", "_"), lorem)
}

func (g *Generator) generatePageNames(count int) []string {
	baseNames := []string{
		"dashboard", "profile", "settings", "workitems", "projects", "reports",
		"analytics", "users", "teams", "tasks", "calendar", "messages", "notifications",
		"search", "help", "about", "contact", "privacy", "terms", "login", "register",
		"forgot-password", "reset-password", "verify-email", "change-password", "preferences",
		"account", "billing", "invoices", "payments", "subscriptions", "plans", "pricing",
		"features", "integrations", "api-keys", "webhooks", "logs", "audit", "security",
		"backup", "restore", "import", "export", "downloads", "uploads", "media", "documents",
		"templates", "forms", "surveys", "polls", "quizzes", "tests", "exams", "courses",
		"lessons", "assignments", "grades", "attendance", "schedule", "timetable", "events",
		"meetings", "appointments", "bookings", "reservations", "tickets", "orders", "products",
		"services", "solutions", "portfolio", "gallery", "blog", "news", "articles", "posts",
		"comments", "reviews", "ratings", "feedback", "suggestions", "ideas", "roadmap", "changelog",
		"status", "health", "metrics", "monitoring", "performance", "uptime", "availability", "reliability",
		"scalability", "capacity", "usage", "consumption", "limits", "quotas", "allowances", "permissions",
		"roles", "groups", "members", "invitations", "requests", "approvals", "workflows", "processes",
		"pipelines", "deployments", "releases", "versions", "environments", "staging", "production", "development",
		"testing", "debugging", "troubleshooting", "documentation", "guides", "tutorials", "examples", "samples",
	}

	var names []string
	for i := 0; i < count; i++ {
		if i < len(baseNames) {
			names = append(names, baseNames[i])
		} else {
			names = append(names, fmt.Sprintf("page-%d", i))
		}
	}

	return names
}

func (g *Generator) generateNestedNames(count int) []string {
	var names []string
	for i := 0; i < count; i++ {
		names = append(names, fmt.Sprintf("nested-item-%d", i))
	}
	return names
}

func (g *Generator) generateLorem(length int) string {
	words := []string{
		"lorem", "ipsum", "dolor", "sit", "amet", "consectetur", "adipiscing", "elit",
		"sed", "do", "eiusmod", "tempor", "incididunt", "ut", "labore", "et", "dolore",
		"magna", "aliqua", "enim", "ad", "minim", "veniam", "quis", "nostrud",
		"exercitation", "ullamco", "laboris", "nisi", "aliquip", "ex", "ea", "commodo",
		"consequat", "duis", "aute", "irure", "in", "reprehenderit", "voluptate",
		"velit", "esse", "cillum", "fugiat", "nulla", "pariatur", "excepteur", "sint",
		"occaecat", "cupidatat", "non", "proident", "sunt", "culpa", "qui", "officia",
		"deserunt", "mollit", "anim", "id", "est", "laborum", "at", "vero", "eos",
		"accusamus", "accusantium", "doloremque", "laudantium", "totam", "rem",
		"aperiam", "eaque", "ipsa", "quae", "ab", "illo", "inventore", "veritatis",
		"quasi", "architecto", "beatae", "vitae", "dicta", "sunt", "explicabo",
		"nemo", "ipsam", "voluptatem", "quia", "voluptas", "aspernatur", "aut",
		"odit", "fugit", "consequuntur", "magni", "dolores", "ratione", "sequi",
		"nesciunt", "neque", "porro", "quisquam", "dolorem", "adipisci", "numquam",
		"eius", "modi", "tempora", "incidunt", "magnam", "quaerat", "enim", "ad",
		"minima", "nostrum", "reiciendis", "ratione", "voluptatum", "maiores",
		"alias", "perferendis", "doloribus", "asperiores", "repellat", "facilis",
		"expedita", "distinctio", "similique", "fugiat", "tempore", "corporis",
		"eveniet", "voluptatibus", "maiores", "alias", "perferendis", "doloribus",
		"asperiores", "repellat", "facilis", "expedita", "distinctio", "similique",
	}

	var result []string
	currentLength := 0

	for currentLength < length {
		word := words[g.rand.Intn(len(words))]
		if currentLength+len(word)+1 > length {
			break
		}
		result = append(result, word)
		currentLength += len(word) + 1
	}

	return strings.Join(result, " ") + "."
}

func (g *Generator) writeTemplate(spec TemplateSpec) error {
	path := filepath.Join(g.baseDir, spec.Path)

	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}

	return os.WriteFile(path, []byte(spec.Content), 0644)
}

func CountTemplates(baseDir string) (int, int64, error) {
	var count int
	var totalSize int64

	err := filepath.WalkDir(baseDir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}

		if !d.IsDir() && strings.HasSuffix(path, ".html") {
			count++
			info, err := d.Info()
			if err != nil {
				return err
			}
			totalSize += info.Size()
		}

		return nil
	})

	return count, totalSize, err
}
