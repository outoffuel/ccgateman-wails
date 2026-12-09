package bus

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"math"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

// BusCalendarDayType 住道駅シャトルバス公式年間カレンダーの運行種別
type BusCalendarDayType string

const (
	BusCalWeekday   BusCalendarDayType = "weekday"   // 無色: 平日ダイヤ
	BusCalSaturday  BusCalendarDayType = "saturday"  // 水色: 土曜ダイヤ
	BusCalSummer    BusCalendarDayType = "summer"    // 緑色: 夏期ダイヤ
	BusCalSuspended BusCalendarDayType = "suspended" // ＼印: 運休
	BusCalFreeRide  BusCalendarDayType = "free_ride" // 黄色: 運行日（無料乗車日だが運賃情報は扱わず実曜日ダイヤで解決）
)

// BusAnnualCalendarData 住道駅シャトルバス公式年間カレンダーデータ（時刻表・学年暦とは分離管理）
type BusAnnualCalendarData struct {
	FiscalYear int                           `json:"fiscalYear"`
	SourceURL  string                        `json:"sourceUrl"`
	FetchedAt  string                        `json:"fetchedAt"`
	SourceMode string                        `json:"sourceMode"` // "official" | "cache" | "unavailable"
	Days       map[string]BusCalendarDayType `json:"days"`       // YYYY-MM-DD (JST) -> 運行種別
	LastError  string                        `json:"lastError,omitempty"`
}

// BusAnnualCalendarService 住道駅シャトルバス年間カレンダーPDFの定期取得・キャッシュ管理
type BusAnnualCalendarService struct {
	mu                sync.RWMutex
	data              *BusAnnualCalendarData
	busPageURL        string
	cachePath         string
	httpClient        *http.Client
	syncEvery         time.Duration
	maxJitter         time.Duration
	manualCooldown    time.Duration
	lastManualAttempt time.Time
	cancel            context.CancelFunc
}

// NewBusAnnualCalendarService バス公式年間カレンダーサービスを初期化
func NewBusAnnualCalendarService(cachePath string) *BusAnnualCalendarService {
	s := &BusAnnualCalendarService{
		busPageURL: OfficialBusPageURL,
		cachePath:  cachePath,
		httpClient: &http.Client{
			Timeout: 30 * time.Second,
		},
		syncEvery:      defaultSyncEvery,
		maxJitter:      defaultMaxJitter,
		manualCooldown: defaultManualCooldown,
		data: &BusAnnualCalendarData{
			SourceMode: "unavailable",
			Days:       make(map[string]BusCalendarDayType),
		},
	}
	if cached, err := s.loadCache(); err == nil && isValidBusAnnualCalendar(cached) {
		cached.SourceMode = "cache"
		s.data = cached
		log.Printf("[BusCalendar] Loaded cached bus annual calendar FY%d from %s (%d days, fetchedAt=%s)",
			cached.FiscalYear, cachePath, len(cached.Days), cached.FetchedAt)
	}
	return s
}

func (s *BusAnnualCalendarService) initialWaitDuration(now time.Time) time.Duration {
	s.mu.RLock()
	defer s.mu.RUnlock()

	targetFY := FiscalYearJST(now)
	if s.data != nil && isValidBusAnnualCalendar(s.data) && s.data.FiscalYear == targetFY && s.data.FetchedAt != "" {
		if fetchedAt, err := time.Parse(time.RFC3339, s.data.FetchedAt); err == nil {
			age := now.Sub(fetchedAt)
			if age >= 0 && age < s.syncEvery {
				return (s.syncEvery - age) + randomJitter(s.maxJitter)
			}
		}
	}
	return 0
}

