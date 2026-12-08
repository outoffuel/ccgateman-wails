package service

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"osuccgate/internal/db"
)

func TestGateService_RoleCodesAndForceExit(t *testing.T) {
	tempDir, err := os.MkdirTemp("", "osuccgate_svc_test_*")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tempDir)

	dbPath := filepath.Join(tempDir, "test.db")
	mgr, err := db.InitDB(dbPath)
	if err != nil {
		t.Fatalf("InitDB failed: %v", err)
	}
	defer mgr.Close()

	// 1. 教職員 (RoleCode: 0)
	_ = mgr.UpsertUser(&db.RegisteredUser{
		CardID:   "STAFF001",
		Name:     "教員 先生",
		RoleName: "教職員",
		RoleCode: 0,
	})

	// 2. 学生 (RoleCode: 1)
	_ = mgr.UpsertUser(&db.RegisteredUser{
		CardID:   "STUDENT001",
		Name:     "学生 太郎",
		RoleName: "学生",
		RoleCode: 1,
	})

	// 3. 学生スタッフ (RoleCode: 9)
	_ = mgr.UpsertUser(&db.RegisteredUser{
		CardID:   "STAFFSTUDENT001",
		Name:     "学生 スタッフ次郎",
		RoleName: "学生スタッフ",
		RoleCode: 9,
	})

	svc := NewGateService(mgr)

	// 教職員打刻テスト (RoleCode 0 -> staffEntry)
	resStaff := svc.ProcessSwipe("STAFF001")
	if !resStaff.Success || resStaff.SoundType != "staffEntry" {
		t.Errorf("Expected staffEntry for roleCode 0, got %s", resStaff.SoundType)
	}

	// 学生打刻テスト (RoleCode 1 -> studentEntry)
	resStudent := svc.ProcessSwipe("STUDENT001")
	if !resStudent.Success || resStudent.SoundType != "studentEntry" {
		t.Errorf("Expected studentEntry for roleCode 1, got %s", resStudent.SoundType)
	}

	// 学生スタッフ打刻テスト (RoleCode 9 -> studentEntry)
	resStaffStudent := svc.ProcessSwipe("STAFFSTUDENT001")
	if !resStaffStudent.Success || resStaffStudent.SoundType != "studentEntry" {
		t.Errorf("Expected studentEntry for roleCode 9, got %s", resStaffStudent.SoundType)
	}

	// 現在3人在室中であることを確認
	stats1, _ := mgr.GetDashboardStats()
	if stats1.CurrentInsideCount != 3 {
		t.Fatalf("Expected 3 inside users, got %d", stats1.CurrentInsideCount)
	}

	// 23:00 一括強制退室のテスト
	count, err := svc.ForceExitAllInside()
	if err != nil {
		t.Fatalf("ForceExitAllInside failed: %v", err)
	}
	if count != 3 {
		t.Errorf("Expected 3 users force-exited, got %d", count)
	}

	// 在室者が0人になったことを確認
	stats2, _ := mgr.GetDashboardStats()
	if stats2.CurrentInsideCount != 0 {
		t.Errorf("Expected 0 inside users after force exit, got %d", stats2.CurrentInsideCount)
	}

	// 直近ログ取得の確認 (最新が force_exit であること)
	recentLogs, err := mgr.GetRecentLogs(5)
	if err != nil || len(recentLogs) == 0 {
		t.Fatalf("Failed to get recent logs")
	}
	if recentLogs[0].EventType != "force_exit" {
		t.Errorf("Expected latest log eventType to be 'force_exit', got '%s'", recentLogs[0].EventType)
	}

	// CSVエクスポートで「強制退室」が出力されていることを確認
	currentYear := time.Now().Year()
	csvBytes, err := svc.GenerateFiscalYearCSV(currentYear)
	if err != nil {
		t.Fatalf("GenerateFiscalYearCSV failed: %v", err)
	}
	csvContent := string(csvBytes)
	if !strings.Contains(csvContent, "強制退室") || !strings.Contains(csvContent, "日時,ID,氏名,判定,区分,利用目的,入退室,滞在時間") {
		t.Errorf("CSV should contain '強制退室' and correct headers: %s", csvContent)
	}
}

