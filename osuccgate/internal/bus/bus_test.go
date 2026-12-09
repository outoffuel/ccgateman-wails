package bus

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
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
