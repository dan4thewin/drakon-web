// Package server implements the drakon-web HTTP API and file serving.
package server

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"drakon-web/internal/drakon"
)

// Server serves DrakonHub static assets and a REST API for diagram files.
type Server struct {
	dataDir string
	mux     *http.ServeMux
}

// New creates a Server rooted at the given data and static directories.
func New(dataDir, staticDir, bridgePath, indexPath string) (*Server, error) {
	abs, err := filepath.Abs(dataDir)
	if err != nil {
		return nil, fmt.Errorf("bad data dir: %w", err)
	}
	s := &Server{dataDir: abs, mux: http.NewServeMux()}

	// Static assets — served under both /static/ and /src/static/
	// (client_config.js references "src/static/images/" etc.)
	fs := http.FileServer(http.Dir(staticDir))
	s.mux.Handle("/static/", http.StripPrefix("/static/", fs))
	s.mux.Handle("/src/static/", http.StripPrefix("/src/static/", fs))

	// API endpoints
	s.mux.HandleFunc("/api/list", s.apiList)
	s.mux.HandleFunc("/api/open", s.apiOpen)
	s.mux.HandleFunc("/api/save", s.apiSave)
	s.mux.HandleFunc("/api/export-png", s.apiExportPng)
	s.mux.HandleFunc("/api/recent", s.apiRecent)
	s.mux.HandleFunc("/api/settings", s.apiSettings)
	s.mux.HandleFunc("/api/create", s.apiCreate)
	s.mux.HandleFunc("/api/rename", s.apiRename)
	s.mux.HandleFunc("/api/find", s.apiFind)

	// Bridge script
	s.mux.HandleFunc("/bridge.js", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, bridgePath)
	})

	// Index page
	s.mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		http.ServeFile(w, r, indexPath)
	})

	return s, nil
}

// DataDir returns the resolved data directory path.
func (s *Server) DataDir() string { return s.dataDir }

// ServeHTTP implements http.Handler.
func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	s.mux.ServeHTTP(w, r)
}

// safePath validates that the resolved path is under dataDir.
func (s *Server) safePath(p string) (string, error) {
	if p == "" {
		return s.dataDir, nil
	}
	var abs string
	if filepath.IsAbs(p) {
		abs = filepath.Clean(p)
	} else {
		abs = filepath.Clean(filepath.Join(s.dataDir, p))
	}
	// Use separator suffix to prevent prefix false positives:
	// dataDir="/tmp/data" must not match "/tmp/data-evil"
	if abs != s.dataDir && !strings.HasPrefix(abs, s.dataDir+string(filepath.Separator)) {
		return "", fmt.Errorf("path %q escapes data dir", p)
	}
	return abs, nil
}

func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(v)
}

func httpError(w http.ResponseWriter, code int, format string, args ...any) {
	msg := fmt.Sprintf(format, args...)
	log.Printf("HTTP %d: %s", code, msg)
	http.Error(w, msg, code)
}

// GET /api/list?dir=<path>
func (s *Server) apiList(w http.ResponseWriter, r *http.Request) {
	dir, err := s.safePath(r.URL.Query().Get("dir"))
	if err != nil {
		httpError(w, 400, "%v", err)
		return
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		httpError(w, 500, "readdir: %v", err)
		return
	}
	var files []string
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		name := e.Name()
		ext := strings.ToLower(filepath.Ext(name))
		if ext == ".drakon" || ext == ".graf" || ext == ".free" {
			files = append(files, name)
		}
	}
	if files == nil {
		files = []string{}
	}
	writeJSON(w, map[string]any{"files": files, "dir": dir})
}

// GET /api/open?path=<filepath>
func (s *Server) apiOpen(w http.ResponseWriter, r *http.Request) {
	p, err := s.safePath(r.URL.Query().Get("path"))
	if err != nil {
		httpError(w, 400, "%v", err)
		return
	}
	data, err := os.ReadFile(p)
	if err != nil {
		httpError(w, 404, "read: %v", err)
		return
	}
	// Validate on load — warn in server log but still serve the file.
	// Rejecting on open would lock out files that need manual repair
	// in the editor. The save guard prevents new corruption.
	result := drakon.Validate(data)
	if !result.Valid() {
		log.Printf("WARNING: %s has validation errors: %v", p, result.Errors)
	}
	writeJSON(w, map[string]any{"content": string(data), "path": p})
}

