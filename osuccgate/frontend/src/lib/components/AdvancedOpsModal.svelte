<script>
  import { onMount } from 'svelte';
  import { normalizeIdentifierInput } from '../utils/format.js';
  import LedgerAuditPanel from './admin/LedgerAuditPanel.svelte';
  import { 
    DeleteUser, 
    ClearAllLogs, 
    ForceExitAllInside, 
    ExportFiscalYearLogsCSV,
    ImportUsersCSV,
    ImportLogsCSV,
    GetAppVersion,
    CheckUpdate,
    ApplyUpdate,
    GetBusScheduleInfo,
    RefreshBusScheduleInfo
  } from '../adminApi.js';

  export let selectedFiscalYear = new Date().getFullYear();
  export let availableFiscalYears = [new Date().getFullYear()];
  export let currentFiscalYear = new Date().getFullYear();
  export let onClose = () => {};
  export let onRefresh = () => {};
  export let onEditUser = () => {};

  let isConfirmed = false; // 「継続」を押したか
  let activeSection = 'audit'; // 'audit' | 'system'
  let exportYear = selectedFiscalYear || new Date().getFullYear();
  let deleteCardId = '';
  let statusMessage = '';
  let isError = false;

  // システムアップデート状態
  let currentVersion = 'dev';
  let isCheckingUpdate = false;
  let isApplyingUpdate = false;
  let updateInfo = null;
  let updateCheckMessage = '';

  // シャトルバス時刻表・学年暦・年間カレンダー同期状態
  let busScheduleBundle = null;
  let isRefreshingBus = false;
  let busMessage = '';
  let busIsError = false;

  onMount(async () => {
    try {
      const v = await GetAppVersion();
      if (v) currentVersion = v;
    } catch (e) {
      console.warn('Failed to get app version:', e);
    }
    try {
      busScheduleBundle = await GetBusScheduleInfo();
    } catch (e) {
      console.warn('Failed to get bus schedule info:', e);
    }
  });

  function formatCalModeLabel(mode) {
    if (mode === 'official') return '公式同期済';
    if (mode === 'cache') return 'キャッシュ';
    return '未取得';
  }

  async function handleRefreshBusSchedule() {
    isRefreshingBus = true;
    busMessage = '';
    busIsError = false;
    try {
      const updated = await RefreshBusScheduleInfo();
      if (updated) {
        busScheduleBundle = updated;
        const r = updated.resolved;
        const ac = updated.academicCalendar;
        const bc = updated.busCalendar;
        busMessage = `同期完了：本日(${r?.date || '-'})は「${r?.scheduleLabel || '運行ダイヤ未確認'}」／学年暦 ${ac?.dayCount ?? 0}日・バス年間カレンダー ${bc?.dayCount ?? 0}日`;
      }
    } catch (err) {
      busIsError = true;
      busMessage = String(err?.message || err).replace(/^bus timetable refresh cooldown active:\s*/i, '');
      try {
        busScheduleBundle = await GetBusScheduleInfo();
      } catch (_) {}
    } finally {
      isRefreshingBus = false;
    }
  }

  async function handleCheckUpdate() {
    isCheckingUpdate = true;
    updateCheckMessage = '';
    isError = false;
    updateInfo = null;
    try {
      const info = await CheckUpdate();
      updateInfo = info;
      if (info && info.hasUpdate) {
        updateCheckMessage = `新しいバージョンが見つかりました: ${info.version}`;
      } else {
        updateCheckMessage = `お使いのバージョン (${currentVersion}) は最新です。`;
      }
    } catch (err) {
      isError = true;
      updateCheckMessage = '更新の確認に失敗しました: ' + (err?.message || err);
    } finally {
      isCheckingUpdate = false;
    }
  }

  async function handleApplyUpdate() {
    if (!confirm(`バージョン ${updateInfo?.version || '最新版'} にアップデートして再起動しますか？\n（更新ファイルのダウンロード後、システムが自動的に再起動します）`)) {
      return;
    }
    isApplyingUpdate = true;
    updateCheckMessage = 'アップデートをダウンロード・適用中... しばらくお待ちください';
    try {
      await ApplyUpdate();
      updateCheckMessage = 'アップデートが完了しました。再起動しています...';
    } catch (err) {
      isError = true;
      updateCheckMessage = 'アップデートに失敗しました: ' + (err?.message || err);
      isApplyingUpdate = false;
    }
  }

  function handleConfirm() {
    isConfirmed = true;
  }

  async function handleImportUsers() {
    statusMessage = '利用者CSVを読み込み中...';
    isError = false;
    try {
      const msg = await ImportUsersCSV();
      if (msg) {
        statusMessage = msg;
        onRefresh();
      } else {
        statusMessage = '利用者CSVのインポートがキャンセルされました';
      }
    } catch (err) {
      isError = true;
      statusMessage = '利用者CSVのインポートに失敗しました: ' + err;
    }
  }

  async function handleImportLogs() {
    statusMessage = '入退室ログCSVを読み込み中...';
    isError = false;
    try {
      const msg = await ImportLogsCSV();
      if (msg) {
        statusMessage = msg;
        onRefresh();
      } else {
        statusMessage = '入退室ログCSVのインポートがキャンセルされました';
      }
    } catch (err) {
      isError = true;
      statusMessage = '入退室ログCSVのインポートに失敗しました: ' + err;
    }
  }

  async function handleExportCSV() {
    statusMessage = 'CSV出力中...';
    isError = false;
    try {
      const savedPath = await ExportFiscalYearLogsCSV(Number(exportYear));
      if (savedPath) {
        statusMessage = `CSVファイルを保存しました:\n${savedPath}`;
      } else {
        statusMessage = 'エクスポートがキャンセルされました';
      }
    } catch (err) {
      isError = true;
      statusMessage = 'CSV出力に失敗しました: ' + err;
    }
  }

  async function handleForceExitAll() {
    if (!confirm('現在在室中のすべての利用者を強制退室処理しますか？\n（ログには「強制退室」として記録されます）')) {
      return;
    }

    try {
      const count = await ForceExitAllInside();
      statusMessage = `${count} 名の利用者を強制退室処理しました`;
      onRefresh();
    } catch (err) {
      isError = true;
      statusMessage = '強制退室処理に失敗しました: ' + err;
    }
  }

  function handleDeleteCardIdInput(e) {
    if (e.isComposing) return;
    const target = e.currentTarget;
    const start = target.selectionStart;
    const end = target.selectionEnd;
    const upper = normalizeIdentifierInput(target.value);
    if (target.value !== upper) {
      target.value = upper;
      if (start !== null && end !== null) {
        try {
          target.setSelectionRange(start, end);
        } catch (_) {}
      }
    }
    deleteCardId = upper;
  }

  async function handleDeleteUser() {
    const id = normalizeIdentifierInput(deleteCardId).trim();
    deleteCardId = id;
    if (!id) {
      isError = true;
      statusMessage = '削除するカードIDまたは学籍番号を入力してください';
      return;
    }

    if (!confirm(`本当にID: ${id} の利用者を削除しますか？\n（関連する打刻ログも削除されます）`)) {
      return;
    }

    try {
      await DeleteUser(id);
      deleteCardId = '';
      statusMessage = `ID: ${id} を削除しました`;
      onRefresh();
    } catch (err) {
      isError = true;
      statusMessage = '削除に失敗しました: ' + err;
    }
  }

  async function handleClearAllLogs() {
    if (!confirm('【重大な警告】\nすべての入退室ログ履歴を完全に削除します。\nこの操作は元に戻せません。本当に実行しますか？')) {
      return;
    }

    try {
      await ClearAllLogs();
      statusMessage = 'すべての入退室ログを削除しました';
      onRefresh();
    } catch (err) {
      isError = true;
      statusMessage = 'ログ削除に失敗しました: ' + err;
    }
  }
