package bus

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"math"
	"net/http"
	"net/url"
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
	OfficialAcademicCalendarIndexURL = "https://www.osaka-sandai.ac.jp/campuslife/calendar/"
)

// JST 日本標準時ロケーション（UTC+9固定フォールバック付き）
var jstLocation = loadJSTLocation()

func loadJSTLocation() *time.Location {
	loc, err := time.LoadLocation("Asia/Tokyo")
	if err != nil {
		return time.FixedZone("Asia/Tokyo", 9*60*60)
	}
	return loc
}

// NowJST 日本標準時（JST）で現在時刻を返す
func NowJST() time.Time {
	return time.Now().In(jstLocation)
}

// ToJST 任意の時刻を日本標準時（JST）に変換する
func ToJST(t time.Time) time.Time {
	return t.In(jstLocation)
}

// FiscalYearJST JST基準の年度（4月〜翌年3月）を返す
func FiscalYearJST(t time.Time) int {
	jt := ToJST(t)
	if jt.Month() >= time.April {
		return jt.Year()
	}
	return jt.Year() - 1
}

// AcademicDayInfo 学年暦PDFから抽出された1日分の構造化情報
type AcademicDayInfo struct {
	Date          string   `json:"date"` // YYYY-MM-DD (JST)
	Weekday       string   `json:"weekday"`
	ClassMarker   string   `json:"classMarker,omitempty"` // 1..15, 試, 土, 月 等
	Events        []string `json:"events,omitempty"`
	IsClassDay    bool     `json:"isClassDay"`    // 授業日（通常授業・祝日通常授業含む）
	IsCancelled   bool     `json:"isCancelled"`   // 休講日
	IsHoliday     bool     `json:"isHoliday"`     // 休日（日曜・祝日・創立記念日等の非授業日）
	IsExamDay     bool     `json:"isExamDay"`     // 定期試験期間
	IsSummerBreak bool     `json:"isSummerBreak"` // 夏期休業期間
	IsWinterBreak bool     `json:"isWinterBreak"` // 冬期休業期間
	IsSpringBreak bool     `json:"isSpringBreak"` // 春期休業期間
	IsMakeupClass bool     `json:"isMakeupClass"` // 振替授業日（例: 土曜日の授業実施）
}

// AcademicCalendarData 大学公式学年暦データ（バス時刻表とは独立管理）
type AcademicCalendarData struct {
	FiscalYear  int                        `json:"fiscalYear"`
	SourceURL   string                     `json:"sourceUrl"`
	FetchedAt   string                     `json:"fetchedAt"`
	SourceMode  string                     `json:"sourceMode"` // "official" | "cache" | "unavailable"
	SummerStart string                     `json:"summerStart,omitempty"`
	SummerEnd   string                     `json:"summerEnd,omitempty"`
	WinterStart string                     `json:"winterStart,omitempty"`
	WinterEnd   string                     `json:"winterEnd,omitempty"`
	SpringStart string                     `json:"springStart,omitempty"`
	SpringEnd   string                     `json:"springEnd,omitempty"`
	Days        map[string]AcademicDayInfo `json:"days"`
	LastError   string                     `json:"lastError,omitempty"`
}

// AcademicCalendarService 大学公式学年暦PDFの定期取得・キャッシュ管理
type AcademicCalendarService struct {
	mu                sync.RWMutex
	data              *AcademicCalendarData
	indexURL          string
	cachePath         string
	httpClient        *http.Client
	syncEvery         time.Duration
	maxJitter         time.Duration
	manualCooldown    time.Duration
	lastManualAttempt time.Time
	cancel            context.CancelFunc
}

// NewAcademicCalendarService 学年暦サービスを初期化（既存キャッシュがあれば復元）
func NewAcademicCalendarService(cachePath string) *AcademicCalendarService {
	s := &AcademicCalendarService{
		indexURL:  OfficialAcademicCalendarIndexURL,
		cachePath: cachePath,
		httpClient: &http.Client{
			Timeout: 30 * time.Second,
		},
		syncEvery:      defaultSyncEvery,
		maxJitter:      defaultMaxJitter,
		manualCooldown: defaultManualCooldown,
		data: &AcademicCalendarData{
			SourceMode: "unavailable",
			Days:       make(map[string]AcademicDayInfo),
		},
	}
	if cached, err := s.loadCache(); err == nil && isValidAcademicCalendar(cached) {
		cached.SourceMode = "cache"
		s.data = cached
		log.Printf("[AcademicCalendar] Loaded cached academic calendar FY%d from %s (%d days, fetchedAt=%s)",
			cached.FiscalYear, cachePath, len(cached.Days), cached.FetchedAt)
	}
	return s
}

