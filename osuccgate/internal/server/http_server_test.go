package server

import (
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestHTTPServer_AutoRetryAfterPortReleased(t *testing.T) {
	// 1. 先にランダム空きポートを全インターフェースで占有して「旧プロセスがポートを掴んでいる状態」を再現
	blocker, err := net.Listen("tcp", ":0")
	if err != nil {
		t.Fatalf("failed to open blocker listener: %v", err)
	}
	port := blocker.Addr().(*net.TCPAddr).Port

	srv := NewHTTPServer(nil, nil, port, "8202", nil, nil, "test-v1")
	srv.Start()
	defer srv.Stop()

	// 少し待って最初の Listen 失敗を確認してからブロッカーを解放
	time.Sleep(150 * time.Millisecond)
	_ = blocker.Close()

	// 自動リトライで起動し /api/health が 200 を返すことを確認
	url := fmt.Sprintf("http://127.0.0.1:%d/api/health", port)
	client := &http.Client{Timeout: 2 * time.Second}
	deadline := time.Now().Add(5 * time.Second)
	var lastErr error
	for time.Now().Before(deadline) {
		resp, err := client.Get(url)
		if err == nil {
			defer resp.Body.Close()
			if resp.StatusCode == http.StatusOK {
				var body map[string]interface{}
				if decErr := json.NewDecoder(resp.Body).Decode(&body); decErr != nil {
					t.Fatalf("failed to decode health response: %v", decErr)
				}
				if body["status"] != "ok" || body["version"] != "test-v1" {
					t.Fatalf("unexpected health body: %+v", body)
				}
				return
			}
			lastErr = fmt.Errorf("unexpected status %d", resp.StatusCode)
		} else {
			lastErr = err
		}
		time.Sleep(200 * time.Millisecond)
	}
	t.Fatalf("HTTP server did not recover after port release: %v", lastErr)
}

func TestHTTPServer_RecoverMiddleware(t *testing.T) {
	srv := NewHTTPServer(nil, nil, 0, "8202", nil, nil, "test-v1")
	h := srv.withRecover(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		panic("simulated handler panic")
	}))

	req := httptest.NewRequest(http.MethodGet, "/api/health", nil)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("expected status 500 after panic recovery, got %d", rec.Code)
	}
}
