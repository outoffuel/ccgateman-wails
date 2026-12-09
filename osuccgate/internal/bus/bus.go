package bus

import (
	"context"
	"crypto/rand"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"html"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

const (
	OfficialBusPageURL    = "https://www.osaka-sandai.ac.jp/campusmap/bus.html"
	defaultSyncEvery      = 24 * time.Hour
	defaultMaxJitter      = 30 * time.Minute
	defaultManualCooldown = 5 * time.Minute
)

// ErrRefreshCooldown 手動更新の連打防止クールダウン中エラー
var ErrRefreshCooldown = errors.New("bus timetable refresh cooldown active")

// DepartureTime 発車時刻 (時・分)
type DepartureTime struct {
	Hour   int `json:"hour"`
	Minute int `json:"minute"`
}

// DateRange 特別ダイヤの適用月日範囲 (例: 4/2〜5/1)
type DateRange struct {
	StartMonth int `json:"startMonth"`
	StartDay   int `json:"startDay"`
	EndMonth   int `json:"endMonth"`
	EndDay     int `json:"endDay"`
}

// TimetableSchedule 1つのダイヤ表（大学発・JR住道駅行きのみ）
type TimetableSchedule struct {
	Title      string          `json:"title"`
	Departures []DepartureTime `json:"departures"`
	DateRanges []DateRange     `json:"dateRanges,omitempty"`
}

// TimetableData 大学発⇒JR住道駅 シャトルバス時刻表データ
type TimetableData struct {
	SourceURL      string            `json:"sourceUrl"`
	FetchedAt      string            `json:"fetchedAt"`
	SourceMode     string            `json:"sourceMode"` // "official" | "cache" | "fallback"
	Weekday        TimetableSchedule `json:"weekday"`
	WeekdaySpecial TimetableSchedule `json:"weekdaySpecial"`
	Saturday       TimetableSchedule `json:"saturday"`
	Summer         TimetableSchedule `json:"summer"`
	LastError      string            `json:"lastError,omitempty"`
}

// Service 公式バス時刻表の定期取得・ローカルキャッシュ管理
type Service struct {
	mu                sync.RWMutex
	data              *TimetableData
	sourceURL         string
	cachePath         string
	httpClient        *http.Client
	syncEvery         time.Duration
	maxJitter         time.Duration
	manualCooldown    time.Duration
	lastManualAttempt time.Time
	cancel            context.CancelFunc
}

// NewService 時刻表サービスを初期化（既存キャッシュがあれば即座に読み込み、無ければ2026年度公式フォールバックを使用）
func NewService(cachePath string) *Service {
	s := &Service{
		sourceURL: OfficialBusPageURL,
		cachePath: cachePath,
		httpClient: &http.Client{
			Timeout: 20 * time.Second,
		},
		syncEvery:      defaultSyncEvery,
		maxJitter:      defaultMaxJitter,
		manualCooldown: defaultManualCooldown,
		data:           DefaultTimetable(),
	}
	if cached, err := s.loadCache(); err == nil && isValidTimetable(cached) {
		cached.SourceMode = "cache"
		s.data = cached
		log.Printf("[Bus] Loaded cached timetable from %s (fetchedAt=%s)", cachePath, cached.FetchedAt)
	}
	return s
}

// nextWaitDuration 24時間TTL＋微小ジッターを考慮した次回取得までの待機時間を算出する
func (s *Service) initialWaitDuration(now time.Time) time.Duration {
	s.mu.RLock()
	defer s.mu.RUnlock()

	if s.data != nil && (s.data.SourceMode == "cache" || s.data.SourceMode == "official") && s.data.FetchedAt != "" {
		if fetchedAt, err := time.Parse(time.RFC3339, s.data.FetchedAt); err == nil {
			age := now.Sub(fetchedAt)
			if age >= 0 && age < s.syncEvery {
				// 1. キャッシュTTL内は起動時HTTP取得をスキップし、有効期限切れ後＋ジッターで次回実行
				return (s.syncEvery - age) + randomJitter(s.maxJitter)
			}
		}
	}
	// キャッシュ未存在または期限切れ時は起動直後に1回のみ取得（失敗しても即リトライしない）
	return 0
}

func randomJitter(max time.Duration) time.Duration {
	if max <= 0 {
		return 0
	}
	var b [8]byte
	if _, err := rand.Read(b[:]); err != nil {
		return max / 2
	}
	v := binary.LittleEndian.Uint64(b[:])
	return time.Duration(v % uint64(max))
}

// Start 24時間TTL・ジッター・失敗時リトライなし方針で定期更新ループを開始
func (s *Service) Start() {
	s.mu.Lock()
	if s.cancel != nil {
		s.mu.Unlock()
		return
	}
	ctx, cancel := context.WithCancel(context.Background())
	s.cancel = cancel
	s.mu.Unlock()

	go func() {
		wait := s.initialWaitDuration(time.Now())
		if wait > 0 {
			log.Printf("[Bus] Cache is fresh within TTL (%v). Skipping startup fetch; next sync in %v", s.syncEvery, wait.Round(time.Second))
		}

		for {
			if wait > 0 {
				timer := time.NewTimer(wait)
				select {
				case <-ctx.Done():
					timer.Stop()
					return
				case <-timer.C:
				}
			}
			if ctx.Err() != nil {
				return
			}

			reqCtx, reqCancel := context.WithTimeout(ctx, 25*time.Second)
			if _, err := s.RefreshNow(reqCtx); err != nil {
				// 2. 失敗時は連続リトライせず既存キャッシュ/フォールバックを維持し、次回定期サイクルまで待機
				log.Printf("[Bus] Official timetable sync failed (no immediate retry; keeping current data): %v", err)
			}
			reqCancel()

			// 3. 複数台集中を避けるため 24時間 + 微小ジッター (最大30分) を次回待機時間とする
			s.mu.RLock()
			base := s.syncEvery
			jitter := randomJitter(s.maxJitter)
			s.mu.RUnlock()
			wait = base + jitter
		}
	}()
}

// RefreshManual 管理メニューからの手動更新（連打防止クールダウン付き）
func (s *Service) RefreshManual(ctx context.Context) (*TimetableData, error) {
	now := time.Now()
	s.mu.Lock()
	if s.manualCooldown > 0 && !s.lastManualAttempt.IsZero() {
		elapsed := now.Sub(s.lastManualAttempt)
		if elapsed < s.manualCooldown {
			rem := (s.manualCooldown - elapsed).Round(time.Second)
			if rem < time.Second {
				rem = time.Second
			}
			s.mu.Unlock()
			return s.GetTimetable(), fmt.Errorf("%w: 連続更新防止のため、あと %d 秒お待ちください", ErrRefreshCooldown, int(rem.Seconds()))
		}
	}
	s.lastManualAttempt = now
	s.mu.Unlock()

	return s.RefreshNow(ctx)
}

// Stop 定期更新ループを停止
func (s *Service) Stop() {
	s.mu.Lock()
	cancel := s.cancel
	s.cancel = nil
	s.mu.Unlock()
	if cancel != nil {
		cancel()
	}
}

// GetTimetable 現在保持している時刻表データのコピーを返す
func (s *Service) GetTimetable() *TimetableData {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return cloneTimetable(s.data)
}

// RefreshNow 大学公式サイトから最新時刻表を取得・検証し、正常であればメモリとキャッシュを更新する
func (s *Service) RefreshNow(ctx context.Context) (*TimetableData, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, s.sourceURL, nil)
	if err != nil {
		return s.recordError(err), err
	}
	req.Header.Set("User-Agent", "osuccgate-bus-sync/1.0")
	req.Header.Set("Accept", "text/html,application/xhtml+xml")

	resp, err := s.httpClient.Do(req)
	if err != nil {
		return s.recordError(err), err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		statusErr := fmt.Errorf("unexpected HTTP status %d from %s", resp.StatusCode, s.sourceURL)
		return s.recordError(statusErr), statusErr
	}

	raw, err := io.ReadAll(io.LimitReader(resp.Body, 2*1024*1024))
	if err != nil {
		return s.recordError(err), err
	}

	parsed, err := ParseOfficialHTML(string(raw))
	if err != nil {
		return s.recordError(err), err
	}

	parsed.SourceURL = s.sourceURL
	parsed.FetchedAt = time.Now().Format(time.RFC3339)
	parsed.SourceMode = "official"
	parsed.LastError = ""

	s.mu.Lock()
	s.data = parsed
	s.mu.Unlock()

	if saveErr := s.saveCache(parsed); saveErr != nil {
		log.Printf("[Bus] Warning: failed to persist bus timetable cache: %v", saveErr)
	}
	log.Printf("[Bus] Synced official timetable: weekday=%d, special=%d, saturday=%d, summer=%d",
		len(parsed.Weekday.Departures), len(parsed.WeekdaySpecial.Departures),
		len(parsed.Saturday.Departures), len(parsed.Summer.Departures))

	return cloneTimetable(parsed), nil
}

