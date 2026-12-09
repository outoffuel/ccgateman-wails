package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"
	"time"

	"osuccgate/internal/bus"
	"osuccgate/internal/db"
	"osuccgate/internal/nfc"
	"osuccgate/internal/server"
	"osuccgate/internal/service"
	"osuccgate/internal/updater"

	"github.com/wailsapp/wails/v2/pkg/runtime"
)

// App struct
type App struct {
	ctx         context.Context
	dbManager   *db.DBManager
	gateService *service.GateService
	busManager  *bus.ScheduleManager
	nfcReader   *nfc.NFCReader
	httpServer  *server.HTTPServer
	updater     *updater.Updater
	adminPin    string
	appVersion  string
}

// NewApp creates a new App application struct
func NewApp(version string) *App {
	if version == "" {
		version = "dev"
	}
	return &App{
		adminPin:   "8202",
		appVersion: version,
		updater:    updater.NewUpdater(version),
	}
}

// resolveDatabasePath データベースファイルの最適なパスを解決する
func resolveDatabasePath() string {
	exePath, _ := os.Executable()
	cwd, _ := os.Getwd()
	return resolveDatabasePathFrom(os.Getenv("OSUCCGATE_DB_PATH"), exePath, cwd)
}

func resolveDatabasePathFrom(envPath, exePath, cwd string) string {
	// 1. 環境変数による明示的な指定があれば最優先
	if strings.TrimSpace(envPath) != "" {
		return envPath
	}

	isTempExe := true
	exeDir := ""
	exeCandidate := ""
	if exePath != "" {
		exeDir = filepath.Dir(exePath)
		lowerDir := strings.ToLower(filepath.ToSlash(exeDir))
		if !strings.Contains(lowerDir, "go-build") && filepath.Clean(exeDir) != filepath.Clean(os.TempDir()) {
			isTempExe = false
			exeCandidate = filepath.Join(exeDir, "osuccgate.db")
			// 実行ファイルと同じディレクトリに実データ入りのDBがあれば最優先 (本番配置)
			if db.CountDBRecords(exeCandidate) > 0 {
				return exeCandidate
			}
		}
	}

	// 2. 候補パス一覧を重複除去して収集
	var rawCandidates []string
	if exeCandidate != "" {
		rawCandidates = append(rawCandidates, exeCandidate)
	}
	// build/bin 配下の実行ファイルからはプロジェクト直下の osuccgate.db も探索対象にする
	if exeDir != "" && strings.EqualFold(filepath.Base(exeDir), "bin") && strings.EqualFold(filepath.Base(filepath.Dir(exeDir)), "build") {
		rawCandidates = append(rawCandidates, filepath.Join(exeDir, "..", "..", "osuccgate.db"))
	}
	if cwd != "" {
		rawCandidates = append(rawCandidates,
			filepath.Join(cwd, "osuccgate.db"),
			filepath.Join(cwd, "osuccgate", "osuccgate.db"),
			filepath.Join(cwd, "build", "bin", "osuccgate.db"),
			filepath.Join(cwd, "osuccgate", "build", "bin", "osuccgate.db"),
		)
	}

	seen := make(map[string]bool, len(rawCandidates))
	var bestCandidate string
	bestRecords := 0
	var bestSize int64

	for _, raw := range rawCandidates {
		c := filepath.Clean(raw)
		key := strings.ToLower(c)
		if seen[key] {
			continue
		}
		seen[key] = true

		fi, err := os.Stat(c)
		if err != nil || fi.IsDir() {
			continue
		}
		records := db.CountDBRecords(c)
		if records > bestRecords || (records > 0 && records == bestRecords && fi.Size() > bestSize) {
			bestRecords = records
			bestSize = fi.Size()
			bestCandidate = c
		}
	}
	if bestCandidate != "" && bestRecords > 0 {
		return bestCandidate
	}

	// 3. いずれの候補にもデータが無い場合 (初回起動): 実行ディレクトリまたはカレントディレクトリに新規作成
	if !isTempExe && exeCandidate != "" {
		return exeCandidate
	}
	if cwd != "" {
		return filepath.Join(cwd, "osuccgate.db")
	}
	return "osuccgate.db"
}

