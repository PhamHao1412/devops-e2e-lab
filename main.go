package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"sync"
	"sync/atomic"
	"syscall"
	"time"
)

type Item struct {
	ID        int       `json:"id"`
	Name      string    `json:"name"`
	CreatedAt time.Time `json:"created_at"`
}

type App struct {
	version    string
	startTime  time.Time
	logger     *slog.Logger
	mu         sync.RWMutex
	items      []Item
	nextID     int
	reqTotal   atomic.Uint64
	errTotal   atomic.Uint64
}

func NewApp(version string, logger *slog.Logger) *App {
	return &App{
		version:   version,
		startTime: time.Now(),
		logger:    logger,
		items: []Item{
			{ID: 1, Name: "sample-item", CreatedAt: time.Now().UTC()},
		},
		nextID: 2,
	}
}

func (a *App) routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", a.handleHealthz)
	mux.HandleFunc("GET /items", a.handleListItems)
	mux.HandleFunc("POST /items", a.handleCreateItem)
	mux.HandleFunc("GET /metrics", a.handleMetrics)
	return a.loggingMiddleware(mux)
}

type statusRecorder struct {
	http.ResponseWriter
	status int
}

func (r *statusRecorder) WriteHeader(code int) {
	r.status = code
	r.ResponseWriter.WriteHeader(code)
}

func (a *App) loggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		rec := &statusRecorder{ResponseWriter: w, status: http.StatusOK}

		next.ServeHTTP(rec, r)

		a.reqTotal.Add(1)
		if rec.status >= 500 {
			a.errTotal.Add(1)
		}

		a.logger.Info("http_request",
			"method", r.Method,
			"path", r.URL.Path,
			"status", rec.status,
			"latency_ms", time.Since(start).Milliseconds(),
			"remote_addr", r.RemoteAddr,
		)
	})
}

func (a *App) handleHealthz(w http.ResponseWriter, r *http.Request) {
	if os.Getenv("SIMULATE_UNHEALTHY") == "true" {
		writeJSON(w, http.StatusServiceUnavailable, map[string]string{
			"status":  "unhealthy",
			"version": a.version,
		})
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{
		"status":  "ok",
		"version": a.version,
	})
}

func (a *App) handleListItems(w http.ResponseWriter, r *http.Request) {
	a.mu.RLock()
	defer a.mu.RUnlock()
	writeJSON(w, http.StatusOK, map[string]any{
		"items": a.items,
		"total": len(a.items),
	})
}

func (a *App) handleCreateItem(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Name string `json:"name"`
	}
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil || input.Name == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{
			"error": "invalid request body: name is required",
		})
		return
	}

	a.mu.Lock()
	item := Item{
		ID:        a.nextID,
		Name:      input.Name,
		CreatedAt: time.Now().UTC(),
	}
	a.nextID++
	a.items = append(a.items, item)
	a.mu.Unlock()

	writeJSON(w, http.StatusCreated, item)
}

func (a *App) handleMetrics(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/plain; version=0.0.4; charset=utf-8")
	uptime := time.Since(a.startTime).Seconds()
	fmt.Fprintf(w, "# HELP http_requests_total Total HTTP requests processed\n")
	fmt.Fprintf(w, "# TYPE http_requests_total counter\n")
	fmt.Fprintf(w, "http_requests_total %d\n", a.reqTotal.Load())
	fmt.Fprintf(w, "# HELP http_request_errors_total Total HTTP 5xx responses\n")
	fmt.Fprintf(w, "# TYPE http_request_errors_total counter\n")
	fmt.Fprintf(w, "http_request_errors_total %d\n", a.errTotal.Load())
	fmt.Fprintf(w, "# HELP app_uptime_seconds Application uptime in seconds\n")
	fmt.Fprintf(w, "# TYPE app_uptime_seconds gauge\n")
	fmt.Fprintf(w, "app_uptime_seconds %.2f\n", uptime)
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	port := getEnv("PORT", "8080")
	version := getEnv("APP_VERSION", "0.1.0")

	app := NewApp(version, logger)
	srv := &http.Server{
		Addr:              ":" + port,
		Handler:           app.routes(),
		ReadHeaderTimeout: 5 * time.Second,
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	go func() {
		logger.Info("server_starting", "port", port, "version", version)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			logger.Error("server_failed", "error", err)
			os.Exit(1)
		}
	}()

	<-ctx.Done()
	logger.Info("server_shutting_down")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		logger.Error("server_forced_shutdown", "error", err)
	}
	logger.Info("server_stopped")
}
