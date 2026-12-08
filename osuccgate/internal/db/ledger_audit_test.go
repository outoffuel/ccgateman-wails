package db

import (
	"fmt"
	"path/filepath"
	"testing"
)

func TestLedgerAudit_DiagnoseCompactAndUndo(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "audit_test.db")
	mgr, err := InitDB(dbPath)
	if err != nil {
		t.Fatalf("InitDB failed: %v", err)
	}
	defer mgr.Close()

	// 2026年度: 1..171 + (欠番 172,173,174) + 175,176 + (欠番 177) + 178,179,180 + 特別枠 296..299
	missing := map[int]bool{172: true, 173: true, 174: true, 177: true}
	var seed []RegisteredUser
	for n := 1; n <= 180; n++ {
		if missing[n] {
			continue
		}
		seed = append(seed, RegisteredUser{
			CardID:     fmt.Sprintf("CARD26_%04d", n),
			FiscalYear: 2026,
			StudentNo:  fmt.Sprintf("S26%04d", n),
			Name:       fmt.Sprintf("テスト 太郎%d", n),
			RoleName:   "学生",
			RoleCode:   1,
			AdminNo:    fmt.Sprintf("%d", n),
		})
	}
	for n := 296; n <= 299; n++ {
		seed = append(seed, RegisteredUser{
			CardID:     fmt.Sprintf("STAFF26_%04d", n),
			FiscalYear: 2026,
			StudentNo:  fmt.Sprintf("T26%04d", n),
			Name:       fmt.Sprintf("職員 %d", n),
			RoleName:   "教職員",
			RoleCode:   0,
			AdminNo:    fmt.Sprintf("%d", n),
		})
	}
	// 別年度 (2025年度)
	seed = append(seed, RegisteredUser{
		CardID:     "CARD25_0001",
		FiscalYear: 2025,
		StudentNo:  "S250001",
		Name:       "昨年度 太郎",
		RoleName:   "学生",
		RoleCode:   1,
		AdminNo:    "5",
	})
	if _, err := mgr.ImportUsers(seed, 2026); err != nil {
		t.Fatalf("ImportUsers failed: %v", err)
	}

	// 1. 整合性診断 (特別枠296..299が分離され、170番台の欠番4件が検出される)
	diag, err := mgr.DiagnoseLedger(2026, 0)
	if err != nil {
		t.Fatalf("DiagnoseLedger failed: %v", err)
	}
	if diag.NormalBandMax != 180 {
		t.Fatalf("expected NormalBandMax=180, got %d", diag.NormalBandMax)
	}
	if len(diag.SpecialBandNumbers) != 4 {
		t.Fatalf("expected 4 special band numbers, got %v", diag.SpecialBandNumbers)
	}
	wantMissing := []int{172, 173, 174, 177}
	if len(diag.MissingNumbers) != len(wantMissing) {
		t.Fatalf("expected missing %v, got %v", wantMissing, diag.MissingNumbers)
	}
	for i, w := range wantMissing {
		if diag.MissingNumbers[i] != w {
			t.Fatalf("missing[%d]=%d, want %d", i, diag.MissingNumbers[i], w)
		}
	}

	// 2. 照合履歴保存
	savedAudit, err := mgr.SaveLedgerAudit(&LedgerAuditRecord{
		FiscalYear:      2026,
		CheckedCount:    5,
		MatchedCount:    4,
		MismatchCount:   1,
		Mode:            "spot_check",
		FirstMismatchNo: "175",
		Note:            "170番台に欠番確認",
	})
	if err != nil || savedAudit.ID <= 0 {
		t.Fatalf("SaveLedgerAudit failed: %v", err)
	}

	// 3. ドライラン (開始番号170, 上限180)
	preview, err := mgr.PreviewCompactAdminNos(2026, 170, 180)
	if err != nil {
		t.Fatalf("PreviewCompactAdminNos failed: %v", err)
	}
	if len(preview.Changes) != 5 {
		t.Fatalf("expected 5 compaction changes, got %d: %+v", len(preview.Changes), preview.Changes)
	}
	if preview.Changes[0].OldAdminNo != "175" || preview.Changes[0].NewAdminNo != "172" {
		t.Fatalf("unexpected first change: %+v", preview.Changes[0])
	}

	// ドライラン後はDBが変わっていないこと
	u175Before, _ := mgr.GetUser("CARD26_0175", 2026)
	if u175Before == nil || u175Before.AdminNo != "175" {
		t.Fatalf("dry-run modified DB! got %+v", u175Before)
	}

	// 4. 部分前詰め実行
	applyRes, err := mgr.ApplyCompactAdminNos(2026, 170, 180)
	if err != nil {
		t.Fatalf("ApplyCompactAdminNos failed: %v", err)
	}
	if applyRes.UpdatedCount != 5 || applyRes.BatchID == "" {
		t.Fatalf("unexpected apply result: %+v", applyRes)
	}

	// 1..169と特別枠296..299、2025年度が保護され、欠番が0になっていること
	diagAfter, err := mgr.DiagnoseLedger(2026, 0)
	if err != nil {
		t.Fatalf("DiagnoseLedger after compact failed: %v", err)
	}
	if len(diagAfter.MissingNumbers) != 0 {
		t.Fatalf("expected 0 missing numbers after compaction, got %v", diagAfter.MissingNumbers)
	}
	if diagAfter.NormalBandMax != 176 {
		t.Fatalf("expected NormalBandMax=176, got %d", diagAfter.NormalBandMax)
	}
	if diagAfter.LatestUndoBatch == nil || diagAfter.LatestUndoBatch.Count != 5 {
		t.Fatalf("expected LatestUndoBatch with count 5, got %+v", diagAfter.LatestUndoBatch)
	}
	u296, _ := mgr.GetUser("STAFF26_0296", 2026)
	if u296 == nil || u296.AdminNo != "296" {
		t.Fatalf("special band user 296 was modified: %+v", u296)
	}
	u2025, _ := mgr.GetUser("CARD25_0001", 2025)
	if u2025 == nil || u2025.AdminNo != "5" {
		t.Fatalf("FY2025 user was modified: %+v", u2025)
	}

	// 5. 新規登録時に特別枠299+1=300ではなく通常帯の177が自動採番されること
	if err := mgr.UpsertUser(&RegisteredUser{
		CardID:     "CARD26_NEW",
		FiscalYear: 2026,
		StudentNo:  "S26NEW",
		Name:       "新規 ユーザー",
		RoleName:   "学生",
		RoleCode:   1,
	}); err != nil {
		t.Fatalf("UpsertUser new failed: %v", err)
	}
	uNew, _ := mgr.GetUser("CARD26_NEW", 2026)
	if uNew == nil || uNew.AdminNo != "177" {
		t.Fatalf("expected next auto AdminNo=177 (not 300), got %+v", uNew)
	}
	// 既存ユーザーをAdminNo空欄で再保存しても既存番号177が維持されること
	if err := mgr.UpsertUser(&RegisteredUser{
		CardID:     "CARD26_NEW",
		FiscalYear: 2026,
		StudentNo:  "S26NEW",
		Name:       "新規 ユーザー改",
		RoleName:   "学生",
		RoleCode:   1,
		AdminNo:    "",
	}); err != nil {
		t.Fatalf("UpsertUser edit failed: %v", err)
	}
	uNewEdited, _ := mgr.GetUser("CARD26_NEW", 2026)
	if uNewEdited == nil || uNewEdited.AdminNo != "177" {
		t.Fatalf("expected edited user to preserve AdminNo=177, got %+v", uNewEdited)
	}

	// 新規テストユーザーを削除してからUndo復元を検証
	_ = mgr.DeleteUser("CARD26_NEW", 2026)

	// 6. Undo復元
	undoRes, err := mgr.UndoLastCompactAdminNos(2026)
	if err != nil {
		t.Fatalf("UndoLastCompactAdminNos failed: %v", err)
	}
	if undoRes.RestoredCount != 5 {
		t.Fatalf("expected RestoredCount=5, got %d", undoRes.RestoredCount)
	}
	u175Restored, _ := mgr.GetUser("CARD26_0175", 2026)
	if u175Restored == nil || u175Restored.AdminNo != "175" {
		t.Fatalf("expected restored AdminNo=175, got %+v", u175Restored)
	}
	diagRestored, _ := mgr.DiagnoseLedger(2026, 0)
	if len(diagRestored.MissingNumbers) != 4 {
		t.Fatalf("expected 4 missing numbers restored, got %v", diagRestored.MissingNumbers)
	}
}