func (s *Service) recordError(err error) *TimetableData {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.data != nil {
		s.data.LastError = err.Error()
	}
	return cloneTimetable(s.data)
}

func (s *Service) loadCache() (*TimetableData, error) {
	if s.cachePath == "" {
		return nil, os.ErrNotExist
	}
	raw, err := os.ReadFile(s.cachePath)
	if err != nil {
		return nil, err
	}
	var data TimetableData
	if err := json.Unmarshal(raw, &data); err != nil {
		return nil, err
	}
	return &data, nil
}

func (s *Service) saveCache(data *TimetableData) error {
	if s.cachePath == "" || data == nil {
		return nil
	}
	dir := filepath.Dir(s.cachePath)
	if err := os.MkdirAll(dir, 0755); err != nil && dir != "." {
		return err
	}
	encoded, err := json.MarshalIndent(data, "", "  ")
	if err != nil {
		return err
	}
	tmpPath := s.cachePath + ".tmp"
	if err := os.WriteFile(tmpPath, encoded, 0644); err != nil {
		return err
	}
	return os.Rename(tmpPath, s.cachePath)
}

func isValidTimetable(d *TimetableData) bool {
	return d != nil && len(d.Weekday.Departures) >= 5 && len(d.Saturday.Departures) >= 5
}

