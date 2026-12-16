---
marp: true
theme: a4-landscape
paginate: false
math: false
style: |
  section * {
    box-sizing: border-box;
  }

  /* ヘッダー帯 */
  .header {
    display: flex;
    justify-content: space-between;
    align-items: center;
    background: #1b4f9c;
    color: #ffffff;
    padding: 10px 18px;
    border-radius: 10px;
    border: 2px solid #1b4f9c;
    flex-shrink: 0;
  }

  .header.back {
    background: #143d7a;
    border-color: #143d7a;
  }

  .header-title {
    font-size: 19px;
    font-weight: 800;
    letter-spacing: 0.03em;
    line-height: 1.2;
  }

  .header-sub {
    font-size: 10.6px;
    opacity: 0.94;
    margin-top: 2px;
  }

  .header-badge {
    background: #ffffff;
    color: #1b4f9c;
    font-size: 11px;
    font-weight: 800;
    padding: 5px 12px;
    border-radius: 6px;
    white-space: nowrap;
  }

  /* 導入バナー */
  .lead-box {
    background: #eef4fc;
    border-left: 5px solid #1b4f9c;
    border-top: 1px solid #c6daf5;
    border-right: 1px solid #c6daf5;
    border-bottom: 1px solid #c6daf5;
    border-radius: 7px;
    padding: 7px 14px;
    font-size: 11.8px;
    line-height: 1.4;
    flex-shrink: 0;
  }

  .lead-box strong {
    color: #123c7a;
  }

  /* 2カラムメインエリア */
  .main-2col {
    display: grid;
    grid-template-columns: 0.94fr 1.16fr;
    gap: 14px;
    flex: 1;
    min-height: 0;
  }

  .main-2col-back {
    display: grid;
    grid-template-columns: 1.12fr 0.98fr;
    gap: 14px;
    flex: 1;
    min-height: 0;
  }

  .panel {
    border: 1.4px solid #c8d2de;
    border-radius: 10px;
    padding: 10px 13px;
    background: #ffffff;
    display: flex;
    flex-direction: column;
    gap: 8px;
    min-height: 0;
  }

  .step-head {
    display: flex;
    align-items: center;
    gap: 8px;
    padding-bottom: 5px;
    border-bottom: 1.3px solid #e2e8f0;
    flex-shrink: 0;
  }

  .step-num {
    background: #1b4f9c;
    color: #ffffff;
    font-size: 10.6px;
    font-weight: 800;
    padding: 2px 10px;
    border-radius: 99px;
    letter-spacing: 0.04em;
    white-space: nowrap;
  }

  .step-title {
    font-size: 14px;
    font-weight: 800;
    color: #102a4c;
  }

  /* 操作画面キャプチャ枠 */
  .shot-wrap {
    background: #f8fafc;
    border: 1px solid #cbd5e1;
    border-radius: 8px;
    padding: 5px;
    display: flex;
    align-items: center;
    justify-content: center;
    overflow: hidden;
  }

  .shot-wrap img {
    width: 100%;
    height: auto;
    display: block;
    border-radius: 5px;
  }

  /* UIボタン風バッジ */
  .btn {
    display: inline-block;
    padding: 0 6px;
    border-radius: 4px;
    font-size: 10.6px;
    font-weight: 800;
    border: 1.2px solid #1b4f9c;
    background: #eaf1fb;
    color: #123c7a;
    line-height: 1.32;
  }

  .btn-warn {
    border-color: #b45309;
    background: #fef3c7;
    color: #92400e;
  }

  .btn-dark {
    border-color: #334155;
    background: #f1f5f9;
    color: #0f172a;
  }

  .card-row-2 {
    display: grid;
    grid-template-columns: 1fr 1fr;
    gap: 8px;
  }

  .mini-card {
    background: #f8fafc;
    border: 1px solid #cbd5e1;
    border-radius: 7px;
    padding: 7px 10px;
    font-size: 11px;
    line-height: 1.4;
  }

  .mini-card.accent {
    background: #fffbeb;
    border-color: #f59e0b;
  }

  .mini-card.blue {
    background: #eef4fc;
    border-color: #93c5fd;
  }

  .mini-title {
    font-weight: 800;
    font-size: 11.4px;
    color: #102a4c;
    margin-bottom: 3px;
  }

  .mini-title.warn {
    color: #92400e;
  }

  .checklist {
    display: grid;
    grid-template-columns: 1fr 1fr 1fr;
    gap: 7px;
  }

  .check-item {
    background: #f8fafc;
    border: 1px solid #cbd5e1;
    border-radius: 7px;
    padding: 6px 8px;
    font-size: 10.6px;
    line-height: 1.36;
  }

  .check-item > strong:first-child {
    display: block;
    color: #1b4f9c;
    font-size: 11px;
    margin-bottom: 2px;
  }

  .notice-box {
    background: #fff8f1;
    border: 1.4px solid #ea580c;
    border-radius: 8px;
    padding: 7px 11px;
    font-size: 10.5px;
    line-height: 1.38;
  }

  .notice-title {
    font-weight: 800;
    color: #9a3412;
    font-size: 11.4px;
    margin-bottom: 2px;
  }

  ul.compact {
    margin: 0;
    padding-left: 15px;
  }

  ul.compact li {
    margin: 2px 0;
  }

  code {
    font-family: "Consolas", "MS Gothic", monospace;
    background: #f1f5f9;
    padding: 0.5px 4px;
    border-radius: 3px;
    font-size: 10.4px;
    color: #0f172a;
  }

  .footer-meta {
    display: flex;
    justify-content: space-between;
    align-items: center;
    font-size: 9.8px;
    color: #475569;
    border-top: 1px solid #cbd5e1;
    padding-top: 4px;
    flex-shrink: 0;
  }

  .next-pill {
    font-weight: 800;
    color: #1b4f9c;
  }
