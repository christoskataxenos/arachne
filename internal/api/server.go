package api

import (
	"embed"
	"encoding/json"
	"io/fs"
	"log"
	"net/http"
	"strconv"
	"strings"

	"github.com/christoskataxenos/arachne/internal/db"
	"github.com/christoskataxenos/arachne/internal/scanner"
)

type Server struct {
	db          *db.DB
	scanner     *scanner.Scanner
	dashboardFS embed.FS
}

func NewServer(database *db.DB, s *scanner.Scanner, dashFS embed.FS) *Server {
	return &Server{db: database, scanner: s, dashboardFS: dashFS}
}

func (s *Server) Start(port string) error {
	mux := http.NewServeMux()

	// API routes
	mux.HandleFunc("/api/v1/health", s.handleHealth)
	mux.HandleFunc("/api/v1/scan", s.handleScan)
	mux.HandleFunc("/api/v1/scan/", s.handleScanByID)
	mux.HandleFunc("/api/v1/scans", s.handleListScans)

	// Fallback to static files
	mux.HandleFunc("/", s.handleStatic)

	handler := s.corsMiddleware(mux)
	log.Printf("🕸️ Arachne SEO Auditor running on http://localhost:%s\n", port)
	return http.ListenAndServe(":"+port, handler)
}

func (s *Server) corsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")

		if r.Method == "OPTIONS" {
			w.WriteHeader(http.StatusOK)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"status": "ok", "service": "arachne"})
}

func (s *Server) handleScan(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req struct {
		URL      string `json:"url"`
		MaxPages int    `json:"max_pages"`
		RenderJS bool   `json:"render_js"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	if req.URL == "" {
		http.Error(w, "URL is required", http.StatusBadRequest)
		return
	}
	if req.MaxPages <= 0 {
		req.MaxPages = 50
	}

	scanID, err := s.scanner.RunScan(req.URL, req.MaxPages, req.RenderJS)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusAccepted)
	json.NewEncoder(w).Encode(map[string]interface{}{
		"message": "Scan started",
		"scan_id": scanID,
	})
}

func (s *Server) handleScanByID(w http.ResponseWriter, r *http.Request) {
	idStr := strings.TrimPrefix(r.URL.Path, "/api/v1/scan/")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "Invalid scan ID", http.StatusBadRequest)
		return
	}

	switch r.Method {
	case http.MethodGet:
		scan, err := s.db.GetScan(r.Context(), id)
		if err != nil {
			http.Error(w, "Scan not found", http.StatusNotFound)
			return
		}
		findings, _ := s.db.GetFindingsByScanID(r.Context(), id)
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]interface{}{
			"scan":     scan,
			"findings": findings,
		})

	case http.MethodDelete:
		if err := s.db.DeleteScan(r.Context(), id); err != nil {
			http.Error(w, "Failed to delete scan", http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]string{"message": "Scan deleted"})

	default:
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
}

func (s *Server) handleListScans(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	scans, err := s.db.GetScans(r.Context())
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(scans)
}

func (s *Server) handleStatic(w http.ResponseWriter, r *http.Request) {
	buildFS, err := fs.Sub(s.dashboardFS, "dashboard/build")
	if err != nil {
		http.Error(w, "Frontend not available. Build the dashboard first.", http.StatusNotFound)
		return
	}

	// Try to serve the requested file
	path := r.URL.Path
	if path == "/" {
		path = "/index.html"
	}

	// Check if the file exists
	file, err := buildFS.Open(strings.TrimPrefix(path, "/"))
	if err != nil {
		// SPA fallback: serve index.html for client-side routing
		r.URL.Path = "/"
		http.FileServer(http.FS(buildFS)).ServeHTTP(w, r)
		return
	}
	file.Close()

	http.FileServer(http.FS(buildFS)).ServeHTTP(w, r)
}