func (s *AcademicCalendarService) initialWaitDuration(now time.Time) time.Duration {
	s.mu.RLock()
	defer s.mu.RUnlock()

	targetFY := FiscalYearJST(now)
	if s.data != nil && isValidAcademicCalendar(s.data) && s.data.FiscalYear == targetFY && s.data.FetchedAt != "" {
		if fetchedAt, err := time.Parse(time.RFC3339, s.data.FetchedAt); err == nil {
			age := now.Sub(fetchedAt)
			if age >= 0 && age < s.syncEvery {
				return (s.syncEvery - age) + randomJitter(s.maxJitter)
			}
		}
	}
	return 0
}

// Start 24時間TTL・ジッター・失敗時リトライなし方針で学年暦の定期更新を開始
func (s *AcademicCalendarService) Start() {
	s.mu.Lock()
	if s.cancel != nil {
		s.mu.Unlock()
		return
	}
	ctx, cancel := context.WithCancel(context.Background())
	s.cancel = cancel
	s.mu.Unlock()

	go func() {
		wait := s.initialWaitDuration(NowJST())
		if wait > 0 {
			log.Printf("[AcademicCalendar] Cache is fresh within TTL (%v). Skipping startup fetch; next sync in %v", s.syncEvery, wait.Round(time.Second))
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

			reqCtx, reqCancel := context.WithTimeout(ctx, 40*time.Second)
			if _, err := s.RefreshNow(reqCtx); err != nil {
				// 取得失敗時は既存キャッシュ（最新正常データ）を維持し、即リトライしない
				log.Printf("[AcademicCalendar] Official PDF sync failed (keeping latest valid cache): %v", err)
			}
			reqCancel()

			s.mu.RLock()
			base := s.syncEvery
			jitter := randomJitter(s.maxJitter)
			s.mu.RUnlock()
			wait = base + jitter
		}
	}()
}

// Stop 定期更新ループを停止
func (s *AcademicCalendarService) Stop() {
	s.mu.Lock()
	cancel := s.cancel
	s.cancel = nil
	s.mu.Unlock()
	if cancel != nil {
		cancel()
	}
}

// GetCalendar 保持している学年暦データのコピーを返す
func (s *AcademicCalendarService) GetCalendar() *AcademicCalendarData {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return cloneAcademicCalendar(s.data)
}

// RefreshNow 大学公式サイトから現在年度の学年暦PDFを発見・取得・パースし、正常時のみ更新する
func (s *AcademicCalendarService) RefreshNow(ctx context.Context) (*AcademicCalendarData, error) {
	indexHTML, err := fetchURLBytes(ctx, s.httpClient, s.indexURL, 4*1024*1024)
	if err != nil {
		return s.recordError(err), err
	}

	targetFY := FiscalYearJST(NowJST())
	pdfURL, err := DiscoverAcademicCalendarPDFURL(string(indexHTML), s.indexURL, targetFY)
	if err != nil {
		return s.recordError(err), err
	}

	pdfBytes, err := fetchURLBytes(ctx, s.httpClient, pdfURL, 16*1024*1024)
	if err != nil {
		return s.recordError(err), err
	}

	parsed, err := ParseAcademicCalendarPDF(pdfBytes)
	if err != nil {
		return s.recordError(err), err
	}

	parsed.SourceURL = pdfURL
	parsed.FetchedAt = NowJST().Format(time.RFC3339)
	parsed.SourceMode = "official"
	parsed.LastError = ""

	s.mu.Lock()
	s.data = parsed
	s.mu.Unlock()

	if saveErr := s.saveCache(parsed); saveErr != nil {
		log.Printf("[AcademicCalendar] Warning: failed to persist cache: %v", saveErr)
	}
	log.Printf("[AcademicCalendar] Synced FY%d academic calendar: %d days (summer=%s..%s, winter=%s..%s)",
		parsed.FiscalYear, len(parsed.Days), parsed.SummerStart, parsed.SummerEnd, parsed.WinterStart, parsed.WinterEnd)

	return cloneAcademicCalendar(parsed), nil
}

