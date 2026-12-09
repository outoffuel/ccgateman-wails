package bus

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestDiscoverAcademicCalendarPDFURL(t *testing.T) {
	sampleHTML := `
	<ul>
		<li><a href="https://www.osaka-sandai.ac.jp/campuslife/wp-content/uploads/sites/14/2025/11/kmk_gakunenreki_2026in.pdf">2026年度学年暦(大学院)</a></li>
		<li><a href="https://www.osaka-sandai.ac.jp/campuslife/wp-content/uploads/sites/14/2025/11/kmk_gakunenreki_2026.pdf">2026年度学年暦(大学)</a></li>
		<li><a href="https://www.osaka-sandai.ac.jp/campuslife/wp-content/uploads/sites/14/2026/09/kmk_gakunenreki_2027.pdf">2027年度学年暦(大学)</a></li>
		<li><a href="https://www.osaka-sandai.ac.jp/campuslife/wp-content/uploads/sites/14/2026/10/kmk_gakunenreki_2027in.pdf">2027年度学年暦(大学院)</a></li>
	</ul>`

	url2026, err := DiscoverAcademicCalendarPDFURL(sampleHTML, OfficialAcademicCalendarIndexURL, 2026)
	if err != nil {
		t.Fatalf("FY2026 discovery failed: %v", err)
	}
	if !strings.HasSuffix(url2026, "kmk_gakunenreki_2026.pdf") {
		t.Fatalf("expected 2026 undergrad PDF, got %s", url2026)
	}

	url2027, err := DiscoverAcademicCalendarPDFURL(sampleHTML, OfficialAcademicCalendarIndexURL, 2027)
	if err != nil {
		t.Fatalf("FY2027 discovery failed: %v", err)
	}
	if !strings.HasSuffix(url2027, "kmk_gakunenreki_2027.pdf") {
		t.Fatalf("expected 2027 undergrad PDF, got %s", url2027)
	}
}

func TestDiscoverBusAnnualCalendarPDFURL(t *testing.T) {
	sampleHTML := `
	<a href="https://www.osaka-sandai.ac.jp/campusmap/wp-content/uploads/sites/15/2026/04/生駒_2026カレンダー.pdf">生駒</a>
	<a href="https://www.osaka-sandai.ac.jp/campusmap/wp-content/uploads/sites/15/2026/03/住道_2026年度カレンダー.pdf">住道</a>`

	got, err := DiscoverBusAnnualCalendarPDFURL(sampleHTML, OfficialBusPageURL)
	if err != nil {
		t.Fatalf("Suminodo PDF discovery failed: %v", err)
	}
	if !strings.Contains(got, "%E4%BD%8F%E9%81%93") && !strings.Contains(got, "住道") {
		t.Fatalf("expected Suminodo PDF URL, got %s", got)
	}
	if strings.Contains(got, "生駒") || strings.Contains(got, "%E7%94%9F%E9%A7%92") {
		t.Fatalf("must not pick Ikoma PDF URL: %s", got)
	}
}