---

<!-- ==================== 表面 (Page 1 / 2) ==================== -->

<div class="header">
  <div>
    <div class="header-title">利用者登録・年度更新 操作マニュアル【表面：管理画面起動・フォーム表示】</div>
    <div class="header-sub">クリエイトセンター 入退室管理システム（osuccgate）｜受付業務 手元資料</div>
  </div>
  <div class="header-badge">A4 横向き・両面 (1 / 2)</div>
</div>

<div class="lead-box">
  <strong>対象：</strong>カード読み取り時に <strong>「エラー（未登録）」</strong> または <strong>「今年度未更新」</strong> が表示された利用者の登録・更新操作。
  先にカードを1回読み取らせると「入退室履歴」に記録が追加され、履歴行のボタンから直接フォームを開けます。
</div>

<div class="main-2col">
  <!-- 左カラム: STEP 1 -->
  <div class="panel">
    <div class="step-head">
      <span class="step-num">STEP 1</span>
      <span class="step-title">管理画面を開く（PIN 認証）</span>
    </div>
    <div class="shot-wrap">
      <img src="images/step1-kiosk-admin.png" alt="キオスク画面の右上管理ボタンをクリックする場所" />
    </div>
    <div class="card-row-2">
      <div class="mini-card blue">
        <div class="mini-title">受付キオスク端末での操作</div>
        右上の <span class="btn btn-dark">管理</span> をクリックすると PIN 入力画面が開きます。管理者 PIN を入力すると管理画面へ遷移します。
      </div>
      <div class="mini-card">
        <div class="mini-title">LAN 内ブラウザでの操作</div>
        <code>http://&lt;端末IP&gt;:8080/</code> を開くと PIN 入力画面が表示されます。管理者 PIN を入力すると管理画面へ遷移します。
      </div>
    </div>
    <div class="mini-card" style="font-size:10.6px;">
      <strong>画面表示の動作：</strong>未登録・今年度未更新カードを読み取った際、エラー表示の下部に読み取り済みの <code>カードID</code> が表示されます（3.5秒後に待機画面へ自動復帰）。
    </div>
  </div>

  <!-- 右カラム: STEP 2 -->
  <div class="panel">
    <div class="step-head">
      <span class="step-num">STEP 2</span>
      <span class="step-title">「入退室履歴」から登録 / 更新フォームを開く</span>
    </div>
    <div class="shot-wrap">
      <img src="images/step2-logs-register.png" alt="入退室履歴から未登録行の登録ボタンまたは今年度未登録行の更新ボタンをクリックする場所" />
    </div>
    <div class="card-row-2">
      <div class="mini-card blue">
        <div class="mini-title">② 未登録行の「登録」（新規登録）</div>
        青の <span class="btn">登録</span> をクリックすると、読み取られたカードIDが初期入力された状態で新規登録フォームが開きます。
      </div>
      <div class="mini-card accent">
        <div class="mini-title warn">③ 今年度未登録行の「更新」（年度更新）</div>
        黄の <span class="btn btn-warn">更新</span> をクリックすると、前年度の氏名・区分・連絡先が引き継がれた状態で更新フォームが開きます。
      </div>
    </div>
    <div class="mini-card" style="font-size:10.6px;">
      <strong>事前読み取りを行わない場合：</strong>左メニュー <span class="btn btn-dark">ユーザー管理</span> を開き、右上の <span class="btn">＋ 登録</span> をクリックすると空の新規登録フォームが開きます（裏面の図を参照）。
    </div>
  </div>
