package client

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestHBaseClient_CreateNamespace(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Errorf("expected POST, got %s", r.Method)
		}
		if r.URL.Path != "/namespaces/test_ns" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}

		body, _ := io.ReadAll(r.Body)
		if len(body) > 0 {
			var props map[string]string
			if err := json.Unmarshal(body, &props); err != nil {
				t.Errorf("invalid JSON body: %v", err)
			}
			if props["team"] != "data-eng" {
				t.Errorf("expected team=data-eng, got %s", props["team"])
			}
		}
		w.WriteHeader(http.StatusCreated)
	}))
	defer server.Close()

	client := NewHBaseClient(server.URL, server.Client())
	err := client.CreateNamespace("test_ns", map[string]string{"team": "data-eng"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestHBaseClient_GetNamespace(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/namespaces/test_ns" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]string{"team": "data-eng"})
	}))
	defer server.Close()

	client := NewHBaseClient(server.URL, server.Client())
	ns, err := client.GetNamespace("test_ns")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if ns == nil {
		t.Fatal("expected namespace, got nil")
	}
	if ns.Properties["team"] != "data-eng" {
		t.Errorf("expected team=data-eng, got %s", ns.Properties["team"])
	}
}

func TestHBaseClient_GetNamespace_NotFound(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
	}))
	defer server.Close()

	client := NewHBaseClient(server.URL, server.Client())
	ns, err := client.GetNamespace("nonexistent")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if ns != nil {
		t.Errorf("expected nil, got %+v", ns)
	}
}

func TestHBaseClient_DeleteNamespace(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodDelete {
			t.Errorf("expected DELETE, got %s", r.Method)
		}
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	client := NewHBaseClient(server.URL, server.Client())
	if err := client.DeleteNamespace("test_ns"); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}
