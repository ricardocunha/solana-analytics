package api

import (
	"context"
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
	"time"

	"solana-poc1/internal/cache"
	"solana-poc1/internal/observability"
	"solana-poc1/internal/store"
)

type Server struct {
	Store    store.Store
	Cache    cache.Cache
	Metrics  *observability.Metrics
	CacheTTL time.Duration
}

func NewServer(store store.Store, cache cache.Cache, metrics *observability.Metrics) *Server {
	return &Server{
		Store:    store,
		Cache:    cache,
		Metrics:  metrics,
		CacheTTL: 30 * time.Second,
	}
}

func (s *Server) Routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/health", s.handleHealth)
	mux.HandleFunc("/metrics", s.handleMetrics)
	mux.HandleFunc("/wallets/", s.handleWalletFlow)
	mux.HandleFunc("/tokens/", s.handleTokenMetrics)
	mux.HandleFunc("/alerts", s.handleAlerts)
	return mux
}

func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (s *Server) handleMetrics(w http.ResponseWriter, r *http.Request) {
	if s.Metrics == nil {
		writeJSON(w, http.StatusOK, map[string]string{"status": "metrics disabled"})
		return
	}
	writeJSON(w, http.StatusOK, s.Metrics.Snapshot())
}

func (s *Server) handleWalletFlow(w http.ResponseWriter, r *http.Request) {
	segments := pathSegments(r.URL.Path)
	if len(segments) != 3 || segments[0] != "wallets" || segments[2] != "flows" {
		http.NotFound(w, r)
		return
	}
	wallet := segments[1]
	window := parseWindow(r, 30*time.Minute)
	cacheKey := "wallet:" + wallet + ":" + window.String()
	if payload, ok := s.cacheGet(r.Context(), cacheKey); ok {
		writeRawJSON(w, http.StatusOK, payload)
		return
	}
	summary, err := s.Store.GetWalletFlow(r.Context(), wallet, window)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	payload := writeAndCache(w, http.StatusOK, summary)
	s.cacheSet(r.Context(), cacheKey, payload)
}

func (s *Server) handleTokenMetrics(w http.ResponseWriter, r *http.Request) {
	segments := pathSegments(r.URL.Path)
	if len(segments) != 3 || segments[0] != "tokens" || segments[2] != "metrics" {
		http.NotFound(w, r)
		return
	}
	mint := segments[1]
	window := parseWindow(r, 1*time.Hour)
	cacheKey := "token:" + mint + ":" + window.String()
	if payload, ok := s.cacheGet(r.Context(), cacheKey); ok {
		writeRawJSON(w, http.StatusOK, payload)
		return
	}
	metrics, err := s.Store.GetTokenMetrics(r.Context(), mint, window)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	payload := writeAndCache(w, http.StatusOK, metrics)
	s.cacheSet(r.Context(), cacheKey, payload)
}

func (s *Server) handleAlerts(w http.ResponseWriter, r *http.Request) {
	limit := 20
	if val := r.URL.Query().Get("limit"); val != "" {
		if parsed, err := strconv.Atoi(val); err == nil {
			limit = parsed
		}
	}
	alerts, err := s.Store.ListAlerts(r.Context(), limit)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"alerts": alerts})
}

func (s *Server) cacheGet(ctx context.Context, key string) ([]byte, bool) {
	if s.Cache == nil {
		return nil, false
	}
	return s.Cache.Get(ctx, key)
}

func (s *Server) cacheSet(ctx context.Context, key string, payload []byte) {
	if s.Cache == nil || payload == nil {
		return
	}
	s.Cache.Set(ctx, key, payload, s.CacheTTL)
}

func parseWindow(r *http.Request, fallback time.Duration) time.Duration {
	window := r.URL.Query().Get("window")
	if window == "" {
		return fallback
	}
	parsed, err := time.ParseDuration(window)
	if err != nil {
		return fallback
	}
	return parsed
}

func pathSegments(path string) []string {
	path = strings.Trim(path, "/")
	if path == "" {
		return nil
	}
	return strings.Split(path, "/")
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func writeRawJSON(w http.ResponseWriter, status int, payload []byte) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_, _ = w.Write(payload)
}

func writeAndCache(w http.ResponseWriter, status int, payload any) []byte {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	encoded, _ := json.Marshal(payload)
	_, _ = w.Write(encoded)
	return encoded
}

func writeError(w http.ResponseWriter, status int, err error) {
	writeJSON(w, status, map[string]string{"error": err.Error()})
}
