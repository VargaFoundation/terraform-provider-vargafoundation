package client

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestRangerClient_CreatePolicy(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Errorf("expected POST, got %s", r.Method)
		}
		if r.URL.Path != "/service/public/v2/api/policy" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}

		// Verify basic auth
		user, pass, ok := r.BasicAuth()
		if !ok || user != "admin" || pass != "admin" {
			t.Errorf("expected basic auth admin:admin, got %s:%s", user, pass)
		}

		body, _ := io.ReadAll(r.Body)
		var p map[string]interface{}
		json.Unmarshal(body, &p)
		p["id"] = float64(42)

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(p)
	}))
	defer server.Close()

	client := NewRangerClient(server.URL, "admin", "admin", server.Client())
	policy := &RangerPolicy{
		Name:    "test-policy",
		Service: "hdfs_service",
		Resources: map[string]RangerPolicyResource{
			"path": {Values: []string{"/data"}, IsRecursive: true},
		},
		PolicyItems: []RangerPolicyItem{
			{
				Users:    []string{"hive"},
				Accesses: []RangerPolicyAccess{{Type: "read", IsAllowed: true}},
			},
		},
	}

	created, err := client.CreatePolicy(policy)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if created.ID != 42 {
		t.Errorf("expected id=42, got %d", created.ID)
	}
}

func TestRangerClient_GetPolicy(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/service/public/v2/api/policy/42" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(RangerPolicy{
			ID:      42,
			Name:    "test-policy",
			Service: "hdfs_service",
		})
	}))
	defer server.Close()

	client := NewRangerClient(server.URL, "admin", "admin", server.Client())
	policy, err := client.GetPolicy(42)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if policy.Name != "test-policy" {
		t.Errorf("expected name=test-policy, got %s", policy.Name)
	}
}

func TestRangerClient_GetPolicy_NotFound(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
	}))
	defer server.Close()

	client := NewRangerClient(server.URL, "admin", "admin", server.Client())
	policy, err := client.GetPolicy(999)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if policy != nil {
		t.Errorf("expected nil, got %+v", policy)
	}
}

func TestRangerClient_DeletePolicy(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodDelete {
			t.Errorf("expected DELETE, got %s", r.Method)
		}
		w.WriteHeader(http.StatusNoContent)
	}))
	defer server.Close()

	client := NewRangerClient(server.URL, "admin", "admin", server.Client())
	if err := client.DeletePolicy(42); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}
