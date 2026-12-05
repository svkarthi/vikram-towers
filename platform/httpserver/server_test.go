package httpserver_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/vikram-towers/hotel-management/platform/config"
	"github.com/vikram-towers/hotel-management/platform/httpserver"
	"github.com/vikram-towers/hotel-management/platform/logger"
)

type fakeReadiness struct {
	err error
}

func (f fakeReadiness) CheckReadiness(_ context.Context) error {
	return f.err
}

func testConfig() config.Config {
	return config.Config{
		AppEnv:             "test",
		Port:               8080,
		LogLevel:           "error",
		HotelTimezone:      "Asia/Kolkata",
		DatabaseURL:        "postgres://test:test@127.0.0.1:5432/test?sslmode=disable",
		CORSAllowedOrigins: []string{"http://localhost:5173"},
		MaxRequestBytes:    1 << 20,
	}
}

func TestHealthEndpoint(t *testing.T) {
	var logBuf bytes.Buffer
	router := httpserver.NewRouter(httpserver.Dependencies{
		Config:    testConfig(),
		Logger:    logger.NewWithWriter(&logBuf, "error", "test"),
		Readiness: fakeReadiness{},
		Version:   "0.1.0-test",
	})

	for _, path := range []string{"/healthz", "/api/v1/health"} {
		req := httptest.NewRequest(http.MethodGet, path, nil)
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("%s: expected 200, got %d", path, rec.Code)
		}

		var body struct {
			Data map[string]any `json:"data"`
		}
		if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
			t.Fatalf("%s: invalid json: %v", path, err)
		}
		if body.Data["status"] != "ok" {
			t.Fatalf("%s: expected status ok, got %v", path, body.Data["status"])
		}
	}
}

func TestReadinessEndpoint_HealthyAndUnhealthy(t *testing.T) {
	var logBuf bytes.Buffer
	healthyRouter := httpserver.NewRouter(httpserver.Dependencies{
		Config:    testConfig(),
		Logger:    logger.NewWithWriter(&logBuf, "error", "test"),
		Readiness: fakeReadiness{err: nil},
	})

	req := httptest.NewRequest(http.MethodGet, "/readyz", nil)
	rec := httptest.NewRecorder()
	healthyRouter.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 for healthy readiness, got %d", rec.Code)
	}

	unhealthyRouter := httpserver.NewRouter(httpserver.Dependencies{
		Config:    testConfig(),
		Logger:    logger.NewWithWriter(&logBuf, "error", "test"),
		Readiness: fakeReadiness{err: errors.New("connection refused")},
	})

	req = httptest.NewRequest(http.MethodGet, "/readyz", nil)
	rec = httptest.NewRecorder()
	unhealthyRouter.ServeHTTP(rec, req)
	if rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("expected 503 for unhealthy readiness, got %d", rec.Code)
	}

	var errBody httpserver.ErrorEnvelope
	if err := json.Unmarshal(rec.Body.Bytes(), &errBody); err != nil {
		t.Fatalf("invalid error json: %v", err)
	}
	if errBody.Error.Code != "DATABASE_UNAVAILABLE" {
		t.Fatalf("expected DATABASE_UNAVAILABLE, got %q", errBody.Error.Code)
	}
}

func TestCORSAllowlist(t *testing.T) {
	var logBuf bytes.Buffer
	router := httpserver.NewRouter(httpserver.Dependencies{
		Config:    testConfig(),
		Logger:    logger.NewWithWriter(&logBuf, "error", "test"),
		Readiness: fakeReadiness{},
	})

	allowedReq := httptest.NewRequest(http.MethodGet, "/api/v1/health", nil)
	allowedReq.Header.Set("Origin", "http://localhost:5173")
	allowedRec := httptest.NewRecorder()
	router.ServeHTTP(allowedRec, allowedReq)
	if got := allowedRec.Header().Get("Access-Control-Allow-Origin"); got != "http://localhost:5173" {
		t.Fatalf("expected allowed origin header, got %q", got)
	}

	disallowedReq := httptest.NewRequest(http.MethodGet, "/api/v1/health", nil)
	disallowedReq.Header.Set("Origin", "https://evil.example.com")
	disallowedRec := httptest.NewRecorder()
	router.ServeHTTP(disallowedRec, disallowedReq)
	if got := disallowedRec.Header().Get("Access-Control-Allow-Origin"); got != "" {
		t.Fatalf("expected empty CORS header for disallowed origin, got %q", got)
	}
}
