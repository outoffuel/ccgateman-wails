package db

import (
	"fmt"
	"sort"
	"strconv"
	"strings"
	"time"
)

// LedgerSampleUser 照合チェック・二分探索用の軽量ユーザー情報
type LedgerSampleUser struct {
	CardID     string `json:"cardId"`
	StudentNo  string `json:"studentNo"`
	Name       string `json:"name"`
	Furigana   string `json:"furigana"`
	RoleName   string `json:"roleName"`
	AdminNo    string `json:"adminNo"`
	AdminNoInt int    `json:"adminNoInt"`
	CreatedAt  string `json:"createdAt"`
}

// LedgerOrderInversion 登録番号と登録日の逆転検知アイテム
type LedgerOrderInversion struct {
	PrevAdminNo   string `json:"prevAdminNo"`
	PrevName      string `json:"prevName"`
	PrevCreatedAt string `json:"prevCreatedAt"`
	CurrAdminNo   string `json:"currAdminNo"`
	CurrName      string `json:"currName"`
	CurrCreatedAt string `json:"currCreatedAt"`
}

// LedgerAuditRecord 紙台帳との照合実施履歴
type LedgerAuditRecord struct {
	ID              int64  `json:"id"`
	FiscalYear      int    `json:"fiscalYear"`
	CheckedCount    int    `json:"checkedCount"`
	MatchedCount    int    `json:"matchedCount"`
	MismatchCount   int    `json:"mismatchCount"`
	Mode            string `json:"mode"` // "spot_check" | "binary_search"
	FirstMismatchNo string `json:"firstMismatchNo"`
	Note            string `json:"note"`
	CreatedAt       string `json:"createdAt"`
}

// UndoBatchSummary 元に戻せる最新の前詰めバッチ情報
type UndoBatchSummary struct {
	BatchID    string `json:"batchId"`
	FiscalYear int    `json:"fiscalYear"`
	Count      int    `json:"count"`
	CreatedAt  string `json:"createdAt"`
}

// LedgerDiagnosis 台帳整合性診断レスポンス
type LedgerDiagnosis struct {
	FiscalYear         int                    `json:"fiscalYear"`
	TotalUsers         int                    `json:"totalUsers"`
	NumericUsers       int                    `json:"numericUsers"`
	NormalBandMax      int                    `json:"normalBandMax"`
	SpecialBandNumbers []int                  `json:"specialBandNumbers"`
	MissingNumbers     []int                  `json:"missingNumbers"`
	DuplicateNumbers   []string               `json:"duplicateNumbers"`
	EmptyAdminNoUsers  []LedgerSampleUser     `json:"emptyAdminNoUsers"`
	OrderInversions    []LedgerOrderInversion `json:"orderInversions"`
	OrderedUsers       []LedgerSampleUser     `json:"orderedUsers"`
	LastAudit          *LedgerAuditRecord     `json:"lastAudit,omitempty"`
	DaysSinceLastAudit int                    `json:"daysSinceLastAudit"`
	RecentAudits       []LedgerAuditRecord    `json:"recentAudits"`
	LatestUndoBatch    *UndoBatchSummary      `json:"latestUndoBatch,omitempty"`
}

// AdminNoChange 前詰めによる変更1件分の差分
type AdminNoChange struct {
	CardID     string `json:"cardId"`
	StudentNo  string `json:"studentNo"`
	Name       string `json:"name"`
	OldAdminNo string `json:"oldAdminNo"`
	NewAdminNo string `json:"newAdminNo"`
}

// CompactionPreview 部分前詰めドライラン結果
type CompactionPreview struct {
	FiscalYear     int             `json:"fiscalYear"`
	StartNo        int             `json:"startNo"`
	MaxBound       int             `json:"maxBound"`
	Changes        []AdminNoChange `json:"changes"`
	UnchangedCount int             `json:"unchangedCount"`
	ResultNextNo   int             `json:"resultNextNo"`
}

