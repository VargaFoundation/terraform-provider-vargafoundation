package client

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestHDFSClient_CreateDirectory(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPut {
			t.Errorf("expected PUT, got %s", r.Method)
		}
		op := r.URL.Query().Get("op")
		if op != "MKDIRS" {
			t.Errorf("expected op=MKDIRS, got %s", op)
		}
		perm := r.URL.Query().Get("permission")
		if perm != "755" {
			t.Errorf("expected permission=755, got %s", perm)
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]bool{"boolean": true})
	}))
	defer server.Close()

	client := NewHDFSClient(server.URL, "test", server.Client())
	if err := client.CreateDirectory("/test/path", "755"); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestHDFSClient_GetFileStatus(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]interface{}{
			"FileStatus": map[string]interface{}{
				"pathSuffix": "",
				"type":       "DIRECTORY",
				"owner":      "hdfs",
				"group":      "supergroup",
				"permission": "755",
			},
		})
	}))
	defer server.Close()

	client := NewHDFSClient(server.URL, "test", server.Client())
	status, err := client.GetFileStatus("/test/path")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if status == nil {
		t.Fatal("expected status, got nil")
	}
	if status.Owner != "hdfs" {
		t.Errorf("expected owner=hdfs, got %s", status.Owner)
	}
	if status.Permission != "755" {
		t.Errorf("expected permission=755, got %s", status.Permission)
	}
}

func TestHDFSClient_GetFileStatus_NotFound(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
	}))
	defer server.Close()

	client := NewHDFSClient(server.URL, "test", server.Client())
	status, err := client.GetFileStatus("/nonexistent")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if status != nil {
		t.Errorf("expected nil, got %+v", status)
	}
}

func TestHDFSClient_Delete(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodDelete {
			t.Errorf("expected DELETE, got %s", r.Method)
		}
		recursive := r.URL.Query().Get("recursive")
		if recursive != "true" {
			t.Errorf("expected recursive=true, got %s", recursive)
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]bool{"boolean": true})
	}))
	defer server.Close()

	client := NewHDFSClient(server.URL, "test", server.Client())
	if err := client.Delete("/test/path", true); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}