func (s *AcademicCalendarService) recordError(err error) *AcademicCalendarData {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.data != nil {
		s.data.LastError = err.Error()
	}
	return cloneAcademicCalendar(s.data)
}

func (s *AcademicCalendarService) loadCache() (*AcademicCalendarData, error) {
	if s.cachePath == "" {
		return nil, os.ErrNotExist
	}
	raw, err := os.ReadFile(s.cachePath)
	if err != nil {
		return nil, err
	}
	var data AcademicCalendarData
	if err := json.Unmarshal(raw, &data); err != nil {
		return nil, err
	}
	if data.Days == nil {
		data.Days = make(map[string]AcademicDayInfo)
	}
	return &data, nil
}

func (s *AcademicCalendarService) saveCache(data *AcademicCalendarData) error {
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

func isValidAcademicCalendar(d *AcademicCalendarData) bool {
	return d != nil && d.FiscalYear >= 2020 && len(d.Days) >= 300
}

func cloneAcademicCalendar(d *AcademicCalendarData) *AcademicCalendarData {
	if d == nil {
		return &AcademicCalendarData{SourceMode: "unavailable", Days: make(map[string]AcademicDayInfo)}
	}
	cp := *d
	cp.Days = make(map[string]AcademicDayInfo, len(d.Days))
	for k, v := range d.Days {
		evCopy := append([]string(nil), v.Events...)
		v.Events = evCopy
		cp.Days[k] = v
	}
	return &cp
}

// =========================================================================
// 学年暦PDF URL自動検出・HTTP取得ヘルパー
// =========================================================================

var (
	reAnchorPDF     = regexp.MustCompile(`(?is)<a[^>]+href=["']([^"']+\.pdf[^"']*)["'][^>]*>(.*?)</a\s*>`)
	reFiscalYearNum = regexp.MustCompile(`(20\d{2})\s*年度`)
	reMonthHeader   = regexp.MustCompile(`^(\d{1,2})月$`)
	reIntOnly       = regexp.MustCompile(`^\d{1,2}$`)
)

// DiscoverAcademicCalendarPDFURL 学年暦一覧HTMLから指定年度（大学学部向け）のPDF URLを動的に検出する
func DiscoverAcademicCalendarPDFURL(indexHTML string, baseURL string, targetFY int) (string, error) {
	matches := reAnchorPDF.FindAllStringSubmatch(indexHTML, -1)
	if len(matches) == 0 {
		return "", fmt.Errorf("no PDF links found on academic calendar page")
	}

	type candidate struct {
		url   string
		score int
	}
	fyStr := strconv.Itoa(targetFY)
	var cands []candidate

	for _, m := range matches {
		href := strings.TrimSpace(m[1])
		label := stripHTML(m[2])
		lowerHref := strings.ToLower(href)

		// 大学院向け学年暦は除外
		if strings.Contains(label, "大学院") || strings.Contains(lowerHref, "in.pdf") {
			continue
		}
		// 学部向け学年暦リンクを優先スコア付け
		isGakunenreki := strings.Contains(lowerHref, "gakunenreki") || strings.Contains(label, "学年暦")
		if !isGakunenreki {
			continue
		}
		score := 10
		if strings.Contains(href, fyStr) || strings.Contains(label, fyStr) {
			score += 100
		}
		if strings.Contains(label, "(大学)") || strings.Contains(label, "（大学）") {
			score += 20
		}
		resolved := resolveAndEncodeURL(baseURL, href)
		if resolved != "" {
			cands = append(cands, candidate{url: resolved, score: score})
		}
	}

	if len(cands) == 0 {
		return "", fmt.Errorf("academic calendar PDF link for FY%d not found", targetFY)
	}
	sort.SliceStable(cands, func(i, j int) bool {
		return cands[i].score > cands[j].score
	})
	return cands[0].url, nil
}

func resolveAndEncodeURL(baseStr, rawHref string) string {
	rawHref = strings.TrimSpace(rawHref)
	if rawHref == "" {
		return ""
	}
	base, err := url.Parse(baseStr)
	if err != nil {
		return rawHref
	}
	// 非ASCII文字（NFD濁点等）を含む生パスを安全にURLパース・解決する
	ref, err := url.Parse(rawHref)
	if err != nil {
		return ""
	}
	resolved := base.ResolveReference(ref)
	return resolved.String()
}

func fetchURLBytes(ctx context.Context, client *http.Client, targetURL string, maxBytes int64) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, targetURL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "osuccgate-bus-sync/1.0")

	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("unexpected HTTP status %d from %s", resp.StatusCode, targetURL)
	}
	return io.ReadAll(io.LimitReader(resp.Body, maxBytes))
}