func cloneTimetable(d *TimetableData) *TimetableData {
	if d == nil {
		return DefaultTimetable()
	}
	cp := *d
	cp.Weekday = cloneSchedule(d.Weekday)
	cp.WeekdaySpecial = cloneSchedule(d.WeekdaySpecial)
	cp.Saturday = cloneSchedule(d.Saturday)
	cp.Summer = cloneSchedule(d.Summer)
	return &cp
}

func cloneSchedule(sc TimetableSchedule) TimetableSchedule {
	out := TimetableSchedule{Title: sc.Title}
	if len(sc.Departures) > 0 {
		out.Departures = append([]DepartureTime(nil), sc.Departures...)
	} else {
		out.Departures = []DepartureTime{}
	}
	if len(sc.DateRanges) > 0 {
		out.DateRanges = append([]DateRange(nil), sc.DateRanges...)
	}
	return out
}

// =========================================================================
// 公式 HTML パーサー (https://www.osaka-sandai.ac.jp/campusmap/bus.html)
// =========================================================================

var (
	reSuminodoTable = regexp.MustCompile(`(?is)<table[^>]*class=["'][^"']*timetable_suminodo[^"']*["'][^>]*>(.*?)</table\s*>`)
	reH3Tag         = regexp.MustCompile(`(?is)<h3[^>]*>(.*?)</h3\s*>`)
	reTRTag         = regexp.MustCompile(`(?is)<tr[^>]*>(.*?)</tr\s*>`)
	reCellTag       = regexp.MustCompile(`(?is)<t[hd][^>]*>(.*?)</t[hd]\s*>`)
	reHTMLTags      = regexp.MustCompile(`(?s)<[^>]+>`)
	reDigits        = regexp.MustCompile(`\d+`)
	reDateRange     = regexp.MustCompile(`(\d{1,2})\s*/\s*(\d{1,2})\s*[〜～\-−–]\s*(\d{1,2})\s*/\s*(\d{1,2})`)
)

func stripHTML(s string) string {
	noTags := reHTMLTags.ReplaceAllString(s, " ")
	unescaped := html.UnescapeString(noTags)
	return strings.Join(strings.Fields(unescaped), " ")
}

