---
marp: true
theme: a4-portrait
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
    padding: 12px 18px;
    border-radius: 10px;
    border: 2px solid #1b4f9c;
  }

  .header-title {
    font-size: 20px;
    font-weight: 800;
    letter-spacing: 0.03em;
    margin: 0;
    line-height: 1.2;
  }

  .header-sub {
    font-size: 10.8px;
    opacity: 0.94;
    margin-top: 3px;
  }

  .header-badge {
    background: #ffffff;
    color: #1b4f9c;
    font-size: 11px;
    font-weight: 800;
    padding: 5px 11px;
    border-radius: 6px;
    white-space: nowrap;
    border: 1.5px solid #1b4f9c;
  }

  /* 導入バナー */
  .lead-box {
    background: #eef4fc;
    border-left: 5px solid #1b4f9c;
    border-top: 1px solid #c6daf5;
    border-right: 1px solid #c6daf5;
    border-bottom: 1px solid #c6daf5;
    border-radius: 7px;
    padding: 8px 13px;
    font-size: 11.8px;
    line-height: 1.42;
  }

  .lead-box strong {
    color: #123c7a;
  }

  /* ステップ共通ブロック */
  .step-block {
    border: 1.4px solid #c8d2de;
    border-radius: 9px;
    padding: 9px 14px;
    background: #ffffff;
  }

  .step-head {
    display: flex;
    align-items: center;
    gap: 8px;
    margin-bottom: 6px;
    padding-bottom: 4px;
    border-bottom: 1.2px solid #e2e8f0;
  }

  .step-num {
    background: #1b4f9c;
    color: #ffffff;
    font-size: 10.5px;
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
    margin: 0;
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
    vertical-align: baseline;
    line-height: 1.3;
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

  .req {
    display: inline-block;
    background: #c62828;
    color: #ffffff;
    font-size: 9.5px;
    font-weight: 800;
    padding: 1px 5px;
    border-radius: 4px;
    margin-left: 4px;
    vertical-align: middle;
  }

  .opt {
    display: inline-block;
    background: #e2e8f0;
    color: #334155;
    font-size: 9.5px;
    font-weight: 700;
    padding: 1px 5px;
    border-radius: 4px;
    margin-left: 4px;
    vertical-align: middle;
  }

  /* 2カラムグリッド */
  .grid-2 {
    display: grid;
    grid-template-columns: 1fr 1fr;
    gap: 10px;
  }

  .sub-card {
    background: #f8fafc;
    border: 1px solid #cbd5e1;
    border-radius: 7px;
    padding: 8px 11px;
    font-size: 11.2px;
    line-height: 1.4;
  }

  .sub-card-accent {
    background: #fffbeb;
    border: 1.2px solid #f59e0b;
    border-radius: 7px;
    padding: 8px 11px;
    font-size: 11.2px;
    line-height: 1.4;
  }

  .sub-title {
    font-size: 12px;
    font-weight: 800;
    color: #102a4c;
    margin: 0 0 4px 0;
  }

  .sub-title-warn {
    font-size: 12px;
    font-weight: 800;
    color: #92400e;
    margin: 0 0 4px 0;
  }

  ul.compact {
    margin: 0;
    padding-left: 15px;
  }

  ul.compact li {
    margin: 2.5px 0;
  }

  /* 入力項目テーブル */
  table.field-table {
    width: 100%;
    border-collapse: collapse;
    font-size: 11.1px;
    margin: 0;
    line-height: 1.38;
  }

  table.field-table th,
  table.field-table td {
    border: 1px solid #cbd5e1;
    padding: 4.5px 8px;
    text-align: left;
    vertical-align: top;
  }

  table.field-table th {
    background: #edf2f7;
    color: #1e293b;
    font-weight: 800;
    font-size: 10.8px;
  }

  table.field-table tr:nth-child(even) td {
    background: #fafcff;
  }

  .col-field {
    width: 30%;
    font-weight: 700;
    color: #0f172a;
    white-space: nowrap;
  }

  .col-rule {
    width: 70%;
  }

  code {
    font-family: "Consolas", "MS Gothic", monospace;
    background: #f1f5f9;
    padding: 0.5px 4px;
    border-radius: 3px;
    font-size: 10.5px;
    color: #0f172a;
  }

  /* STEP 4 横並び3ステップ */
  .flow-3 {
    display: grid;
    grid-template-columns: 1fr 1fr 1fr;
    gap: 9px;
  }

  .flow-item {
    background: #f8fafc;
    border: 1px solid #cbd5e1;
    border-radius: 7px;
    padding: 7px 10px;
    font-size: 11px;
    line-height: 1.38;
  }

  .flow-label {
    font-weight: 800;
    color: #1b4f9c;
    font-size: 11.6px;
    margin-bottom: 3px;
  }

  /* 注意事項フッターボックス */
  .notice-box {
    background: #fff8f1;
    border: 1.4px solid #ea580c;
    border-radius: 8px;
    padding: 8px 13px;
    font-size: 10.8px;
    line-height: 1.38;
  }

  .notice-title {
    font-weight: 800;
    color: #9a3412;
    font-size: 11.8px;
    margin-bottom: 3px;
  }

  .footer-meta {
    display: flex;
    justify-content: space-between;
    font-size: 9.5px;
    color: #64748b;
    border-top: 1px solid #cbd5e1;
    padding-top: 4px;
  }
---

<div class="header">
  <div>
    <div class="header-title">利用者登録・年度更新 操作マニュアル</div>
    <div class="header-sub">クリエイトセンター 入退室管理システム（osuccgate）｜受付業務 手元資料</div>
  </div>
  <div class="header-badge">A4 印刷用・1枚版</div>
</div>

<div class="lead-box">
  <strong>対象：</strong>カード読み取り時に <strong>「エラー（未登録）」</strong> または <strong>「今年度未更新」</strong> が表示された利用者の登録・更新手順。<br>
  <strong>事前操作：</strong>先にカードを1回読み取らせると「入退室履歴」に記録が追加され、履歴行のボタンから直接フォームを開けます。
</div>

<div class="step-block">
  <div class="step-head">
    <span class="step-num">STEP 1</span>
    <span class="step-title">管理画面を開く（PIN 認証）</span>
  </div>
  <div class="grid-2">
    <div class="sub-card">
      <div class="sub-title">受付キオスク端末での操作</div>
      待機画面の右上 <span class="btn btn-dark">管理</span> をクリックすると PIN 入力画面が開きます。管理者 PIN を入力すると管理画面へ遷移します。
    </div>
    <div class="sub-card">
      <div class="sub-title">LAN 内ブラウザでの操作</div>
      ブラウザで <code>http://&lt;端末IP&gt;:8080/</code> を開くと PIN 入力画面が表示されます。管理者 PIN を入力すると管理画面へ遷移します。
    </div>
  </div>
</div>

<div class="step-block">
  <div class="step-head">
    <span class="step-num">STEP 2</span>
    <span class="step-title">登録 / 更新フォームを開く</span>
  </div>
  <div class="grid-2">
    <div class="sub-card">
      <div class="sub-title">A. 新規登録（未登録利用者）</div>
      <ul class="compact">
        <li><strong>履歴から開く：</strong>左メニュー <span class="btn btn-dark">入退室履歴</span> → 該当の「未登録」行の <span class="btn">登録</span> をクリックすると、読取カードIDが初期入力されたフォームが開きます。</li>
        <li><strong>手動で開く：</strong>左メニュー <span class="btn btn-dark">ユーザー管理</span> → 右上 <span class="btn">+ 登録</span> をクリックすると空のフォームが開きます。</li>
      </ul>
    </div>
    <div class="sub-card-accent">
      <div class="sub-title-warn">B. 年度更新（前年度までの登録者）</div>
      <ul class="compact">
        <li>左メニュー <span class="btn btn-dark">入退室履歴</span> → 該当の「今年度未登録」行の <span class="btn btn-warn">更新</span> をクリックします。</li>
        <li>前年度の氏名・区分・連絡先が初期入力された更新フォームが開きます。内容を確認して <span class="btn">更新</span> をクリックすると今年度の No が自動採番されます。</li>
      </ul>
    </div>
  </div>
</div>

<div class="step-block">
  <div class="step-head">
    <span class="step-num">STEP 3</span>
    <span class="step-title">入力項目とシステムの動作仕様</span>
  </div>
  <table class="field-table">
    <thead>
      <tr>
        <th class="col-field">入力項目</th>
        <th class="col-rule">入力仕様・システム動作</th>
      </tr>
    </thead>
    <tbody>
      <tr>
        <td class="col-field">学籍番号 / 職員番号<span class="req">必須</span></td>
        <td class="col-rule">例：<code>A0012345</code>。英字小文字・全角英数字は入力確定時に <strong>半角大文字</strong> へ自動変換されます。</td>
      </tr>
      <tr>
        <td class="col-field">登録番号 (No)<span class="opt">通常空欄</span></td>
        <td class="col-rule"><strong>空欄のまま保存すると自動採番</strong>されます（学生・スタッフは <code>001</code>〜昇順、<strong>教職員は <code>999</code>〜降順</strong>）。</td>
      </tr>
      <tr>
        <td class="col-field">氏名<span class="req">必須</span>・フリガナ</td>
        <td class="col-rule">語の区切りにスペースを入力（例：<code>山田 太郎</code> / <code>NGUYEN VAN AN</code>）。全角・連続空白はフォーカス移動時に半角スペース1つへ統一されます。</td>
      </tr>
      <tr>
        <td class="col-field">性別・区分</td>
        <td class="col-rule">区分は <strong>学生 / 教職員 / 学生スタッフ</strong> から選択します。選択した区分に応じて自動採番の番号帯が決まります。</td>
      </tr>
      <tr>
        <td class="col-field">カードID<span class="opt">任意</span></td>
        <td class="col-rule">空欄のまま保存すると学籍番号と同じ値が設定されます。PaSoRi (NFC) 等の個別 IDm を使う場合は読み取り値を保持します。</td>
      </tr>
      <tr>
        <td class="col-field">連絡先・利用目的<span class="opt">任意</span></td>
        <td class="col-rule">必要に応じて入力します。連絡先は「ユーザー管理」一覧上では既定でマスク表示されます。</td>
      </tr>
    </tbody>
  </table>
</div>

<div class="step-block">
  <div class="step-head">
    <span class="step-num">STEP 4</span>
    <span class="step-title">保存・採番確認・打刻動作確認</span>
  </div>
  <div class="flow-3">
    <div class="flow-item">
      <div class="flow-label">① 保存実行</div>
      右下の <span class="btn">登録</span>（更新時は <span class="btn">更新</span>）をクリックすると今年度マスターへ保存されます。
    </div>
    <div class="flow-item">
      <div class="flow-label">② 採番 No の照合</div>
      <span class="btn btn-dark">ユーザー管理</span> 一覧で割り当てられた <strong>No</strong> を確認し、紙の登録簿と照合・記入します。
    </div>
    <div class="flow-item">
      <div class="flow-label">③ 待機画面復帰・打刻確認</div>
      左メニュー <span class="btn btn-dark">戻る</span> で待機画面へ戻し、カードをかざして <strong>「入室」</strong> 表示と通知音を確認します。
    </div>
  </div>
</div>

<div class="notice-box">
  <div class="notice-title">運用上の仕様・修正操作</div>
  <ul class="compact">
    <li><strong>管理画面表示中の動作：</strong>キオスク端末が管理画面を表示している間は通常打刻を受け付けません。作業終了後に <span class="btn btn-dark">戻る</span> で待機画面へ戻します。</li>
    <li><strong>連続読み取りの制御（2秒デバウンス）：</strong>同一カードを2秒以内に続けて読み取った場合、2回目以降の処理は無効化されます。</li>
    <li><strong>登録番号 (No) の修正動作：</strong><span class="btn btn-dark">ユーザー管理</span> の編集画面から <code>No</code> を変更して保存すると確認ダイアログが表示されます（重複時は重複先の No を連鎖指定して一括更新）。複数件のズレ修正は <span class="btn btn-dark">管理メニュー</span> の「紙台帳照合」を使用します。</li>
  </ul>
</div>

<div class="footer-meta">
  <span>OSUCC Gateman (osuccgate) 利用者登録・年度更新 操作マニュアル</span>
  <span>詳細仕様・トラブル対処：GitHub Wiki（Operations Guide / Troubleshooting）</span>
</div>