// =========================================================================
// 学年暦PDF パーサー
// =========================================================================

// ParseAcademicCalendarPDF 大学公式学年暦PDFから全日程（授業日・休講日・休日・試験期間・夏期/冬期/春期休業・振替授業日）を抽出する
func ParseAcademicCalendarPDF(pdfBytes []byte) (*AcademicCalendarData, error) {
	pages, err := ExtractPDFPages(pdfBytes)
	if err != nil {
		return nil, fmt.Errorf("failed to extract academic calendar PDF: %w", err)
	}

	fiscalYear := detectFiscalYearFromPages(pages)
	if fiscalYear < 2020 {
		return nil, fmt.Errorf("failed to detect fiscal year from academic calendar PDF")
	}

	cal := &AcademicCalendarData{
		FiscalYear: fiscalYear,
		Days:       make(map[string]AcademicDayInfo),
	}

	for _, page := range pages {
		parseAcademicCalendarPage(page, cal)
	}

	if len(cal.Days) < 300 {
		return nil, fmt.Errorf("parsed academic calendar has too few days (%d)", len(cal.Days))
	}

	applyBreakPeriods(cal)
	return cal, nil
}

func detectFiscalYearFromPages(pages []PDFPageContent) int {
	for _, p := range pages {
		// ページ上部の見出しを優先して探索
		sorted := append([]PDFTextSpan(nil), p.Spans...)
		sort.Slice(sorted, func(i, j int) bool {
			return sorted[i].Y > sorted[j].Y
		})
		for _, sp := range sorted {
			if m := reFiscalYearNum.FindStringSubmatch(sp.Text); len(m) >= 2 {
				if yr, err := strconv.Atoi(m[1]); err == nil && yr >= 2020 && yr <= 2100 {
					return yr
				}
			}
		}
	}
	return 0
}

type academicMonthCol struct {
	month int
	dayX  float64
	hdrY  float64
}

type academicDayAnchor struct {
	day     int
	y       float64
	weekday string
}

