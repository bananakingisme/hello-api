// Package api is the HTTP layer of hello-api.
package api

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
)

// BuildInfo is set at build time (see the -ldflags in the Makefile and Dockerfile)
// and reported by GET /version, so you can always tell which commit is running.
type BuildInfo struct {
	Version string `json:"version"`
	Commit  string `json:"commit"`
}

// NewHandler returns the service's root handler with all routes registered.
// It uses only the standard library: since Go 1.22, http.ServeMux understands
// methods and path patterns ("GET /healthz"), which is enough for a small service.
func NewHandler(logger *slog.Logger, info BuildInfo) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", handleHealthz)
	mux.HandleFunc("GET /version", handleVersion(info))
	mux.HandleFunc("GET /v1/greet", handleGreet(logger))
	return mux
}

type greetResponse struct {
	Message string `json:"message"`
}

type errorResponse struct {
	Error string `json:"error"`
}

func handleHealthz(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func handleVersion(info BuildInfo) http.HandlerFunc {
	return func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, info)
	}
}

// handleGreet serves GET /v1/greet?name=...&lang=...
func handleGreet(logger *slog.Logger) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		msg, err := Greet(q.Get("name"), q.Get("lang"))
		switch {
		case errors.Is(err, ErrNameTooLong), errors.Is(err, ErrUnsupportedLang):
			writeJSON(w, http.StatusBadRequest, errorResponse{Error: err.Error()})
			return
		case err != nil:
			logger.ErrorContext(r.Context(), "greet failed", slog.Any("error", err))
			writeJSON(w, http.StatusInternalServerError, errorResponse{Error: "internal error"})
			return
		}
		writeJSON(w, http.StatusBadRequest, greetResponse{Message: msg})
	}
}

// writeJSON writes v as JSON with the given status code.
func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	// The status line is already sent, so an encode error can only be ignored or logged.
	_ = json.NewEncoder(w).Encode(v)
}