// CompactionResult 部分前詰め実行結果
type CompactionResult struct {
	BatchID      string          `json:"batchId"`
	FiscalYear   int             `json:"fiscalYear"`
	UpdatedCount int             `json:"updatedCount"`
	Changes      []AdminNoChange `json:"changes"`
}

// UndoCompactionResult 前詰め復元（Undo）結果
type UndoCompactionResult struct {
	BatchID       string `json:"batchId"`
	FiscalYear    int    `json:"fiscalYear"`
	RestoredCount int    `json:"restoredCount"`
}

// detectNormalBandMax 通常連番帯の上限と孤立した上位特別枠（例: 1..180 と 296..299 のように50以上の大断絶がある場合）を判定する
func detectNormalBandMax(sortedNums []int) (normalMax int, specialBand []int) {
	if len(sortedNums) == 0 {
		return 0, []int{}
	}
	unique := make([]int, 0, len(sortedNums))
	for _, n := range sortedNums {
		if n <= 0 {
			continue
		}
		if len(unique) == 0 || unique[len(unique)-1] != n {
			unique = append(unique, n)
		}
	}
	if len(unique) == 0 {
		return 0, []int{}
	}

	// 通常帯（先頭から10件以上）の後に50以上の大きな断絶があり、上位側が少数の特別枠(30件以下)なら分離する
	const largeGapThreshold = 50
	const minNormalCount = 10
	const maxSpecialCluster = 30

	for i := minNormalCount - 1; i < len(unique)-1; i++ {
		if unique[i+1]-unique[i] >= largeGapThreshold {
			remaining := len(unique) - (i + 1)
			if remaining > 0 && remaining <= maxSpecialCluster {
				return unique[i], append([]int{}, unique[i+1:]...)
			}
		}
	}
	return unique[len(unique)-1], []int{}
}

// isFacultyRole 教職員区分かどうかを判定する (role_code == 0 または role_name == "教職員")
func isFacultyRole(roleCode int, roleName string) bool {
	return roleCode == 0 || strings.TrimSpace(roleName) == "教職員"
}

const (
	facultyAdminNoStart = 999
	facultyAdminNoMin   = 900
)

// nextAutoAdminNoForRoleLocked 区分に応じた安全な自動採番値を返す
// - 教職員: 999 からカウントダウン (999, 998, 997, ...)
// - 学生・学生スタッフ: 教職員枠・孤立した特別枠を除いた通常帯の最大値 + 1
func (m *DBManager) nextAutoAdminNoForRoleLocked(fy int, isFaculty bool) int {
	rows, err := m.db.Query("SELECT admin_no, role_code, role_name FROM registered_users WHERE fiscal_year = ? AND admin_no != ''", fy)
	if err != nil {
		if isFaculty {
			return facultyAdminNoStart
		}
		return 1
	}
	defer rows.Close()

	var studentNums []int
	present := make(map[int]bool)
	for rows.Next() {
		var s, roleName string
		var roleCode int
		if err := rows.Scan(&s, &roleCode, &roleName); err == nil {
			if n, convErr := strconv.Atoi(strings.TrimSpace(s)); convErr == nil && n > 0 {
				present[n] = true
				if !isFacultyRole(roleCode, roleName) && n < facultyAdminNoMin {
					studentNums = append(studentNums, n)
				}
			}
		}
	}

	if isFaculty {
		candidate := facultyAdminNoStart
		for candidate >= 1 && present[candidate] {
			candidate--
		}
		if candidate < 1 {
			candidate = facultyAdminNoStart + 1
			for present[candidate] {
				candidate++
			}
		}
		return candidate
	}

	if len(studentNums) == 0 {
		candidate := 1
		for present[candidate] {
			candidate++
		}
		return candidate
	}
	sort.Ints(studentNums)
	normalMax, _ := detectNormalBandMax(studentNums)
	candidate := normalMax + 1
	for present[candidate] {
		candidate++
	}
	return candidate
}