func parseAcademicCalendarPage(page PDFPageContent, cal *AcademicCalendarData) {
	// 1. 「4月」「5月」... の月見出しを検出（ページ上部領域）
	maxY := 0.0
	for _, sp := range page.Spans {
		if sp.Y > maxY {
			maxY = sp.Y
		}
	}
	if maxY <= 0 {
		return
	}

	var monthHdrs []PDFTextSpan
	for _, sp := range page.Spans {
		if sp.Y >= maxY-140 && reMonthHeader.MatchString(sp.Text) {
			monthHdrs = append(monthHdrs, sp)
		}
	}
	if len(monthHdrs) == 0 {
		return
	}
	sort.Slice(monthHdrs, func(i, j int) bool {
		return monthHdrs[i].X < monthHdrs[j].X
	})

	// 1ページ目左端の前年度「3月」プレビュー列は除外する（右に「4月」が続く場合）
	hasApril := false
	for _, mh := range monthHdrs {
		if mh.Text == "4月" {
			hasApril = true
			break
		}
	}

	var cols []academicMonthCol
	for _, mh := range monthHdrs {
		mMatch := reMonthHeader.FindStringSubmatch(mh.Text)
		if len(mMatch) < 2 {
			continue
		}
		mNum, _ := strconv.Atoi(mMatch[1])
		if mNum < 1 || mNum > 12 {
			continue
		}
		if hasApril && mNum == 3 {
			// 前年度3月（FY-1）はスキップ
			continue
		}
		// 月見出し直下左寄りの「1」日セルX座標を検出
		bestX := -1.0
		bestDist := 1e9
		for _, sp := range page.Spans {
			if sp.Text == "1" && sp.Y < mh.Y && sp.Y >= mh.Y-35 && sp.X <= mh.X+10 && sp.X >= mh.X-140 {
				// 同じY付近に曜日文字があることを確認
				if findWeekdaySpanNear(page.Spans, sp.X, sp.Y) != "" {
					dist := mh.X - sp.X
					if dist >= 0 && dist < bestDist {
						bestDist = dist
						bestX = sp.X
					}
				}
			}
		}
		if bestX >= 0 {
			cols = append(cols, academicMonthCol{month: mNum, dayX: bestX, hdrY: mh.Y})
		}
	}

	sort.Slice(cols, func(i, j int) bool {
		return cols[i].dayX < cols[j].dayX
	})

	// グレー塗りつぶし矩形（日曜・非授業祝日セル）を抽出
	var grayRects []PDFRect
	for _, r := range page.Rects {
		if r.W >= 40 && r.H >= 12 && r.H <= 35 && isGrayFill(r.FillR, r.FillG, r.FillB) {
			grayRects = append(grayRects, r)
		}
	}

	for i, col := range cols {
		xMax := 1e9
		if i+1 < len(cols) {
			xMax = cols[i+1].dayX - 12
		}

		// この月列の全日付アンカー（1..31 + 曜日）を収集
		var anchors []academicDayAnchor
		seenDay := make(map[int]bool)
		for _, sp := range page.Spans {
			if sp.Y >= col.hdrY-3 || math.Abs(sp.X-col.dayX) > 9 {
				continue
			}
			if !reIntOnly.MatchString(sp.Text) {
				continue
			}
			dNum, err := strconv.Atoi(sp.Text)
			if err != nil || dNum < 1 || dNum > 31 || seenDay[dNum] {
				continue
			}
			wd := findWeekdaySpanNear(page.Spans, sp.X, sp.Y)
			if wd == "" {
				continue
			}
			seenDay[dNum] = true
			anchors = append(anchors, academicDayAnchor{day: dNum, y: sp.Y, weekday: wd})
		}
		sort.Slice(anchors, func(a, b int) bool {
			return anchors[a].day < anchors[b].day
		})
		if len(anchors) == 0 {
			continue
		}

		// 行ピッチを動的に算出（連続する日付のY差の中央値）
		rowPitch := estimateRowPitch(anchors)
		halfPitch := rowPitch * 0.495

		year := cal.FiscalYear
		if col.month <= 3 {
			year = cal.FiscalYear + 1
		}

		for _, anc := range anchors {
			// 実在するカレンダー日付か検証
			dt := time.Date(year, time.Month(col.month), anc.day, 0, 0, 0, 0, jstLocation)
			if int(dt.Month()) != col.month || dt.Day() != anc.day {
				continue
			}
			dateKey := dt.Format("2006-01-02")

			// この日の行帯にあるテキスト要素を収集
			var markerSpans []PDFTextSpan
			var eventSpans []PDFTextSpan
			for _, sp := range page.Spans {
				if math.Abs(sp.Y-anc.y) > halfPitch {
					continue
				}
				if sp.X < col.dayX+24 || sp.X >= xMax {
					continue
				}
				// 授業回数・試験マーカー列（曜日列のすぐ右）と行事本文列を分離
				if sp.X <= col.dayX+50 && isClassMarkerText(sp.Text) {
					markerSpans = append(markerSpans, sp)
				} else {
					eventSpans = append(eventSpans, sp)
				}
			}

			sortSpansReadingOrder(markerSpans)
			sortSpansReadingOrder(eventSpans)

			markerParts := make([]string, 0, len(markerSpans))
			for _, ms := range markerSpans {
				markerParts = append(markerParts, ms.Text)
			}
			classMarker := strings.Join(markerParts, " ")

			eventText := joinEventLines(eventSpans)
			var events []string
			if eventText != "" {
				events = append(events, eventText)
			}

			// グレー背景（日曜・休日）判定
			hasGray := false
			for _, gr := range grayRects {
				if col.dayX+5 >= gr.X-2 && col.dayX+5 <= gr.X+gr.W+2 &&
					anc.y >= gr.Y-2 && anc.y <= gr.Y+gr.H+2 {
					hasGray = true
					break
				}
			}

			info := classifyAcademicDay(dateKey, anc.weekday, classMarker, events, hasGray)
			cal.Days[dateKey] = info
		}
	}
}

