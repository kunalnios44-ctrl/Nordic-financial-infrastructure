package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestHealthAndReadiness(t *testing.T) {
	s := &server{}
	for _, path := range []struct {
		name string
		want string
	}{
		{name: "/healthz", want: "ok"},
		{name: "/readyz", want: "ready"},
	} {
		t.Run(path.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, path.name, nil)
			rec := httptest.NewRecorder()
			s.routes().ServeHTTP(rec, req)
			if rec.Code != http.StatusOK {
				t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
			}
			if got := rec.Header().Get("Content-Type"); got != "application/json; charset=utf-8" {
				t.Fatalf("content type = %q", got)
			}
			var got response
			if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
				t.Fatalf("decode response: %v", err)
			}
			if got.Service != serviceName || got.Status != path.want {
				t.Fatalf("response = %+v", got)
			}
		})
	}
}

func TestRequestIDHandling(t *testing.T) {
	s := &server{}
	for _, tc := range []struct {
		name string
		in   string
		want string
	}{
		{name: "preserve valid", in: "trace-123", want: "trace-123"},
		{name: "replace invalid", in: "bad value"},
		{name: "replace oversized", in: string(make([]byte, 65))},
	} {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "/healthz", nil)
			if tc.in != "" {
				req.Header.Set("X-Request-ID", tc.in)
			}
			rec := httptest.NewRecorder()
			s.routes().ServeHTTP(rec, req)
			got := rec.Header().Get("X-Request-ID")
			if got == "" {
				t.Fatal("missing response request ID")
			}
			if tc.want != "" && got != tc.want {
				t.Fatalf("request ID = %q, want %q", got, tc.want)
			}
			if tc.want == "" && !validRequestID(got) {
				t.Fatalf("generated request ID is invalid: %q", got)
			}
		})
	}
}

func TestUnknownRoute(t *testing.T) {
	rec := httptest.NewRecorder()
	(&server{}).routes().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/missing", nil))
	if rec.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusNotFound)
	}
}

func TestRequestIDValidation(t *testing.T) {
	for _, value := range []string{"", "a b", "a/b", string(make([]byte, 65))} {
		if validRequestID(value) {
			t.Errorf("validRequestID(%q) = true, want false", value)
		}
	}
	for _, value := range []string{"abc-123", "trace_id.1"} {
		if !validRequestID(value) {
			t.Errorf("validRequestID(%q) = false, want true", value)
		}
	}
}