func TestResolveBusScheduleRules(t *testing.T) {
	tt := DefaultTimetable()
	// テスト用フィクスチャとして公式HTML由来の1-B特別ダイヤ期間を設定（本番コードへのハードコードではない）
	tt.WeekdaySpecial.DateRanges = []DateRange{
		{StartMonth: 4, StartDay: 2, EndMonth: 5, EndDay: 1},
		{StartMonth: 9, StartDay: 24, EndMonth: 10, EndDay: 2},
	}

	academic := &AcademicCalendarData{
		FiscalYear:  2026,
		SummerStart: "2026-08-07",
		SummerEnd:   "2026-09-20",
		WinterStart: "2026-12-29",
		WinterEnd:   "2027-01-06",
		SpringStart: "2027-01-31",
		SpringEnd:   "2027-03-31",
		Days: map[string]AcademicDayInfo{
			// 通常授業（平日1-B特別期間内）
			"2026-04-13": {Date: "2026-04-13", Weekday: "月", ClassMarker: "1", IsClassDay: true},
			// 通常授業（平日1-A）
			"2026-06-10": {Date: "2026-06-10", Weekday: "水", ClassMarker: "9", IsClassDay: true},
			// 通常授業（土曜日）
			"2026-06-13": {Date: "2026-06-13", Weekday: "土", ClassMarker: "9", IsClassDay: true},
			// 祝日だが通常授業あり（水曜・昭和の日）
			"2026-04-29": {Date: "2026-04-29", Weekday: "水", ClassMarker: "3", Events: []string{"通常授業／昭和の日"}, IsClassDay: true},
			// 祝日だが通常授業あり（火曜・文化の日）
			"2026-11-03": {Date: "2026-11-03", Weekday: "火", ClassMarker: "6", Events: []string{"通常授業／文化の日"}, IsClassDay: true},
			// 休日（みどりの日・非授業）
			"2026-05-04": {Date: "2026-05-04", Weekday: "月", Events: []string{"みどりの日"}, IsHoliday: true},
			// 休講日（大学祭準備）
			"2026-10-30": {Date: "2026-10-30", Weekday: "金", Events: []string{"大学祭準備(休講)"}, IsCancelled: true},
			// 定期試験期間（木曜・土曜）
			"2026-07-30": {Date: "2026-07-30", Weekday: "木", ClassMarker: "試", Events: []string{"前期試験"}, IsExamDay: true},
			"2026-08-01": {Date: "2026-08-01", Weekday: "土", ClassMarker: "試", IsExamDay: true},
			// 夏期休業期間（平日・土曜・祝日）
			"2026-08-07": {Date: "2026-08-07", Weekday: "金", Events: []string{"夏期休業開始"}, IsSummerBreak: true},
			"2026-08-08": {Date: "2026-08-08", Weekday: "土", IsSummerBreak: true},
			"2026-08-11": {Date: "2026-08-11", Weekday: "火", Events: []string{"山の日"}, IsHoliday: true, IsSummerBreak: true},
			// 冬期休業期間（平日・元日）
			"2026-12-29": {Date: "2026-12-29", Weekday: "火", Events: []string{"冬期休業開始"}, IsWinterBreak: true},
			"2027-01-01": {Date: "2027-01-01", Weekday: "金", Events: []string{"元日"}, IsHoliday: true, IsWinterBreak: true},
			// 振替授業日（木曜に土曜の授業実施 → 実際の曜日「木曜＝平日ダイヤ」を適用）
			"2027-01-07": {Date: "2027-01-07", Weekday: "木", ClassMarker: "土 14", Events: []string{"土曜日の授業実施"}, IsClassDay: true, IsMakeupClass: true},
			// 春期休業期間（平日・土曜）
			"2027-02-10": {Date: "2027-02-10", Weekday: "水", IsSpringBreak: true},
			"2027-02-11": {Date: "2027-02-11", Weekday: "木", Events: []string{"建国記念の日"}, IsHoliday: true, IsSpringBreak: true},
			// 行事のみの日（学年暦だけでは運行判断不可）
			"2026-04-02": {Date: "2026-04-02", Weekday: "木", Events: []string{"新入生各種ガイダンス"}},
		},
	}

	jst := jstLocation
	makeJST := func(y, m, d, hh, mm int) time.Time {
		return time.Date(y, time.Month(m), d, hh, mm, 0, 0, jst)
	}

	// 1. 学年暦のみ（バス年間カレンダー未取得）でのルール検証
	casesAcademicOnly := []struct {
		name       string
		when       time.Time
		wantStatus string
		wantKey    string
	}{
		{"平日通常授業(1-B期間)", makeJST(2026, 4, 13, 10, 0), ScheduleStatusOperating, "weekday_special"},
		{"平日通常授業(1-A)", makeJST(2026, 6, 10, 10, 0), ScheduleStatusOperating, "weekday"},
		{"土曜通常授業", makeJST(2026, 6, 13, 10, 0), ScheduleStatusOperating, "saturday"},
		{"祝日通常授業(昭和の日・水)", makeJST(2026, 4, 29, 10, 0), ScheduleStatusOperating, "weekday_special"},
		{"祝日通常授業(文化の日・火)", makeJST(2026, 11, 3, 10, 0), ScheduleStatusOperating, "weekday"},
		{"休日(みどりの日)は非表示", makeJST(2026, 5, 4, 10, 0), ScheduleStatusNoService, ""},
		{"休講日(大学祭準備)は非表示", makeJST(2026, 10, 30, 10, 0), ScheduleStatusNoService, ""},
		{"定期試験期間(木)は平日ダイヤ", makeJST(2026, 7, 30, 10, 0), ScheduleStatusOperating, "weekday"},
		{"定期試験期間(土)は土曜ダイヤ", makeJST(2026, 8, 1, 10, 0), ScheduleStatusOperating, "saturday"},
		{"振替授業日(木に土曜授業)は実曜日=平日ダイヤ", makeJST(2027, 1, 7, 10, 0), ScheduleStatusOperating, "weekday"},
		{"夏期休業期間(金)は夏期ダイヤ", makeJST(2026, 8, 7, 10, 0), ScheduleStatusOperating, "summer"},
		{"夏期休業中の祝日(山の日)は非表示", makeJST(2026, 8, 11, 10, 0), ScheduleStatusNoService, ""},
		{"冬期休業(火)を夏期ダイヤにせず未確認", makeJST(2026, 12, 29, 10, 0), ScheduleStatusUnknown, ""},
		{"冬期休業中の元日は非表示", makeJST(2027, 1, 1, 10, 0), ScheduleStatusNoService, ""},
		{"春期休業(水)を夏期ダイヤにせず未確認", makeJST(2027, 2, 10, 10, 0), ScheduleStatusUnknown, ""},
		{"春期休業中の祝日は非表示", makeJST(2027, 2, 11, 10, 0), ScheduleStatusNoService, ""},
		{"学年暦のみで判断できない行事日は未確認", makeJST(2026, 4, 2, 10, 0), ScheduleStatusUnknown, ""},
		{"学年暦に対象外の日付は推測せず未確認", makeJST(2099, 5, 1, 10, 0), ScheduleStatusUnknown, ""},
	}

	for _, tc := range casesAcademicOnly {
		t.Run("AcademicOnly/"+tc.name, func(t *testing.T) {
			got := ResolveBusSchedule(tc.when, tt, academic, nil)
			if got.Status != tc.wantStatus || got.ScheduleKey != tc.wantKey {
				t.Fatalf("got (status=%s, key=%s, label=%s), want (status=%s, key=%s)",
					got.Status, got.ScheduleKey, got.ScheduleLabel, tc.wantStatus, tc.wantKey)
			}
			if tc.wantStatus != ScheduleStatusOperating && len(got.Departures) != 0 {
				t.Fatalf("expected 0 departures when status=%s, got %d", got.Status, len(got.Departures))
			}
			if tc.wantStatus == ScheduleStatusUnknown && got.ScheduleLabel != "運行ダイヤ未確認" {
				t.Fatalf("expected label 運行ダイヤ未確認, got %q", got.ScheduleLabel)
			}
			if strings.Contains(got.ScheduleLabel, "無料") || strings.Contains(got.Reason, "無料") || strings.Contains(got.Reason, "運賃") {
				t.Fatalf("must never expose free-ride/fare info: label=%q reason=%q", got.ScheduleLabel, got.Reason)
			}
		})
	}

	// 2. バス公式年間カレンダー連携（補完 + 相違時の公式バス優先 + 無料乗車無視）
	busCal := &BusAnnualCalendarData{
		FiscalYear: 2026,
		Days: map[string]BusCalendarDayType{
			"2026-04-02": BusCalFreeRide,  // ガイダンス日（黄色・無料乗車）→ 運賃無視・実曜日木=平日特別ダイヤ
			"2026-08-08": BusCalSuspended, // 夏期休業中土曜だが公式バスカレンダーは運休（相違→バス公式優先）
			"2026-10-30": BusCalWeekday,   // 学年暦は休講日だが公式バスカレンダーは平日運行（相違→バス公式優先）
			"2026-11-01": BusCalFreeRide,  // 日曜大学祭（黄色）→ 日曜ダイヤ表が無いため推測せず未確認
			"2026-12-29": BusCalSuspended, // 冬期休業中 → バス公式カレンダーにより運休確定
			"2027-02-10": BusCalWeekday,   // 春期休業中 → バス公式カレンダーにより平日ダイヤ確定（夏期ではない！）
		},
	}

	casesWithBusCal := []struct {
		name       string
		when       time.Time
		wantStatus string
		wantKey    string
		wantSource string
	}{
		{"ガイダンス日(無料乗車色)は運賃無視で平日特別ダイヤ", makeJST(2026, 4, 2, 10, 0), ScheduleStatusOperating, "weekday_special", "bus_calendar"},
		{"夏期休業土曜でも公式バス運休を優先", makeJST(2026, 8, 8, 10, 0), ScheduleStatusNoService, "", "bus_calendar"},
		{"休講日でも公式バス平日運行を優先", makeJST(2026, 10, 30, 10, 0), ScheduleStatusOperating, "weekday", "bus_calendar"},
		{"日曜臨時運行は時刻表推測せず未確認", makeJST(2026, 11, 1, 10, 0), ScheduleStatusUnknown, "", "unknown"},
		{"冬期休業は公式バスカレンダーで運休確定", makeJST(2026, 12, 29, 10, 0), ScheduleStatusNoService, "", "bus_calendar"},
		{"春期休業は公式バスカレンダーで平日ダイヤ確定", makeJST(2027, 2, 10, 10, 0), ScheduleStatusOperating, "weekday", "bus_calendar"},
	}

	for _, tc := range casesWithBusCal {
		t.Run("WithBusCal/"+tc.name, func(t *testing.T) {
			got := ResolveBusSchedule(tc.when, tt, academic, busCal)
			if got.Status != tc.wantStatus || got.ScheduleKey != tc.wantKey || got.DecisionSource != tc.wantSource {
				t.Fatalf("got (status=%s, key=%s, src=%s, label=%s), want (status=%s, key=%s, src=%s)",
					got.Status, got.ScheduleKey, got.DecisionSource, got.ScheduleLabel, tc.wantStatus, tc.wantKey, tc.wantSource)
			}
			if strings.Contains(got.ScheduleLabel, "無料") || strings.Contains(got.Reason, "無料") || strings.Contains(got.Reason, "運賃") {
				t.Fatalf("must never expose free-ride/fare info: label=%q reason=%q", got.ScheduleLabel, got.Reason)
			}
		})
	}

	// 3. JST基準のタイムゾーン境界テスト（UTC金曜 15:30 = JST土曜 00:30 → 土曜ダイヤ）
	utcFridayLate := time.Date(2026, 6, 12, 15, 30, 0, 0, time.UTC)
	gotJST := ResolveBusSchedule(utcFridayLate, tt, academic, nil)
	if gotJST.Date != "2026-06-13" || gotJST.Weekday != "土" || gotJST.ScheduleKey != "saturday" {
		t.Fatalf("expected JST 2026-06-13 (土) saturday, got date=%s wd=%s key=%s", gotJST.Date, gotJST.Weekday, gotJST.ScheduleKey)
	}
}

