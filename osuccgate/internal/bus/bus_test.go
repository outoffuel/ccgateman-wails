package bus

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"sync/atomic"
	"testing"
	"time"
)

const sampleOfficialHTML = `
<html><body>
<table class="timetable_suminodo">
  <h3 class="third-title">1-A.平日（月〜金）</h3>
  <tbody>
    <tr><th>時</th><th>大学発</th><th>JR住道駅発</th></tr>
    <tr><th>7</th><td>30 45 55</td><td>10 25</td></tr>
    <tr><th>8</th><td>00 17 32 42</td><td>00 15</td></tr>
    <tr><th>21</th><td>00 50</td><td>20</td></tr>
  </tbody>
</table>
<table class="timetable_suminodo">
  <h3 class="third-title">1-B.平日特別ダイヤ（4/2〜5/1 および 9/24〜10/2）</h3>
  <tbody>
    <tr><th>時</th><th>大学発</th><th>JR住道駅発</th></tr>
    <tr><th>12</th><td>30 45</td><td>00 10</td></tr>
    <tr><th>14</th><td>10 30 35 40</td><td>00 10</td></tr>
  </tbody>
</table>
<table class="timetable_suminodo">
  <h3 class="third-title">2.土曜日</h3>
  <tbody>
    <tr><th>時</th><th>大学発</th><th>JR住道駅発</th></tr>
    <tr><th>8</th><td>05 32</td><td>15 30</td></tr>
    <tr><th>9</th><td>05 40 50</td><td>00 30</td></tr>
    <tr><th>20</th><td>10</td><td></td></tr>
  </tbody>
</table>
<table class="timetable_suminodo">
  <h3 class="third-title">3.夏期限定ダイヤ</h3>
  <tbody>
    <tr><th>時</th><th>大学発</th><th>JR住道駅発</th></tr>
    <tr><th>8</th><td>20 50</td><td>15 50</td></tr>
    <tr><th>17</th><td>00 40</td><td></td></tr>
  </tbody>
</table>
</body></html>
`

func TestParseOfficialHTML_AndCachePersistence(t *testing.T) {
	parsed, err := ParseOfficialHTML(sampleOfficialHTML)
	if err != nil {
		t.Fatalf("ParseOfficialHTML failed: %v", err)
	}
	if len(parsed.Weekday.Departures) != 9 {
		t.Fatalf("weekday count=%d, want 9", len(parsed.Weekday.Departures))
	}
	if parsed.Weekday.Departures[0] != (DepartureTime{7, 30}) || parsed.Weekday.Departures[8] != (DepartureTime{21, 50}) {
		t.Fatalf("unexpected weekday bounds: %+v", parsed.Weekday.Departures)
	}
	if len(parsed.WeekdaySpecial.DateRanges) != 2 {
		t.Fatalf("expected 2 date ranges on 1-B, got %+v", parsed.WeekdaySpecial.DateRanges)
	}
	if len(parsed.Saturday.Departures) != 6 {
		t.Fatalf("saturday count=%d, want 6", len(parsed.Saturday.Departures))
	}
	if len(parsed.Summer.Departures) != 4 {
		t.Fatalf("summer count=%d, want 4", len(parsed.Summer.Departures))
	}

	// モックHTTPサーバ経由で同期→キャッシュ保存→再起動読み込み＆異常HTML時の保護を検証
	broken := false
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if broken {
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte("<html><body>maintenance</body></html>"))
			return
		}
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(sampleOfficialHTML))
	}))
	defer ts.Close()

	cacheFile := filepath.Join(t.TempDir(), "bus_timetable_cache.json")
	svc := NewService(cacheFile)
	svc.sourceURL = ts.URL

	got, err := svc.RefreshNow(context.Background())
	if err != nil {
		t.Fatalf("RefreshNow failed: %v", err)
	}
	if got.SourceMode != "official" || len(got.Weekday.Departures) != 9 {
		t.Fatalf("unexpected synced data: %+v", got)
	}
	if _, statErr := os.Stat(cacheFile); statErr != nil {
		t.Fatalf("cache file was not written: %v", statErr)
	}

	// 公式サイトがメンテナンスHTMLを返しても既存の正常データが壊されないこと
	broken = true
	if _, err := svc.RefreshNow(context.Background()); err == nil {
		t.Fatalf("expected error on broken maintenance HTML")
	}
	preserved := svc.GetTimetable()
	if len(preserved.Weekday.Departures) != 9 {
		t.Fatalf("broken sync overwrote valid timetable: %+v", preserved)
	}

	// 再起動時にキャッシュから復元されること
	svc2 := NewService(cacheFile)
	loaded := svc2.GetTimetable()
	if loaded.SourceMode != "cache" || len(loaded.Weekday.Departures) != 9 {
		t.Fatalf("expected cache restore, got mode=%s weekday=%d", loaded.SourceMode, len(loaded.Weekday.Departures))
	}
}