// NextFacultyAdminNo 指定年度の教職員向け次の管理番号 (999カウントダウン) を取得
func (m *DBManager) NextFacultyAdminNo(fiscalYears ...int) int {
	m.mu.RLock()
	defer m.mu.RUnlock()

	fy := CurrentFiscalYear()
	if len(fiscalYears) > 0 && fiscalYears[0] > 0 {
		fy = fiscalYears[0]
	}
	return m.nextAutoAdminNoForRoleLocked(fy, true)
}

// migrateFacultyAdminNosLocked 既存の教職員で 900〜999 帯に配置されていないレコードを 999 からカウントダウンへ自動配置する
func (m *DBManager) migrateFacultyAdminNosLocked() error {
	fyRows, err := m.db.Query("SELECT DISTINCT fiscal_year FROM registered_users")
	if err != nil {
		return err
	}
	var years []int
	for fyRows.Next() {
		var fy int
		if err := fyRows.Scan(&fy); err == nil && fy > 0 {
			years = append(years, fy)
		}
	}
	fyRows.Close()

	for _, fy := range years {
		rows, err := m.db.Query(`
			SELECT card_id, admin_no, role_code, role_name
			FROM registered_users
			WHERE fiscal_year = ?
			ORDER BY created_at ASC, CAST(admin_no AS INTEGER) ASC, rowid ASC
		`, fy)
		if err != nil {
			return err
		}

		type facultyTarget struct {
			cardID string
		}
		used := make(map[int]bool)
		var toAssign []facultyTarget

		for rows.Next() {
			var cardID, adminNo, roleName string
			var roleCode int
			if scanErr := rows.Scan(&cardID, &adminNo, &roleCode, &roleName); scanErr != nil {
				rows.Close()
				return scanErr
			}
			n, convErr := strconv.Atoi(strings.TrimSpace(adminNo))
			if isFacultyRole(roleCode, roleName) {
				if convErr == nil && n >= facultyAdminNoMin && n <= facultyAdminNoStart && !used[n] {
					used[n] = true
				} else {
					toAssign = append(toAssign, facultyTarget{cardID: cardID})
				}
			} else if convErr == nil && n > 0 {
				used[n] = true
			}
		}
		rows.Close()

		if len(toAssign) == 0 {
			continue
		}

		tx, err := m.db.Begin()
		if err != nil {
			return err
		}
		stmt, err := tx.Prepare("UPDATE registered_users SET admin_no = ? WHERE fiscal_year = ? AND card_id = ?")
		if err != nil {
			tx.Rollback()
			return err
		}
		nextNo := facultyAdminNoStart
		for _, target := range toAssign {
			for nextNo >= 1 && used[nextNo] {
				nextNo--
			}
			used[nextNo] = true
			if _, err := stmt.Exec(strconv.Itoa(nextNo), fy, target.cardID); err != nil {
				stmt.Close()
				tx.Rollback()
				return err
			}
			nextNo--
		}
		stmt.Close()
		if err := tx.Commit(); err != nil {
			return err
		}
	}
	return nil
}

