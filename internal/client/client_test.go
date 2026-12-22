package client

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestNew(t *testing.T) {
	c := New("http://localhost:3000", "scalix_sk_test")
	if c.BaseURL != "http://localhost:3000" {
		t.Fatalf("expected base URL http://localhost:3000, got %s", c.BaseURL)
	}
	if c.Token != "scalix_sk_test" {
		t.Fatalf("expected token scalix_sk_test, got %s", c.Token)
	}
	if c.HTTPClient == nil {
		t.Fatal("expected non-nil HTTP client")
	}
}

func TestGet(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			t.Fatalf("expected GET, got %s", r.Method)
		}
		if r.URL.Path != "/api/v1/health" {
			t.Fatalf("expected path /api/v1/health, got %s", r.URL.Path)
		}
		if r.Header.Get("Authorization") != "Bearer tok123" {
			t.Fatalf("expected Bearer tok123, got %s", r.Header.Get("Authorization"))
		}
		w.Write([]byte(`{"status":"healthy"}`))
	}))
	defer ts.Close()

	c := New(ts.URL, "tok123")
	data, err := c.Get("/api/v1/health")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	var result map[string]string
	json.Unmarshal(data, &result)
	if result["status"] != "healthy" {
		t.Fatalf("expected status healthy, got %s", result["status"])
	}
}

func TestPost(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Fatalf("expected POST, got %s", r.Method)
		}
		if r.Header.Get("Content-Type") != "application/json" {
			t.Fatalf("expected application/json content type, got %s", r.Header.Get("Content-Type"))
		}

		var body map[string]string
		json.NewDecoder(r.Body).Decode(&body)
		if body["name"] != "test-project" {
			t.Fatalf("expected name test-project, got %s", body["name"])
		}

		w.Write([]byte(`{"id":"proj-1","name":"test-project"}`))
	}))
	defer ts.Close()

	c := New(ts.URL, "tok")
	data, err := c.Post("/orgs/org-1/projects", map[string]string{"name": "test-project"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	var result map[string]string
	json.Unmarshal(data, &result)
	if result["id"] != "proj-1" {
		t.Fatalf("expected id proj-1, got %s", result["id"])
	}
}

func TestPut(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPut {
			t.Fatalf("expected PUT, got %s", r.Method)
		}
		w.Write([]byte(`{"ok":true}`))
	}))
	defer ts.Close()

	c := New(ts.URL, "tok")
	_, err := c.Put("/v1/domains/d-1", map[string]string{"target": "svc-2"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestDelete(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodDelete {
			t.Fatalf("expected DELETE, got %s", r.Method)
		}
		if r.URL.Path != "/v1/functions/functions/fn-1" {
			t.Fatalf("expected path /v1/functions/functions/fn-1, got %s", r.URL.Path)
		}
		w.WriteHeader(http.StatusNoContent)
	}))
	defer ts.Close()

	c := New(ts.URL, "tok")
	data, err := c.Delete("/v1/functions/functions/fn-1")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(data) != 0 {
		t.Fatalf("expected empty body for 204, got %d bytes", len(data))
	}
}

func TestApiError(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
		w.Write([]byte(`{"error":"not found"}`))
	}))
	defer ts.Close()

	c := New(ts.URL, "tok")
	_, err := c.Get("/missing")
	if err == nil {
		t.Fatal("expected error for 404")
	}

	apiErr, ok := err.(*ApiError)
	if !ok {
		t.Fatalf("expected *ApiError, got %T", err)
	}
	if apiErr.StatusCode != 404 {
		t.Fatalf("expected status 404, got %d", apiErr.StatusCode)
	}
}

func TestApiErrorMessage(t *testing.T) {
	e := &ApiError{StatusCode: 403, Message: "forbidden"}
	msg := e.Error()
	if msg != "scalix api error (status 403): forbidden" {
		t.Fatalf("unexpected error message: %s", msg)
	}
}

func TestApiError500(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte("internal error"))
	}))
	defer ts.Close()

	c := New(ts.URL, "tok")
	_, err := c.Get("/broken")
	if err == nil {
		t.Fatal("expected error for 500")
	}
	apiErr := err.(*ApiError)
	if apiErr.StatusCode != 500 {
		t.Fatalf("expected 500, got %d", apiErr.StatusCode)
	}
}

func TestGetNoBody(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Content-Type") != "" {
			t.Fatal("GET should not set Content-Type")
		}
		w.Write([]byte(`{}`))
	}))
	defer ts.Close()

	c := New(ts.URL, "tok")
	_, err := c.Get("/test")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestPostNilBody(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{}`))
	}))
	defer ts.Close()

	c := New(ts.URL, "tok")
	_, err := c.Post("/test", nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestAuthHeaderAlwaysSet(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if got := r.Header.Get("Authorization"); got != "Bearer scalix_sk_abc" {
			t.Fatalf("expected Bearer scalix_sk_abc, got %s", got)
		}
		w.Write([]byte(`{}`))
	}))
	defer ts.Close()

	c := New(ts.URL, "scalix_sk_abc")
	c.Get("/a")
	c.Post("/b", map[string]string{"x": "y"})
	c.Put("/c", nil)
	c.Delete("/d")
}
