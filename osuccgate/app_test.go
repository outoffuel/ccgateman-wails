package main

import (
	"os"
	"path/filepath"
	"testing"

	"osuccgate/internal/db"
)

func TestResolveDatabasePathFrom(t *testing.T) {
	root := t.TempDir()
	buildBin := filepath.Join(root, "build", "bin")
	if err := os.MkdirAll(buildBin, 0755); err != nil {
		t.Fatalf("mkdir build/bin: %v", err)
	}

	// 空の build/bin/osuccgate.db を作成
	emptyDBPath := filepath.Join(buildBin, "osuccgate.db")
	emptyMgr, err := db.InitDB(emptyDBPath)
	if err != nil {
		t.Fatalf("init empty db: %v", err)
	}
	emptyMgr.Close()

	// データ入りの root/osuccgate.db を作成
	populatedDBPath := filepath.Join(root, "osuccgate.db")
	popMgr, err := db.InitDB(populatedDBPath)
	if err != nil {
		t.Fatalf("init populated db: %v", err)
	}
	if err := popMgr.UpsertUser(&db.RegisteredUser{
		CardID:    "CARD001",
		StudentNo: "A001",
		Name:      "山田 太郎",
		RoleName:  "学生",
		RoleCode:  1,
	}); err != nil {
		popMgr.Close()
		t.Fatalf("upsert user: %v", err)
	}
	popMgr.Close()

	exeInBuildBin := filepath.Join(buildBin, "osuccgate.exe")

	// 1. build/bin/osuccgate.db が空で root/osuccgate.db にデータがある場合 -> root/osuccgate.db が選ばれる
	got := resolveDatabasePathFrom("", exeInBuildBin, buildBin)
	if filepath.Clean(got) != filepath.Clean(populatedDBPath) {
		t.Fatalf("expected populated root DB %q, got %q", populatedDBPath, got)
	}

	// 2. 実行ファイル直下のDBに実データがある場合 -> 実行ファイル直下が最優先される
	prodMgr, err := db.InitDB(emptyDBPath)
	if err != nil {
		t.Fatalf("reopen build/bin db: %v", err)
	}
	if err := prodMgr.UpsertUser(&db.RegisteredUser{
		CardID:    "CARD002",
		StudentNo: "A002",
		Name:      "佐藤 花子",
		RoleName:  "学生",
		RoleCode:  1,
	}); err != nil {
		prodMgr.Close()
		t.Fatalf("upsert prod user: %v", err)
	}
	prodMgr.Close()

	gotProd := resolveDatabasePathFrom("", exeInBuildBin, root)
	if filepath.Clean(gotProd) != filepath.Clean(emptyDBPath) {
		t.Fatalf("expected populated exe-dir DB %q, got %q", emptyDBPath, gotProd)
	}

	// 3. 環境変数指定があれば最優先
	customPath := filepath.Join(root, "custom.db")
	if gotEnv := resolveDatabasePathFrom(customPath, exeInBuildBin, root); gotEnv != customPath {
		t.Fatalf("expected env DB %q, got %q", customPath, gotEnv)
	}
}
