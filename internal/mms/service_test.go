package mms

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"sync/atomic"
	"testing"
)

// retrieveConf is a minimal m-retrieve-conf with one text/plain body.
var retrieveConf = append([]byte{0x8C, 0x84, 0x84, 0x83}, []byte("hello mms")...)

func testService(t *testing.T) *Service {
	t.Helper()
	svc := NewService(t.TempDir())
	svc.NewTransport = func(string) http.RoundTripper { return http.DefaultTransport }
	return svc
}

func TestGetFetchesOnceAndCaches(t *testing.T) {
	var hits atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		if r.Method != http.MethodGet || r.Header.Get("User-Agent") == "" {
			t.Errorf("unexpected request %s ua=%q", r.Method, r.Header.Get("User-Agent"))
		}
		w.Header().Set("Content-Type", "application/vnd.wap.mms-message")
		_, _ = w.Write(retrieveConf)
	}))
	svc := testService(t)

	msg, err := svc.Get(context.Background(), 7, srv.URL+"/mms/abc", "wwan0")
	if err != nil {
		t.Fatalf("Get: %v", err)
	}
	if len(msg.Parts) != 1 || msg.Parts[0].Text() != "hello mms" {
		t.Fatalf("parts = %+v", msg.Parts)
	}
	srv.Close()

	again, err := svc.Get(context.Background(), 7, srv.URL+"/mms/abc", "wwan0")
	if err != nil {
		t.Fatalf("cached Get: %v", err)
	}
	if again.Parts[0].Text() != "hello mms" || hits.Load() != 1 {
		t.Fatalf("cache miss: hits=%d", hits.Load())
	}
	info, err := os.Stat(svc.path(7))
	if err != nil || info.Mode().Perm() != 0o600 {
		t.Fatalf("cache file = %v, %v", info, err)
	}
	if err := svc.Remove(7); err != nil {
		t.Fatalf("Remove: %v", err)
	}
	if _, err := os.Stat(svc.path(7)); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("cache file not removed: %v", err)
	}
}

func TestGetRejectsNonRetrieveConfWithoutCaching(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte{0x8C, 0x82}) // m-notification-ind
	}))
	defer srv.Close()
	svc := testService(t)
	if _, err := svc.Get(context.Background(), 1, srv.URL+"/mms", ""); !errors.Is(err, ErrNotRetrieveConf) {
		t.Fatalf("err = %v, want ErrNotRetrieveConf", err)
	}
	if _, err := os.Stat(svc.path(1)); !errors.Is(err, os.ErrNotExist) {
		t.Fatal("invalid body must not be cached")
	}
}

func TestGetReportsHTTPErrors(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		http.Error(w, "gone", http.StatusNotFound)
	}))
	defer srv.Close()
	if _, err := testService(t).Get(context.Background(), 2, srv.URL+"/mms", ""); err == nil {
		t.Fatal("HTTP 404 must fail")
	}
}

func TestGetRejectsOversizedBody(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write(make([]byte, 64))
	}))
	defer srv.Close()
	svc := testService(t)
	svc.MaxBytes = 16
	if _, err := svc.Get(context.Background(), 3, srv.URL+"/mms", ""); err == nil {
		t.Fatal("oversized body must fail")
	}
}

func TestGetRejectsNonHTTPLocation(t *testing.T) {
	if _, err := testService(t).Get(context.Background(), 4, "file:///etc/passwd", ""); err == nil {
		t.Fatal("non-http content location must fail")
	}
}