// Start 24時間TTL・ジッター・失敗時リトライなし方針でバス公式年間カレンダーの定期更新を開始
func (s *BusAnnualCalendarService) Start() {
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
			log.Printf("[BusCalendar] Cache is fresh within TTL (%v). Skipping startup fetch; next sync in %v", s.syncEvery, wait.Round(time.Second))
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
				log.Printf("[BusCalendar] Official bus annual calendar sync failed (keeping latest valid cache): %v", err)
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
func (s *BusAnnualCalendarService) Stop() {
	s.mu.Lock()
	cancel := s.cancel
	s.cancel = nil
	s.mu.Unlock()
	if cancel != nil {
		cancel()
	}
}

// GetCalendar 保持しているバス公式年間カレンダーデータのコピーを返す
func (s *BusAnnualCalendarService) GetCalendar() *BusAnnualCalendarData {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return cloneBusAnnualCalendar(s.data)
}

// RefreshNow 大学公式バスページから住道駅年間カレンダーPDFを自動発見・取得・パースする
func (s *BusAnnualCalendarService) RefreshNow(ctx context.Context) (*BusAnnualCalendarData, error) {
	busHTML, err := fetchURLBytes(ctx, s.httpClient, s.busPageURL, 4*1024*1024)
	if err != nil {
		return s.recordError(err), err
	}

	pdfURL, err := DiscoverBusAnnualCalendarPDFURL(string(busHTML), s.busPageURL)
	if err != nil {
		return s.recordError(err), err
	}

	pdfBytes, err := fetchURLBytes(ctx, s.httpClient, pdfURL, 16*1024*1024)
	if err != nil {
		return s.recordError(err), err
	}

	parsed, err := ParseBusAnnualCalendarPDF(pdfBytes)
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
		log.Printf("[BusCalendar] Warning: failed to persist cache: %v", saveErr)
	}
	log.Printf("[BusCalendar] Synced FY%d Suminodo bus annual calendar: %d days", parsed.FiscalYear, len(parsed.Days))

	return cloneBusAnnualCalendar(parsed), nil
}

func (s *BusAnnualCalendarService) recordError(err error) *BusAnnualCalendarData {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.data != nil {
		s.data.LastError = err.Error()
	}
	return cloneBusAnnualCalendar(s.data)
}

func (s *BusAnnualCalendarService) loadCache() (*BusAnnualCalendarData, error) {
	if s.cachePath == "" {
		return nil, os.ErrNotExist
	}
	raw, err := os.ReadFile(s.cachePath)
	if err != nil {
		return nil, err
	}
	var data BusAnnualCalendarData
	if err := json.Unmarshal(raw, &data); err != nil {
		return nil, err
	}
	if data.Days == nil {
		data.Days = make(map[string]BusCalendarDayType)
	}
	return &data, nil
}