// POST /api/save  { "path": "...", "diagram": {...} }
func (s *Server) apiSave(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Path    string          `json:"path"`
		Diagram json.RawMessage `json:"diagram"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httpError(w, 400, "decode: %v", err)
		return
	}
	p, err := s.safePath(req.Path)
	if err != nil {
		httpError(w, 400, "%v", err)
		return
	}
	// Validate diagram before saving — reject bad charts rather than
	// letting the frontend crash on next load.
	result := drakon.Validate(req.Diagram)
	if !result.Valid() {
		log.Printf("validation failed for %s: %v", p, result.Errors)
		writeJSON(w, map[string]any{
			"ok":       false,
			"errors":   result.Errors,
			"warnings": result.Warnings,
		})
		return
	}

	if err := os.MkdirAll(filepath.Dir(p), 0755); err != nil {
		httpError(w, 500, "mkdir: %v", err)
		return
	}
	if err := os.WriteFile(p, req.Diagram, 0644); err != nil {
		httpError(w, 500, "write: %v", err)
		return
	}
	log.Printf("saved %s (%d bytes)", p, len(req.Diagram))
	resp := map[string]any{"ok": true}
	if len(result.Warnings) > 0 {
		resp["warnings"] = result.Warnings
	}
	writeJSON(w, resp)
}

// POST /api/export-png  { "name": "...", "data": "<base64 or data-url>" }
func (s *Server) apiExportPng(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Name string `json:"name"`
		Data string `json:"data"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httpError(w, 400, "decode: %v", err)
		return
	}
	b64 := req.Data
	if idx := strings.Index(b64, ","); idx >= 0 {
		b64 = b64[idx+1:]
	}
	raw, err := base64.StdEncoding.DecodeString(b64)
	if err != nil {
		httpError(w, 400, "base64: %v", err)
		return
	}
	name := strings.ReplaceAll(req.Name, "/", "_")
	if !strings.HasSuffix(name, ".png") {
		name += ".png"
	}
	p := filepath.Join(s.dataDir, name)
	if err := os.WriteFile(p, raw, 0644); err != nil {
		httpError(w, 500, "write: %v", err)
		return
	}
	log.Printf("exported PNG %s (%d bytes)", p, len(raw))
	writeJSON(w, map[string]any{"ok": true, "path": p})
}

// GET/POST /api/recent
func (s *Server) apiRecent(w http.ResponseWriter, r *http.Request) {
	p := filepath.Join(s.dataDir, ".recent.json")
	if r.Method == http.MethodPost {
		data, err := io.ReadAll(r.Body)
		if err != nil {
			httpError(w, 400, "read body: %v", err)
			return
		}
		if err := os.WriteFile(p, data, 0644); err != nil {
			httpError(w, 500, "write: %v", err)
			return
		}
		writeJSON(w, map[string]any{"ok": true})
		return
	}
	data, err := os.ReadFile(p)
	if err != nil {
		writeJSON(w, []any{})
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.Write(data)
}

// GET/POST /api/settings
func (s *Server) apiSettings(w http.ResponseWriter, r *http.Request) {
	p := filepath.Join(s.dataDir, ".settings.json")
	if r.Method == http.MethodPost {
		data, err := io.ReadAll(r.Body)
		if err != nil {
			httpError(w, 400, "read body: %v", err)
			return
		}
		if err := os.WriteFile(p, data, 0644); err != nil {
			httpError(w, 500, "write: %v", err)
			return
		}
		writeJSON(w, map[string]any{"ok": true})
		return
	}
	data, err := os.ReadFile(p)
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte("{}"))
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.Write(data)
}

// POST /api/create  { "type": "drakon", "name": "New Diagram" }
func (s *Server) apiCreate(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Type string `json:"type"`
		Name string `json:"name"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httpError(w, 400, "decode: %v", err)
		return
	}
	if req.Type == "" {
		req.Type = "drakon"
	}
	if req.Name == "" {
		req.Name = "New Diagram"
	}
	diagram := map[string]any{
		"type":  req.Type,
		"name":  req.Name,
		"items": map[string]any{},
	}
	content, _ := json.Marshal(diagram)
	filename := req.Name + "." + req.Type
	p := filepath.Join(s.dataDir, filename)
	if err := os.WriteFile(p, content, 0644); err != nil {
		httpError(w, 500, "write: %v", err)
		return
	}
	log.Printf("created %s", p)
	writeJSON(w, map[string]any{"content": string(content), "path": p})
}

// POST /api/rename  { "oldPath": "...", "newPath": "..." }
func (s *Server) apiRename(w http.ResponseWriter, r *http.Request) {
	var req struct {
		OldPath string `json:"oldPath"`
		NewPath string `json:"newPath"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httpError(w, 400, "decode: %v", err)
		return
	}
	oldP, err := s.safePath(req.OldPath)
	if err != nil {
		httpError(w, 400, "old: %v", err)
		return
	}
	newP, err := s.safePath(req.NewPath)
	if err != nil {
		httpError(w, 400, "new: %v", err)
		return
	}
	if err := os.Rename(oldP, newP); err != nil {
		httpError(w, 500, "rename: %v", err)
		return
	}
	log.Printf("renamed %s → %s", oldP, newP)
	writeJSON(w, map[string]any{"ok": true})
}

// GET /api/find?name=<name>
func (s *Server) apiFind(w http.ResponseWriter, r *http.Request) {
	name := r.URL.Query().Get("name")
	if name == "" {
		httpError(w, 400, "missing name parameter")
		return
	}
	extensions := []string{".drakon", ".graf", ".free"}
	for _, ext := range extensions {
		p := filepath.Join(s.dataDir, name+ext)
		if _, err := os.Stat(p); err == nil {
			writeJSON(w, map[string]any{"path": p})
			return
		}
	}
	httpError(w, 404, "diagram %q not found", name)
}