// DiagnoseLedger 指定年度の登録番号整合性を診断し、スポットチェック・二分探索用の整列済み一覧と照合履歴を返す
func (m *DBManager) DiagnoseLedger(fiscalYear int, maxNormalNo int) (*LedgerDiagnosis, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	fy := fiscalYear
	if fy <= 0 {
		fy = CurrentFiscalYear()
	}

	rows, err := m.db.Query(`
		SELECT card_id, student_no, name, furigana, role_name, role_code, admin_no, created_at
		FROM registered_users
		WHERE fiscal_year = ?
		ORDER BY rowid ASC
	`, fy)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	diag := &LedgerDiagnosis{
		FiscalYear:         fy,
		SpecialBandNumbers: []int{},
		MissingNumbers:     []int{},
		DuplicateNumbers:   []string{},
		EmptyAdminNoUsers:  []LedgerSampleUser{},
		OrderInversions:    []LedgerOrderInversion{},
		OrderedUsers:       []LedgerSampleUser{},
		DaysSinceLastAudit: -1,
		RecentAudits:       []LedgerAuditRecord{},
	}

	adminNoCounts := make(map[string]int)
	var numericUsers []LedgerSampleUser
	var studentNums []int
	var facultyNums []int

	for rows.Next() {
		var u LedgerSampleUser
		var roleCode int
		if err := rows.Scan(&u.CardID, &u.StudentNo, &u.Name, &u.Furigana, &u.RoleName, &roleCode, &u.AdminNo, &u.CreatedAt); err != nil {
			return nil, err
		}
		diag.TotalUsers++
		trimmed := strings.TrimSpace(u.AdminNo)
		u.AdminNo = trimmed
		if trimmed == "" {
			diag.EmptyAdminNoUsers = append(diag.EmptyAdminNoUsers, u)
			continue
		}
		adminNoCounts[trimmed]++
		if n, convErr := strconv.Atoi(trimmed); convErr == nil && n > 0 {
			u.AdminNoInt = n
			numericUsers = append(numericUsers, u)
			if isFacultyRole(roleCode, u.RoleName) || n >= facultyAdminNoMin {
				facultyNums = append(facultyNums, n)
			} else {
				studentNums = append(studentNums, n)
			}
		}
	}
	rows.Close()

	diag.NumericUsers = len(numericUsers)

	// 重複番号の抽出
	for no, cnt := range adminNoCounts {
		if cnt > 1 {
			diag.DuplicateNumbers = append(diag.DuplicateNumbers, no)
		}
	}
	sort.Slice(diag.DuplicateNumbers, func(i, j int) bool {
		ni, ei := strconv.Atoi(diag.DuplicateNumbers[i])
		nj, ej := strconv.Atoi(diag.DuplicateNumbers[j])
		if ei == nil && ej == nil {
			return ni < nj
		}
		return diag.DuplicateNumbers[i] < diag.DuplicateNumbers[j]
	})

	// 数値番号順にソート（同番号は作成日時順）
	sort.SliceStable(numericUsers, func(i, j int) bool {
		if numericUsers[i].AdminNoInt != numericUsers[j].AdminNoInt {
			return numericUsers[i].AdminNoInt < numericUsers[j].AdminNoInt
		}
		return numericUsers[i].CreatedAt < numericUsers[j].CreatedAt
	})
	diag.OrderedUsers = numericUsers

	// 通常連番帯と特別枠（教職員999カウントダウン枠含む）の判定、および欠番の算出
	sort.Ints(studentNums)
	specialSet := make(map[int]bool)
	for _, n := range facultyNums {
		specialSet[n] = true
	}

	normalMax := maxNormalNo
	if normalMax > 0 {
		for _, n := range studentNums {
			if n > normalMax {
				specialSet[n] = true
			}
		}
	} else {
		var detectedSpecial []int
		normalMax, detectedSpecial = detectNormalBandMax(studentNums)
		for _, n := range detectedSpecial {
			specialSet[n] = true
		}
	}
	for n := range specialSet {
		diag.SpecialBandNumbers = append(diag.SpecialBandNumbers, n)
	}
	sort.Ints(diag.SpecialBandNumbers)
	diag.NormalBandMax = normalMax

	present := make(map[int]bool, len(studentNums)+len(facultyNums))
	for _, n := range studentNums {
		present[n] = true
	}
	for _, n := range facultyNums {
		present[n] = true
	}
	for n := 1; n <= normalMax; n++ {
		if !present[n] {
			diag.MissingNumbers = append(diag.MissingNumbers, n)
		}
	}

	// 登録番号と登録日（YYYY-MM-DD）の逆転を検出（通常帯内のみ、最大20件）
	var prevUser *LedgerSampleUser
	for i := range numericUsers {
		curr := &numericUsers[i]
		if normalMax > 0 && curr.AdminNoInt > normalMax {
			continue
		}
		currDay := extractDatePrefix(curr.CreatedAt)
		if prevUser != nil && currDay != "" {
			prevDay := extractDatePrefix(prevUser.CreatedAt)
			if prevDay != "" && currDay < prevDay {
				if len(diag.OrderInversions) < 20 {
					diag.OrderInversions = append(diag.OrderInversions, LedgerOrderInversion{
						PrevAdminNo:   prevUser.AdminNo,
						PrevName:      prevUser.Name,
						PrevCreatedAt: prevDay,
						CurrAdminNo:   curr.AdminNo,
						CurrName:      curr.Name,
						CurrCreatedAt: currDay,
					})
				}
			}
		}
		prevUser = curr
	}

	// 直近の照合履歴を取得
	auditRows, err := m.db.Query(`
		SELECT id, fiscal_year, checked_count, matched_count, mismatch_count, mode, first_mismatch_no, note, created_at
		FROM ledger_audit_logs
		WHERE fiscal_year = ?
		ORDER BY id DESC
		LIMIT 10
	`, fy)
	if err == nil {
		for auditRows.Next() {
			var rec LedgerAuditRecord
			if scanErr := auditRows.Scan(&rec.ID, &rec.FiscalYear, &rec.CheckedCount, &rec.MatchedCount, &rec.MismatchCount, &rec.Mode, &rec.FirstMismatchNo, &rec.Note, &rec.CreatedAt); scanErr == nil {
				diag.RecentAudits = append(diag.RecentAudits, rec)
			}
		}
		auditRows.Close()
	}
	if len(diag.RecentAudits) > 0 {
		last := diag.RecentAudits[0]
		diag.LastAudit = &last
		if ts, parseErr := time.Parse(time.RFC3339, last.CreatedAt); parseErr == nil {
			days := int(time.Since(ts).Hours() / 24)
			if days < 0 {
				days = 0
			}
			diag.DaysSinceLastAudit = days
		}
	}

	// Undo 可能な最新スナップショットバッチを確認
	var batchID, batchCreated string
	var batchCount int
	err = m.db.QueryRow(`
		SELECT batch_id, COUNT(*), MAX(created_at)
		FROM admin_no_renumber_snapshots
		WHERE fiscal_year = ?
		GROUP BY batch_id
		ORDER BY MAX(created_at) DESC, batch_id DESC
		LIMIT 1
	`, fy).Scan(&batchID, &batchCount, &batchCreated)
	if err == nil && batchID != "" && batchCount > 0 {
		diag.LatestUndoBatch = &UndoBatchSummary{
			BatchID:    batchID,
			FiscalYear: fy,
			Count:      batchCount,
			CreatedAt:  batchCreated,
		}
	}

	return diag, nil
}