func TestGateService_CSVImportAndDualAuth(t *testing.T) {
	tempDir, err := os.MkdirTemp("", "osuccgate_csv_test_*")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tempDir)

	dbPath := filepath.Join(tempDir, "test.db")
	mgr, err := db.InitDB(dbPath)
	if err != nil {
		t.Fatalf("InitDB failed: %v", err)
	}
	defer mgr.Close()

	svc := NewGateService(mgr)

	// 1. 新フォーマット利用者CSVインポートテスト
	// 管理番号,登録日,ID,氏名,フリガナ,性別,区分コード(1:学生 9:学生スタッフ 0:教職員),利用目的,連絡先
	userCSV := "\xEF\xBB\xBF管理番号,登録日,ID,氏名,フリガナ,性別,区分コード,利用目的,連絡先\n" +
		"100,2026/04/01,B2026001,山田 太郎,ヤマダ タロウ,男,1,プログラミング自習,090-1111-2222\n" +
		",2026-04-02,B2026002,佐藤 花子,サトウ ハナコ,女,9,受付スタッフ業務,test@example.com\n" +
		",2026/04/03 10:00:00,T9999001,鈴木 一郎,スズキ イチロウ,男,0,研究室利用,\n"

	imported, total, err := svc.ImportUsersCSV([]byte(userCSV))
	if err != nil {
		t.Fatalf("ImportUsersCSV failed: %v", err)
	}
	if imported != 3 || total != 3 {
		t.Errorf("Expected 3 imported users, got imported=%d, total=%d", imported, total)
	}

	// 2. 登録内容および管理番号自動採番の検証
	u1, err := mgr.GetUser("B2026001")
	if err != nil || u1 == nil {
		t.Fatalf("Failed to get user 1 by studentNo: %v", err)
	}
	if u1.AdminNo != "100" || u1.Furigana != "ヤマダ タロウ" || u1.Gender != "男" || u1.RoleCode != 1 || u1.Purpose != "プログラミング自習" || u1.Contact != "090-1111-2222" {
		t.Errorf("Unexpected user 1 data: %+v", u1)
	}

	u2, err := mgr.GetUser("B2026002")
	if err != nil || u2 == nil {
		t.Fatalf("Failed to get user 2 by studentNo: %v", err)
	}
	// 管理番号が空だったため 100 の次の 101 が自動採番されているはず
	if u2.AdminNo != "101" || u2.RoleCode != 9 || u2.RoleName != "学生スタッフ" || u2.Contact != "test@example.com" {
		t.Errorf("Unexpected user 2 data (auto adminNo): %+v", u2)
	}

	u3, err := mgr.GetUser("T9999001")
	if err != nil || u3 == nil {
		t.Fatalf("Failed to get user 3: %v", err)
	}
	// 教職員かつ管理番号が空だったため 999 からカウントダウンで 999 が自動採番されているはず
	if u3.AdminNo != "999" || u3.RoleCode != 0 || u3.RoleName != "教職員" || u3.Purpose != "研究室利用" {
		t.Errorf("Unexpected user 3 data: %+v", u3)
	}

	// 4. ログCSVインポートテスト
	logCSV := "打刻日時,識別ID,氏名,区分,入退室種別,入力方法,滞在時間(秒)\n" +
		"2026-04-01 09:00:00,B2026001,山田 太郎,学生,入室,カード読み取り,0\n" +
		"2026-04-01 10:30:00,B2026001,山田 太郎,学生,退室,カード読み取り,5400\n" +
		"2026-04-01 23:00:00,NFC002,佐藤 花子,学生スタッフ,強制退室,システム自動,3600\n"

	logImported, logTotal, err := svc.ImportLogsCSV([]byte(logCSV))
	if err != nil {
		t.Fatalf("ImportLogsCSV failed: %v", err)
	}
	if logImported != 3 || logTotal != 3 {
		t.Errorf("Expected 3 imported logs, got imported=%d, total=%d", logImported, logTotal)
	}
}