func parseDateRanges(title string) []DateRange {
	matches := reDateRange.FindAllStringSubmatch(title, -1)
	var ranges []DateRange
	for _, m := range matches {
		sm, _ := strconv.Atoi(m[1])
		sd, _ := strconv.Atoi(m[2])
		em, _ := strconv.Atoi(m[3])
		ed, _ := strconv.Atoi(m[4])
		if sm >= 1 && sm <= 12 && sd >= 1 && sd <= 31 && em >= 1 && em <= 12 && ed >= 1 && ed <= 31 {
			ranges = append(ranges, DateRange{
				StartMonth: sm,
				StartDay:   sd,
				EndMonth:   em,
				EndDay:     ed,
			})
		}
	}
	return ranges
}

func parseCampusDeparturesFromTable(tableInnerHTML string) []DepartureTime {
	rows := reTRTag.FindAllStringSubmatch(tableInnerHTML, -1)
	hourColIdx := 0
	campusColIdx := 1

	// ヘッダ行から「時」「大学発」の列位置を動的検出
	for _, r := range rows {
		cells := reCellTag.FindAllStringSubmatch(r[1], -1)
		if len(cells) < 2 {
			continue
		}
		foundHeader := false
		for idx, c := range cells {
			txt := stripHTML(c[1])
			if txt == "時" {
				hourColIdx = idx
				foundHeader = true
			} else if strings.Contains(txt, "大学発") {
				campusColIdx = idx
				foundHeader = true
			}
		}
		if foundHeader {
			break
		}
	}

	seen := make(map[int]bool)
	var list []DepartureTime
	for _, r := range rows {
		cells := reCellTag.FindAllStringSubmatch(r[1], -1)
		if len(cells) <= hourColIdx || len(cells) <= campusColIdx {
			continue
		}
		hourText := stripHTML(cells[hourColIdx][1])
		hour, err := strconv.Atoi(hourText)
		if err != nil || hour < 0 || hour > 23 {
			continue
		}
		minText := stripHTML(cells[campusColIdx][1])
		for _, tok := range reDigits.FindAllString(minText, -1) {
			min, convErr := strconv.Atoi(tok)
			if convErr != nil || min < 0 || min > 59 {
				continue
			}
			key := hour*60 + min
			if !seen[key] {
				seen[key] = true
				list = append(list, DepartureTime{Hour: hour, Minute: min})
			}
		}
	}

	sort.Slice(list, func(i, j int) bool {
		if list[i].Hour != list[j].Hour {
			return list[i].Hour < list[j].Hour
		}
		return list[i].Minute < list[j].Minute
	})
	return list
}

// ParseOfficialHTML 大阪産業大学公式バスページのHTMLから「大学発⇒JR住道駅」の時刻表を抽出する
func ParseOfficialHTML(pageHTML string) (*TimetableData, error) {
	locMatches := reSuminodoTable.FindAllStringSubmatchIndex(pageHTML, -1)
	if len(locMatches) == 0 {
		return nil, fmt.Errorf("timetable_suminodo tables not found in official HTML")
	}

	out := &TimetableData{
		SourceURL: OfficialBusPageURL,
	}

	for _, loc := range locMatches {
		tableStart := loc[0]
		tableInner := pageHTML[loc[2]:loc[3]]

		// <h3> は <table> 内部または直前に配置されるため双方に対応
		title := ""
		if h3 := reH3Tag.FindStringSubmatch(tableInner); len(h3) >= 2 {
			title = stripHTML(h3[1])
		} else {
			lookbackStart := tableStart - 300
			if lookbackStart < 0 {
				lookbackStart = 0
			}
			before := pageHTML[lookbackStart:tableStart]
			h3List := reH3Tag.FindAllStringSubmatch(before, -1)
			if len(h3List) > 0 {
				title = stripHTML(h3List[len(h3List)-1][1])
			}
		}

		deps := parseCampusDeparturesFromTable(tableInner)
		if len(deps) == 0 {
			continue
		}

		schedule := TimetableSchedule{
			Title:      title,
			Departures: deps,
			DateRanges: parseDateRanges(title),
		}

		switch {
		case strings.Contains(title, "夏期"):
			out.Summer = schedule
		case strings.Contains(title, "土曜"):
			out.Saturday = schedule
		case strings.Contains(title, "1-B") || strings.Contains(title, "特別"):
			out.WeekdaySpecial = schedule
		case strings.Contains(title, "1-A") || strings.Contains(title, "平日") || len(out.Weekday.Departures) == 0:
			out.Weekday = schedule
		}
	}

	if !isValidTimetable(out) {
		return nil, fmt.Errorf("parsed timetable failed validation (weekday=%d, saturday=%d)",
			len(out.Weekday.Departures), len(out.Saturday.Departures))
	}
	return out, nil
}