func TestAcademicCalendarFallbackOnFetchFailure(t *testing.T) {
	tmpDir := t.TempDir()
	cachePath := filepath.Join(tmpDir, "academic_calendar_cache.json")

	// 事前に正常キャッシュを保存
	seed := &AcademicCalendarData{
		FiscalYear:  2026,
		SourceURL:   "https://example.invalid/kmk_gakunenreki_2026.pdf",
		FetchedAt:   "2026-04-01T00:00:00+09:00",
		SourceMode:  "official",
		SummerStart: "2026-08-07",
		SummerEnd:   "2026-09-20",
		Days:        make(map[string]AcademicDayInfo),
	}
	baseDate := time.Date(2026, 4, 1, 0, 0, 0, 0, jstLocation)
	for i := 0; i < 365; i++ {
		d := baseDate.AddDate(0, 0, i).Format("2006-01-02")
		seed.Days[d] = AcademicDayInfo{Date: d, IsClassDay: true}
	}

	svc := NewAcademicCalendarService(cachePath)
	if err := svc.saveCache(seed); err != nil {
		t.Fatalf("saveCache failed: %v", err)
	}

	// キャッシュ復元後、HTTP取得が500エラーで失敗しても最新正常キャッシュを維持することを確認
	failSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "service unavailable", http.StatusServiceUnavailable)
	}))
	defer failSrv.Close()

	svc2 := NewAcademicCalendarService(cachePath)
	svc2.indexURL = failSrv.URL
	if svc2.GetCalendar().SourceMode != "cache" || len(svc2.GetCalendar().Days) != 365 {
		t.Fatalf("expected 365-day cached academic calendar, got mode=%s days=%d",
			svc2.GetCalendar().SourceMode, len(svc2.GetCalendar().Days))
	}

	got, err := svc2.RefreshNow(context.Background())
	if err == nil {
		t.Fatal("expected refresh error from failing server")
	}
	if len(got.Days) != 365 || got.FiscalYear != 2026 || got.LastError == "" {
		t.Fatalf("expected existing valid cache preserved with LastError recorded, got days=%d fy=%d err=%q",
			len(got.Days), got.FiscalYear, got.LastError)
	}
}