func TestFacultyAdminNo_CountdownFrom999(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "faculty_countdown.db")
	mgr, err := InitDB(dbPath)
	if err != nil {
		t.Fatalf("InitDB failed: %v", err)
	}

	// 教職員2名・学生2名を新規登録（admin_no 未指定）
	if err := mgr.UpsertUser(&RegisteredUser{CardID: "T001", FiscalYear: 2026, StudentNo: "T001", Name: "教員 一郎", RoleName: "教職員", RoleCode: 0}); err != nil {
		t.Fatalf("upsert T001: %v", err)
	}
	if err := mgr.UpsertUser(&RegisteredUser{CardID: "S001", FiscalYear: 2026, StudentNo: "S001", Name: "学生 一郎", RoleName: "学生", RoleCode: 1}); err != nil {
		t.Fatalf("upsert S001: %v", err)
	}
	if err := mgr.UpsertUser(&RegisteredUser{CardID: "T002", FiscalYear: 2026, StudentNo: "T002", Name: "教員 二郎", RoleName: "教職員", RoleCode: 0}); err != nil {
		t.Fatalf("upsert T002: %v", err)
	}
	if err := mgr.UpsertUser(&RegisteredUser{CardID: "S002", FiscalYear: 2026, StudentNo: "S002", Name: "学生 二郎", RoleName: "学生", RoleCode: 1}); err != nil {
		t.Fatalf("upsert S002: %v", err)
	}

	t1, _ := mgr.GetUser("T001", 2026)
	t2, _ := mgr.GetUser("T002", 2026)
	s1, _ := mgr.GetUser("S001", 2026)
	s2, _ := mgr.GetUser("S002", 2026)

	if t1.AdminNo != "999" || t2.AdminNo != "998" {
		t.Fatalf("expected faculty 999, 998; got %q, %q", t1.AdminNo, t2.AdminNo)
	}
	if s1.AdminNo != "1" || s2.AdminNo != "2" {
		t.Fatalf("expected students 1, 2 (not 1000); got %q, %q", s1.AdminNo, s2.AdminNo)
	}

	// 既存DBの旧教職員番号 (296) を再起動時マイグレーションで 997 へ自動配置できること
	if _, err := mgr.ImportUsers([]RegisteredUser{
		{CardID: "T003", FiscalYear: 2026, StudentNo: "T003", Name: "教員 三郎", RoleName: "教職員", RoleCode: 0, AdminNo: "296"},
	}, 2026); err != nil {
		t.Fatalf("import legacy faculty: %v", err)
	}
	mgr.Close()

	mgr2, err := InitDB(dbPath)
	if err != nil {
		t.Fatalf("re-InitDB failed: %v", err)
	}
	defer mgr2.Close()

	t3, _ := mgr2.GetUser("T003", 2026)
	if t3 == nil || t3.AdminNo != "997" {
		t.Fatalf("expected migrated legacy faculty T003 -> 997, got %+v", t3)
	}

	// GetAllUsers が No 昇順 (1, 2, 997, 998, 999) で返ること
	all, err := mgr2.GetAllUsers(2026)
	if err != nil {
		t.Fatalf("GetAllUsers failed: %v", err)
	}
	wantOrder := []string{"1", "2", "997", "998", "999"}
	if len(all) != len(wantOrder) {
		t.Fatalf("got %d users, want %d", len(all), len(wantOrder))
	}
	for i, w := range wantOrder {
		if all[i].AdminNo != w {
			t.Fatalf("all[%d].AdminNo=%q, want %q", i, all[i].AdminNo, w)
		}
	}
}