func extractDatePrefix(ts string) string {
	s := strings.TrimSpace(ts)
	if len(s) >= 10 {
		return s[:10]
	}
	return ""
}

// SaveLedgerAudit 台帳照合チェックの結果をDBに保存する
func (m *DBManager) SaveLedgerAudit(rec *LedgerAuditRecord) (*LedgerAuditRecord, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	if rec == nil {
		return nil, fmt.Errorf("audit record is nil")
	}
	fy := rec.FiscalYear
	if fy <= 0 {
		fy = CurrentFiscalYear()
	}
	mode := strings.TrimSpace(rec.Mode)
	if mode == "" {
		mode = "spot_check"
	}
	nowStr := time.Now().Format(time.RFC3339)

	res, err := m.db.Exec(`
		INSERT INTO ledger_audit_logs (fiscal_year, checked_count, matched_count, mismatch_count, mode, first_mismatch_no, note, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?)
	`, fy, rec.CheckedCount, rec.MatchedCount, rec.MismatchCount, mode, strings.TrimSpace(rec.FirstMismatchNo), strings.TrimSpace(rec.Note), nowStr)
	if err != nil {
		return nil, err
	}
	id, _ := res.LastInsertId()
	saved := *rec
	saved.ID = id
	saved.FiscalYear = fy
	saved.Mode = mode
	saved.CreatedAt = nowStr
	return &saved, nil
}