func TestService_TTLSkipNoImmediateRetryJitterAndManualCooldown(t *testing.T) {
	var hits int32
	failMode := false
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(&hits, 1)
		if failMode {
			w.WriteHeader(http.StatusServiceUnavailable)
			return
		}
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(sampleOfficialHTML))
	}))
	defer ts.Close()

	cacheFile := filepath.Join(t.TempDir(), "bus_timetable_cache.json")

	// 1. まず正常キャッシュを作成
	seedSvc := NewService(cacheFile)
	seedSvc.sourceURL = ts.URL
	if _, err := seedSvc.RefreshNow(context.Background()); err != nil {
		t.Fatalf("seed RefreshNow failed: %v", err)
	}
	if atomic.LoadInt32(&hits) != 1 {
		t.Fatalf("expected 1 hit after seed, got %d", hits)
	}

	// 1. TTL (24h) 内のキャッシュがある状態で Start() しても起動時HTTP取得がスキップされること
	svcFresh := NewService(cacheFile)
	svcFresh.sourceURL = ts.URL
	svcFresh.syncEvery = 24 * time.Hour
	svcFresh.maxJitter = 30 * time.Minute
	wait := svcFresh.initialWaitDuration(time.Now())
	if wait <= 23*time.Hour {
		t.Fatalf("expected initialWaitDuration > 23h for fresh cache, got %v", wait)
	}
	svcFresh.Start()
	time.Sleep(120 * time.Millisecond)
	svcFresh.Stop()
	if atomic.LoadInt32(&hits) != 1 {
		t.Fatalf("expected startup fetch to be skipped when cache is fresh, got hits=%d", hits)
	}

	// 2. 失敗時は連続リトライせず1回で止まること
	failMode = true
	emptyCache := filepath.Join(t.TempDir(), "empty_cache.json")
	svcFail := NewService(emptyCache)
	svcFail.sourceURL = ts.URL
	svcFail.syncEvery = 24 * time.Hour
	svcFail.maxJitter = 0
	svcFail.Start()
	time.Sleep(200 * time.Millisecond)
	svcFail.Stop()
	if atomic.LoadInt32(&hits) != 2 {
		t.Fatalf("expected exactly 1 failed attempt without immediate retry (total hits=2), got %d", hits)
	}

	// 3. ジッターが [0, maxJitter) の範囲内に収まること
	for i := 0; i < 20; i++ {
		j := randomJitter(30 * time.Minute)
		if j < 0 || j >= 30*time.Minute {
			t.Fatalf("jitter out of range: %v", j)
		}
	}

	// 4. 手動更新クールダウン（連打防止）
	failMode = false
	svcManual := NewService(filepath.Join(t.TempDir(), "manual_cache.json"))
	svcManual.sourceURL = ts.URL
	svcManual.manualCooldown = 5 * time.Minute
	if _, err := svcManual.RefreshManual(context.Background()); err != nil {
		t.Fatalf("first RefreshManual failed: %v", err)
	}
	hitsBefore := atomic.LoadInt32(&hits)
	if _, err := svcManual.RefreshManual(context.Background()); !errors.Is(err, ErrRefreshCooldown) {
		t.Fatalf("expected ErrRefreshCooldown on immediate second manual refresh, got %v", err)
	}
	if atomic.LoadInt32(&hits) != hitsBefore {
		t.Fatalf("cooldown refresh should not hit server! hits before=%d after=%d", hitsBefore, atomic.LoadInt32(&hits))
	}
}