func TestGateService_FiscalYearAndRenewalSwipe(t *testing.T) {
	tempDir, err := os.MkdirTemp("", "osuccgate_fy_test_*")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tempDir)

	dbPath := filepath.Join(tempDir, "test.db")
	mgr, err := db.InitDB(dbPath)
	if err != nil {
		t.Fatalf("InitDB failed: %v", err)
	}
	defer mgr.Close()

	svc := NewGateService(mgr)
	currentFY := db.CurrentFiscalYear()
	pastFY := currentFY - 1

	// 1. 前年度（pastFY）のユーザーを登録
	pastUser := &db.RegisteredUser{
		CardID:     "PAST_CARD_001",
		FiscalYear: pastFY,
		Name:       "昨年度 太郎",
		Furigana:   "サクネンド タロウ",
		RoleName:   "学生",
		RoleCode:   1,
		StudentNo:  "B2025001",
		Purpose:    "プログラミング",
	}
	if err := mgr.UpsertUser(pastUser); err != nil {
		t.Fatalf("Failed to insert past user: %v", err)
	}

	// 2. 今年度未登録カードの打刻判定
	resRenewal := svc.ProcessSwipe("PAST_CARD_001")
	if resRenewal.Success {
		t.Errorf("Expected swipe to fail for past year user in new fiscal year")
	}
	if resRenewal.EventType != "unregistered_renewal" {
		t.Errorf("Expected eventType 'unregistered_renewal', got '%s'", resRenewal.EventType)
	}
	if !strings.Contains(resRenewal.ErrorMessage, "今年度の利用登録が未更新です") || !strings.Contains(resRenewal.ErrorMessage, "昨年度 太郎") {
		t.Errorf("Unexpected error message: %s", resRenewal.ErrorMessage)
	}
	if resRenewal.SoundType != "booboo" {
		t.Errorf("Expected booboo sound, got %s", resRenewal.SoundType)
	}

	// 3. 完全未登録カードの打刻判定
	resUnregistered := svc.ProcessSwipe("UNKNOWN_999")
	if resUnregistered.Success {
		t.Errorf("Expected swipe to fail for unknown card")
	}
	if resUnregistered.EventType != "unregistered" {
		t.Errorf("Expected eventType 'unregistered', got '%s'", resUnregistered.EventType)
	}
	if !strings.Contains(resUnregistered.ErrorMessage, "未登録のカードです") || !strings.Contains(resUnregistered.ErrorMessage, "UNKNOWN_999") {
		t.Errorf("Unexpected error message: %s", resUnregistered.ErrorMessage)
	}
	if resUnregistered.SoundType != "booboo" {
		t.Errorf("Expected booboo sound, got %s", resUnregistered.SoundType)
	}

	// 4. access_logs にスナップショットが記録されているか検証
	logs, err := mgr.GetRecentLogs(10)
	if err != nil || len(logs) < 2 {
		t.Fatalf("Expected at least 2 logs, got %d", len(logs))
	}
	// 最新は UNKNOWN_999
	if logs[0].EventType != "unregistered" || logs[0].CardID != "UNKNOWN_999" {
		t.Errorf("Unexpected latest log: %+v", logs[0])
	}
	// その前は PAST_CARD_001 (今年度未登録)
	if logs[1].EventType != "unregistered_renewal" || logs[1].UserName != "昨年度 太郎" || logs[1].StudentNo != "B2025001" {
		t.Errorf("Unexpected renewal log snapshot: %+v", logs[1])
	}

	// 5. 在室者数・月別統計から未登録打刻が除外されていることを検証
	stats, err := mgr.GetDashboardStats()
	if err != nil {
		t.Fatalf("GetDashboardStats failed: %v", err)
	}
	if stats.CurrentInsideCount != 0 {
		t.Errorf("CurrentInsideCount should be 0, got %d", stats.CurrentInsideCount)
	}
	if stats.TodayLogCount != 0 {
		t.Errorf("TodayLogCount should be 0 (unregistered excluded), got %d", stats.TodayLogCount)
	}

	// 6. 今年度への登録更新 (ワンクリック更新の動作検証)
	currentUser := &db.RegisteredUser{
		CardID:     pastUser.CardID,
		FiscalYear: currentFY,
		Name:       pastUser.Name,
		Furigana:   pastUser.Furigana,
		RoleName:   pastUser.RoleName,
		RoleCode:   pastUser.RoleCode,
		StudentNo:  pastUser.StudentNo,
		Purpose:    pastUser.Purpose,
	}
	if err := mgr.UpsertUser(currentUser); err != nil {
		t.Fatalf("Failed to upsert user for current fiscal year: %v", err)
	}

	// 今年度登録後の打刻 -> デバウンス待機後に打刻して成功することを確認
	time.Sleep(2100 * time.Millisecond)
	resCurrent := svc.ProcessSwipe("PAST_CARD_001")
	if !resCurrent.Success {
		t.Errorf("Expected swipe to succeed after renewal, got error: %s", resCurrent.ErrorMessage)
	}
	if resCurrent.EventType != "entry" {
		t.Errorf("Expected eventType 'entry', got '%s'", resCurrent.EventType)
	}

	// 7. 未登録カード (UNKNOWN_999) を新規登録した際、過去ログにユーザー情報が適応されるか検証 (43prompt要件)
	newUnknownUser := &db.RegisteredUser{
		CardID:     "UNKNOWN_999",
		FiscalYear: currentFY,
		Name:       "新規 太郎",
		Furigana:   "シンキ タロウ",
		RoleName:   "学生",
		RoleCode:   1,
		StudentNo:  "B2026999",
		Purpose:    "自習・研究",
	}
	if err := mgr.UpsertUser(newUnknownUser); err != nil {
		t.Fatalf("Failed to upsert new user: %v", err)
	}

	logsAfterAdapt, err := mgr.GetRecentLogs(10)
	if err != nil {
		t.Fatalf("Failed to get logs after adaptation: %v", err)
	}
	var adaptedLog *db.AccessLog
	for i := range logsAfterAdapt {
		if logsAfterAdapt[i].CardID == "UNKNOWN_999" && logsAfterAdapt[i].EventType == "unregistered" {
			adaptedLog = &logsAfterAdapt[i]
			break
		}
	}
	if adaptedLog == nil {
		t.Fatalf("Expected to find unregistered log for UNKNOWN_999")
	}
	if adaptedLog.UserName != "新規 太郎" {
		t.Errorf("Expected adapted UserName '新規 太郎', got '%s'", adaptedLog.UserName)
	}
	if adaptedLog.StudentNo != "B2026999" {
		t.Errorf("Expected adapted StudentNo 'B2026999', got '%s'", adaptedLog.StudentNo)
	}
	if adaptedLog.Purpose != "自習・研究" {
		t.Errorf("Expected adapted Purpose '自習・研究', got '%s'", adaptedLog.Purpose)
	}
}