// buildCompactionPlanLocked 指定範囲の部分前詰め差分を計算する (呼び出し元でロック保持必須)
func (m *DBManager) buildCompactionPlanLocked(fy int, startNo int, maxBound int) (*CompactionPreview, error) {
	if fy <= 0 {
		fy = CurrentFiscalYear()
	}
	if startNo < 1 {
		startNo = 1
	}

	rows, err := m.db.Query(`
		SELECT card_id, student_no, name, admin_no, role_code, role_name, created_at, rowid
		FROM registered_users
		WHERE fiscal_year = ?
		ORDER BY rowid ASC
	`, fy)
	if err != nil {
		return nil, err
	}

	type rowItem struct {
		cardID    string
		studentNo string
		name      string
		adminNo   string
		roleCode  int
		roleName  string
		num       int
		createdAt string
		rowID     int64
	}
	var numericRows []rowItem
	for rows.Next() {
		var r rowItem
		if scanErr := rows.Scan(&r.cardID, &r.studentNo, &r.name, &r.adminNo, &r.roleCode, &r.roleName, &r.createdAt, &r.rowID); scanErr != nil {
			rows.Close()
			return nil, scanErr
		}
		trimmed := strings.TrimSpace(r.adminNo)
		if n, convErr := strconv.Atoi(trimmed); convErr == nil && n > 0 {
			r.adminNo = trimmed
			r.num = n
			numericRows = append(numericRows, r)
		}
	}
	rows.Close()

	// 現行番号順（同番号は登録日時→rowid順）
	sort.Slice(numericRows, func(i, j int) bool {
		if numericRows[i].num != numericRows[j].num {
			return numericRows[i].num < numericRows[j].num
		}
		if numericRows[i].createdAt != numericRows[j].createdAt {
			return numericRows[i].createdAt < numericRows[j].createdAt
		}
		return numericRows[i].rowID < numericRows[j].rowID
	})

	fixedNums := make(map[int]bool)
	var targets []rowItem
	unchanged := 0
	for _, r := range numericRows {
		// 教職員枠（role_code==0 / 900〜999帯）は通常連番の前詰め対象から除外して保護する
		if isFacultyRole(r.roleCode, r.roleName) || r.num < startNo || (maxBound > 0 && r.num > maxBound) {
			fixedNums[r.num] = true
			unchanged++
		} else {
			targets = append(targets, r)
		}
	}

	changes := []AdminNoChange{}
	nextNo := startNo
	for _, r := range targets {
		for fixedNums[nextNo] {
			nextNo++
		}
		newNoStr := strconv.Itoa(nextNo)
		if r.adminNo != newNoStr {
			changes = append(changes, AdminNoChange{
				CardID:     r.cardID,
				StudentNo:  r.studentNo,
				Name:       r.name,
				OldAdminNo: r.adminNo,
				NewAdminNo: newNoStr,
			})
		} else {
			unchanged++
		}
		nextNo++
	}

	return &CompactionPreview{
		FiscalYear:     fy,
		StartNo:        startNo,
		MaxBound:       maxBound,
		Changes:        changes,
		UnchangedCount: unchanged,
		ResultNextNo:   nextNo,
	}, nil
}

// PreviewCompactAdminNos 指定した開始番号・上限番号で部分前詰めした場合のドライランプレビューを返す（DB変更なし）
func (m *DBManager) PreviewCompactAdminNos(fiscalYear int, startNo int, maxBound int) (*CompactionPreview, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	return m.buildCompactionPlanLocked(fiscalYear, startNo, maxBound)
}