</div>

<div class="footer-meta">
  <span>OSUCC Gateman (osuccgate) 利用者登録・年度更新 操作マニュアル</span>
  <span class="next-pill">裏面（2 / 2）：フォーム入力仕様・保存後の動作・待機画面への復帰 ▶</span>
</div>

---

<!-- ==================== 裏面 (Page 2 / 2) ==================== -->

<div class="header back">
  <div>
    <div class="header-title">利用者登録・年度更新 操作マニュアル【裏面：入力仕様・保存・完了確認】</div>
    <div class="header-sub">クリエイトセンター 入退室管理システム（osuccgate）｜受付業務 手元資料</div>
  </div>
  <div class="header-badge">A4 横向き・両面 (2 / 2)</div>
</div>

<div class="main-2col-back">
  <!-- 左カラム: STEP 3 -->
  <div class="panel">
    <div class="step-head">
      <span class="step-num">STEP 3</span>
      <span class="step-title">フォーム入力と保存動作</span>
    </div>
    <div class="shot-wrap">
      <img src="images/step3-user-modal.png" alt="利用者新規登録モーダルの各入力欄と登録ボタンを指し示した図" />
    </div>
    <div class="card-row-2">
      <div class="mini-card blue">
        <div class="mini-title">入力値の自動正規化動作</div>
        学籍/職員番号の英字小文字・全角英数字は入力確定時に <strong>半角大文字</strong> へ変換されます。氏名・フリガナの全角および連続空白は <strong>半角スペース1つ</strong> へ変換されます。
      </div>
      <div class="mini-card accent">
        <div class="mini-title warn">区分による登録番号 (No) の採番動作</div>
        <code>No</code> を空欄のまま保存すると自動採番されます。<strong>学生・学生スタッフ</strong> は <code>001</code> から昇順、<strong>教職員</strong> は <code>999</code> から降順で割り当てられます。
      </div>
    </div>
  </div>

  <!-- 右カラム: STEP 4 + 注意点 -->
  <div class="panel">
    <div class="step-head">
      <span class="step-num">STEP 4</span>
      <span class="step-title">採番確認・待機画面復帰・打刻動作確認</span>
    </div>
    <div class="shot-wrap">
      <img src="images/step2-users-manual.png" alt="ユーザー管理画面のNo列・手動登録ボタン・戻るボタンの位置を示した図" />
    </div>
    <div class="checklist">
      <div class="check-item">
        <strong>① 採番 No の確認</strong>
        保存後、<span class="btn btn-dark">ユーザー管理</span> 一覧に追加された行の <strong>No</strong> を確認し、紙の利用者登録簿と照合・記入します。
      </div>
      <div class="check-item">
        <strong>② 待機画面への復帰</strong>
        キオスク端末では左下の <span class="btn btn-dark">← 戻る</span> をクリックすると打刻待機画面へ戻ります。
      </div>
      <div class="check-item">
        <strong>③ 打刻動作確認</strong>
        登録済みカードをリーダーにかざし、<strong>「入室」</strong> 表示と通知音が出力されることを確認します。
      </div>
    </div>
    <div class="notice-box">
      <div class="notice-title">運用上の仕様・修正操作</div>
      <ul class="compact">
        <li><strong>連続読み取りの制御（2秒デバウンス）：</strong>同一カードを2秒以内に続けて読み取った場合、2回目以降の処理は無効化されます。</li>
        <li><strong>登録番号 (No) の修正動作：</strong><span class="btn btn-dark">ユーザー管理</span> の「編集」から <code>No</code> を変更して保存すると確認ダイアログが開きます。変更先が重複する場合は重複先の新しい <code>No</code> を連鎖指定して一括更新します。複数件のズレ修正は <span class="btn btn-dark">管理メニュー</span> の「紙台帳照合」を使用します。</li>
        <li><strong>管理画面表示中の打刻制御：</strong>キオスク端末が管理画面を表示している間は通常打刻を受け付けません。作業終了後に <span class="btn btn-dark">← 戻る</span> で復帰させてください。</li>
      </ul>
    </div>
  </div>
</div>

<div class="footer-meta">
  <span>OSUCC Gateman (osuccgate) 利用者登録・年度更新 操作マニュアル</span>
  <span>詳細仕様・トラブル対処：GitHub Wiki（Operations Guide / Troubleshooting）</span>
</div>
