package bus

import (
	"context"
	"fmt"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

// ScheduleStatus 運行ダイヤ判定ステータス
const (
	ScheduleStatusOperating = "operating"  // 運行あり（確定ダイヤで時刻表表示）
	ScheduleStatusNoService = "no_service" // 休講日・休日・運休日（時刻表非表示）
	ScheduleStatusUnknown   = "unknown"    // 判定不能（推測せず「運行ダイヤ未確認」を表示）
)

// ResolvedSchedule 特定日（JST）のバス運行ダイヤ判定結果
type ResolvedSchedule struct {
	Date           string          `json:"date"`           // YYYY-MM-DD (JST)
	Weekday        string          `json:"weekday"`        // 日〜土
	Status         string          `json:"status"`         // "operating" | "no_service" | "unknown"
	ScheduleKey    string          `json:"scheduleKey"`    // "weekday" | "weekday_special" | "saturday" | "summer" | ""
	ScheduleLabel  string          `json:"scheduleLabel"`  // 平日ダイヤ / 平日特別ダイヤ / 土曜ダイヤ / 夏期ダイヤ / 運休 / 運行ダイヤ未確認
	DecisionSource string          `json:"decisionSource"` // "bus_calendar" | "academic_calendar" | "unknown"
	Reason         string          `json:"reason"`
	Departures     []DepartureTime `json:"departures"`
}

// CalendarSyncStatus 学年暦・バス年間カレンダーそれぞれの同期ステータス要約（UI管理画面向け）
type CalendarSyncStatus struct {
	FiscalYear int    `json:"fiscalYear"`
	SourceURL  string `json:"sourceUrl"`
	FetchedAt  string `json:"fetchedAt"`
	SourceMode string `json:"sourceMode"` // "official" | "cache" | "unavailable"
	DayCount   int    `json:"dayCount"`
	LastError  string `json:"lastError,omitempty"`
}

// BusScheduleBundle フロントエンドへ配信する時刻表＋本日判定結果＋各データソース同期状態
type BusScheduleBundle struct {
	Timetable        *TimetableData     `json:"timetable"`
	Resolved         ResolvedSchedule   `json:"resolved"`
	AcademicCalendar CalendarSyncStatus `json:"academicCalendar"`
	BusCalendar      CalendarSyncStatus `json:"busCalendar"`
}

var jstWeekdayLabels = [7]string{"日", "月", "火", "水", "木", "金", "土"}

// ResolveBusSchedule 学年暦・公式バス年間カレンダー・公式時刻表から指定日時（JST）の運行ダイヤを判定する独立純粋関数
//
// 判定ルール:
//   - 日付・曜日はすべて日本標準時（JST）基準
//   - 月〜金は平日ダイヤ（1-B特別ダイヤ期間該当時は平日特別ダイヤ）、土曜は土曜ダイヤ
//   - 祝日でも通常授業日は実際の曜日、振替授業日・定期試験期間も実際の曜日を基準に判定
//   - 夏期休業期間は夏期ダイヤを適用（冬期・春期休業は夏期ダイヤとして扱わない）
//   - 学年暦から休講日または休日と確実に判定できる場合は時刻表を表示しない（no_service）
//   - 無料乗車日は考慮せず、運賃情報も一切出力しない
//   - 学年暦のみで判断できない日は公式バス年間カレンダーを参照
//   - 学年暦と公式バス年間カレンダーに相違がある場合はバスの公式情報を優先
//   - いずれでも確定できない場合は推測せず「運行ダイヤ未確認」（unknown）を返す
func ResolveBusSchedule(
	now time.Time,
	timetable *TimetableData,
	academic *AcademicCalendarData,
	busCal *BusAnnualCalendarData,
) ResolvedSchedule {
	jstNow := ToJST(now)
	dateKey := jstNow.Format("2006-01-02")
	wdLabel := jstWeekdayLabels[jstNow.Weekday()]

	// 1. 学年暦による独立判定
	academicRes := resolveFromAcademicCalendar(jstNow, dateKey, wdLabel, timetable, academic)

	// 2. 公式バス年間カレンダーによる独立判定
	busRes, busExplicitOperatingAmbiguous := resolveFromBusAnnualCalendar(jstNow, dateKey, wdLabel, timetable, busCal)

	// 3. バスの公式情報を優先しつつ、未取得・対象外日は学年暦で補完、判定不能時は推測しない
	if busRes.Status != ScheduleStatusUnknown {
		return busRes
	}
	// 公式バスカレンダー上で運行あり（例: 日曜の大学祭）だが該当曜日の公式時刻表が存在しない場合は、
	// 学年暦の「休日(運休)」で上書きせず、推測せずに「運行ダイヤ未確認」とする
	if busExplicitOperatingAmbiguous {
		return busRes
	}
	if academicRes.Status != ScheduleStatusUnknown {
		return academicRes
	}

	return ResolvedSchedule{
		Date:           dateKey,
		Weekday:        wdLabel,
		Status:         ScheduleStatusUnknown,
		ScheduleKey:    "",
		ScheduleLabel:  "運行ダイヤ未確認",
		DecisionSource: "unknown",
		Reason:         "学年暦およびバス公式年間カレンダーから運行ダイヤを確定できません",
		Departures:     []DepartureTime{},
	}
}

func resolveFromBusAnnualCalendar(
	jstNow time.Time,
	dateKey string,
	wdLabel string,
	timetable *TimetableData,
	busCal *BusAnnualCalendarData,
) (ResolvedSchedule, bool) {
	unknown := ResolvedSchedule{
		Date:           dateKey,
		Weekday:        wdLabel,
		Status:         ScheduleStatusUnknown,
		ScheduleLabel:  "運行ダイヤ未確認",
		DecisionSource: "unknown",
		Departures:     []DepartureTime{},
	}
	if busCal == nil || len(busCal.Days) == 0 {
		return unknown, false
	}
	dayType, ok := busCal.Days[dateKey]
	if !ok {
		return unknown, false
	}

	switch dayType {
	case BusCalSuspended:
		return ResolvedSchedule{
			Date:           dateKey,
			Weekday:        wdLabel,
			Status:         ScheduleStatusNoService,
			ScheduleKey:    "",
			ScheduleLabel:  "運休",
			DecisionSource: "bus_calendar",
			Reason:         "バス公式年間カレンダーにより運休",
			Departures:     []DepartureTime{},
		}, false

	case BusCalSummer:
		return buildOperatingSchedule(dateKey, wdLabel, "summer", "bus_calendar", "バス公式年間カレンダー（夏期ダイヤ）", timetable), false

	case BusCalSaturday:
		return buildOperatingSchedule(dateKey, wdLabel, "saturday", "bus_calendar", "バス公式年間カレンダー（土曜ダイヤ）", timetable), false

	case BusCalWeekday:
		key := selectWeekdayScheduleKey(jstNow, timetable)
		return buildOperatingSchedule(dateKey, wdLabel, key, "bus_calendar", "バス公式年間カレンダー（平日ダイヤ）", timetable), false

	case BusCalFreeRide:
		// 無料乗車日であっても運賃情報は扱わず、実際の曜日に対応するダイヤを適用する
		switch jstNow.Weekday() {
		case time.Monday, time.Tuesday, time.Wednesday, time.Thursday, time.Friday:
			key := selectWeekdayScheduleKey(jstNow, timetable)
			return buildOperatingSchedule(dateKey, wdLabel, key, "bus_calendar", "バス公式年間カレンダー（平日運行）", timetable), false
		case time.Saturday:
			return buildOperatingSchedule(dateKey, wdLabel, "saturday", "bus_calendar", "バス公式年間カレンダー（土曜運行）", timetable), false
		default:
			// 日曜日の臨時運行など、公式時刻表に日曜専用ダイヤがない場合は推測せず「運行ダイヤ未確認」
			unknown.Reason = "バス公式年間カレンダー上で運行予定ですが、適用時刻表を確定できません"
			return unknown, true
		}
	default:
		return unknown, false
	}
}

func resolveFromAcademicCalendar(
	jstNow time.Time,
	dateKey string,
	wdLabel string,
	timetable *TimetableData,
	academic *AcademicCalendarData,
) ResolvedSchedule {
	unknown := ResolvedSchedule{
		Date:           dateKey,
		Weekday:        wdLabel,
		Status:         ScheduleStatusUnknown,
		ScheduleLabel:  "運行ダイヤ未確認",
		DecisionSource: "unknown",
		Departures:     []DepartureTime{},
	}
	if academic == nil || len(academic.Days) == 0 {
		return unknown
	}
	info, ok := academic.Days[dateKey]
	if !ok {
		return unknown
	}

	// 1. 夏期休業期間（夏期ダイヤ適用。ただし日曜・休講日・休日は運休扱い）
	if info.IsSummerBreak {
		if info.IsHoliday || info.IsCancelled || jstNow.Weekday() == time.Sunday {
			return ResolvedSchedule{
				Date:           dateKey,
				Weekday:        wdLabel,
				Status:         ScheduleStatusNoService,
				ScheduleLabel:  "運休",
				DecisionSource: "academic_calendar",
				Reason:         "学年暦により休日・休講日（夏期休業中）",
				Departures:     []DepartureTime{},
			}
		}
		return buildOperatingSchedule(dateKey, wdLabel, "summer", "academic_calendar", "学年暦（夏期休業期間）", timetable)
	}

	// 2. 冬期休業・春期休業期間（夏期ダイヤとしては絶対に扱わない）
	if info.IsWinterBreak || info.IsSpringBreak {
		if info.IsClassDay || info.IsExamDay || info.IsMakeupClass {
			return resolveActualWeekdayOperating(jstNow, dateKey, wdLabel, "academic_calendar", "学年暦（授業・試験日）", timetable)
		}
		if info.IsHoliday || info.IsCancelled || jstNow.Weekday() == time.Sunday {
			return ResolvedSchedule{
				Date:           dateKey,
				Weekday:        wdLabel,
				Status:         ScheduleStatusNoService,
				ScheduleLabel:  "運休",
				DecisionSource: "academic_calendar",
				Reason:         "学年暦により休日・休講日",
				Departures:     []DepartureTime{},
			}
		}
		// 休業期間中の平日・土曜は学年暦だけでは運行有無を確定できないため未確認（バス年間カレンダー参照へ）
		return unknown
	}

	// 3. 授業日・祝日通常授業・振替授業日・定期試験期間 → すべて「実際の曜日」を基準に判定
	if info.IsClassDay || info.IsExamDay || info.IsMakeupClass {
		reason := "学年暦（通常授業日）"
		if info.IsExamDay {
			reason = "学年暦（定期試験期間・実曜日基準）"
		} else if info.IsMakeupClass {
			reason = "学年暦（振替授業日・実曜日基準）"
		}
		return resolveActualWeekdayOperating(jstNow, dateKey, wdLabel, "academic_calendar", reason, timetable)
	}

	// 4. 学年暦から確実に休講日または休日と判断できる場合 → バス時刻表を表示しない
	if info.IsCancelled {
		return ResolvedSchedule{
			Date:           dateKey,
			Weekday:        wdLabel,
			Status:         ScheduleStatusNoService,
			ScheduleLabel:  "運休",
			DecisionSource: "academic_calendar",
			Reason:         "学年暦により休講日",
			Departures:     []DepartureTime{},
		}
	}
	if info.IsHoliday || jstNow.Weekday() == time.Sunday {
		return ResolvedSchedule{
			Date:           dateKey,
			Weekday:        wdLabel,
			Status:         ScheduleStatusNoService,
			ScheduleLabel:  "運休",
			DecisionSource: "academic_calendar",
			Reason:         "学年暦により休日",
			Departures:     []DepartureTime{},
		}
	}

	// 5. 学年暦だけでは判断できない日（行事日・授業予備日等）は未確認を返す
	return unknown
}

func resolveActualWeekdayOperating(
	jstNow time.Time,
	dateKey string,
	wdLabel string,
	source string,
	reason string,
	timetable *TimetableData,
) ResolvedSchedule {
	switch jstNow.Weekday() {
	case time.Monday, time.Tuesday, time.Wednesday, time.Thursday, time.Friday:
		key := selectWeekdayScheduleKey(jstNow, timetable)
		return buildOperatingSchedule(dateKey, wdLabel, key, source, reason, timetable)
	case time.Saturday:
		return buildOperatingSchedule(dateKey, wdLabel, "saturday", source, reason, timetable)
	default:
		return ResolvedSchedule{
			Date:           dateKey,
			Weekday:        wdLabel,
			Status:         ScheduleStatusUnknown,
			ScheduleLabel:  "運行ダイヤ未確認",
			DecisionSource: "unknown",
			Reason:         "日曜日の適用ダイヤを確定できません",
			Departures:     []DepartureTime{},
		}
	}
}

func selectWeekdayScheduleKey(jstNow time.Time, timetable *TimetableData) string {
	if timetable != nil && len(timetable.WeekdaySpecial.Departures) > 0 && isInDateRanges(jstNow, timetable.WeekdaySpecial.DateRanges) {
		return "weekday_special"
	}
	return "weekday"
}

func isInDateRanges(jstNow time.Time, ranges []DateRange) bool {
	if len(ranges) == 0 {
		return false
	}
	mmdd := int(jstNow.Month())*100 + jstNow.Day()
	for _, r := range ranges {
		start := r.StartMonth*100 + r.StartDay
		end := r.EndMonth*100 + r.EndDay
		if start <= end {
			if mmdd >= start && mmdd <= end {
				return true
			}
		} else {
			if mmdd >= start || mmdd <= end {
				return true
			}
		}
	}
	return false
}

func buildOperatingSchedule(
	dateKey string,
	wdLabel string,
	scheduleKey string,
	source string,
	reason string,
	timetable *TimetableData,
) ResolvedSchedule {
	var label string
	var deps []DepartureTime

	switch scheduleKey {
	case "weekday_special":
		label = "平日特別ダイヤ"
		if timetable != nil && len(timetable.WeekdaySpecial.Departures) > 0 {
			deps = append([]DepartureTime(nil), timetable.WeekdaySpecial.Departures...)
		} else if timetable != nil {
			scheduleKey = "weekday"
			label = "平日ダイヤ"
			deps = append([]DepartureTime(nil), timetable.Weekday.Departures...)
		}
	case "weekday":
		label = "平日ダイヤ"
		if timetable != nil {
			deps = append([]DepartureTime(nil), timetable.Weekday.Departures...)
		}
	case "saturday":
		label = "土曜ダイヤ"
		if timetable != nil {
			deps = append([]DepartureTime(nil), timetable.Saturday.Departures...)
		}
	case "summer":
		label = "夏期ダイヤ"
		if timetable != nil {
			deps = append([]DepartureTime(nil), timetable.Summer.Departures...)
		}
	}

	if len(deps) == 0 {
		return ResolvedSchedule{
			Date:           dateKey,
			Weekday:        wdLabel,
			Status:         ScheduleStatusUnknown,
			ScheduleKey:    "",
			ScheduleLabel:  "運行ダイヤ未確認",
			DecisionSource: "unknown",
			Reason:         "該当ダイヤの時刻表データが未取得です",
			Departures:     []DepartureTime{},
		}
	}

	return ResolvedSchedule{
		Date:           dateKey,
		Weekday:        wdLabel,
		Status:         ScheduleStatusOperating,
		ScheduleKey:    scheduleKey,
		ScheduleLabel:  label,
		DecisionSource: source,
		Reason:         reason,
		Departures:     deps,
	}
}

// =========================================================================
// 統合マネージャー（3つの独立サービスを分離管理しつつUIへ統合提供）
// =========================================================================

// ScheduleManager 公式時刻表・学年暦・バス公式年間カレンダーの3サービスを分離保持・調整する
type ScheduleManager struct {
	Timetable        *Service
	AcademicCalendar *AcademicCalendarService
	BusCalendar      *BusAnnualCalendarService

	mu                sync.Mutex
	manualCooldown    time.Duration
	lastManualAttempt time.Time
}

// NewScheduleManager キャッシュ配置ディレクトリを指定して3つの独立サービスを初期化する
func NewScheduleManager(cacheDir string) *ScheduleManager {
	return &ScheduleManager{
		Timetable:        NewService(filepath.Join(cacheDir, "bus_timetable_cache.json")),
		AcademicCalendar: NewAcademicCalendarService(filepath.Join(cacheDir, "academic_calendar_cache.json")),
		BusCalendar:      NewBusAnnualCalendarService(filepath.Join(cacheDir, "bus_annual_calendar_cache.json")),
		manualCooldown:   defaultManualCooldown,
	}
}

// Start 3つの独立サービスの定期同期ループを開始する
func (m *ScheduleManager) Start() {
	m.Timetable.Start()
	m.AcademicCalendar.Start()
	m.BusCalendar.Start()
}

// Stop 3つの独立サービスの定期同期ループを停止する
func (m *ScheduleManager) Stop() {
	m.Timetable.Stop()
	m.AcademicCalendar.Stop()
	m.BusCalendar.Stop()
}

// GetBundle 指定時刻（JST）の判定済みダイヤ・時刻表・各データソース同期状態を返す
func (m *ScheduleManager) GetBundle(now time.Time) *BusScheduleBundle {
	tt := m.Timetable.GetTimetable()
	ac := m.AcademicCalendar.GetCalendar()
	bc := m.BusCalendar.GetCalendar()

	resolved := ResolveBusSchedule(now, tt, ac, bc)

	return &BusScheduleBundle{
		Timetable: tt,
		Resolved:  resolved,
		AcademicCalendar: CalendarSyncStatus{
			FiscalYear: ac.FiscalYear,
			SourceURL:  ac.SourceURL,
			FetchedAt:  ac.FetchedAt,
			SourceMode: ac.SourceMode,
			DayCount:   len(ac.Days),
			LastError:  ac.LastError,
		},
		BusCalendar: CalendarSyncStatus{
			FiscalYear: bc.FiscalYear,
			SourceURL:  bc.SourceURL,
			FetchedAt:  bc.FetchedAt,
			SourceMode: bc.SourceMode,
			DayCount:   len(bc.Days),
			LastError:  bc.LastError,
		},
	}
}

// RefreshManual 管理メニューからの手動更新（5分クールダウン付きで3ソースを順次同期）
func (m *ScheduleManager) RefreshManual(ctx context.Context) (*BusScheduleBundle, error) {
	now := time.Now()
	m.mu.Lock()
	if m.manualCooldown > 0 && !m.lastManualAttempt.IsZero() {
		elapsed := now.Sub(m.lastManualAttempt)
		if elapsed < m.manualCooldown {
			rem := (m.manualCooldown - elapsed).Round(time.Second)
			if rem < time.Second {
				rem = time.Second
			}
			m.mu.Unlock()
			return m.GetBundle(NowJST()), fmt.Errorf("%w: 連続更新防止のため、あと %d 秒お待ちください", ErrRefreshCooldown, int(rem.Seconds()))
		}
	}
	m.lastManualAttempt = now
	m.mu.Unlock()

	var errs []string
	if _, err := m.Timetable.RefreshNow(ctx); err != nil {
		errs = append(errs, "時刻表: "+err.Error())
	}
	if _, err := m.AcademicCalendar.RefreshNow(ctx); err != nil {
		errs = append(errs, "学年暦: "+err.Error())
	}
	if _, err := m.BusCalendar.RefreshNow(ctx); err != nil {
		errs = append(errs, "バス年間カレンダー: "+err.Error())
	}

	bundle := m.GetBundle(NowJST())
	if len(errs) > 0 {
		return bundle, fmt.Errorf("%s", strings.Join(errs, " / "))
	}
	return bundle, nil
}