func findWeekdaySpanNear(spans []PDFTextSpan, dayX, dayY float64) string {
	for _, sp := range spans {
		if math.Abs(sp.Y-dayY) <= 3.5 && sp.X > dayX+6 && sp.X < dayX+36 {
			if isJapaneseWeekday(sp.Text) {
				return sp.Text
			}
		}
	}
	return ""
}

func isJapaneseWeekday(s string) bool {
	switch s {
	case "日", "月", "火", "水", "木", "金", "土":
		return true
	}
	return false
}

func isClassMarkerText(s string) bool {
	if s == "試" || isJapaneseWeekday(s) {
		return true
	}
	if reIntOnly.MatchString(s) {
		n, err := strconv.Atoi(s)
		return err == nil && n >= 1 && n <= 20
	}
	return false
}

func isGrayFill(r, g, b float64) bool {
	if math.Abs(r-g) > 0.04 || math.Abs(g-b) > 0.04 {
		return false
	}
	return r >= 0.60 && r <= 0.94
}

func estimateRowPitch(anchors []academicDayAnchor) float64 {
	var diffs []float64
	for i := 1; i < len(anchors); i++ {
		if anchors[i].day == anchors[i-1].day+1 {
			d := anchors[i-1].y - anchors[i].y
			if d > 8 && d < 50 {
				diffs = append(diffs, d)
			}
		}
	}
	if len(diffs) == 0 {
		return 21.25
	}
	sort.Float64s(diffs)
	return diffs[len(diffs)/2]
}

func sortSpansReadingOrder(spans []PDFTextSpan) {
	sort.Slice(spans, func(i, j int) bool {
		if math.Abs(spans[i].Y-spans[j].Y) > 3.5 {
			return spans[i].Y > spans[j].Y
		}
		return spans[i].X < spans[j].X
	})
}

func joinEventLines(spans []PDFTextSpan) string {
	if len(spans) == 0 {
		return ""
	}
	var sb strings.Builder
	for i, sp := range spans {
		if i > 0 {
			if math.Abs(sp.Y-spans[i-1].Y) > 3.5 {
				sb.WriteString(" ")
			}
		}
		sb.WriteString(sp.Text)
	}
	return strings.TrimSpace(sb.String())
}

var nonClassHolidayKeywords = []string{
	"元日", "成人の日", "建国記念の日", "天皇誕生日", "春分の日",
	"昭和の日", "憲法記念日", "みどりの日", "こどもの日", "海の日",
	"山の日", "敬老の日", "秋分の日", "スポーツの日", "文化の日",
	"勤労感謝の日", "振替休日", "国民の休日", "創立記念日",
}

