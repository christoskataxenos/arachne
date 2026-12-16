package api

import (
	"bytes"
	"embed"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"log"
	"net"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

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
	listener, err := net.Listen("tcp", ":"+port)
	if err != nil {
		return err
	}
	defer listener.Close()

	// A crawl belongs to this server process. Use one server per database.
	if _, err := s.db.Exec("UPDATE scans SET status='interrupted', completed_at=CURRENT_TIMESTAMP WHERE status='running'"); err != nil {
		return err
	}

	mux := http.NewServeMux()

	// API routes
	mux.HandleFunc("/api/v1/health", s.handleHealth)
	mux.HandleFunc("/api/v1/scan", s.handleScan)
	mux.HandleFunc("/api/v1/scan/", s.handleScanByID)
	mux.HandleFunc("/api/v1/scans", s.handleListScans)
	mux.HandleFunc("/api/v1/ai/models", s.handleFetchAIModels)
	mux.HandleFunc("/api/v1/ai/audit-report", s.handleAIAuditReport)

	// Fallback to static files
	mux.HandleFunc("/", s.handleStatic)

	handler := s.corsMiddleware(mux)
	log.Printf("Arachne SEO Auditor running on http://localhost:%s\n", port)
	return http.Serve(listener, handler)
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
		findings, readErr := s.db.GetFindingsByScanID(r.Context(), id)
		if readErr != nil {
			http.Error(w, "Cannot read findings", http.StatusInternalServerError)
			return
		}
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

func (s *Server) handleFetchAIModels(w http.ResponseWriter, r *http.Request) {
	apiKey := r.Header.Get("Authorization")
	if apiKey == "" {
		apiKey = os.Getenv("NVIDIA_API_KEY")
	}
	if apiKey == "" {
		http.Error(w, "NVIDIA API Key required in Authorization header", http.StatusUnauthorized)
		return
	}

	req, err := http.NewRequestWithContext(r.Context(), "GET", "https://integrate.api.nvidia.com/v1/models", nil)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	if !strings.HasPrefix(apiKey, "Bearer ") {
		apiKey = "Bearer " + apiKey
	}
	req.Header.Set("Authorization", apiKey)

	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		http.Error(w, fmt.Sprintf("Failed to reach NVIDIA API: %v", err), http.StatusBadGateway)
		return
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(resp.StatusCode)
	w.Write(body)
}

type AIAuditReportRequest struct {
	Model           string  `json:"model"`
	Domain          string  `json:"domain"`
	URL             string  `json:"url"`
	Score           float64 `json:"score"`
	Grade           string  `json:"grade"`
	PagesCount      int     `json:"pages_count"`
	FindingsSummary string  `json:"findings_summary"`
	Language        string  `json:"language"`
	Stream          bool    `json:"stream"`
}

func (s *Server) handleAIAuditReport(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req AIAuditReportRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid JSON body", http.StatusBadRequest)
		return
	}

	apiKey := r.Header.Get("Authorization")
	if apiKey == "" {
		apiKey = os.Getenv("NVIDIA_API_KEY")
	}
	if apiKey == "" {
		http.Error(w, "API Key missing. Please provide your NVIDIA API Key in Settings.", http.StatusUnauthorized)
		return
	}

	model := req.Model
	if model == "" {
		model = "meta/llama-3.3-70b-instruct"
	}

	langInstruction := "Respond strictly in English with a professional, authoritative executive consulting tone. Do NOT use emojis."
	if req.Language != "" && req.Language != "en" && req.Language != "el" {
		langInstruction = fmt.Sprintf("Respond strictly in %s with a professional executive tone. Do NOT use emojis.", req.Language)
	}

	systemPrompt := fmt.Sprintf(`YOU ARE: "Arachne" (The AI Master Technical SEO Auditor, Search Engine Visibility Strategist, and Web Architect).

ROLE & PURPOSE:
You conduct complete, high-level, actionable SEO Research & Strategy Audits for websites. You do not just list errors; you provide an Executive Summary, Technical Diagnosis, Google Ranking Impact Analysis, and a Prioritized Step-by-Step Action Plan with exact code and meta examples.

GUIDELINES:
1. %s
2. Structure your study/report cleanly in GitHub Markdown with these exact sections (do NOT use emojis):
   - **Executive SEO Verdict & Health Summary** (Overall rating, search engine crawlability status)
   - **Core Bottlenecks & Ranking Penalties** (What is actively hurting visibility on search engines)
   - **Strategic Action Plan (Priority 1: Immediate Wins, Priority 2: Technical Fixes, Priority 3: Structured Data & Social)**
   - **Exact Code & Meta Implementation Snippets** (Provide actual copy-paste HTML, JSON-LD, or robots.txt snippets tailored for this website)
   - **Growth & Content Strategy Roadmap** (How to gain organic search traffic going forward)
3. Keep it concise, authoritative, highly actionable, and formatted with clean bullet points and code blocks.`, langInstruction)

	userPrompt := fmt.Sprintf(`Generate a complete, comprehensive SEO Audit Study for:
- **Target Domain:** %s
- **Target URL:** %s
- **Audited SEO Health Score:** %.1f/100 (Grade: %s)
- **Pages Audited in Crawl:** %d

### Summary of Detected Issues & Violations:
%s

Please synthesize all these findings into a unified, master SEO Audit Report and Strategic Roadmap.`, req.Domain, req.URL, req.Score, req.Grade, req.PagesCount, req.FindingsSummary)

	// Check if streaming requested
	stream := req.Stream || true // default to stream for zero latency feel

	aiReqBody := map[string]interface{}{
		"model": model,
		"messages": []map[string]string{
			{"role": "system", "content": systemPrompt},
			{"role": "user", "content": userPrompt},
		},
		"temperature": 0.3,
		"max_tokens":  2500,
		"stream":      stream,
	}

	jsonData, _ := json.Marshal(aiReqBody)
	httpReq, err := http.NewRequestWithContext(r.Context(), "POST", "https://integrate.api.nvidia.com/v1/chat/completions", bytes.NewReader(jsonData))
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	if !strings.HasPrefix(apiKey, "Bearer ") {
		apiKey = "Bearer " + apiKey
	}
	httpReq.Header.Set("Authorization", apiKey)
	httpReq.Header.Set("Content-Type", "application/json")

	client := &http.Client{Timeout: 120 * time.Second}
	resp, err := client.Do(httpReq)
	if err != nil {
		http.Error(w, fmt.Sprintf("Failed to query AI provider: %v", err), http.StatusBadGateway)
		return
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(resp.StatusCode)
		w.Write(body)
		return
	}

	if stream {
		w.Header().Set("Content-Type", "text/event-stream")
		w.Header().Set("Cache-Control", "no-cache")
		w.Header().Set("Connection", "keep-alive")
		w.WriteHeader(http.StatusOK)

		flusher, ok := w.(http.Flusher)
		buf := make([]byte, 1024)
		for {
			n, err := resp.Body.Read(buf)
			if n > 0 {
				w.Write(buf[:n])
				if ok {
					flusher.Flush()
				}
			}
			if err != nil {
				break
			}
		}
		return
	}

	body, _ := io.ReadAll(resp.Body)
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(resp.StatusCode)
	w.Write(body)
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