func (s *BusAnnualCalendarService) saveCache(data *BusAnnualCalendarData) error {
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

func isValidBusAnnualCalendar(d *BusAnnualCalendarData) bool {
	return d != nil && d.FiscalYear >= 2020 && len(d.Days) >= 300
}

func cloneBusAnnualCalendar(d *BusAnnualCalendarData) *BusAnnualCalendarData {
	if d == nil {
		return &BusAnnualCalendarData{SourceMode: "unavailable", Days: make(map[string]BusCalendarDayType)}
	}
	cp := *d
	cp.Days = make(map[string]BusCalendarDayType, len(d.Days))
	for k, v := range d.Days {
		cp.Days[k] = v
	}
	return &cp
}

// =========================================================================
// 住道駅シャトルバス年間カレンダーPDF URL検出＆パーサー
// =========================================================================

// DiscoverBusAnnualCalendarPDFURL 公式バスHTMLから「住道駅シャトルバス年間カレンダーPDF」のURLを抽出する
func DiscoverBusAnnualCalendarPDFURL(busHTML string, baseURL string) (string, error) {
	matches := reAnchorPDF.FindAllStringSubmatch(busHTML, -1)
	if len(matches) == 0 {
		return "", fmt.Errorf("no PDF links found on official bus page")
	}

	for _, m := range matches {
		rawHref := strings.TrimSpace(m[1])
		decodedHref, err := url.PathUnescape(rawHref)
		if err != nil {
			decodedHref = rawHref
		}
		if strings.Contains(decodedHref, "生駒") {
			continue
		}
		if strings.Contains(decodedHref, "住道") || strings.Contains(strings.ToLower(decodedHref), "suminodo") {
			resolved := resolveAndEncodeURL(baseURL, rawHref)
			if resolved != "" {
				return resolved, nil
			}
		}
	}
	return "", fmt.Errorf("Suminodo bus annual calendar PDF link not found on official bus page")
}

type busCalMonthBlock struct {
	month int
	x1    float64
	x2    float64
	y1    float64
	y2    float64
}

// ParseBusAnnualCalendarPDF 住道駅シャトルバス公式年間カレンダーPDFから365日分の運行区分を抽出する
func ParseBusAnnualCalendarPDF(pdfBytes []byte) (*BusAnnualCalendarData, error) {
	pages, err := ExtractPDFPages(pdfBytes)
	if err != nil {
		return nil, fmt.Errorf("failed to extract bus annual calendar PDF: %w", err)
	}

	fiscalYear := detectFiscalYearFromPages(pages)
	if fiscalYear < 2020 {
		return nil, fmt.Errorf("failed to detect fiscal year from bus annual calendar PDF")
	}

	cal := &BusAnnualCalendarData{
		FiscalYear: fiscalYear,
		Days:       make(map[string]BusCalendarDayType),
	}

	for _, page := range pages {
		parseBusAnnualCalendarPage(page, cal)
	}

	if len(cal.Days) < 300 {
		return nil, fmt.Errorf("parsed bus annual calendar has too few days (%d)", len(cal.Days))
	}
	return cal, nil
}

func parseBusAnnualCalendarPage(page PDFPageContent, cal *BusAnnualCalendarData) {
	// 1. 曜日ヘッダ行「日」の位置から各月カレンダーブロック（4行×3列 = 12ヶ月）を動的に特定
	var sunSpans []PDFTextSpan
	for _, sp := range page.Spans {
		if sp.Text == "日" {
			// 右側に「月」がある曜日ヘッダ行のみ採用
			hasMon := false
			for _, other := range page.Spans {
				if other.Text == "月" && math.Abs(other.Y-sp.Y) <= 2.5 && other.X > sp.X+8 && other.X < sp.X+35 {
					hasMon = true
					break
				}
			}
			if hasMon {
				sunSpans = append(sunSpans, sp)
			}
		}
	}
	if len(sunSpans) == 0 {
		return
	}

	// Y降順（上段→下段）、同一段内はX昇順（左→右）にソート
	sort.Slice(sunSpans, func(i, j int) bool {
		if math.Abs(sunSpans[i].Y-sunSpans[j].Y) > 10 {
			return sunSpans[i].Y > sunSpans[j].Y
		}
		return sunSpans[i].X < sunSpans[j].X
	})

	// ブロック幅と段間隔を動的に推定
	blockW := 130.0
	blockH := 92.0
	var dxList, dyList []float64
	for i := 0; i < len(sunSpans); i++ {
		for j := i + 1; j < len(sunSpans); j++ {
			if math.Abs(sunSpans[i].Y-sunSpans[j].Y) <= 5 {
				dx := math.Abs(sunSpans[j].X - sunSpans[i].X)
				if dx > 60 && dx < 250 {
					dxList = append(dxList, dx)
				}
			}
			if math.Abs(sunSpans[i].X-sunSpans[j].X) <= 5 {
				dy := math.Abs(sunSpans[i].Y - sunSpans[j].Y)
				if dy > 50 && dy < 200 {
					dyList = append(dyList, dy)
				}
			}
		}
	}
	if len(dxList) > 0 {
		sort.Float64s(dxList)
		blockW = dxList[0] - 8
	}
	if len(dyList) > 0 {
		sort.Float64s(dyList)
		blockH = dyList[0] - 24
	}

	var blocks []busCalMonthBlock
	for _, sun := range sunSpans {
		// 曜日ヘッダの上方（sun.Y+5 .. sun.Y+30）にある月番号（1..12）を検出
		mNum := 0
		bestDist := 1e9
		for _, sp := range page.Spans {
			if sp.X >= sun.X-5 && sp.X <= sun.X+blockW && sp.Y >= sun.Y+5 && sp.Y <= sun.Y+35 {
				clean := strings.TrimSuffix(sp.Text, "月")
				if reIntOnly.MatchString(clean) {
					v, err := strconv.Atoi(clean)
					if err == nil && v >= 1 && v <= 12 {
						dist := sp.Y - sun.Y
						if dist < bestDist {
							bestDist = dist
							mNum = v
						}
					}
				}
			}
		}
		if mNum == 0 {
			continue
		}
		blocks = append(blocks, busCalMonthBlock{
			month: mNum,
			x1:    sun.X - 10,
			x2:    sun.X + blockW,
			y1:    sun.Y - blockH,
			y2:    sun.Y - 2,
		})
	}

	// 2. セル背景矩形（無色以外のダイヤ色）を収集
	var coloredRects []PDFRect
	for _, r := range page.Rects {
		if r.W >= 10 && r.H >= 6 && r.H <= 22 {
			if classifyBusCalendarColor(r.FillR, r.FillG, r.FillB) != BusCalWeekday {
				coloredRects = append(coloredRects, r)
			}
		}
	}

	// 3. 運休の斜線パス（「＼」多角形または斜め線分）を収集
	var slashBoxes []PDFPath
	for _, p := range page.Paths {
		w := p.MaxX - p.MinX
		h := p.MaxY - p.MinY
		if w >= 8 && w <= 30 && h >= 5 && h <= 22 && isDiagonalSlashPath(p) {
			slashBoxes = append(slashBoxes, p)
		}
	}

	// 4. 各月ブロック内の日付セル（1..31）を色と斜線で判定
	for _, blk := range blocks {
		year := cal.FiscalYear
		if blk.month <= 3 {
			year = cal.FiscalYear + 1
		}
		for _, sp := range page.Spans {
			if sp.X < blk.x1 || sp.X > blk.x2 || sp.Y < blk.y1 || sp.Y > blk.y2 {
				continue
			}
			if !reIntOnly.MatchString(sp.Text) {
				continue
			}
			dayNum, err := strconv.Atoi(sp.Text)
			if err != nil || dayNum < 1 || dayNum > 31 {
				continue
			}
			dt := time.Date(year, time.Month(blk.month), dayNum, 0, 0, 0, 0, jstLocation)
			if int(dt.Month()) != blk.month || dt.Day() != dayNum {
				continue
			}
			dateKey := dt.Format("2006-01-02")

			// 運休斜線「＼」があれば最優先で運休
			isSlashed := false
			for _, sb := range slashBoxes {
				if sp.X >= sb.MinX-2 && sp.X <= sb.MaxX+2 && sp.Y >= sb.MinY-2 && sp.Y <= sb.MaxY+2 {
					isSlashed = true
					break
				}
			}
			if isSlashed {
				cal.Days[dateKey] = BusCalSuspended
				continue
			}

			// セル塗りつぶし色からダイヤ種別を判定（後から塗られた矩形を優先）
			dayType := BusCalWeekday
			for _, r := range coloredRects {
				if sp.X >= r.X-2 && sp.X <= r.X+r.W+2 && sp.Y >= r.Y-2 && sp.Y <= r.Y+r.H+2 {
					dayType = classifyBusCalendarColor(r.FillR, r.FillG, r.FillB)
				}
			}
			cal.Days[dateKey] = dayType
		}
	}
}

func isDiagonalSlashPath(p PDFPath) bool {
	// 少なくとも1本の斜めエッジ（Δx > 4 かつ Δy > 4）を持つこと（水平・垂直罫線のみを除外）
	for i := 1; i < len(p.Points); i++ {
		dx := math.Abs(p.Points[i].X - p.Points[i-1].X)
		dy := math.Abs(p.Points[i].Y - p.Points[i-1].Y)
		if dx > 4 && dy > 4 {
			return true
		}
	}
	return false
}

func classifyBusCalendarColor(r, g, b float64) BusCalendarDayType {
	// 黄色・アンバー系（例: 1.0, 0.753, 0.0）→ 無料乗車日（運行あり、実曜日ダイヤで処理）
	if r > 0.85 && g > 0.55 && b < 0.25 {
		return BusCalFreeRide
	}
	// 緑系（例: 0.573, 0.816, 0.314）→ 夏期ダイヤ
	if g > 0.65 && g > r+0.12 && g > b+0.15 {
		return BusCalSummer
	}
	// 水色・青系（例: 0.741, 0.843, 0.933）→ 土曜ダイヤ
	if b > 0.75 && b > r+0.08 && g > 0.60 {
		return BusCalSaturday
	}
	return BusCalWeekday
}
