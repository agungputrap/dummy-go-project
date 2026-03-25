package handler

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/labstack/echo/v4"
)

// ─── helpers ────────────────────────────────────────────────────────────────

func newEcho() *echo.Echo {
	e := echo.New()
	RegisterRoutes(e)
	return e
}

// ─── HealthCheck tests ───────────────────────────────────────────────────────

func TestHealthCheck(t *testing.T) {
	e := newEcho()

	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("expected status 200, got %d", rec.Code)
	}

	var body map[string]string
	if err := json.NewDecoder(rec.Body).Decode(&body); err != nil {
		t.Fatalf("failed to decode response body: %v", err)
	}

	if body["status"] != "ok" {
		t.Errorf("expected status=ok, got %q", body["status"])
	}
}

// ─── Add tests ───────────────────────────────────────────────────────────────

func TestAdd(t *testing.T) {
	e := newEcho()

	tests := []struct {
		name           string
		query          string
		expectedStatus int
		expectedResult *int // nil means we only check the status code
	}{
		{
			name:           "valid integers",
			query:          "/add?a=3&b=7",
			expectedStatus: http.StatusOK,
			expectedResult: intPtr(10),
		},
		{
			name:           "negative numbers",
			query:          "/add?a=-5&b=3",
			expectedStatus: http.StatusOK,
			expectedResult: intPtr(-2),
		},
		{
			name:           "zeros",
			query:          "/add?a=0&b=0",
			expectedStatus: http.StatusOK,
			expectedResult: intPtr(0),
		},
		{
			name:           "missing param a",
			query:          "/add?b=5",
			expectedStatus: http.StatusBadRequest,
			expectedResult: nil,
		},
		{
			name:           "missing param b",
			query:          "/add?a=5",
			expectedStatus: http.StatusBadRequest,
			expectedResult: nil,
		},
		{
			name:           "non-numeric a",
			query:          "/add?a=foo&b=5",
			expectedStatus: http.StatusBadRequest,
			expectedResult: nil,
		},
		{
			name:           "non-numeric b",
			query:          "/add?a=5&b=bar",
			expectedStatus: http.StatusBadRequest,
			expectedResult: nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, tt.query, nil)
			rec := httptest.NewRecorder()
			e.ServeHTTP(rec, req)

			if rec.Code != tt.expectedStatus {
				t.Errorf("expected status %d, got %d", tt.expectedStatus, rec.Code)
			}

			if tt.expectedResult != nil {
				var body map[string]int
				if err := json.NewDecoder(rec.Body).Decode(&body); err != nil {
					t.Fatalf("failed to decode response body: %v", err)
				}
				if body["result"] != *tt.expectedResult {
					t.Errorf("expected result %d, got %d", *tt.expectedResult, body["result"])
				}
			}
		})
	}
}

// ─── Multiply tests ──────────────────────────────────────────────────────────

func TestMultiply(t *testing.T) {
	e := newEcho()

	tests := []struct {
		name           string
		query          string
		expectedStatus int
		expectedResult *int
	}{
		{
			name:           "valid integers",
			query:          "/multiply?a=3&b=7",
			expectedStatus: http.StatusOK,
			expectedResult: intPtr(21),
		},
		{
			name:           "multiply by zero",
			query:          "/multiply?a=5&b=0",
			expectedStatus: http.StatusOK,
			expectedResult: intPtr(0),
		},
		{
			name:           "negative numbers",
			query:          "/multiply?a=-4&b=3",
			expectedStatus: http.StatusOK,
			expectedResult: intPtr(-12),
		},
		{
			name:           "missing param a",
			query:          "/multiply?b=5",
			expectedStatus: http.StatusBadRequest,
			expectedResult: nil,
		},
		{
			name:           "missing param b",
			query:          "/multiply?a=5",
			expectedStatus: http.StatusBadRequest,
			expectedResult: nil,
		},
		{
			name:           "non-numeric a",
			query:          "/multiply?a=foo&b=5",
			expectedStatus: http.StatusBadRequest,
			expectedResult: nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, tt.query, nil)
			rec := httptest.NewRecorder()
			e.ServeHTTP(rec, req)

			if rec.Code != tt.expectedStatus {
				t.Errorf("expected status %d, got %d", tt.expectedStatus, rec.Code)
			}

			if tt.expectedResult != nil {
				var body map[string]int
				if err := json.NewDecoder(rec.Body).Decode(&body); err != nil {
					t.Fatalf("failed to decode response body: %v", err)
				}
				if body["result"] != *tt.expectedResult {
					t.Errorf("expected result %d, got %d", *tt.expectedResult, body["result"])
				}
			}
		})
	}
}

// intPtr is a tiny helper to get a pointer to an int literal.
func intPtr(i int) *int { return &i }