// startup is called at application startup
func (a *App) startup(ctx context.Context) {
	a.ctx = ctx

	// データベース保存パスの決定 (実行ディレクトリまたはAppData)
	dbPath := resolveDatabasePath()
	log.Printf("[Startup] Using SQLite database: %s", dbPath)

	// SQLite初期化
	dbMgr, err := db.InitDB(dbPath)
	if err != nil {
		log.Fatalf("Failed to initialize database: %v", err)
	}
	a.dbManager = dbMgr

	// ゲートサービス初期化 & スケジューラ開始
	a.gateService = service.NewGateService(dbMgr)
	a.gateService.SetUpdater(a.updater, a.appVersion)
	a.gateService.StartScheduler()

	// NFC PaSoRi リーダーの監視開始
	a.nfcReader = nfc.NewNFCReader(func(cardID string) {
		// NFCカード検出時のコールバック
		resp := a.gateService.ProcessSwipe(cardID)
		if !resp.IsDebounced {
			// Wailsフロントエンドへイベント通知
			runtime.EventsEmit(a.ctx, "card_swiped", resp)
		}
	})
	a.nfcReader.Start()

	// 大学公式シャトルバス時刻表・学年暦・バス年間カレンダーの分離定期同期サービス起動
	a.busManager = bus.NewScheduleManager(filepath.Dir(dbPath))
	a.busManager.Start()

	// LAN向けWeb管理者サーバーの起動 (ポート 8080)
	a.httpServer = server.NewHTTPServer(a.dbManager, a.gateService, 8080, a.adminPin, assets, a.updater, a.appVersion)
	a.httpServer.SetBusManager(a.busManager)
	a.httpServer.Start()

	// 自動アップデート再起動の直前にHTTPサーバ(ポート8080)等を解放し、新プロセスとのポート競合を防止
	if a.updater != nil {
		a.updater.OnBeforeRestart = func() {
			if a.busManager != nil {
				a.busManager.Stop()
			}
			if a.gateService != nil {
				a.gateService.StopScheduler()
			}
			if a.nfcReader != nil {
				a.nfcReader.Stop()
			}
			if a.httpServer != nil {
				a.httpServer.Stop()
			}
		}
	}
}

// domReady is called after front-end resources have been loaded
func (a *App) domReady(ctx context.Context) {
}

// beforeClose is called when the application is about to quit
func (a *App) beforeClose(ctx context.Context) (prevent bool) {
	return false
}

// shutdown is called at application termination
func (a *App) shutdown(ctx context.Context) {
	if a.busManager != nil {
		a.busManager.Stop()
	}
	if a.gateService != nil {
		a.gateService.StopScheduler()
	}
	if a.nfcReader != nil {
		a.nfcReader.Stop()
	}
	if a.httpServer != nil {
		a.httpServer.Stop()
	}
	if a.dbManager != nil {
		_ = a.dbManager.Close()
	}
}

// ==========================================
// Wails Frontend Bindings
// ==========================================

// ProcessSwipe 磁気カード・キーボード入力・画面入力からの打刻処理
func (a *App) ProcessSwipe(cardID string) *service.SwipeResponse {
	return a.gateService.ProcessSwipe(cardID)
}

// VerifyPIN 管理者PINコードの検証
func (a *App) VerifyPIN(pin string) bool {
	return pin == a.adminPin
}

// GetAvailableFiscalYears 利用可能な年度一覧（降順）を取得
func (a *App) GetAvailableFiscalYears() ([]int, error) {
	return a.dbManager.GetAvailableFiscalYears()
}

// GetCurrentFiscalYear 現在の年度を取得
func (a *App) GetCurrentFiscalYear() int {
	return db.CurrentFiscalYear()
}

