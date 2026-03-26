package api

import (
	"bytes"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"industry-intel-crawler/internal/catalog"
	"industry-intel-crawler/internal/collector"
	"industry-intel-crawler/internal/config"
	"industry-intel-crawler/internal/model"
	"industry-intel-crawler/internal/storage"
)

type Server struct {
	cfg        config.Settings
	store      *storage.Store
	collectors map[string]collector.Collector
}

func NewServer(cfg config.Settings, store *storage.Store) *Server {
	return &Server{cfg: cfg, store: store, collectors: collector.Registry(cfg)}
}

func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/api/health", s.handleHealth)
	mux.HandleFunc("/api/dashboard/summary", s.handleSummary)
	mux.HandleFunc("/api/dashboard/ppi", s.handlePPI)
	mux.HandleFunc("/api/dashboard/assets", s.handleAssets)
	mux.HandleFunc("/api/dashboard/feed", s.handleFeed)
	mux.HandleFunc("/api/tasks/run", s.handleRunTask)
	return withErrorLog(withCORS(s.withFrontend(mux)))
}

func (s *Server) handleHealth(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (s *Server) handleSummary(w http.ResponseWriter, r *http.Request) {
	cat, err := catalog.Load(s.cfg.AssetCatalogPath)
	if err != nil {
		writeError(w, r, err)
		return
	}

	totalEvents, err := s.store.CountEvents()
	if err != nil {
		writeError(w, r, err)
		return
	}
	totalIndicators, err := s.store.CountIndicators()
	if err != nil {
		writeError(w, r, err)
		return
	}
	successfulRuns, err := s.store.CountSuccessfulRuns()
	if err != nil {
		writeError(w, r, err)
		return
	}
	latestRunAt, err := s.store.LatestRunAt()
	if err != nil {
		writeError(w, r, err)
		return
	}
	eventBreakdown, err := s.store.EventTypeBreakdown()
	if err != nil {
		writeError(w, r, err)
		return
	}

	priorityBreakdown := map[string]int{}
	for _, asset := range cat.Assets {
		priorityBreakdown[asset.Priority]++
	}

	resp := model.DashboardSummary{
		TotalAssets:        len(cat.Assets),
		P0Assets:           priorityBreakdown["P0"],
		P1Assets:           priorityBreakdown["P1"],
		TotalEvents:        totalEvents,
		TotalIndicators:    totalIndicators,
		SuccessfulRuns:     successfulRuns,
		LatestRunAt:        latestRunAt,
		RegisteredSources:  len(s.collectors),
		EventTypeBreakdown: eventBreakdown,
		PriorityBreakdown:  priorityBreakdown,
	}
	writeJSON(w, http.StatusOK, resp)
}

func (s *Server) handleAssets(w http.ResponseWriter, r *http.Request) {
	cat, err := catalog.Load(s.cfg.AssetCatalogPath)
	if err != nil {
		writeError(w, r, err)
		return
	}
	latestRuns, err := s.store.LatestRunsByAsset()
	if err != nil {
		writeError(w, r, err)
		return
	}

	assets := make([]model.AssetStatus, 0, len(cat.Assets))
	for _, asset := range cat.Assets {
		current := model.AssetStatus{
			Code:             asset.Code,
			Name:             asset.Name,
			Priority:         asset.Priority,
			UpdateFrequency:  asset.UpdateFrequency,
			StorageModel:     asset.StorageModel,
			Coverage:         asset.Coverage,
			SourceCategories: asset.SourceCategories,
			Notes:            asset.Notes,
			LastStatus:       "not_run",
		}
		if latest, ok := latestRuns[asset.Code]; ok {
			current.LastStatus = latest.LastStatus
			current.LastFinishedAt = latest.LastFinishedAt
			current.LastRecordCount = latest.LastRecordCount
		}
		assets = append(assets, current)
	}
	writeJSON(w, http.StatusOK, assets)
}

func (s *Server) handlePPI(w http.ResponseWriter, r *http.Request) {
	snapshot, err := s.store.LatestPPISnapshot()
	if err != nil {
		writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, snapshot)
}

func (s *Server) handleFeed(w http.ResponseWriter, r *http.Request) {
	limit := 12
	offset := 0
	if raw := r.URL.Query().Get("limit"); raw != "" {
		if parsed, err := strconv.Atoi(raw); err == nil && parsed > 0 && parsed <= 500 {
			limit = parsed
		}
	}
	if raw := r.URL.Query().Get("offset"); raw != "" {
		if parsed, err := strconv.Atoi(raw); err == nil && parsed >= 0 {
			offset = parsed
		}
	}
	items, err := s.store.LatestFeed(limit, offset)
	if err != nil {
		writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, items)
}

func (s *Server) handleRunTask(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method not allowed"})
		return
	}

	var req struct {
		AssetCode string `json:"assetCode"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid request body"})
		return
	}
	if req.AssetCode == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "assetCode is required"})
		return
	}

	if err := s.store.InitDB(); err != nil {
		writeError(w, r, err)
		return
	}

	currentCollector, ok := s.collectors[req.AssetCode]
	if !ok {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "unknown asset code"})
		return
	}

	result, err := currentCollector.Collect()
	if err != nil {
		_ = s.store.RecordRun(req.AssetCode, "failed", 0, truncateMessage(err.Error()))
		writeError(w, r, err)
		return
	}

	records, err := s.store.Persist(result)
	if err != nil {
		_ = s.store.RecordRun(req.AssetCode, "failed", 0, truncateMessage(err.Error()))
		writeError(w, r, err)
		return
	}

	writeJSON(w, http.StatusOK, model.TaskRunResponse{
		AssetCode: req.AssetCode,
		Status:    "success",
		Records:   records,
		Message:   "run completed",
	})
}

func (s *Server) withFrontend(apiHandler http.Handler) http.Handler {
	distPath := s.cfg.FrontendDistPath
	indexPath := filepath.Join(distPath, "index.html")
	if _, err := os.Stat(indexPath); err != nil {
		return apiHandler
	}

	fileServer := http.FileServer(http.Dir(distPath))
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/api" || strings.HasPrefix(r.URL.Path, "/api/") {
			apiHandler.ServeHTTP(w, r)
			return
		}
		if r.URL.Path == "" || r.URL.Path == "/" {
			http.ServeFile(w, r, indexPath)
			return
		}
		if filepath.Ext(r.URL.Path) != "" {
			target := filepath.Join(distPath, filepath.Clean(r.URL.Path))
			_, statErr := os.Stat(target)
			if statErr == nil {
				fileServer.ServeHTTP(w, r)
				return
			}
			if !errors.Is(statErr, os.ErrNotExist) {
				http.Error(w, statErr.Error(), http.StatusInternalServerError)
				return
			}
		}
		if filepath.Ext(r.URL.Path) == "" {
			http.ServeFile(w, r, indexPath)
			return
		}
		apiHandler.ServeHTTP(w, r)
	})
}

func withCORS(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func withErrorLog(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		rec := &statusRecorder{ResponseWriter: w, statusCode: http.StatusOK}
		next.ServeHTTP(rec, r)
		if rec.statusCode >= http.StatusInternalServerError {
			log.Printf("http %d method=%s path=%s", rec.statusCode, r.Method, r.URL.String())
		}
	})
}

type statusRecorder struct {
	http.ResponseWriter
	statusCode int
}

func (r *statusRecorder) WriteHeader(statusCode int) {
	r.statusCode = statusCode
	r.ResponseWriter.WriteHeader(statusCode)
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func writeError(w http.ResponseWriter, r *http.Request, err error) {
	if r != nil {
		log.Printf("api error method=%s path=%s err=%v", r.Method, r.URL.Path, err)
	} else {
		log.Printf("api error err=%v", err)
	}
	writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
}

func truncateMessage(message string) string {
	trimmed := bytes.TrimSpace([]byte(message))
	if len(trimmed) <= 240 {
		return string(trimmed)
	}
	return string(trimmed[:240])
}
