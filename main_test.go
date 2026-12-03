package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestVersionRoute(t *testing.T) {
	mux := newMux()
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/version", nil))

	if w.Code != http.StatusOK || w.Header().Get("Content-Type") != "application/json" ||
		w.Header().Get("Cache-Control") != "no-store" {
		t.Fatalf("unexpected /version response: %d %v %s", w.Code, w.Header(), w.Body)
	}
	var got map[string]json.RawMessage
	if err := json.Unmarshal(w.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if len(got) != 3 || got["go"] == nil || got["path"] == nil || got["settings"] == nil {
		t.Fatalf("unexpected version fields: %s", w.Body)
	}
	var info versionInfo
	if err := json.Unmarshal(w.Body.Bytes(), &info); err != nil {
		t.Fatal(err)
	}
	if info.Go == "" || info.Settings == nil {
		t.Fatalf("missing Go version or settings map: %s", w.Body)
	}

	for _, tc := range []struct {
		method, path string
		status       int
	}{
		{http.MethodPost, "/version", http.StatusMethodNotAllowed},
		{http.MethodGet, "/version/", http.StatusNotFound},
	} {
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, httptest.NewRequest(tc.method, tc.path, nil))
		if w.Code != tc.status {
			t.Errorf("%s %s: got %d, want %d", tc.method, tc.path, w.Code, tc.status)
		}
	}
}

func TestReservedVersionAlias(t *testing.T) {
	store := NewInMemoryStore()
	oldStore := urlStore
	urlStore = store
	t.Cleanup(func() { urlStore = oldStore })
	const legacyURL = "https://example.com/legacy"
	if err := store.Set("version", legacyURL); err != nil {
		t.Fatal(err)
	}
	mux := newMux()

	for _, tc := range []struct{ contentType, body string }{
		{"application/json", `{"url":"https://example.com/new","alias":"version"}`},
		{"application/x-www-form-urlencoded", "url=https://example.com/new&alias=version"},
	} {
		req := httptest.NewRequest(http.MethodPost, "/create", strings.NewReader(tc.body))
		req.Header.Set("Content-Type", tc.contentType)
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, req)
		var got map[string]string
		if err := json.Unmarshal(w.Body.Bytes(), &got); err != nil {
			t.Fatal(err)
		}
		if w.Code != http.StatusBadRequest || got["error"] != `Alias "version" is reserved` {
			t.Fatalf("unexpected create response: %d %s", w.Code, w.Body)
		}
	}
	if got, ok := store.Get("version"); !ok || got != legacyURL {
		t.Fatalf("legacy alias changed to %q (exists: %t)", got, ok)
	}
}

func TestOtherAliasStillRedirects(t *testing.T) {
	oldStore := urlStore
	urlStore = NewInMemoryStore()
	t.Cleanup(func() { urlStore = oldStore })
	mux := newMux()
	const target = "https://example.com"

	req := httptest.NewRequest(http.MethodPost, "/create", strings.NewReader(`{"url":"`+target+`","alias":"version-notes"}`))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("unexpected create response: %d %s", w.Code, w.Body)
	}

	w = httptest.NewRecorder()
	mux.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/version-notes", nil))
	if w.Code != http.StatusMovedPermanently || w.Header().Get("Location") != target {
		t.Fatalf("unexpected redirect: %d %v", w.Code, w.Header())
	}
}