</script>

<!-- M3 Dialog Scrim (No backdrop-blur for smooth rendering) -->
<div 
  class="fixed inset-0 bg-black/50 flex items-center justify-center p-4 z-50 animate-fade"
  on:click|self={onClose}
>
  <!-- M3 Dialog Container (rounded-[28px]) -->
  <div 
    class="bg-m3-surface-container-lowest border border-m3-outline-variant rounded-[28px] p-7 w-full shadow-m3-3 {isConfirmed ? 'max-w-3xl' : 'max-w-xl'}"
    on:click|stopPropagation
  >
    <!-- ヘッダー -->
    <div class="flex items-center justify-between pb-4 mb-4 border-b border-m3-outline-variant">
      <div class="flex items-center gap-3.5">
        <div class="w-11 h-11 rounded-2xl bg-m3-error-container text-m3-on-error-container flex items-center justify-center text-xl">
          ⚠️
        </div>
        <div>
          <h3 class="text-lg font-bold text-m3-on-surface">管理メニュー</h3>
          <p class="text-xs text-m3-on-surface-variant font-medium">台帳照合・番号整理・システム設定・CSV移行・ログ管理</p>
        </div>
      </div>
      <button
        type="button"
        on:click={onClose}
        aria-label="閉じる"
        class="dads-focus text-m3-on-surface-variant hover:text-m3-on-surface hover:bg-m3-surface-container-high p-2 rounded-full transition-colors duration-150"
      >
        <svg class="w-5 h-5" fill="none" stroke="currentColor" viewBox="0 0 24 24">
          <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M6 18L18 6M6 6l12 12"/>
        </svg>
      </button>
    </div>

    {#if !isConfirmed}
      <!-- 警告確認画面 (M3 Error Container) -->
      <div class="bg-m3-error-container/70 border border-m3-error/25 rounded-3xl p-6 mb-6 text-left">
        <p class="text-m3-on-error-container text-sm font-bold leading-relaxed mb-2.5">
          【重要】システムの管理者及びリーダーに了承を得て操作を行ってください。
        </p>
        <p class="text-m3-on-error-container/80 text-xs leading-relaxed">
          このメニューでは紙台帳との照合・登録番号の部分前詰め（Undo対応）、登録データの削除、ログの完全消去、手動一斉強制退室、および年度別アーカイブの書き出しを実行できます。誤った操作によるデータ消失にご注意ください。
        </p>
      </div>

      <div class="flex items-center justify-end gap-3">
        <button 
          type="button" 
          on:click={onClose}
          aria-label="操作を中止して戻る"
          class="m3-btn-neutral dads-target-lg"
        >
          中止
        </button>
        <button 
          type="button" 
          on:click={handleConfirm}
          aria-label="警告を了承して継続"
          class="m3-btn-danger dads-target-lg"
        >
          継続
        </button>
      </div>

    {:else}
      <!-- 管理メニュー内セクション切替タブ (M3 Segmented Tabs) -->
      <div class="mb-4 flex items-center justify-between gap-3">
        <div role="tablist" aria-label="管理メニュー切替" class="inline-flex flex-nowrap rounded-full border border-m3-outline/60 overflow-hidden text-xs font-bold divide-x divide-m3-outline/50 bg-m3-surface-container-lowest">
          <button
            type="button"
            role="tab"
            aria-selected={activeSection === 'audit'}
            on:click={() => activeSection = 'audit'}
            class="px-4 py-2 whitespace-nowrap transition-colors duration-150 dads-focus {activeSection === 'audit' ? 'bg-m3-secondary-container text-m3-on-secondary-container' : 'text-m3-on-surface-variant hover:bg-m3-surface-container-high'}"
          >
            台帳照合・番号整理
          </button>
          <button
            type="button"
            role="tab"
            aria-selected={activeSection === 'system'}
            on:click={() => activeSection = 'system'}
            class="px-4 py-2 whitespace-nowrap transition-colors duration-150 dads-focus {activeSection === 'system' ? 'bg-m3-secondary-container text-m3-on-secondary-container' : 'text-m3-on-surface-variant hover:bg-m3-surface-container-high'}"
          >
            システム・データ操作
          </button>
        </div>
      </div>

      <!-- 操作パネル -->
      <div class="space-y-4 mb-5 text-left max-h-[64vh] overflow-y-auto pr-1">
        {#if activeSection === 'audit'}
          <LedgerAuditPanel
            fiscalYear={selectedFiscalYear}
            {availableFiscalYears}
            {currentFiscalYear}
            {onRefresh}
            {onEditUser}
          />
        {:else}
        {#if statusMessage}
          <div class={`p-3.5 rounded-2xl text-xs font-mono whitespace-pre-line font-semibold ${isError ? 'bg-m3-error-container text-m3-on-error-container' : 'bg-m3-tertiary-container text-m3-on-tertiary-container'}`}>
            {statusMessage}
          </div>
        {/if}

        <!-- 0. システムアップデート (M3 Primary Container Tonal Section) -->
        <div class="p-5 bg-m3-surface-container-low rounded-3xl border border-m3-outline-variant/60 space-y-3">
          <div class="flex flex-wrap items-center justify-between gap-2">
            <div class="font-bold text-m3-primary text-sm flex items-center gap-2">
              <span>🔄</span> システムアップデート (自己更新)
            </div>
            <div class="text-xs text-m3-on-primary-container font-mono bg-m3-primary-container px-3 py-1 rounded-full font-bold">
              現在のバージョン: {currentVersion}
            </div>
          </div>
          <p class="text-xs text-m3-on-surface-variant">
            GitHub Releases から最新リリースを確認し、自動で更新・再起動を行います（毎日 23:05 にも自動更新チェックが実行されます）。
          </p>

          {#if updateCheckMessage}
            <div class={`p-3 rounded-2xl text-xs font-mono whitespace-pre-line font-semibold ${isError ? 'bg-m3-error-container text-m3-on-error-container' : (updateInfo?.hasUpdate ? 'bg-m3-primary-container text-m3-on-primary-container' : 'bg-m3-surface-container-highest text-m3-on-surface')}`}>
              {updateCheckMessage}
            </div>
          {/if}

          <div class="flex flex-wrap items-center gap-3 pt-1">
            <button 
              type="button"
              on:click={handleCheckUpdate}
              disabled={isCheckingUpdate || isApplyingUpdate}
              aria-disabled={isCheckingUpdate || isApplyingUpdate}
              aria-label="最新バージョンの有無を確認"
              class="m3-btn-outlined"
            >
              <svg class={`w-3.5 h-3.5 ${isCheckingUpdate ? 'animate-spin' : ''}`} fill="none" stroke="currentColor" viewBox="0 0 24 24">
                <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M4 4v5h.582m15.356 2A8.001 8.001 0 004.582 9m0 0H9m11 11v-5h-.581m0 0a8.003 8.003 0 01-15.357-2m15.357 2H15" />
              </svg>
              <span>{isCheckingUpdate ? '確認中...' : '確認'}</span>
            </button>

            {#if updateInfo && updateInfo.hasUpdate}
              <button 
                type="button"
                on:click={handleApplyUpdate}
                disabled={isApplyingUpdate}
                aria-disabled={isApplyingUpdate}
                aria-label={`バージョン ${updateInfo.version} へ更新して再起動`}
                class="m3-btn-filled"
              >
                <svg class="w-4 h-4" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                  <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M4 16v1a3 3 0 003 3h10a3 3 0 003-3v-1m-4-4l-4 4m0 0l-4-4m4 4V4" />
                </svg>
                <span>{isApplyingUpdate ? '更新中...' : '更新'}</span>
              </button>
              <span class="text-xs font-mono font-bold text-m3-primary">対象: {updateInfo.version}</span>
            {/if}
          </div>
        </div>

        <!-- 0b. シャトルバス運行ダイヤ・学年暦・年間カレンダーの手動同期 -->
        <div class="p-5 bg-m3-surface-container-low rounded-3xl border border-m3-outline-variant/60 space-y-3">
          <div class="flex flex-wrap items-center justify-between gap-2">
            <div class="font-bold text-m3-on-surface text-sm flex items-center gap-2">
              <span>🚌</span> シャトルバス運行ダイヤ（学年暦・公式カレンダー連携）
            </div>
            {#if busScheduleBundle?.resolved}
              <div class="text-[11px] font-mono font-bold px-3 py-1 rounded-full bg-m3-secondary-container text-m3-on-secondary-container">
                本日判定：{busScheduleBundle.resolved.scheduleLabel}
              </div>
            {/if}
          </div>
          <p class="text-xs text-m3-on-surface-variant">
            公式時刻表・学年暦PDF・住道駅バス年間カレンダーPDFを分離管理し、24時間ごとに1回自動更新します（連打防止のため手動更新は5分間隔）。
          </p>
          {#if busScheduleBundle}
            <div class="grid grid-cols-1 sm:grid-cols-3 gap-2 text-[11px] font-mono">
              <div class="rounded-2xl bg-m3-surface-container-lowest border border-m3-outline-variant/50 px-3 py-2">
                <div class="font-bold text-m3-on-surface">公式時刻表</div>
                <div class="text-m3-on-surface-variant mt-0.5">
                  {busScheduleBundle.timetable?.sourceMode === 'official' ? '公式同期済' : (busScheduleBundle.timetable?.sourceMode === 'cache' ? 'キャッシュ' : '内蔵ダイヤ')}
                </div>
                <div class="text-m3-on-surface-variant/80">
                  平{busScheduleBundle.timetable?.weekday?.departures?.length ?? 0}/土{busScheduleBundle.timetable?.saturday?.departures?.length ?? 0}/夏{busScheduleBundle.timetable?.summer?.departures?.length ?? 0}便
                </div>
              </div>
              <div class="rounded-2xl bg-m3-surface-container-lowest border border-m3-outline-variant/50 px-3 py-2">
                <div class="font-bold text-m3-on-surface">大学学年暦PDF</div>
                <div class="text-m3-on-surface-variant mt-0.5">
                  {formatCalModeLabel(busScheduleBundle.academicCalendar?.sourceMode)}
                  {#if busScheduleBundle.academicCalendar?.fiscalYear}
                    （{busScheduleBundle.academicCalendar.fiscalYear}年度）
                  {/if}
                </div>
                <div class="text-m3-on-surface-variant/80">
                  抽出 {busScheduleBundle.academicCalendar?.dayCount ?? 0}日
                </div>
              </div>
              <div class="rounded-2xl bg-m3-surface-container-lowest border border-m3-outline-variant/50 px-3 py-2">
                <div class="font-bold text-m3-on-surface">バス年間カレンダーPDF</div>
                <div class="text-m3-on-surface-variant mt-0.5">
                  {formatCalModeLabel(busScheduleBundle.busCalendar?.sourceMode)}
                  {#if busScheduleBundle.busCalendar?.fiscalYear}
                    （{busScheduleBundle.busCalendar.fiscalYear}年度）
                  {/if}
                </div>
                <div class="text-m3-on-surface-variant/80">
                  抽出 {busScheduleBundle.busCalendar?.dayCount ?? 0}日
                </div>
              </div>
            </div>
          {/if}
          {#if busMessage}
            <div role="status" class={`p-3 rounded-2xl text-xs font-semibold ${busIsError ? 'bg-m3-error-container text-m3-on-error-container' : 'bg-m3-tertiary-container text-m3-on-tertiary-container'}`}>
              {busMessage}
            </div>
          {/if}
          <div class="flex flex-wrap items-center justify-between gap-2 pt-0.5">
            <span class="text-[11px] font-mono text-m3-on-surface-variant">
              {#if busScheduleBundle?.resolved}
                {busScheduleBundle.resolved.date}({busScheduleBundle.resolved.weekday})：{busScheduleBundle.resolved.reason}
              {/if}
            </span>
            <button
              type="button"
              on:click={handleRefreshBusSchedule}
              disabled={isRefreshingBus}
              aria-disabled={isRefreshingBus}
              aria-label="大学公式サイトから時刻表・学年暦・バス年間カレンダーを手動更新"
              class="m3-btn-outlined dads-target-xs"
            >
              {isRefreshingBus ? '更新中...' : '更新'}
            </button>
          </div>
        </div>

        <!-- 1. CSVインポート (旧システムからのデータ移行) -->
        <div class="p-5 bg-m3-surface-container-low rounded-3xl border border-m3-outline-variant/60 space-y-3">
          <div class="font-bold text-m3-on-surface text-sm flex items-center gap-2">
            <span>📥</span> CSVデータインポート (旧システム移行)
          </div>
          <p class="text-xs text-m3-on-surface-variant">
            旧システム等で管理していた利用者マスターや入退室ログのCSVファイルを一括取り込みします。
          </p>
          
          <div class="grid grid-cols-1 sm:grid-cols-2 gap-3 pt-1">
            <!-- 利用者CSVインポート -->
            <div class="bg-m3-surface-container-lowest p-4 rounded-2xl border border-m3-outline-variant/50 flex flex-col justify-between gap-3">
              <div>
                <div class="text-xs font-bold text-m3-on-surface flex items-center gap-1.5">
                  <span>👥</span> 利用者登録マスター CSV
                </div>
                <p class="text-[11px] text-m3-on-surface-variant mt-1 leading-relaxed">
                  管理番号、登録日、ID、氏名、フリガナ、性別、区分コード(1:学生 9:学生スタッフ 0:教職員)、利用目的、連絡先を取り込みます。
                </p>
              </div>
              <button 
                type="button"
                on:click={handleImportUsers}
                aria-label="利用者登録マスターCSVをインポート"
                class="w-full m3-btn-filled"
              >
                インポート
              </button>
            </div>

            <!-- ログCSVインポート -->
            <div class="bg-m3-surface-container-lowest p-4 rounded-2xl border border-m3-outline-variant/50 flex flex-col justify-between gap-3">
              <div>
                <div class="text-xs font-bold text-m3-on-surface flex items-center gap-1.5">
                  <span>📋</span> 入退室ログ CSV
                </div>
                <p class="text-[11px] text-m3-on-surface-variant mt-1 leading-relaxed">
                  過去の入退室打刻日時、種別（入室/退室/強制退室）等の履歴を取り込みます。
                </p>
              </div>
              <button 
                type="button"
                on:click={handleImportLogs}
                aria-label="入退室ログCSVをインポート"
                class="w-full m3-btn-outlined"
              >
                インポート
              </button>
            </div>
          </div>
        </div>

        <!-- 2. 年度別入退室ログ出力 -->
        <div class="p-5 bg-m3-surface-container-low rounded-3xl border border-m3-outline-variant/60">
          <div class="font-bold text-m3-on-surface text-sm mb-1 flex items-center gap-2">
            <span>📊</span> 年度別 入退室ログ出力 (CSV)
          </div>
          <p class="text-xs text-m3-on-surface-variant mb-3">
            指定した年度（4月1日〜翌年3月31日）のログをCSV形式でダウンロード・保存します。
          </p>
          <div class="flex gap-2.5 items-center">
            <input 
              type="number" 
              bind:value={exportYear} 
              min="2000" 
              max="2100" 
              aria-label="出力対象年度"
              class="m3-input-outlined w-32 font-mono py-2"
            />
            <button 
              type="button"
              on:click={handleExportCSV}
              aria-label="指定年度の入退室ログをCSV出力"
              class="m3-btn-filled"
            >
              出力
            </button>
          </div>
        </div>

        <!-- 3. 手動一斉強制退室 -->
        <div class="p-5 bg-m3-warning-container/40 rounded-3xl border border-m3-warning/25">
          <div class="font-bold text-m3-on-warning-container text-sm mb-1 flex items-center gap-2">
            <span>🚪</span> 在室者の一括強制退室 (手動実行)
          </div>
          <p class="text-xs text-m3-on-warning-container/80 mb-3">
            現在在室中のすべての利用者を即座に強制退室させます（毎日23:00に自動実行される処理の手動トリガーです）。
          </p>
          <button 
            type="button"
            on:click={handleForceExitAll}
            aria-label="在室中メンバーを一括強制退室"
            class="w-full m3-btn-warning"
          >
            実行
          </button>
        </div>

        <!-- 4. 登録者の削除 -->
        <div class="p-5 bg-m3-surface-container-low rounded-3xl border border-m3-outline-variant/60">
          <div class="font-bold text-m3-error text-sm mb-1 flex items-center gap-2">
            <span>🗑️</span> 登録利用者の削除
          </div>
          <p class="text-xs text-m3-on-surface-variant mb-3">
            削除対象の識別カードID（磁気またはNFC IDm）または学籍番号を指定して削除します。
          </p>
          <div class="flex gap-2.5 items-center">
            <input 
              type="text" 
              value={deleteCardId}
              on:input={handleDeleteCardIdInput}
              on:compositionend={handleDeleteCardIdInput}
              autocapitalize="characters"
              placeholder="カードIDまたは学籍番号を入力" 
              class="m3-input-outlined flex-1 font-mono uppercase py-2"
            />
            <button 
              type="button"
              on:click={handleDeleteUser}
              aria-label="指定した利用者を削除"
              class="m3-btn-danger"
            >
              削除
            </button>
          </div>
        </div>

        <!-- 5. 入退室ログ全削除 -->
        <div class="p-5 bg-m3-error-container/50 rounded-3xl border border-m3-error/30">
          <div class="font-bold text-m3-on-error-container text-sm mb-1 flex items-center gap-2">
            <span>💣</span> 全入退室ログの完全初期化
          </div>
          <p class="text-xs text-m3-on-error-container/80 mb-3">
            蓄積されたすべての入退室ログを削除します（利用者マスターデータは残ります）。
          </p>
          <button 
            type="button"
            on:click={handleClearAllLogs}
            aria-label="全入退室ログ履歴を消去"
            class="w-full m3-btn-danger-outlined"
          >
            消去
          </button>
        </div>
        {/if}
      </div>

      <div class="flex justify-end pt-3 border-t border-m3-outline-variant/40">
        <button 
          type="button"
          on:click={onClose}
          class="m3-btn-neutral"
        >
          閉じる
        </button>
      </div>
    {/if}

  </div>
</div>

<style>
  .animate-fade {
    animation: fadeIn 0.2s cubic-bezier(0.2, 0, 0, 1);
  }
  @keyframes fadeIn {
    from { opacity: 0; transform: scale(0.97); }
    to { opacity: 1; transform: scale(1); }
  }
</style>
