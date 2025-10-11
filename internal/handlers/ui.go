package handlers

import (
	"net/http"
	"path/filepath"
	"strings"
)

// ServeUI handles serving the frontend UI files
func (h *Handler) ServeUI(w http.ResponseWriter, r *http.Request) {
	// Get the path after /ui/
	path := strings.TrimPrefix(r.URL.Path, "/ui/")

	// If path is empty or just "/", serve index.html
	if path == "" || path == "/" {
		http.ServeFile(w, r, "frontend/index.html")
		return
	}

	// Build the full file path
	fullPath := filepath.Join("frontend", path)

	// Check if file exists and serve it
	http.ServeFile(w, r, fullPath)
}

// ServeRoot redirects root path to /ui/
func (h *Handler) ServeRoot(w http.ResponseWriter, r *http.Request) {
	http.Redirect(w, r, "/ui/", http.StatusFound)
}