func TestParseRealOfficial2026PDFsIfPresent(t *testing.T) {
	scratchDir := `C:\Users\iamto\.gemini\antigravity\brain\dd127cae-a10e-46e5-91b9-1e275b117c7f\scratch`
	acadPath := filepath.Join(scratchDir, "gakunenreki_2026.pdf")
	busCalPath := filepath.Join(scratchDir, "suminodo_cal_2026.pdf")

	acadBytes, err1 := os.ReadFile(acadPath)
	busCalBytes, err2 := os.ReadFile(busCalPath)
	if err1 != nil || err2 != nil {
		t.Skip("official 2026 reference PDFs not present in local scratch directory")
	}

	acad, err := ParseAcademicCalendarPDF(acadBytes)
	if err != nil {
		t.Fatalf("ParseAcademicCalendarPDF failed: %v", err)
	}
	if acad.FiscalYear != 2026 {
		t.Fatalf("expected FiscalYear 2026, got %d", acad.FiscalYear)
	}
	if len(acad.Days) != 365 {
		t.Fatalf("expected 365 days in FY2026 academic calendar, got %d", len(acad.Days))
	}
	if acad.SummerStart != "2026-08-07" || acad.SummerEnd != "2026-09-20" {
		t.Fatalf("unexpected summer break: %s..%s", acad.SummerStart, acad.SummerEnd)
	}
	if acad.WinterStart != "2026-12-29" || acad.WinterEnd != "2027-01-06" {
		t.Fatalf("unexpected winter break: %s..%s", acad.WinterStart, acad.WinterEnd)
	}
	if acad.SpringStart != "2027-01-31" || acad.SpringEnd != "2027-03-31" {
		t.Fatalf("unexpected spring break: %s..%s", acad.SpringStart, acad.SpringEnd)
	}

	// 学年暦の重要日付フラグ検証
	if !acad.Days["2026-04-29"].IsClassDay || acad.Days["2026-04-29"].IsHoliday {
		t.Fatalf("2026-04-29 (通常授業／昭和の日) should be IsClassDay=true, IsHoliday=false: %+v", acad.Days["2026-04-29"])
	}
	if !acad.Days["2026-05-04"].IsHoliday || acad.Days["2026-05-04"].IsClassDay {
		t.Fatalf("2026-05-04 (みどりの日) should be IsHoliday=true: %+v", acad.Days["2026-05-04"])
	}
	if !acad.Days["2026-07-30"].IsExamDay || !acad.Days["2026-08-01"].IsExamDay {
		t.Fatalf("2026-07-30 and 08-01 should be IsExamDay=true")
	}
	if !acad.Days["2026-10-30"].IsCancelled {
		t.Fatalf("2026-10-30 (大学祭準備(休講)) should be IsCancelled=true: %+v", acad.Days["2026-10-30"])
	}
	if !acad.Days["2027-01-07"].IsMakeupClass || !acad.Days["2027-01-07"].IsClassDay {
		t.Fatalf("2027-01-07 (土曜日の授業実施) should be IsMakeupClass=true, IsClassDay=true: %+v", acad.Days["2027-01-07"])
	}
	if !acad.Days["2027-01-16"].IsCancelled {
		t.Fatalf("2027-01-16 (共通テスト休講) should be IsCancelled=true: %+v", acad.Days["2027-01-16"])
	}
	if !acad.Days["2027-01-23"].IsExamDay {
		t.Fatalf("2027-01-23 (後期試験・土) should be IsExamDay=true: %+v", acad.Days["2027-01-23"])
	}

	busCal, err := ParseBusAnnualCalendarPDF(busCalBytes)
	if err != nil {
		t.Fatalf("ParseBusAnnualCalendarPDF failed: %v", err)
	}
	if busCal.FiscalYear != 2026 {
		t.Fatalf("expected bus calendar FiscalYear 2026, got %d", busCal.FiscalYear)
	}
	if len(busCal.Days) != 365 {
		t.Fatalf("expected 365 days in FY2026 bus annual calendar, got %d", len(busCal.Days))
	}

	// 公式バス年間カレンダーの代表日付検証
	busChecks := map[string]BusCalendarDayType{
		"2026-04-01": BusCalFreeRide,
		"2026-04-04": BusCalSaturday,
		"2026-04-05": BusCalSuspended,
		"2026-04-29": BusCalWeekday,
		"2026-05-04": BusCalSuspended,
		"2026-08-07": BusCalSummer,
		"2026-08-08": BusCalSuspended,
		"2026-08-10": BusCalSummer,
		"2026-08-11": BusCalSuspended,
		"2026-08-13": BusCalSuspended,
		"2026-09-19": BusCalFreeRide,
		"2026-10-30": BusCalWeekday,
		"2026-10-31": BusCalFreeRide,
		"2026-11-01": BusCalFreeRide,
		"2026-11-03": BusCalWeekday,
		"2026-12-29": BusCalSuspended,
		"2027-01-06": BusCalSuspended,
		"2027-01-07": BusCalWeekday,
		"2027-01-16": BusCalSaturday,
		"2027-02-11": BusCalSuspended,
		"2027-03-19": BusCalFreeRide,
		"2027-03-21": BusCalSuspended,
		"2027-03-22": BusCalSuspended,
	}
	for dt, want := range busChecks {
		if got := busCal.Days[dt]; got != want {
			t.Errorf("busCal[%s] = %q, want %q", dt, got, want)
		}
	}

	// 統合判定の代表日検証
	tt := DefaultTimetable()
	resMakeup := ResolveBusSchedule(time.Date(2027, 1, 7, 10, 0, 0, 0, jstLocation), tt, acad, busCal)
	if resMakeup.Status != ScheduleStatusOperating || resMakeup.ScheduleKey != "weekday" {
		t.Fatalf("2027-01-07 should resolve to weekday, got %+v", resMakeup)
	}
	resSummer := ResolveBusSchedule(time.Date(2026, 8, 18, 10, 0, 0, 0, jstLocation), tt, acad, busCal)
	if resSummer.Status != ScheduleStatusOperating || resSummer.ScheduleKey != "summer" {
		t.Fatalf("2026-08-18 should resolve to summer, got %+v", resSummer)
	}
	resSpring := ResolveBusSchedule(time.Date(2027, 2, 15, 10, 0, 0, 0, jstLocation), tt, acad, busCal)
	if resSpring.ScheduleKey == "summer" {
		t.Fatalf("2027-02-15 (spring break) must NEVER be summer, got %+v", resSpring)
	}
}
