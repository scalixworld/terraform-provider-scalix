package client

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestCreateProject(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Fatalf("expected POST, got %s", r.Method)
		}
		if r.URL.Path != "/v1/orgs/org-1/projects" {
			t.Fatalf("expected path /v1/orgs/org-1/projects, got %s", r.URL.Path)
		}
		if r.Header.Get("Authorization") != "Bearer test-token" {
			t.Fatalf("expected Bearer test-token, got %s", r.Header.Get("Authorization"))
		}
		if r.Header.Get("Content-Type") != "application/json" {
			t.Fatalf("expected application/json, got %s", r.Header.Get("Content-Type"))
		}

		var body map[string]string
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Fatalf("failed to decode request body: %v", err)
		}
		if body["name"] != "test" {
			t.Fatalf("expected name test, got %s", body["name"])
		}

		w.WriteHeader(http.StatusCreated)
		w.Write([]byte(`{"id":"proj-1","name":"test","slug":"test","org_id":"org-1"}`))
	}))
	defer ts.Close()

	c := New(ts.URL, "test-token")
	data, err := c.Post("/v1/orgs/org-1/projects", map[string]string{"name": "test"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	var result struct {
		Id    string `json:"id"`
		Name  string `json:"name"`
		Slug  string `json:"slug"`
		OrgId string `json:"org_id"`
	}
	if err := json.Unmarshal(data, &result); err != nil {
		t.Fatalf("failed to unmarshal response: %v", err)
	}
	if result.Id != "proj-1" {
		t.Fatalf("expected id proj-1, got %s", result.Id)
	}
	if result.Name != "test" {
		t.Fatalf("expected name test, got %s", result.Name)
	}
	if result.Slug != "test" {
		t.Fatalf("expected slug test, got %s", result.Slug)
	}
	if result.OrgId != "org-1" {
		t.Fatalf("expected org_id org-1, got %s", result.OrgId)
	}
}

func TestGetProject(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			t.Fatalf("expected GET, got %s", r.Method)
		}
		if r.URL.Path != "/v1/orgs/org-1/projects/test" {
			t.Fatalf("expected path /v1/orgs/org-1/projects/test, got %s", r.URL.Path)
		}
		if r.Header.Get("Authorization") != "Bearer test-token" {
			t.Fatalf("expected Bearer test-token, got %s", r.Header.Get("Authorization"))
		}

		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"id":"proj-1","name":"test","slug":"test","org_id":"org-1"}`))
	}))
	defer ts.Close()

	c := New(ts.URL, "test-token")
	data, err := c.Get("/v1/orgs/org-1/projects/test")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	var result struct {
		Id    string `json:"id"`
		Name  string `json:"name"`
		Slug  string `json:"slug"`
		OrgId string `json:"org_id"`
	}
	if err := json.Unmarshal(data, &result); err != nil {
		t.Fatalf("failed to unmarshal response: %v", err)
	}
	if result.Id != "proj-1" {
		t.Fatalf("expected id proj-1, got %s", result.Id)
	}
	if result.Name != "test" {
		t.Fatalf("expected name test, got %s", result.Name)
	}
	if result.Slug != "test" {
		t.Fatalf("expected slug test, got %s", result.Slug)
	}
	if result.OrgId != "org-1" {
		t.Fatalf("expected org_id org-1, got %s", result.OrgId)
	}
}

func TestDeleteProject(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodDelete {
			t.Fatalf("expected DELETE, got %s", r.Method)
		}
		if r.URL.Path != "/v1/orgs/org-1/projects/proj-1" {
			t.Fatalf("expected path /v1/orgs/org-1/projects/proj-1, got %s", r.URL.Path)
		}
		if r.Header.Get("Authorization") != "Bearer test-token" {
			t.Fatalf("expected Bearer test-token, got %s", r.Header.Get("Authorization"))
		}
		w.WriteHeader(http.StatusNoContent)
	}))
	defer ts.Close()

	c := New(ts.URL, "test-token")
	data, err := c.Delete("/v1/orgs/org-1/projects/proj-1")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(data) != 0 {
		t.Fatalf("expected empty body for 204, got %d bytes", len(data))
	}
}

func TestCreateFunction(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Fatalf("expected POST, got %s", r.Method)
		}
		if r.URL.Path != "/v1/functions/functions" {
			t.Fatalf("expected path /v1/functions/functions, got %s", r.URL.Path)
		}

		var body map[string]string
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Fatalf("failed to decode request body: %v", err)
		}
		if body["name"] != "hello" {
			t.Fatalf("expected name hello, got %s", body["name"])
		}
		if body["image"] != "img" {
			t.Fatalf("expected image img, got %s", body["image"])
		}

		w.WriteHeader(http.StatusCreated)
		w.Write([]byte(`{"id":"fn-1","name":"hello","image":"img","status":"ready","url":"https://fn.test/hello"}`))
	}))
	defer ts.Close()

	c := New(ts.URL, "test-token")
	data, err := c.Post("/v1/functions/functions", map[string]string{
		"name":  "hello",
		"image": "img",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	var result struct {
		Id     string `json:"id"`
		Name   string `json:"name"`
		Image  string `json:"image"`
		Status string `json:"status"`
		Url    string `json:"url"`
	}
	if err := json.Unmarshal(data, &result); err != nil {
		t.Fatalf("failed to unmarshal response: %v", err)
	}
	if result.Id != "fn-1" {
		t.Fatalf("expected id fn-1, got %s", result.Id)
	}
	if result.Name != "hello" {
		t.Fatalf("expected name hello, got %s", result.Name)
	}
	if result.Image != "img" {
		t.Fatalf("expected image img, got %s", result.Image)
	}
	if result.Status != "ready" {
		t.Fatalf("expected status ready, got %s", result.Status)
	}
	if result.Url != "https://fn.test/hello" {
		t.Fatalf("expected url https://fn.test/hello, got %s", result.Url)
	}
}

func TestCreateDomain(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Fatalf("expected POST, got %s", r.Method)
		}
		if r.URL.Path != "/v1/domains/" {
			t.Fatalf("expected path /v1/domains/, got %s", r.URL.Path)
		}

		var body map[string]string
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Fatalf("failed to decode request body: %v", err)
		}
		if body["domain"] != "app.example.com" {
			t.Fatalf("expected domain app.example.com, got %s", body["domain"])
		}
		if body["target"] != "svc-1" {
			t.Fatalf("expected target svc-1, got %s", body["target"])
		}

		w.WriteHeader(http.StatusCreated)
		w.Write([]byte(`{"id":"dom-1","domain":"app.example.com","target":"svc-1","status":"pending","ssl_status":"provisioning"}`))
	}))
	defer ts.Close()

	c := New(ts.URL, "test-token")
	data, err := c.Post("/v1/domains/", map[string]string{
		"domain": "app.example.com",
		"target": "svc-1",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	var result struct {
		Id        string `json:"id"`
		Domain    string `json:"domain"`
		Target    string `json:"target"`
		Status    string `json:"status"`
		SslStatus string `json:"ssl_status"`
	}
	if err := json.Unmarshal(data, &result); err != nil {
		t.Fatalf("failed to unmarshal response: %v", err)
	}
	if result.Id != "dom-1" {
		t.Fatalf("expected id dom-1, got %s", result.Id)
	}
	if result.Domain != "app.example.com" {
		t.Fatalf("expected domain app.example.com, got %s", result.Domain)
	}
	if result.Target != "svc-1" {
		t.Fatalf("expected target svc-1, got %s", result.Target)
	}
	if result.Status != "pending" {
		t.Fatalf("expected status pending, got %s", result.Status)
	}
	if result.SslStatus != "provisioning" {
		t.Fatalf("expected ssl_status provisioning, got %s", result.SslStatus)
	}
}

func TestNotFound(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusNotFound)
		w.Write([]byte(`{"error":"not found"}`))
	}))
	defer ts.Close()

	c := New(ts.URL, "test-token")
	_, err := c.Get("/v1/orgs/org-1/projects/nonexistent")
	if err == nil {
		t.Fatal("expected error for 404 response")
	}

	apiErr, ok := err.(*ApiError)
	if !ok {
		t.Fatalf("expected *ApiError, got %T", err)
	}
	if apiErr.StatusCode != 404 {
		t.Fatalf("expected status 404, got %d", apiErr.StatusCode)
	}
	if apiErr.Message == "" {
		t.Fatal("expected non-empty error message")
	}
}

func TestConflict(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusConflict)
		w.Write([]byte(`{"error":"already exists"}`))
	}))
	defer ts.Close()

	c := New(ts.URL, "test-token")
	_, err := c.Post("/v1/orgs/org-1/projects", map[string]string{"name": "dup"})
	if err == nil {
		t.Fatal("expected error for 409 response")
	}

	apiErr, ok := err.(*ApiError)
	if !ok {
		t.Fatalf("expected *ApiError, got %T", err)
	}
	if apiErr.StatusCode != 409 {
		t.Fatalf("expected status 409, got %d", apiErr.StatusCode)
	}
	if apiErr.Message == "" {
		t.Fatal("expected non-empty error message")
	}
}

func TestServerError(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte(`{"error":"internal"}`))
	}))
	defer ts.Close()

	c := New(ts.URL, "test-token")
	_, err := c.Get("/v1/anything")
	if err == nil {
		t.Fatal("expected error for 500 response")
	}

	apiErr, ok := err.(*ApiError)
	if !ok {
		t.Fatalf("expected *ApiError, got %T", err)
	}
	if apiErr.StatusCode != 500 {
		t.Fatalf("expected status 500, got %d", apiErr.StatusCode)
	}
	if apiErr.Message == "" {
		t.Fatal("expected non-empty error message")
	}
}

func TestCreateDatabase(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Fatalf("expected POST, got %s", r.Method)
		}
		if r.URL.Path != "/v1/databases" {
			t.Fatalf("expected path /v1/databases, got %s", r.URL.Path)
		}

		var body map[string]string
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Fatalf("failed to decode request body: %v", err)
		}
		if body["name"] != "prod" {
			t.Fatalf("expected name prod, got %s", body["name"])
		}
		if body["pg_version"] != "18" {
			t.Fatalf("expected pg_version 18, got %s", body["pg_version"])
		}

		w.WriteHeader(http.StatusCreated)
		w.Write([]byte(`{"id":"db-1","name":"prod","pg_database":"db_ab12","tenant_id":"t-1","connection_string":"postgres://...","status":"active","isolation":"shared","pg_version":"18"}`))
	}))
	defer ts.Close()

	c := New(ts.URL, "test-token")
	data, err := c.Post("/v1/databases", map[string]string{"name": "prod", "pg_version": "18"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	var result struct {
		Id        string `json:"id"`
		PgVersion string `json:"pg_version"`
		Isolation string `json:"isolation"`
	}
	if err := json.Unmarshal(data, &result); err != nil {
		t.Fatalf("failed to unmarshal response: %v", err)
	}
	if result.Id != "db-1" {
		t.Fatalf("expected id db-1, got %s", result.Id)
	}
	if result.PgVersion != "18" {
		t.Fatalf("expected pg_version 18, got %s", result.PgVersion)
	}
	if result.Isolation != "shared" {
		t.Fatalf("expected isolation shared, got %s", result.Isolation)
	}
}

func TestGetDatabase(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			t.Fatalf("expected GET, got %s", r.Method)
		}
		if r.URL.Path != "/v1/databases/db-1" {
			t.Fatalf("expected path /v1/databases/db-1, got %s", r.URL.Path)
		}

		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"id":"db-1","name":"prod","pg_database":"db_ab12","tenant_id":"t-1","status":"active","isolation":"shared","pg_version":"18","created_at":"2026-07-28T00:00:00Z"}`))
	}))
	defer ts.Close()

	c := New(ts.URL, "test-token")
	data, err := c.Get("/v1/databases/db-1")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	var result struct {
		Name      string  `json:"name"`
		CreatedAt *string `json:"created_at"`
	}
	if err := json.Unmarshal(data, &result); err != nil {
		t.Fatalf("failed to unmarshal response: %v", err)
	}
	if result.Name != "prod" {
		t.Fatalf("expected name prod, got %s", result.Name)
	}
	if result.CreatedAt == nil || *result.CreatedAt != "2026-07-28T00:00:00Z" {
		t.Fatal("expected created_at 2026-07-28T00:00:00Z")
	}
}

func TestDeleteDatabase(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodDelete {
			t.Fatalf("expected DELETE, got %s", r.Method)
		}
		if r.URL.Path != "/v1/databases/db-1" {
			t.Fatalf("expected path /v1/databases/db-1, got %s", r.URL.Path)
		}

		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"status":"deleting"}`))
	}))
	defer ts.Close()

	c := New(ts.URL, "test-token")
	if _, err := c.Delete("/v1/databases/db-1"); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}
