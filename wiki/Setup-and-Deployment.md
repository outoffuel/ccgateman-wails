# セットアップ・ビルドガイド (Setup and Deployment)

[← ホームへ戻る](Home)

## 1. 運用端末への導入（ビルド済みバイナリの利用）

### 動作環境
| OS | 要件 |
| :--- | :--- |
| **Windows (64bit)** | Windows 10 / 11、Microsoft Edge WebView2 ランタイム、NFC 利用時は PC/SC 対応リーダー（Sony PaSoRi `RC-S380` 推奨）とドライバ |
| **Linux (64bit)** | Ubuntu 22.04 以降推奨、`libgtk-3`、`libwebkit2gtk-4.1`、`pcscd` (`libpcsclite1` / `pcsc-lite`) |

### 導入手順（Windows）
1. [GitHub Releases](https://github.com/outoffuel/ccgateman-wails/releases) から最新の `osuccgate-windows-amd64.exe` をダウンロードします。
2. 任意の専用フォルダ（例: `C:\osuccgate\`）を作成し、`osuccgate.exe` として配置します。
3. 既存のデータベースがある場合は、**同じフォルダ**に `osuccgate.db` を配置します。
4. 初回起動時に Windows Defender ファイアウォールの確認が表示された場合、LAN 内から Web 管理者画面（ポート `8080`）を利用するなら「プライベートネットワーク」へのアクセスを許可します。

### 導入手順（Linux）
1. [GitHub Releases](https://github.com/outoffuel/ccgateman-wails/releases) から `osuccgate-linux-amd64.tar.gz` を取得して展開します。
2. 実行に必要なライブラリおよび PC/SC デーモンをインストールします。
   ```bash
   sudo apt-get update
   sudo apt-get install -y libgtk-3-0 libwebkit2gtk-4.1-0 pcscd libpcsclite1
   sudo systemctl enable --now pcscd
   ```
3. 展開した `osuccgate` を実行します（既存 `osuccgate.db` がある場合は同一ディレクトリに配置）。

### データベースパス解決ルール
起動時、アプリは以下の優先順位で `osuccgate.db` を自動検出します（`app.go` の `resolveDatabasePathFrom`）。

1. **環境変数 `OSUCCGATE_DB_PATH`** が指定されている場合は最優先でそのパスを使用
2. 実行ファイルと同じディレクトリにある `osuccgate.db` に実レコードが存在する場合は最優先で採用
3. カレントディレクトリ配下や `build/bin/` 配下に実データ入り DB があればレコード数・ファイルサイズが最大のものを自動選択
4. いずれも存在しない場合、実行ファイルと同一ディレクトリに新規 `osuccgate.db` を作成

> **ヒント**: 複数フォルダにテスト用 DB が散在する環境では、環境変数 `OSUCCGATE_DB_PATH` で本番 DB パスを明示すると誤参照を防止できます。

---

## 2. 開発環境のセットアップ

### 前提ツール
- **Go**: `1.25.0` 以上（`osuccgate/go.mod` 準拠）
- **Node.js**: `20` 以上（npm 含む）
- **Wails CLI**: `v2.17.0`
  ```bash
  go install github.com/wailsapp/wails/v2/cmd/wails@v2.17.0
  ```
- **Linux のみ追加パッケージ**:
  ```bash
  sudo apt-get install -y build-essential pkg-config libgtk-3-dev libwebkit2gtk-4.1-dev libpcsclite-dev
  ```

### ローカル開発モードの起動
```bash
cd osuccgate
wails dev
```
ホットリロード付きでデスクトップウィンドウが起動します（フロントエンド開発サーバーは `http://localhost:34115`）。

---

## 3. ビルドとテスト

### テストの実行
```bash
cd osuccgate
go test -v ./...
```
データベース集計、台帳診断・部分前詰め・Undo、NFC リーダー選択、HTTP サーバー復旧、バス時刻表・純粋 Go PDF パーサー・ダイヤ判定ロジック（`internal/bus`）まですべて一括で検証できます。

### プロダクションビルド
- **Windows**:
  ```bash
  cd osuccgate
  wails build --clean --platform windows/amd64
  ```
  生成物: `osuccgate/build/bin/osuccgate.exe`
- **Linux**:
  ```bash
  cd osuccgate
  wails build --clean --platform linux/amd64 -tags webkit2_41
  ```
  生成物: `osuccgate/build/bin/osuccgate`

> **注意**: `frontend/src/lib/wailsjs/` 配下は `wails build` 実行時に Go の公開メソッドから自動生成されます。手動編集すると重複宣言エラーの原因になるため、Go 側メソッド変更後は必ず `wails build`（または `wails generate module`）で再生成してください。

---

## 4. CI/CD リリースと Wiki 自動同期

### リリースワークフロー (`.github/workflows/release.yml`)
| トリガー | リリースタグ | バージョン形式 | 種別 |
| :--- | :--- | :--- | :--- |
| `dev` ブランチへの push | `dev-latest` | `dev-vYYYY.MM.DD.<run>` | Pre-release |
| `master` ブランチへの push | `latest` | `vYYYY.MM.DD.<run>` | Pre-release |
| `v*` タグの push | タグ名（例: `v1.2.0`） | タグ名 | 正式リリース |

### GitHub Wiki 同期ワークフロー (`.github/workflows/sync-wiki.yml`)
本リポジトリでは、Wiki の原稿を `wiki/` ディレクトリで Git 管理（PR レビュー可能）しています。
- `dev` または `master` ブランチへ `wiki/**` の変更がマージされたとき、または GitHub Actions タブから **Sync GitHub Wiki** を手動実行 (`workflow_dispatch`) したときに、`wiki/*.md` を自動的に GitHub Wiki リポジトリ (`ccgateman-wails.wiki.git`) へ反映します。
- **初回のみ必要な設定**: GitHub のリポジトリ設定（`Settings` → `Features` → `Wikis`）を有効化し、Web 画面の **Wiki** タブで「Create the first page」から空の初回ページを 1 回作成しておくと、以降ワークフローによる自動 push が有効になります。