// ApplyCompactAdminNos 部分前詰めをトランザクション内で実行し、Undo用スナップショットを保存する
func (m *DBManager) ApplyCompactAdminNos(fiscalYear int, startNo int, maxBound int) (*CompactionResult, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	fy := fiscalYear
	if fy <= 0 {
		fy = CurrentFiscalYear()
	}

	plan, err := m.buildCompactionPlanLocked(fy, startNo, maxBound)
	if err != nil {
		return nil, err
	}
	if len(plan.Changes) == 0 {
		return &CompactionResult{
			BatchID:      "",
			FiscalYear:   fy,
			UpdatedCount: 0,
			Changes:      []AdminNoChange{},
		}, nil
	}

	now := time.Now()
	nowStr := now.Format(time.RFC3339)
	batchID := fmt.Sprintf("compact_%d_%d", fy, now.UnixNano())

	tx, err := m.db.Begin()
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	snapStmt, err := tx.Prepare(`
		INSERT INTO admin_no_renumber_snapshots (batch_id, fiscal_year, card_id, old_admin_no, new_admin_no, created_at)
		VALUES (?, ?, ?, ?, ?, ?)
	`)
	if err != nil {
		return nil, err
	}
	defer snapStmt.Close()

	updStmt, err := tx.Prepare(`
		UPDATE registered_users
		SET admin_no = ?, updated_at = ?
		WHERE fiscal_year = ? AND card_id = ?
	`)
	if err != nil {
		return nil, err
	}
	defer updStmt.Close()

	for _, ch := range plan.Changes {
		if _, err := snapStmt.Exec(batchID, fy, ch.CardID, ch.OldAdminNo, ch.NewAdminNo, nowStr); err != nil {
			return nil, err
		}
		if _, err := updStmt.Exec(ch.NewAdminNo, nowStr, fy, ch.CardID); err != nil {
			return nil, err
		}
	}

	if err := tx.Commit(); err != nil {
		return nil, err
	}

	return &CompactionResult{
		BatchID:      batchID,
		FiscalYear:   fy,
		UpdatedCount: len(plan.Changes),
		Changes:      plan.Changes,
	}, nil
}

// UndoLastCompactAdminNos 直前の部分前詰めスナップショットから元の登録番号へ復元する
func (m *DBManager) UndoLastCompactAdminNos(fiscalYear int) (*UndoCompactionResult, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	fy := fiscalYear
	if fy <= 0 {
		fy = CurrentFiscalYear()
	}

	var batchID string
	err := m.db.QueryRow(`
		SELECT batch_id
		FROM admin_no_renumber_snapshots
		WHERE fiscal_year = ?
		GROUP BY batch_id
		ORDER BY MAX(created_at) DESC, batch_id DESC
		LIMIT 1
	`, fy).Scan(&batchID)
	if err != nil || batchID == "" {
		return nil, fmt.Errorf("復元可能な前詰め履歴がありません")
	}

	rows, err := m.db.Query(`
		SELECT card_id, old_admin_no
		FROM admin_no_renumber_snapshots
		WHERE batch_id = ? AND fiscal_year = ?
	`, batchID, fy)
	if err != nil {
		return nil, err
	}

	type snapRow struct {
		cardID     string
		oldAdminNo string
	}
	var items []snapRow
	for rows.Next() {
		var s snapRow
		if scanErr := rows.Scan(&s.cardID, &s.oldAdminNo); scanErr != nil {
			rows.Close()
			return nil, scanErr
		}
		items = append(items, s)
	}
	rows.Close()

	nowStr := time.Now().Format(time.RFC3339)
	tx, err := m.db.Begin()
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	updStmt, err := tx.Prepare(`
		UPDATE registered_users
		SET admin_no = ?, updated_at = ?
		WHERE fiscal_year = ? AND card_id = ?
	`)
	if err != nil {
		return nil, err
	}
	defer updStmt.Close()

	for _, item := range items {
		if _, err := updStmt.Exec(item.oldAdminNo, nowStr, fy, item.cardID); err != nil {
			return nil, err
		}
	}
	if _, err := tx.Exec(`DELETE FROM admin_no_renumber_snapshots WHERE batch_id = ? AND fiscal_year = ?`, batchID, fy); err != nil {
		return nil, err
	}

	if err := tx.Commit(); err != nil {
		return nil, err
	}

	return &UndoCompactionResult{
		BatchID:       batchID,
		FiscalYear:    fy,
		RestoredCount: len(items),
	}, nil
}
