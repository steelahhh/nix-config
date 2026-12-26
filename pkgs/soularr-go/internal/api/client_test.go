package api

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestHTTPErrorIncludesRedactedResponseBody(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "bad "+lidarrTestKey, http.StatusBadGateway)
	}))
	defer server.Close()
	client := NewLidarrClient(server.URL, lidarrTestKey, server.Client())
	_, err := client.Tracks(context.Background(), 1)
	if err == nil {
		t.Fatal("Tracks returned nil error")
	}
	var httpErr *HTTPError
	if !errors.As(err, &httpErr) {
		t.Fatalf("error type = %T, want *HTTPError", err)
	}
	if !strings.Contains(httpErr.Body, "bad [redacted]") {
		t.Fatalf("error body = %q", httpErr.Body)
	}
	if strings.Contains(err.Error(), lidarrTestKey) {
		t.Fatal("error forwarded the API key")
	}
}

func TestHTTPClientStripsAPIKeyOnCrossOriginRedirect(t *testing.T) {
	receivedKey := make(chan string, 1)
	destination := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		receivedKey <- r.Header.Get("X-Api-Key")
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte("[]"))
	}))
	defer destination.Close()
	source := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, destination.URL+r.URL.Path, http.StatusTemporaryRedirect)
	}))
	defer source.Close()
	client := NewLidarrClient(source.URL, lidarrTestKey, source.Client())
	if _, err := client.Tracks(context.Background(), 1); err != nil {
		t.Fatal(err)
	}
	if key := <-receivedKey; key != "" {
		t.Fatalf("cross-origin redirect forwarded API key %q", key)
	}
}
