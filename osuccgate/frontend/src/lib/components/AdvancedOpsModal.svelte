<script>
  import { onMount } from 'svelte';
  import { normalizeIdentifierInput } from '../utils/format.js';
  import { 
    DeleteUser, 
    ClearAllLogs, 
    ForceExitAllInside, 
    ExportFiscalYearLogsCSV,
    ImportUsersCSV,
    ImportLogsCSV,
    GetAppVersion,
    CheckUpdate,
    ApplyUpdate
  } from '../adminApi.js';

  export let onClose = () => {};
  export let onRefresh = () => {};

  let isConfirmed = false; // 「継続」を押したか
  let exportYear = new Date().getFullYear();
  let deleteCardId = '';
  let statusMessage = '';
  let isError = false;

  // システムアップデート状態
  let currentVersion = 'dev';
  let isCheckingUpdate = false;
  let isApplyingUpdate = false;
  let updateInfo = null;
  let updateCheckMessage = '';

  onMount(async () => {
    try {
      const v = await GetAppVersion();
      if (v) currentVersion = v;
    } catch (e) {
      console.warn('Failed to get app version:', e);
    }
  });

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

<div class="fixed inset-0 bg-slate-950/85 backdrop-blur-md flex items-center justify-center p-4 z-50 animate-fade">
  <div class="bg-slate-900 border border-rose-700/60 rounded-3xl p-6 max-w-xl w-full shadow-2xl">
    
    <!-- ヘッダー -->
    <div class="flex items-center gap-3 text-rose-400 mb-4">
      <span class="text-3xl">⚠️</span>
      <div>
        <h3 class="text-xl font-bold text-white">高度な操作</h3>
        <p class="text-xs text-rose-300">システム設定・ログ管理・破壊的操作</p>
      </div>
    </div>

    {#if !isConfirmed}
      <!-- 警告確認画面 -->
      <div class="bg-rose-950/50 border border-rose-800/80 rounded-2xl p-5 mb-6 text-left">
        <p class="text-rose-200 text-base font-bold leading-relaxed mb-3">
          【重要】システムの管理者及びリーダーに了承を得て操作を行ってください。
        </p>
        <p class="text-rose-300/80 text-xs leading-relaxed">
          このメニューでは登録データの削除、ログの完全消去、手動一斉強制退室、および年度別アーカイブの書き出しを実行できます。誤った操作によるデータ消失にご注意ください。
        </p>
      </div>

      <div class="grid grid-cols-2 gap-4">
        <button 
          type="button" 
          on:click={onClose}
          aria-label="操作を中止して戻る"
          class="dads-btn dads-btn-dark dads-btn-dark-outline w-full"
        >
          中止
        </button>
        <button 
          type="button" 
          on:click={handleConfirm}
          aria-label="警告を了承して継続"
          class="dads-btn dads-btn-dark dads-btn-dark-danger w-full"
        >
          継続
        </button>
      </div>

    {:else}
      <!-- 操作パネル -->
      <div class="space-y-4 mb-6 text-left max-h-[70vh] overflow-y-auto pr-1">
        {#if statusMessage}
          <div class={`p-3 rounded-xl text-xs font-mono whitespace-pre-line ${isError ? 'bg-rose-950/80 border border-rose-800 text-rose-300' : 'bg-emerald-950/80 border border-emerald-800 text-emerald-300'}`}>
            {statusMessage}
          </div>
        {/if}

        <!-- 0. システムアップデート -->
        <div class="p-4 bg-slate-800/80 rounded-2xl border border-blue-500/40 space-y-3">
          <div class="flex flex-wrap items-center justify-between gap-2">
            <div class="font-bold text-blue-400 text-sm flex items-center gap-2">
              <span>🔄</span> システムアップデート (自己更新)
            </div>
            <div class="text-xs text-slate-300 font-mono bg-slate-900 px-2.5 py-1 rounded-lg border border-slate-700">
              現在のバージョン: <span class="text-blue-400 font-bold">{currentVersion}</span>
            </div>
          </div>
          <p class="text-xs text-slate-400">
            GitHub Releases から最新リリースを確認し、自動で更新・再起動を行います（毎日 23:05 にも自動更新チェックが実行されます）。
          </p>

          {#if updateCheckMessage}
            <div class={`p-2.5 rounded-xl text-xs font-mono whitespace-pre-line ${isError ? 'bg-rose-950/80 border border-rose-800 text-rose-300' : (updateInfo?.hasUpdate ? 'bg-blue-950/80 border border-blue-700 text-blue-200' : 'bg-slate-900 border border-slate-700 text-slate-300')}`}>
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
              class="dads-btn dads-btn-dark dads-btn-sm dads-btn-dark-outline"
            >
              <svg class={`w-4 h-4 ${isCheckingUpdate ? 'animate-spin' : ''}`} fill="none" stroke="currentColor" viewBox="0 0 24 24">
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
                class="dads-btn dads-btn-dark dads-btn-sm dads-btn-dark-primary"
              >
                <svg class="w-4 h-4" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                  <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M4 16v1a3 3 0 003 3h10a3 3 0 003-3v-1m-4-4l-4 4m0 0l-4-4m4 4V4" />
                </svg>
                <span>{isApplyingUpdate ? '更新中...' : '更新'}</span>
              </button>
              <span class="text-xs font-mono text-blue-300">対象: {updateInfo.version}</span>
            {/if}
          </div>
        </div>

        <!-- 1. CSVインポート (旧システムからのデータ移行) -->
        <div class="p-4 bg-slate-800/60 rounded-2xl border border-slate-700/60 space-y-3">
          <div class="font-bold text-blue-400 text-sm flex items-center gap-2">
            <span>📥</span> CSVデータインポート (旧システム移行)
          </div>
          <p class="text-xs text-slate-400">
            旧システム等で管理していた利用者マスターや入退室ログのCSVファイルを一括取り込みします。
          </p>
          
          <div class="grid grid-cols-1 sm:grid-cols-2 gap-3 pt-1">
            <!-- 利用者CSVインポート -->
            <div class="bg-slate-900/80 p-3 rounded-xl border border-slate-800 flex flex-col justify-between gap-3">
              <div>
                <div class="text-xs font-bold text-white flex items-center gap-1.5">
                  <span>👥</span> 利用者登録マスター CSV
                </div>
                <p class="text-[11px] text-slate-400 mt-1">
                  管理番号、登録日、ID、氏名、フリガナ、性別、区分コード(1:学生 9:学生スタッフ 0:教職員)、利用目的、連絡先を取り込みます（管理番号のない行は自動採番されます）。
                </p>
              </div>
              <button 
                type="button"
                on:click={handleImportUsers}
                aria-label="利用者登録マスターCSVをインポート"
                class="dads-btn dads-btn-dark dads-btn-sm dads-btn-dark-primary w-full"
              >
                インポート
              </button>
            </div>

            <!-- ログCSVインポート -->
            <div class="bg-slate-900/80 p-3 rounded-xl border border-slate-800 flex flex-col justify-between gap-3">
              <div>
                <div class="text-xs font-bold text-white flex items-center gap-1.5">
                  <span>📋</span> 入退室ログ CSV
                </div>
                <p class="text-[11px] text-slate-400 mt-1">
                  過去の入退室打刻日時、種別（入室/退室/強制退室）等の履歴を取り込みます。
                </p>
              </div>
              <button 
                type="button"
                on:click={handleImportLogs}
                aria-label="入退室ログCSVをインポート"
                class="dads-btn dads-btn-dark dads-btn-sm dads-btn-dark-primary w-full"
              >
                インポート
              </button>
            </div>
          </div>
        </div>

        <!-- 2. 年度別入退室ログ出力 -->
        <div class="p-4 bg-slate-800/60 rounded-2xl border border-slate-700/60">
          <div class="font-bold text-white text-sm mb-1 flex items-center gap-2">
            <span>📊</span> yyyy年度 入退室ログ出力 (CSV)
          </div>
          <p class="text-xs text-slate-400 mb-3">
            指定した年度（4月1日〜翌年3月31日）のログをCSV形式でダウンロード・保存します。
          </p>
          <div class="flex gap-2 items-center">
            <input 
              type="number" 
              bind:value={exportYear} 
              min="2000" 
              max="2100" 
              aria-label="出力対象年度"
              class="dads-focus-dark bg-slate-900 border border-slate-600 text-white rounded-xl px-3 py-2 text-sm w-32 font-mono"
            />
            <button 
              type="button"
              on:click={handleExportCSV}
              aria-label="指定年度の入退室ログをCSV出力"
              class="dads-btn dads-btn-dark dads-btn-sm dads-btn-dark-primary"
            >
              出力
            </button>
          </div>
        </div>

        <!-- 3. 手動一斉強制退室 -->
        <div class="p-4 bg-slate-800/60 rounded-2xl border border-slate-700/60">
          <div class="font-bold text-amber-300 text-sm mb-1 flex items-center gap-2">
            <span>🚪</span> 在室者の一括強制退室 (手動実行)
          </div>
          <p class="text-xs text-slate-400 mb-3">
            現在在室中のすべての利用者を即座に強制退室させます（毎日23:00に自動実行される処理の手動トリガーです）。
          </p>
          <button 
            type="button"
            on:click={handleForceExitAll}
            aria-label="在室中メンバーを一括強制退室"
            class="dads-btn dads-btn-dark dads-btn-sm dads-btn-dark-warning w-full"
          >
            実行
          </button>
        </div>

        <!-- 4. 登録者の削除 -->
        <div class="p-4 bg-slate-800/60 rounded-2xl border border-slate-700/60">
          <div class="font-bold text-rose-300 text-sm mb-1 flex items-center gap-2">
            <span>🗑️</span> 登録利用者の削除
          </div>
          <p class="text-xs text-slate-400 mb-2">
            削除対象の識別カードID（磁気またはNFC IDm）または学籍番号を指定して削除します。
          </p>
          <div class="flex gap-2 items-center">
            <input 
              type="text" 
              value={deleteCardId}
              on:input={handleDeleteCardIdInput}
              on:compositionend={handleDeleteCardIdInput}
              autocapitalize="characters"
              placeholder="カードID / 学籍番号を入力" 
              class="dads-focus-dark bg-slate-900 border border-slate-600 text-white rounded-xl px-3 py-2 text-sm flex-1 font-mono uppercase"
            />
            <button 
              type="button"
              on:click={handleDeleteUser}
              aria-label="指定した利用者を削除"
              class="dads-btn dads-btn-dark dads-btn-sm dads-btn-dark-danger"
            >
              削除
            </button>
          </div>
        </div>

        <!-- 5. 入退室ログ全削除 -->
        <div class="p-4 bg-slate-800/60 rounded-2xl border border-slate-700/60">
          <div class="font-bold text-rose-400 text-sm mb-1 flex items-center gap-2">
            <span>💣</span> 全入退室ログの完全初期化
          </div>
          <p class="text-xs text-slate-400 mb-3">
            蓄積されたすべての入退室ログを削除します（利用者マスターデータは残ります）。
          </p>
          <button 
            type="button"
            on:click={handleClearAllLogs}
            aria-label="全入退室ログ履歴を消去"
            class="dads-btn dads-btn-dark dads-btn-sm dads-btn-dark-danger-outline w-full"
          >
            消去
          </button>
        </div>
      </div>

      <div class="flex justify-end pt-3 border-t border-slate-800">
        <button 
          type="button"
          on:click={onClose}
          class="dads-btn dads-btn-dark dads-btn-sm dads-btn-dark-outline"
        >
          閉じる
        </button>
      </div>
    {/if}

  </div>
</div>

<style>
  .animate-fade {
    animation: fadeIn 0.2s ease-out;
  }
  @keyframes fadeIn {
    from { opacity: 0; transform: scale(0.98); }
    to { opacity: 1; transform: scale(1); }
  }
</style>