// DefaultTimetable オフライン初回起動用フォールバック（2026年度 大学公式ページ準拠・大学発⇒JR住道駅）
func DefaultTimetable() *TimetableData {
	return &TimetableData{
		SourceURL:  OfficialBusPageURL,
		FetchedAt:  "2026-04-01T00:00:00+09:00",
		SourceMode: "fallback",
		Weekday: TimetableSchedule{
			Title: "1-A.平日（月〜金）",
			Departures: []DepartureTime{
				{7, 30}, {7, 45}, {7, 55},
				{8, 0}, {8, 17}, {8, 32}, {8, 42},
				{9, 0}, {9, 15}, {9, 35}, {9, 40}, {9, 45}, {9, 50},
				{10, 0}, {10, 40}, {10, 50},
				{11, 0}, {11, 30}, {11, 45}, {11, 55},
				{12, 30},
				{13, 5}, {13, 20}, {13, 35}, {13, 45},
				{14, 10}, {14, 30}, {14, 40},
				{15, 0}, {15, 20}, {15, 40}, {15, 55},
				{16, 10}, {16, 15}, {16, 20}, {16, 30}, {16, 45}, {16, 55},
				{17, 10}, {17, 25}, {17, 40}, {17, 50},
				{18, 0}, {18, 15}, {18, 35}, {18, 50},
				{19, 10}, {19, 25}, {19, 45},
				{20, 15}, {20, 35},
				{21, 0}, {21, 50},
			},
		},
		WeekdaySpecial: TimetableSchedule{
			Title: "1-B.平日特別ダイヤ（4/2〜5/1 および 9/24〜10/2）",
			DateRanges: []DateRange{
				{StartMonth: 4, StartDay: 2, EndMonth: 5, EndDay: 1},
				{StartMonth: 9, StartDay: 24, EndMonth: 10, EndDay: 2},
			},
			Departures: []DepartureTime{
				{7, 30}, {7, 45}, {7, 55},
				{8, 0}, {8, 17}, {8, 32}, {8, 42},
				{9, 0}, {9, 15}, {9, 35}, {9, 40}, {9, 45}, {9, 50},
				{10, 0}, {10, 40}, {10, 50},
				{11, 0}, {11, 30}, {11, 45}, {11, 55},
				{12, 30}, {12, 45},
				{13, 5}, {13, 20}, {13, 35}, {13, 45},
				{14, 10}, {14, 30}, {14, 35}, {14, 40},
				{15, 0}, {15, 20}, {15, 35}, {15, 40}, {15, 55},
				{16, 10}, {16, 15}, {16, 20}, {16, 25}, {16, 30}, {16, 45}, {16, 55},
				{17, 10}, {17, 25}, {17, 40}, {17, 50},
				{18, 0}, {18, 15}, {18, 35}, {18, 50},
				{19, 10}, {19, 25}, {19, 45},
				{20, 15}, {20, 35},
				{21, 0}, {21, 50},
			},
		},
		Saturday: TimetableSchedule{
			Title: "2.土曜日",
			Departures: []DepartureTime{
				{8, 5}, {8, 32},
				{9, 5}, {9, 40}, {9, 50},
				{10, 45},
				{11, 5}, {11, 50},
				{12, 0}, {12, 25}, {12, 50},
				{13, 30}, {13, 40},
				{14, 35},
				{15, 10}, {15, 25},
				{16, 15}, {16, 35},
				{17, 0}, {17, 25}, {17, 55},
				{18, 45},
				{19, 10}, {19, 35},
				{20, 10},
			},
		},
		Summer: TimetableSchedule{
			Title: "3.夏期限定ダイヤ",
			Departures: []DepartureTime{
				{8, 20}, {8, 50},
				{9, 20}, {9, 50},
				{10, 20}, {10, 50},
				{15, 0}, {15, 30},
				{16, 0}, {16, 30},
				{17, 0}, {17, 40},
			},
		},
	}
}
