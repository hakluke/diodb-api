package main

import (
	"io"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
)

func TestServeDataPreservesPercentSigns(t *testing.T) {
	payload := `{"url":"https://example.com/foo%2Fbar","note":"100% coverage"}`
	cache.Store(payload)

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	rec := httptest.NewRecorder()
	serveData(rec, req)

	res := rec.Result()
	defer res.Body.Close()

	if res.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want %d", res.StatusCode, http.StatusOK)
	}
	if got := res.Header.Get("Content-Type"); got != "application/json" {
		t.Fatalf("Content-Type = %q, want application/json", got)
	}

	body, err := io.ReadAll(res.Body)
	if err != nil {
		t.Fatal(err)
	}
	if string(body) != payload {
		t.Fatalf("body = %q, want %q", body, payload)
	}
}

func TestCacheConcurrentReadWrite(t *testing.T) {
	cache.Store(`{"ok":true}`)

	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func(n int) {
			defer wg.Done()
			payload := `{"worker":` + string(rune('0'+n%10)) + `}`
			for j := 0; j < 500; j++ {
				cache.Store(payload)
			}
		}(i)
	}
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < 500; j++ {
				req := httptest.NewRequest(http.MethodGet, "/", nil)
				rec := httptest.NewRecorder()
				serveData(rec, req)
				if rec.Body.Len() == 0 {
					t.Error("served empty cache during concurrent update")
					return
				}
			}
		}()
	}
	wg.Wait()
}