// GetDashboardStats ダッシュボード統計データの取得 (年度指定対応)
func (a *App) GetDashboardStats(fiscalYear int) (*db.DashboardStats, error) {
	return a.dbManager.GetDashboardStats(fiscalYear)
}

// GetMonthlyStats 月別・区分別統計データの取得 (01prompt, 19prompt要件、年度指定対応)
func (a *App) GetMonthlyStats(fiscalYear int) (*db.MonthlyStatsResponse, error) {
	return a.dbManager.GetMonthlyStats(fiscalYear)
}

// GetAllUsers 登録ユーザー一覧の取得 (年度指定対応)
func (a *App) GetAllUsers(fiscalYear int) ([]db.RegisteredUser, error) {
	return a.dbManager.GetAllUsers(fiscalYear)
}

// FindUserInAnyFiscalYear 過去年度を含め最新の登録情報を検索 (更新モーダル用)
func (a *App) FindUserInAnyFiscalYear(identifier string) (*db.RegisteredUser, error) {
	return a.dbManager.FindUserInAnyFiscalYear(identifier)
}

// SaveUser ユーザーの登録・更新
func (a *App) SaveUser(user db.RegisteredUser) error {
	return a.dbManager.UpsertUser(&user)
}

// DeleteUser ユーザーの削除 (年度指定対応)
func (a *App) DeleteUser(cardID string, fiscalYear int) error {
	return a.dbManager.DeleteUser(cardID, fiscalYear)
}

// GetRecentLogs 最新の入退室ログを取得 (年度指定対応)
func (a *App) GetRecentLogs(limit int, fiscalYear int) ([]db.AccessLog, error) {
	if limit <= 0 {
		limit = 50
	}
	return a.dbManager.GetRecentLogs(limit, fiscalYear)
}

// GetCurrentInsideUsers 現在在室中ユーザー一覧の取得
func (a *App) GetCurrentInsideUsers() ([]db.UserStatus, error) {
	return a.dbManager.GetCurrentInsideUsers()
}

// ClearAllLogs 全入退室ログの削除（高度な操作）
func (a *App) ClearAllLogs() error {
	return a.dbManager.ClearAllLogs()
}

// ForceExitAllInside 在室中の全利用者を即時一括強制退室（高度な操作）
func (a *App) ForceExitAllInside() (int, error) {
	return a.gateService.ForceExitAllInside()
}

// ExportFiscalYearLogsCSV 指定年度のCSVデータを生成して保存ダイアログを表示
func (a *App) ExportFiscalYearLogsCSV(fiscalYear int) (string, error) {
	csvData, err := a.gateService.GenerateFiscalYearCSV(fiscalYear)
	if err != nil {
		return "", err
	}

	defaultFilename := fmt.Sprintf("access_logs_%d_fiscal_year.csv", fiscalYear)
	savePath, err := runtime.SaveFileDialog(a.ctx, runtime.SaveDialogOptions{
		DefaultFilename: defaultFilename,
		Title:           fmt.Sprintf("%d年度 入退室ログCSVの保存", fiscalYear),
		Filters: []runtime.FileFilter{
			{DisplayName: "CSV Files (*.csv)", Pattern: "*.csv"},
		},
	})
	if err != nil {
		return "", err
	}
	if savePath == "" {
		return "", nil // キャンセルされた場合
	}

	if err := os.WriteFile(savePath, csvData, 0644); err != nil {
		return "", fmt.Errorf("failed to write CSV file: %w", err)
	}

	return savePath, nil
}