func classifyAcademicDay(dateKey, weekday, classMarker string, events []string, hasGray bool) AcademicDayInfo {
	joinedEvents := strings.Join(events, " ")
	// 空白を詰めた検索用文字列（PDF行分割で「通常授業 ／文化の日」等になるケース対応）
	compactEvents := strings.ReplaceAll(strings.ReplaceAll(joinedEvents, " ", ""), "　", "")

	hasSessionNum := false
	for _, tok := range strings.Fields(classMarker) {
		if reIntOnly.MatchString(tok) {
			hasSessionNum = true
			break
		}
	}

	isExam := strings.Contains(classMarker, "試") ||
		strings.Contains(compactEvents, "前期試験") ||
		strings.Contains(compactEvents, "後期・学年末試験") ||
		strings.Contains(compactEvents, "学年末試験") ||
		strings.Contains(compactEvents, "定期試験")

	isMakeup := strings.Contains(compactEvents, "の授業実施") ||
		strings.Contains(compactEvents, "振替授業")

	isClass := hasSessionNum ||
		isMakeup ||
		strings.Contains(compactEvents, "通常授業") ||
		strings.Contains(compactEvents, "前期授業開始") ||
		strings.Contains(compactEvents, "前期授業終了") ||
		strings.Contains(compactEvents, "後期授業開始") ||
		strings.Contains(compactEvents, "後期授業終了") ||
		strings.Contains(compactEvents, "年内授業終了")

	isCancelled := strings.Contains(compactEvents, "休講") && !isClass && !isExam

	hasHolidayKeyword := false
	for _, kw := range nonClassHolidayKeywords {
		if strings.Contains(compactEvents, kw) {
			hasHolidayKeyword = true
			break
		}
	}
	if compactEvents == "休日" || strings.HasPrefix(compactEvents, "休日") {
		hasHolidayKeyword = true
	}

	// 祝日であっても「通常授業」が行われる場合は休日(非授業)扱いしない
	isHoliday := false
	if !isClass && !isExam {
		if weekday == "日" || hasGray || hasHolidayKeyword {
			isHoliday = true
		}
	}

	return AcademicDayInfo{
		Date:          dateKey,
		Weekday:       weekday,
		ClassMarker:   classMarker,
		Events:        events,
		IsClassDay:    isClass,
		IsCancelled:   isCancelled,
		IsHoliday:     isHoliday,
		IsExamDay:     isExam,
		IsMakeupClass: isMakeup,
	}
}

func applyBreakPeriods(cal *AcademicCalendarData) {
	dates := make([]string, 0, len(cal.Days))
	for d := range cal.Days {
		dates = append(dates, d)
	}
	sort.Strings(dates)

	var summerStart, summerEnd string
	var winterStart, winterEnd string
	var springStart, springEnd string
	var lastRegularExamOrReserve string

	for _, d := range dates {
		info := cal.Days[d]
		compact := strings.ReplaceAll(strings.ReplaceAll(strings.Join(info.Events, ""), " ", ""), "　", "")

		if strings.Contains(compact, "夏期休業開始") && summerStart == "" {
			summerStart = d
		}
		if strings.Contains(compact, "夏期休業終了") {
			summerEnd = d
		}
		if strings.Contains(compact, "冬期休業開始") && winterStart == "" {
			winterStart = d
		}
		if strings.Contains(compact, "冬期休業終了") {
			winterEnd = d
		}
		if strings.Contains(compact, "春期休業開始") && springStart == "" {
			springStart = d
		}
		if strings.Contains(compact, "春期休業終了") {
			springEnd = d
		}

		// 年度後半（1〜2月）の定期試験または試験予備日の最終日を記録（春期休業の自動特定用）
		if len(d) >= 7 {
			mPart := d[5:7]
			if mPart == "01" || mPart == "02" {
				if info.IsExamDay || strings.Contains(compact, "試験予備日") {
					lastRegularExamOrReserve = d
				}
			}
		}
	}

	// 春期休業開始・終了が明示されていない場合は、学年末試験（予備日含む）の翌日〜3/31を春期休業として分類
	if springStart == "" && lastRegularExamOrReserve != "" {
		if t, err := time.Parse("2006-01-02", lastRegularExamOrReserve); err == nil {
			springStart = t.AddDate(0, 0, 1).Format("2006-01-02")
		}
	}
	if springStart != "" && springEnd == "" {
		springEnd = fmt.Sprintf("%04d-03-31", cal.FiscalYear+1)
	}

	cal.SummerStart = summerStart
	cal.SummerEnd = summerEnd
	cal.WinterStart = winterStart
	cal.WinterEnd = winterEnd
	cal.SpringStart = springStart
	cal.SpringEnd = springEnd

	for _, d := range dates {
		info := cal.Days[d]
		if summerStart != "" && summerEnd != "" && d >= summerStart && d <= summerEnd {
			info.IsSummerBreak = true
		}
		if winterStart != "" && winterEnd != "" && d >= winterStart && d <= winterEnd {
			info.IsWinterBreak = true
		}
		if springStart != "" && springEnd != "" && d >= springStart && d <= springEnd {
			info.IsSpringBreak = true
		}
		cal.Days[d] = info
	}
}
