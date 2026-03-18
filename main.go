package main

import (
	"embed"
	"fmt"
	"io/fs"
	"log"
	"net/http"
	"os"
	"strings"

	"tersemcp.com/templates"
)

//go:embed static
var staticFiles embed.FS

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8082"
	}

	mux := http.NewServeMux()

	staticFS, err := fs.Sub(staticFiles, "static")
	if err != nil {
		log.Fatal(err)
	}
	mux.Handle("GET /static/", http.StripPrefix("/static/", http.FileServer(http.FS(staticFS))))

	mux.HandleFunc("GET /{$}", handleHome)
	mux.HandleFunc("GET /{slug}", handleTool)

	addr := ":" + port
	fmt.Fprintf(os.Stderr, "tersemcp.com listening on http://localhost%s\n", addr)
	log.Fatal(http.ListenAndServe(addr, mux))
}

func catID(name string) string {
	id := strings.ReplaceAll(strings.ToLower(name), " ", "-")
	id = strings.ReplaceAll(id, "&", "and")
	return id
}

func buildNav() []templates.NavCategory {
	seen := make(map[string]bool)
	var nav []templates.NavCategory
	for _, name := range CategoryOrder() {
		if seen[name] {
			continue
		}
		seen[name] = true
		nav = append(nav, templates.NavCategory{
			Name: name,
			ID:   catID(name),
		})
	}
	return nav
}

func handleHome(w http.ResponseWriter, r *http.Request) {
	nav := buildNav()

	allTools := AllTools()
	catMap := make(map[string][]templates.HomeTool)
	for _, t := range allTools {
		catMap[t.Category] = append(catMap[t.Category], templates.HomeTool{
			Slug:    t.Slug,
			Name:    t.Name,
			Tagline: t.Tagline,
		})
	}

	var categories []templates.HomeCategory
	for _, name := range CategoryOrder() {
		if tools, ok := catMap[name]; ok {
			categories = append(categories, templates.HomeCategory{
				Name:  name,
				ID:    catID(name),
				Tools: tools,
			})
		}
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	err := templates.Home(categories, nav).Render(r.Context(), w)
	if err != nil {
		http.Error(w, "render error", http.StatusInternalServerError)
	}
}

func handleTool(w http.ResponseWriter, r *http.Request) {
	slug := r.PathValue("slug")
	tool, ok := ToolBySlug(slug)
	if !ok {
		http.NotFound(w, r)
		return
	}

	nav := buildNav()

	var examples []templates.ToolExample
	for _, ex := range tool.Examples {
		examples = append(examples, templates.ToolExample{
			Title:       ex.Title,
			Problem:     ex.Problem,
			ProblemLang: ex.ProblemLang,
			Command:     ex.Command,
			Output:      ex.Output,
			OutputLang:  ex.OutputLang,
		})
	}

	var stats []templates.ToolStat
	for _, s := range tool.Stats {
		stats = append(stats, templates.ToolStat{
			Label: s.Label,
			Value: s.Value,
		})
	}

	page := templates.ToolPage{
		Slug:        tool.Slug,
		Name:        tool.Name,
		Tagline:     tool.Tagline,
		Description: tool.Description,
		Language:    tool.Language,
		Category:    tool.Category,
		GitHubURL:   tool.GitHubURL,
		Features:    tool.Features,
		Examples:    examples,
		Stats:       stats,
		InstallCmd:  tool.InstallCmd,
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	err := templates.ToolDetail(page, nav).Render(r.Context(), w)
	if err != nil {
		http.Error(w, "render error", http.StatusInternalServerError)
	}
}