// SaveCSVContent 任意のCSV文字列をファイル保存ダイアログ経由でUTF-8(BOM付き)保存する
func (a *App) SaveCSVContent(defaultFilename string, content string) (string, error) {
	if strings.TrimSpace(defaultFilename) == "" {
		defaultFilename = fmt.Sprintf("access_history_%s.csv", time.Now().Format("2006-01-02"))
	}

	savePath, err := runtime.SaveFileDialog(a.ctx, runtime.SaveDialogOptions{
		DefaultFilename: defaultFilename,
		Title:           "CSVファイルの保存",
		Filters: []runtime.FileFilter{
			{DisplayName: "CSV Files (*.csv)", Pattern: "*.csv"},
		},
	})
	if err != nil {
		return "", err
	}
	if savePath == "" {
		return "", nil // キャンセルされた場合
	}

	// UTF-8 BOM (\xEF\xBB\xBF) が先頭になければ付与する
	const utf8BOM = "\xEF\xBB\xBF"
	if !strings.HasPrefix(content, utf8BOM) {
		content = utf8BOM + content
	}

	if err := os.WriteFile(savePath, []byte(content), 0644); err != nil {
		return "", fmt.Errorf("failed to write CSV file: %w", err)
	}

	return savePath, nil
}

// ImportUsersCSV 利用者マスターCSVファイルの選択・インポート
func (a *App) ImportUsersCSV() (string, error) {
	filePath, err := runtime.OpenFileDialog(a.ctx, runtime.OpenDialogOptions{
		Title: "利用者登録CSVファイルの選択",
		Filters: []runtime.FileFilter{
			{DisplayName: "CSV Files (*.csv)", Pattern: "*.csv"},
		},
	})
	if err != nil {
		return "", err
	}
	if filePath == "" {
		return "", nil // キャンセル
	}

	data, err := os.ReadFile(filePath)
	if err != nil {
		return "", fmt.Errorf("ファイルの読み込みに失敗しました: %w", err)
	}

	imported, total, err := a.gateService.ImportUsersCSV(data)
	if err != nil {
		return "", fmt.Errorf("インポート中にエラーが発生しました: %w", err)
	}

	return fmt.Sprintf("利用者CSVのインポートが完了しました（%d 件登録 / 対象 %d 件）", imported, total), nil
}

// ImportLogsCSV 入退室ログCSVファイルの選択・インポート
func (a *App) ImportLogsCSV() (string, error) {
	filePath, err := runtime.OpenFileDialog(a.ctx, runtime.OpenDialogOptions{
		Title: "入退室ログCSVファイルの選択",
		Filters: []runtime.FileFilter{
			{DisplayName: "CSV Files (*.csv)", Pattern: "*.csv"},
		},
	})
	if err != nil {
		return "", err
	}
	if filePath == "" {
		return "", nil // キャンセル
	}

	data, err := os.ReadFile(filePath)
	if err != nil {
		return "", fmt.Errorf("ファイルの読み込みに失敗しました: %w", err)
	}

	imported, total, err := a.gateService.ImportLogsCSV(data)
	if err != nil {
		return "", fmt.Errorf("インポート中にエラーが発生しました: %w", err)
	}

	return fmt.Sprintf("入退室ログCSVのインポートが完了しました（%d 件インポート / 対象 %d 件）", imported, total), nil
}

// ToggleFullscreen フルスクリーン表示の切り替え
func (a *App) ToggleFullscreen() bool {
	if a.ctx == nil {
		return false
	}
	if runtime.WindowIsFullscreen(a.ctx) {
		runtime.WindowUnfullscreen(a.ctx)
		return false
	}
	runtime.WindowFullscreen(a.ctx)
	return true
}

// GetAppVersion アプリケーションのバージョン文字列を取得
func (a *App) GetAppVersion() string {
	return a.appVersion
}

