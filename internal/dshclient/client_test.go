package dshclient

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestActiveAuthenticatedRead(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/active" || r.Method != http.MethodGet {
			t.Errorf("request = %s %s, want GET /active", r.Method, r.URL.Path)
		}
		if got, want := r.Header.Get("Authorization"), "Bearer test-token"; got != want {
			t.Errorf("Authorization = %q, want %q", got, want)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, `{"ok":true,"sessions":[{"sessionId":"session-1","title":"Running task","state":"running","lastActiveAt":1,"updatedAt":2},{"sessionId":"session-2","title":"Just done","state":"recent"}]}`)
	}))
	defer server.Close()

	client := &Client{baseURL: server.URL, token: "test-token", http: server.Client()}
	sessions, err := client.Active(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(sessions) != 2 || sessions[0].SessionID != "session-1" || sessions[0].State != "running" || sessions[1].Title != "Just done" {
		t.Fatalf("sessions = %+v", sessions)
	}
}

func TestActiveReportsStatus(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, `{"ok":false,"error":"unauthorized"}`, http.StatusUnauthorized)
	}))
	defer server.Close()
	client := &Client{baseURL: server.URL, token: "wrong", http: server.Client()}
	if _, err := client.Active(context.Background()); err == nil || !strings.Contains(err.Error(), "HTTP 401") {
		t.Fatalf("error = %v, want HTTP 401", err)
	}
}

func TestRequestOpenSendsSessionID(t *testing.T) {
	var gotMethod, gotPath, gotAuth string
	var gotBody map[string]string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotMethod, gotPath, gotAuth = r.Method, r.URL.Path, r.Header.Get("Authorization")
		_ = json.NewDecoder(r.Body).Decode(&gotBody)
		w.WriteHeader(http.StatusAccepted)
		_, _ = io.WriteString(w, `{"ok":true}`)
	}))
	defer server.Close()

	client := &Client{baseURL: server.URL, token: "test-token", http: server.Client()}
	if err := client.RequestOpen(context.Background(), "session-abc"); err != nil {
		t.Fatal(err)
	}
	if gotMethod != http.MethodPost || gotPath != "/open" || gotAuth != "Bearer test-token" {
		t.Fatalf("request = %s %s %q", gotMethod, gotPath, gotAuth)
	}
	if gotBody["sessionId"] != "session-abc" {
		t.Fatalf("body sessionId = %q", gotBody["sessionId"])
	}
}
