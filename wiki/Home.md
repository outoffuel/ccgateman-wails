# OSUCC Gateman (osuccgate) Wiki

**OSUCC Gateman (`osuccgate`)** は、大阪産業大学の施設・部室利用向けに開発された、**Wails (Go + Svelte) 製の入退室管理キオスク＆Web管理者コンソールシステム**です。

NFC カードリーダー（Sony PaSoRi RC-S380 等）および磁気/バーコード・キーボード型リーダーの双方に対応し、年度制の利用者管理、SQL ベースの統計ダッシュボード、紙の利用者登録簿との照合・前詰め監査、大学公式シャトルバス（大学発 ⇒ JR住道駅着）の自動運行ダイヤ判定・カウントダウン表示までを単一バイナリで提供します。

---

## 📚 ドキュメント一覧

| ページ | 主な内容 |
| :--- | :--- |
| **[📘 プロジェクト概要](Overview)** | システムの目的、機能一覧、アーキテクチャ、技術スタック、データファイル構成 |
| **[🧩 技術詳細・コード構成](Architecture-and-Codebase)** | 使用技術と選定理由、Go / Svelte 各ファイルの実装機能一覧、今後の拡張構想 |
| **[⚙️ セットアップ・ビルド](Setup-and-Deployment)** | 導入手順（Windows / Linux）、開発環境構築、ビルド、テスト、CI/CD リリースと Wiki 自動同期 |
| **[🖥️ 操作マニュアル](Operations-Guide)** | キオスク打刻、シャトルバス発車案内、管理画面（ダッシュボード・履歴・在室・ユーザー管理・紙台帳照合・CSV・自動更新） |
| **[🛠️ トラブルシューティング](Troubleshooting)** | カード読取不良、DB認識トラブル、登録番号ズレ復旧、LAN管理画面接続不可、バスダイヤ表示、アップデート・ビルド障害の対処法 |

---

## ⚡ クイックリファレンス

- **ローカル管理画面の開き方**: キオスク画面右上の管理ボタンから管理者 PIN（初期値: `8202`）を入力
- **LAN リモート管理画面**: 同一ネットワーク内のブラウザから `http://<キオスク端末のIP>:8080/` へアクセスし、PIN でログイン
- **ヘルスチェック API**: `GET http://<キオスク端末のIP>:8080/api/health`
- **データベース配置**: 実行ファイル (`osuccgate.exe` / `osuccgate`) と同じディレクトリに `osuccgate.db` を配置（または環境変数 `OSUCCGATE_DB_PATH` で明示指定）
- **自動スケジュール処理**:
  - 毎日 **23:00**: 在室中ユーザーの一括強制退室 (`force_exit`)
  - 毎日 **23:05**: GitHub Releases からの自動アップデート確認・適用（本番ビルドのみ）
  - **24時間ごと**（0〜30分ジッター付き）: 大学公式サイトからシャトルバス時刻表・学年暦PDF・バス年間カレンダーPDFを同期

---

## 🔗 関連リンク

- リポジトリ: [outoffuel/ccgateman-wails](https://github.com/outoffuel/ccgateman-wails)
- 大阪産業大学 シャトルバス時刻表: https://www.osaka-sandai.ac.jp/campusmap/bus.html
- 大阪産業大学 学年暦: https://www.osaka-sandai.ac.jp/campuslife/calendar/