// CheckUpdate 最新バージョンの有無を確認
func (a *App) CheckUpdate() (*updater.ReleaseInfo, error) {
	if a.updater == nil {
		return nil, fmt.Errorf("updater is not initialized")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	return a.updater.CheckForUpdate(ctx)
}

// ApplyUpdate 最新バージョンへの更新を適用して再起動
func (a *App) ApplyUpdate() error {
	if a.updater == nil {
		return fmt.Errorf("updater is not initialized")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
	defer cancel()

	info, err := a.updater.CheckForUpdate(ctx)
	if err != nil {
		return fmt.Errorf("failed to check release before updating: %w", err)
	}
	return a.updater.ApplyUpdate(ctx, info)
}

// DiagnoseLedger 紙台帳との照合・整合性診断を実行する
func (a *App) DiagnoseLedger(fiscalYear int, maxNormalNo int) (*db.LedgerDiagnosis, error) {
	return a.dbManager.DiagnoseLedger(fiscalYear, maxNormalNo)
}

// SaveLedgerAudit 紙台帳との照合チェック結果を履歴に保存する
func (a *App) SaveLedgerAudit(fiscalYear int, checkedCount int, matchedCount int, mismatchCount int, mode string, firstMismatchNo string, note string) (*db.LedgerAuditRecord, error) {
	return a.dbManager.SaveLedgerAudit(&db.LedgerAuditRecord{
		FiscalYear:      fiscalYear,
		CheckedCount:    checkedCount,
		MatchedCount:    matchedCount,
		MismatchCount:   mismatchCount,
		Mode:            mode,
		FirstMismatchNo: firstMismatchNo,
		Note:            note,
	})
}

// PreviewCompactAdminNos 開始番号指定の部分前詰めドライラン結果を返す
func (a *App) PreviewCompactAdminNos(fiscalYear int, startNo int, maxBound int) (*db.CompactionPreview, error) {
	return a.dbManager.PreviewCompactAdminNos(fiscalYear, startNo, maxBound)
}

// ApplyCompactAdminNos 開始番号指定の部分前詰めを実行し、Undoスナップショットを保存する
func (a *App) ApplyCompactAdminNos(fiscalYear int, startNo int, maxBound int) (*db.CompactionResult, error) {
	return a.dbManager.ApplyCompactAdminNos(fiscalYear, startNo, maxBound)
}

// UndoLastCompactAdminNos 直前の部分前詰めをスナップショットから復元する
func (a *App) UndoLastCompactAdminNos(fiscalYear int) (*db.UndoCompactionResult, error) {
	return a.dbManager.UndoLastCompactAdminNos(fiscalYear)
}

// GetBusTimetable 最新の大学発⇒JR住道駅シャトルバス時刻表を返す
func (a *App) GetBusTimetable() *bus.TimetableData {
	if a.busManager == nil {
		return bus.DefaultTimetable()
	}
	return a.busManager.Timetable.GetTimetable()
}

// GetBusScheduleInfo 本日(JST)の自動判定済みバス運行ダイヤ・時刻表・各データソース同期状態を返す
func (a *App) GetBusScheduleInfo() *bus.BusScheduleBundle {
	if a.busManager == nil {
		tt := bus.DefaultTimetable()
		return &bus.BusScheduleBundle{
			Timetable: tt,
			Resolved:  bus.ResolveBusSchedule(bus.NowJST(), tt, nil, nil),
		}
	}
	return a.busManager.GetBundle(bus.NowJST())
}

// RefreshBusTimetable 大学公式サイトから最新シャトルバス時刻表・学年暦・年間カレンダーを手動取得する（クールダウン付き）
func (a *App) RefreshBusTimetable() (*bus.TimetableData, error) {
	if a.busManager == nil {
		return bus.DefaultTimetable(), nil
	}
	ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
	defer cancel()
	bundle, err := a.busManager.RefreshManual(ctx)
	if bundle != nil && bundle.Timetable != nil {
		return bundle.Timetable, err
	}
	return a.busManager.Timetable.GetTimetable(), err
}

// RefreshBusScheduleInfo 時刻表・学年暦・バス公式年間カレンダーを手動更新し、最新の判定済みバンドルを返す
func (a *App) RefreshBusScheduleInfo() (*bus.BusScheduleBundle, error) {
	if a.busManager == nil {
		return a.GetBusScheduleInfo(), nil
	}
	ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
	defer cancel()
	return a.busManager.RefreshManual(ctx)
}
