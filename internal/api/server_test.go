package api

import (
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func newTestHandler() http.Handler {
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	return NewHandler(logger, BuildInfo{Version: "v1.2.3", Commit: "abc123"})
}

func TestHandler(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name       string
		method     string
		target     string
		wantStatus int
		wantBody   map[string]string // decoded JSON body; nil means "do not check"
		wantErr    bool              // expect a JSON body like {"error": "..."}
	}{
		{
			name: "healthz", method: http.MethodGet, target: "/healthz",
			wantStatus: http.StatusOK, wantBody: map[string]string{"status": "ok"},
		},
		{
			name: "version", method: http.MethodGet, target: "/version",
			wantStatus: http.StatusOK, wantBody: map[string]string{"version": "v1.2.3", "commit": "abc123"},
		},
		{
			name: "greet default", method: http.MethodGet, target: "/v1/greet",
			wantStatus: http.StatusOK, wantBody: map[string]string{"message": "Hello, World!"},
		},
		{
			name: "greet name and lang", method: http.MethodGet, target: "/v1/greet?name=Viktor&lang=cs",
			wantStatus: http.StatusOK, wantBody: map[string]string{"message": "Ahoj, Viktor!"},
		},
		{
			name: "greet url-encoded name", method: http.MethodGet, target: "/v1/greet?name=Mary%20Jane",
			wantStatus: http.StatusOK, wantBody: map[string]string{"message": "Hello, Mary Jane!"},
		},
		{
			name: "greet bad lang is 400", method: http.MethodGet, target: "/v1/greet?lang=xx",
			wantStatus: http.StatusBadRequest, wantErr: true,
		},
		{
			name: "greet long name is 400", method: http.MethodGet, target: "/v1/greet?name=" + strings.Repeat("a", MaxNameLen+1),
			wantStatus: http.StatusBadRequest, wantErr: true,
		},
		{
			name: "wrong method is 405", method: http.MethodPost, target: "/v1/greet",
			wantStatus: http.StatusMethodNotAllowed,
		},
		{
			name: "unknown path is 404", method: http.MethodGet, target: "/nope",
			wantStatus: http.StatusNotFound,
		},
	}

	h := newTestHandler()

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			req := httptest.NewRequestWithContext(t.Context(), tc.method, tc.target, nil)
			rec := httptest.NewRecorder()

			h.ServeHTTP(rec, req)

			if rec.Code != tc.wantStatus {
				t.Fatalf("%s %s: status = %d, want %d (body: %s)", tc.method, tc.target, rec.Code, tc.wantStatus, rec.Body)
			}
			if tc.wantErr {
				assertJSONError(t, rec)
			}
			if tc.wantBody == nil {
				return
			}
			if ct := rec.Header().Get("Content-Type"); ct != "application/json" {
				t.Errorf("Content-Type = %q, want application/json", ct)
			}
			var got map[string]string
			if err := json.NewDecoder(rec.Body).Decode(&got); err != nil {
				t.Fatalf("decode body: %v", err)
			}
			if len(got) != len(tc.wantBody) {
				t.Fatalf("body = %v, want %v", got, tc.wantBody)
			}
			for k, want := range tc.wantBody {
				if got[k] != want {
					t.Errorf("body[%q] = %q, want %q", k, got[k], want)
				}
			}
		})
	}
}

// assertJSONError checks that an error response is JSON shaped like {"error": "..."}.
func assertJSONError(t *testing.T, rec *httptest.ResponseRecorder) {
	t.Helper()
	if ct := rec.Header().Get("Content-Type"); ct != "application/json" {
		t.Errorf("error Content-Type = %q, want application/json", ct)
	}
	var body struct {
		Error string `json:"error"`
	}
	if err := json.NewDecoder(rec.Body).Decode(&body); err != nil {
		t.Fatalf("decode error body: %v", err)
	}
	if body.Error == "" {
		t.Error(`error body has empty "error" field`)
	}
}
