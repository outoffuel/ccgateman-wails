<script>
  import { onMount } from 'svelte';
  import FiscalYearSelect from './FiscalYearSelect.svelte';
  import {
    DiagnoseLedger,
    SaveLedgerAudit,
    PreviewCompactAdminNos,
    ApplyCompactAdminNos,
    UndoLastCompactAdminNos
  } from '../../adminApi.js';

  export let fiscalYear = 2026;
  export let availableFiscalYears = [2026];
  export let currentFiscalYear = 2026;
  export let onRefresh = () => {};
  export let onEditUser = () => {};

  let targetFY = fiscalYear;
  let diagnosis = null;
  let loading = false;
  let feedbackMsg = '';
  let feedbackIsError = false;

  // Phase 1: スポットチェック（最新＋層化ランダム抽出）
  let sampleSize = 5; // 5 | 10
  let sampleItems = []; // { user, tag: '最新' | 'ランダム', status: 'pending' | 'match' | 'mismatch' }
  let auditNote = '';
  let isSavingAudit = false;

  // Phase 2: 二分探索モード（ズレ開始番号特定）
  let bsActive = false;
  let bsUsers = [];
  let bsLow = 0; // 探索下限インデックス (未確認含む)
  let bsHigh = -1; // 探索上限インデックス
  let bsConfirmedMatchMax = -1;
  let bsConfirmedMismatchMin = -1;
  let bsSteps = 0;
  let bsResultUser = null; // 収束した最初のズレ対象

  // Phase 2: 開始番号指定の部分前詰め（ドライラン＆Undo付き）
  let compactStartNo = 1;
  let compactMaxBound = '';
  let compactPreview = null;
  let isPreviewing = false;
  let isApplying = false;
  let isUndoing = false;

  $: normalUsers = (diagnosis?.orderedUsers || []).filter((u) => {
    if (diagnosis?.normalBandMax > 0 && (diagnosis?.specialBandNumbers?.length || 0) > 0) {
      return u.adminNoInt <= diagnosis.normalBandMax;
    }
    return true;
  });

  $: checkedSampleCount = sampleItems.filter((i) => i.status !== 'pending').length;
  $: matchedSampleCount = sampleItems.filter((i) => i.status === 'match').length;
  $: mismatchSampleCount = sampleItems.filter((i) => i.status === 'mismatch').length;

  $: bsMidIndex = bsActive && bsLow <= bsHigh ? Math.floor((bsLow + bsHigh) / 2) : -1;
  $: bsMidUser = bsMidIndex >= 0 && bsMidIndex < bsUsers.length ? bsUsers[bsMidIndex] : null;
  $: bsRemainingSteps = bsActive && bsLow <= bsHigh
    ? Math.max(1, Math.ceil(Math.log2(bsHigh - bsLow + 2)))
    : 0;

  onMount(() => {
    targetFY = fiscalYear || currentFiscalYear || new Date().getFullYear();
    loadDiagnosis();
  });

  async function loadDiagnosis() {
    loading = true;
    feedbackMsg = '';
    feedbackIsError = false;
    compactPreview = null;
    try {
      const res = await DiagnoseLedger(Number(targetFY), 0);
      diagnosis = res;

      // 最初の欠番があれば部分前詰めの開始番号初期値にセット
      if (res?.missingNumbers && res.missingNumbers.length > 0) {
        compactStartNo = res.missingNumbers[0];
      } else {
        compactStartNo = 1;
      }
      // 特別枠が検出された場合は通常帯上限を自動セットして保護
      if (res?.specialBandNumbers && res.specialBandNumbers.length > 0 && res.normalBandMax > 0) {
        compactMaxBound = String(res.normalBandMax);
      } else {
        compactMaxBound = '';
      }

      // 既存のスポットチェック・二分探索状態をリセットして再抽出
      resetBinarySearch();
      generateHybridSample();
    } catch (err) {
      feedbackIsError = true;
      feedbackMsg = '台帳診断の取得に失敗しました: ' + (err?.message || err);
    } finally {
      loading = false;
    }
  }

  function handleSelectFY(fy) {
    targetFY = Number(fy);
    loadDiagnosis();
  }

  // ハイブリッド抽出: 末尾の最新2〜3名 + 残りから層化ランダム抽出
  function generateHybridSample() {
    const pool = normalUsers;
    if (!pool || pool.length === 0) {
      sampleItems = [];
      return;
    }

    const total = Math.min(sampleSize, pool.length);
    const latestCount = Math.min(total >= 10 ? 3 : 2, pool.length);
    const latestSlice = pool.slice(pool.length - latestCount);
    const selectedMap = new Map();
    for (const u of latestSlice) {
      selectedMap.set(u.cardId, { user: u, tag: '最新', status: 'pending' });
    }

    const remainingPool = pool.slice(0, pool.length - latestCount);
    const randomNeeded = Math.min(total - selectedMap.size, remainingPool.length);

    if (randomNeeded > 0 && remainingPool.length > 0) {
      const bucketSize = remainingPool.length / randomNeeded;
      for (let b = 0; b < randomNeeded; b++) {
        const start = Math.floor(b * bucketSize);
        const end = Math.max(start + 1, Math.min(remainingPool.length, Math.floor((b + 1) * bucketSize)));
        const pickIdx = start + Math.floor(Math.random() * (end - start));
        const picked = remainingPool[pickIdx];
        if (picked && !selectedMap.has(picked.cardId)) {
          selectedMap.set(picked.cardId, { user: picked, tag: 'ランダム', status: 'pending' });
        }
      }
    }

    sampleItems = Array.from(selectedMap.values()).sort(
      (a, b) => a.user.adminNoInt - b.user.adminNoInt
    );
  }

  function setSampleStatus(cardId, status) {
    sampleItems = sampleItems.map((item) =>
      item.user.cardId === cardId ? { ...item, status } : item
    );
  }

  async function handleSaveSpotCheck() {
    if (checkedSampleCount === 0) {
      feedbackIsError = true;
      feedbackMsg = '1件以上「一致」または「ズレ」を判定してから記録してください。';
      return;
    }
    isSavingAudit = true;
    feedbackMsg = '';
    feedbackIsError = false;
    try {
      const firstMismatch = sampleItems.find((i) => i.status === 'mismatch')?.user?.adminNo || '';
      await SaveLedgerAudit({
        fiscalYear: Number(targetFY),
        checkedCount: checkedSampleCount,
        matchedCount: matchedSampleCount,
        mismatchCount: mismatchSampleCount,
        mode: 'spot_check',
        firstMismatchNo: firstMismatch,
        note: auditNote
      });
      auditNote = '';
      feedbackMsg = `スポットチェック結果を記録しました（確認 ${checkedSampleCount}件 / 一致 ${matchedSampleCount}件 / ズレ ${mismatchSampleCount}件）。`;
      await loadDiagnosis();
    } catch (err) {
      feedbackIsError = true;
      feedbackMsg = '照合履歴の保存に失敗しました: ' + (err?.message || err);
    } finally {
      isSavingAudit = false;
    }
  }

  // 二分探索モード開始（スポットチェックの判定結果があれば探索範囲を自動絞り込み）
  function startBinarySearch(fromSpotCheck = false) {
    const pool = normalUsers;
    if (!pool || pool.length === 0) return;

    bsUsers = pool;
    bsSteps = 0;
    bsResultUser = null;
    bsConfirmedMatchMax = -1;
    bsConfirmedMismatchMin = -1;

    let low = 0;
    let high = pool.length - 1;

    if (fromSpotCheck && sampleItems.length > 0) {
      const idxByCard = new Map(pool.map((u, idx) => [u.cardId, idx]));
      let maxMatchIdx = -1;
      let minMismatchIdx = pool.length;

      for (const item of sampleItems) {
        const idx = idxByCard.get(item.user.cardId);
        if (idx === undefined) continue;
        if (item.status === 'match' && idx > maxMatchIdx) maxMatchIdx = idx;
        if (item.status === 'mismatch' && idx < minMismatchIdx) minMismatchIdx = idx;
      }

      if (minMismatchIdx < pool.length) {
        bsConfirmedMismatchMin = minMismatchIdx;
        high = minMismatchIdx - 1;
      }
      if (maxMatchIdx >= 0 && maxMatchIdx < minMismatchIdx) {
        bsConfirmedMatchMax = maxMatchIdx;
        low = maxMatchIdx + 1;
      }
    }

    bsLow = low;
    bsHigh = high;
    bsActive = true;

    if (bsLow > bsHigh && bsConfirmedMismatchMin >= 0) {
      bsResultUser = bsUsers[bsConfirmedMismatchMin];
    }
  }

  function answerBinarySearch(isMatch) {
    if (!bsActive || bsMidIndex < 0) return;
    bsSteps += 1;
    if (isMatch) {
      bsConfirmedMatchMax = bsMidIndex;
      bsLow = bsMidIndex + 1;
    } else {
      bsConfirmedMismatchMin = bsMidIndex;
      bsHigh = bsMidIndex - 1;
    }

    if (bsLow > bsHigh) {
      if (bsConfirmedMismatchMin >= 0 && bsConfirmedMismatchMin < bsUsers.length) {
        bsResultUser = bsUsers[bsConfirmedMismatchMin];
      } else {
        bsResultUser = null;
      }
    }
  }

  function resetBinarySearch() {
    bsActive = false;
    bsUsers = [];
    bsLow = 0;
    bsHigh = -1;
    bsConfirmedMatchMax = -1;
    bsConfirmedMismatchMin = -1;
    bsSteps = 0;
    bsResultUser = null;
  }

  async function handleSaveBinarySearchResult() {
    isSavingAudit = true;
    feedbackMsg = '';
    feedbackIsError = false;
    try {
      const mismatchNo = bsResultUser ? bsResultUser.adminNo : '';
      await SaveLedgerAudit({
        fiscalYear: Number(targetFY),
        checkedCount: bsSteps,
        matchedCount: bsResultUser ? Math.max(0, bsSteps - 1) : bsSteps,
        mismatchCount: bsResultUser ? 1 : 0,
        mode: 'binary_search',
        firstMismatchNo: mismatchNo,
        note: bsResultUser
          ? `二分探索でズレ開始番号 No.${mismatchNo} (${bsResultUser.name}) を特定`
          : '二分探索でズレなしを確認'
      });
      feedbackMsg = bsResultUser
        ? `二分探索結果を記録しました（ズレ開始: No.${mismatchNo}）。`
        : '二分探索結果（ズレなし）を記録しました。';
      await loadDiagnosis();
    } catch (err) {
      feedbackIsError = true;
      feedbackMsg = '二分探索結果の保存に失敗しました: ' + (err?.message || err);
    } finally {
      isSavingAudit = false;
    }
  }

  function applyStartNoToCompaction(no) {
    const parsed = Number(no);
    if (parsed >= 1) {
      compactStartNo = parsed;
      compactPreview = null;
      feedbackIsError = false;
      feedbackMsg = `部分前詰めの開始番号に ${parsed} をセットしました。「試算」を押して変更内容を確認してください。`;
    }
  }

  async function handlePreviewCompact() {
    const startVal = Math.max(1, Number(compactStartNo) || 1);
    const maxVal = compactMaxBound === '' ? 0 : Math.max(0, Number(compactMaxBound) || 0);
    isPreviewing = true;
    feedbackMsg = '';
    feedbackIsError = false;
    try {
      compactPreview = await PreviewCompactAdminNos(Number(targetFY), startVal, maxVal);
      if (compactPreview.changes.length === 0) {
        feedbackMsg = `指定範囲（開始: ${startVal}${maxVal > 0 ? ` 〜 上限: ${maxVal}` : ' 〜 末尾'}）に前詰めが必要な飛び番号はありません。`;
      }
    } catch (err) {
      feedbackIsError = true;
      feedbackMsg = '前詰め試算に失敗しました: ' + (err?.message || err);
    } finally {
      isPreviewing = false;
    }
  }

  async function handleApplyCompact() {
    if (!compactPreview || compactPreview.changes.length === 0) return;
    const count = compactPreview.changes.length;
    if (!confirm(`${targetFY}年度の登録番号 ${count} 件を前詰め更新しますか？\n（実行前の状態はスナップショット保存され、直後であれば「元に戻す」で復元できます）`)) {
      return;
    }
    isApplying = true;
    feedbackMsg = '';
    feedbackIsError = false;
    try {
      const res = await ApplyCompactAdminNos(
        Number(targetFY),
        compactPreview.startNo,
        compactPreview.maxBound
      );
      compactPreview = null;
      feedbackMsg = `${res.updatedCount} 件の登録番号を前詰めしました（誤操作時は下の「元に戻す」で復元できます）。`;
      onRefresh();
      await loadDiagnosis();
    } catch (err) {
      feedbackIsError = true;
      feedbackMsg = '前詰めの適用に失敗しました: ' + (err?.message || err);
    } finally {
      isApplying = false;
    }
  }

  async function handleUndoCompact() {
    if (!diagnosis?.latestUndoBatch) return;
    if (!confirm(`直前の前詰め（${diagnosis.latestUndoBatch.count}件）を取り消し、元の登録番号へ復元しますか？`)) {
      return;
    }
    isUndoing = true;
    feedbackMsg = '';
    feedbackIsError = false;
    try {
      const res = await UndoLastCompactAdminNos(Number(targetFY));
      compactPreview = null;
      feedbackMsg = `${res.restoredCount} 件の登録番号を前詰め前の状態へ復元しました。`;
      onRefresh();
      await loadDiagnosis();
    } catch (err) {
      feedbackIsError = true;
      feedbackMsg = '復元に失敗しました: ' + (err?.message || err);
    } finally {
      isUndoing = false;
    }
  }

  function formatShortDate(iso) {
    if (!iso) return '-';
    return iso.slice(0, 10);
  }

  function formatDateTime(iso) {
    if (!iso) return '-';
    return iso.replace('T', ' ').slice(0, 16);
  }
</script>

<div class="space-y-4">
  <!-- 上部バー: 対象年度・再診断・前回照合ステータス -->
  <div class="flex flex-wrap items-center justify-between gap-3 p-4 bg-m3-surface-container-low rounded-3xl border border-m3-outline-variant/60">
    <div class="flex flex-wrap items-center gap-2.5">
      <FiscalYearSelect
        id="audit-fiscal-year-select"
        {availableFiscalYears}
        selectedFiscalYear={targetFY}
        {currentFiscalYear}
        size="sm"
        align="left"
        onSelect={handleSelectFY}
      />
      <button
        type="button"
        on:click={loadDiagnosis}
        disabled={loading}
        aria-disabled={loading}
        aria-label="台帳の整合性診断を再実行"
        class="m3-btn-neutral dads-target-xs"
      >
        {loading ? '読込中...' : '更新'}
      </button>
    </div>

    <div class="text-xs">
      {#if diagnosis?.lastAudit}
        {#if diagnosis.daysSinceLastAudit >= 14}
          <span class="inline-flex items-center gap-1.5 px-3 py-1 rounded-full bg-m3-warning-container text-m3-on-warning-container font-bold">
            前回照合: {formatShortDate(diagnosis.lastAudit.createdAt)}（{diagnosis.daysSinceLastAudit}日経過）
          </span>
        {:else}
          <span class="inline-flex items-center gap-1.5 px-3 py-1 rounded-full bg-m3-tertiary-container text-m3-on-tertiary-container font-bold">
            前回照合: {formatShortDate(diagnosis.lastAudit.createdAt)}（{diagnosis.daysSinceLastAudit}日前）
          </span>
        {/if}
      {:else}
        <span class="inline-flex items-center gap-1.5 px-3 py-1 rounded-full bg-m3-warning-container text-m3-on-warning-container font-bold">
          台帳照合: 未実施
        </span>
      {/if}
    </div>
  </div>

  {#if feedbackMsg}
    <div
      role="status"
      class={`p-3.5 rounded-2xl text-xs font-semibold whitespace-pre-line ${feedbackIsError ? 'bg-m3-error-container text-m3-on-error-container' : 'bg-m3-tertiary-container text-m3-on-tertiary-container'}`}
    >
      {feedbackMsg}
    </div>
  {/if}

  <!-- ① 自動整合性診断 (フェーズ1) -->
  <div class="p-5 bg-m3-surface-container-low rounded-3xl border border-m3-outline-variant/60 space-y-3">
    <div class="flex items-center justify-between gap-2">
      <div class="font-bold text-m3-on-surface text-sm">1. DB自動整合性診断</div>
      {#if diagnosis}
        <span class="text-xs text-m3-on-surface-variant font-mono">
          登録者 {diagnosis.totalUsers}名 / 通常帯上限 {diagnosis.normalBandMax || '-'}
        </span>
      {/if}
    </div>

    {#if diagnosis}
      <div class="grid grid-cols-2 sm:grid-cols-4 gap-2.5 text-center">
        <div class="p-3 rounded-2xl bg-m3-surface-container-lowest border border-m3-outline-variant/50">
          <div class="text-[11px] font-bold text-m3-on-surface-variant">欠番</div>
          <div class={`text-lg font-extrabold font-mono mt-0.5 ${diagnosis.missingNumbers.length > 0 ? 'text-m3-error' : 'text-m3-primary'}`}>
            {diagnosis.missingNumbers.length}
          </div>
        </div>
        <div class="p-3 rounded-2xl bg-m3-surface-container-lowest border border-m3-outline-variant/50">
          <div class="text-[11px] font-bold text-m3-on-surface-variant">重複番号</div>
          <div class={`text-lg font-extrabold font-mono mt-0.5 ${diagnosis.duplicateNumbers.length > 0 ? 'text-m3-error' : 'text-m3-primary'}`}>
            {diagnosis.duplicateNumbers.length}
          </div>
        </div>
        <div class="p-3 rounded-2xl bg-m3-surface-container-lowest border border-m3-outline-variant/50">
          <div class="text-[11px] font-bold text-m3-on-surface-variant">番号未設定</div>
          <div class={`text-lg font-extrabold font-mono mt-0.5 ${diagnosis.emptyAdminNoUsers.length > 0 ? 'text-m3-warning' : 'text-m3-primary'}`}>
            {diagnosis.emptyAdminNoUsers.length}
          </div>
        </div>
        <div class="p-3 rounded-2xl bg-m3-surface-container-lowest border border-m3-outline-variant/50">
          <div class="text-[11px] font-bold text-m3-on-surface-variant">登録日逆転</div>
          <div class={`text-lg font-extrabold font-mono mt-0.5 ${diagnosis.orderInversions.length > 0 ? 'text-m3-warning' : 'text-m3-primary'}`}>
            {diagnosis.orderInversions.length}
          </div>
        </div>
      </div>

      {#if diagnosis.missingNumbers.length > 0}
        <div class="p-3 rounded-2xl bg-m3-error-container/50 border border-m3-error/25 flex flex-wrap items-center justify-between gap-2 text-xs">
          <div class="text-m3-on-error-container">
            <span class="font-bold">検出された欠番:</span>
            <span class="font-mono ml-1">
              {diagnosis.missingNumbers.slice(0, 20).join(', ')}{diagnosis.missingNumbers.length > 20 ? ` ... 他${diagnosis.missingNumbers.length - 20}件` : ''}
            </span>
          </div>
          <button
            type="button"
            on:click={() => applyStartNoToCompaction(diagnosis.missingNumbers[0])}
            aria-label={`最初の欠番 ${diagnosis.missingNumbers[0]} を部分前詰めの開始番号に反映`}
            class="m3-btn-outlined dads-target-xs"
          >
            反映
          </button>
        </div>
      {/if}

      {#if diagnosis.duplicateNumbers.length > 0}
        <div class="p-3 rounded-2xl bg-m3-error-container/50 border border-m3-error/25 text-xs text-m3-on-error-container">
          <span class="font-bold">重複番号:</span>
          <span class="font-mono ml-1">{diagnosis.duplicateNumbers.join(', ')}</span>
        </div>
      {/if}

      {#if diagnosis.specialBandNumbers.length > 0}
        <div class="p-3 rounded-2xl bg-m3-secondary-container/60 text-xs text-m3-on-secondary-container">
          <span class="font-bold">教職員枠（999カウントダウン）・特別番号帯:</span>
          <span class="font-mono ml-1">{diagnosis.specialBandNumbers.join(', ')}</span>
          <span class="ml-1">（通常連番の欠番計算・前詰め対象から自動除外）</span>
        </div>
      {/if}
    {/if}
  </div>

  <!-- ② 紙の登録簿スポットチェック (フェーズ1: 最新＋層化ランダム抽出) -->
  <div class="p-5 bg-m3-surface-container-low rounded-3xl border border-m3-outline-variant/60 space-y-3">
    <div class="flex flex-wrap items-center justify-between gap-2">
      <div>
        <div class="font-bold text-m3-on-surface text-sm">2. 紙台帳スポットチェック</div>
        <p class="text-[11px] text-m3-on-surface-variant mt-0.5">
          末尾の最新登録者と各番号帯からの層化ランダム抽出を組み合わせて、紙の登録簿と突き合わせます。
        </p>
      </div>
      <div class="flex items-center gap-2 shrink-0">
        <div role="tablist" aria-label="抽出件数" class="inline-flex flex-nowrap rounded-full border border-m3-outline/60 overflow-hidden text-xs font-bold divide-x divide-m3-outline/50 bg-m3-surface-container-lowest">
          <button
            type="button"
            role="tab"
            aria-selected={sampleSize === 5}
            on:click={() => { sampleSize = 5; generateHybridSample(); }}
            class="px-3 py-1 whitespace-nowrap transition-colors duration-150 dads-focus {sampleSize === 5 ? 'bg-m3-secondary-container text-m3-on-secondary-container' : 'text-m3-on-surface-variant hover:bg-m3-surface-container-high'}"
          >
            5件
          </button>
          <button
            type="button"
            role="tab"
            aria-selected={sampleSize === 10}
            on:click={() => { sampleSize = 10; generateHybridSample(); }}
            class="px-3 py-1 whitespace-nowrap transition-colors duration-150 dads-focus {sampleSize === 10 ? 'bg-m3-secondary-container text-m3-on-secondary-container' : 'text-m3-on-surface-variant hover:bg-m3-surface-container-high'}"
          >
            10件
          </button>
        </div>
        <button
          type="button"
          on:click={generateHybridSample}
          aria-label="照合対象を再抽出"
          class="m3-btn-outlined dads-target-xs"
        >
          抽出
        </button>
      </div>
    </div>

    {#if sampleItems.length === 0}
      <p class="text-xs text-m3-on-surface-variant py-3 text-center">対象年度の登録データがありません。</p>
    {:else}
      <div class="space-y-2">
        {#each sampleItems as item (item.user.cardId)}
          <div class="p-3 rounded-2xl border transition-colors duration-150 flex flex-col sm:flex-row sm:items-center justify-between gap-2.5 {item.status === 'match' ? 'bg-m3-tertiary-container/45 border-m3-tertiary/40' : (item.status === 'mismatch' ? 'bg-m3-error-container/55 border-m3-error/40' : 'bg-m3-surface-container-lowest border-m3-outline-variant/60')}">
            <div class="flex items-center gap-3 min-w-0">
              <div class="px-2.5 py-1.5 rounded-xl bg-m3-primary-container text-m3-on-primary-container font-mono font-extrabold text-sm tabular-nums shrink-0">
                No.{item.user.adminNo}
              </div>
              <div class="min-w-0">
                <div class="flex flex-wrap items-center gap-1.5">
                  <span class="font-bold text-xs text-m3-on-surface name-display">{item.user.name}</span>
                  <span class="px-2 py-0.5 rounded-full text-[10px] font-bold {item.tag === '最新' ? 'bg-m3-primary-container text-m3-on-primary-container' : 'bg-m3-surface-container-high text-m3-on-surface-variant'}">
                    {item.tag}
                  </span>
                </div>
                <div class="text-[11px] text-m3-on-surface-variant flex flex-wrap gap-x-2.5 gap-y-0.5 mt-0.5">
                  {#if item.user.furigana}
                    <span class="name-display">{item.user.furigana}</span>
                  {/if}
                  <span class="font-mono">{item.user.studentNo || item.user.cardId}</span>
                  <span class="font-mono">登録日: {formatShortDate(item.user.createdAt)}</span>
                </div>
              </div>
            </div>

            <div class="flex items-center gap-1.5 shrink-0 self-end sm:self-center">
              <button
                type="button"
                on:click={() => setSampleStatus(item.user.cardId, 'match')}
                aria-pressed={item.status === 'match'}
                aria-label={`No.${item.user.adminNo} ${item.user.name} は紙台帳と一致`}
                class="{item.status === 'match' ? 'm3-btn-filled' : 'm3-btn-neutral'} dads-target-xs"
              >
                一致
              </button>
              <button
                type="button"
                on:click={() => setSampleStatus(item.user.cardId, 'mismatch')}
                aria-pressed={item.status === 'mismatch'}
                aria-label={`No.${item.user.adminNo} ${item.user.name} は紙台帳とズレあり`}
                class="{item.status === 'mismatch' ? 'm3-btn-danger' : 'm3-btn-danger-outlined'} dads-target-xs"
              >
                ズレ
              </button>
              <button
                type="button"
                on:click={() => onEditUser(item.user)}
                aria-label={`No.${item.user.adminNo} ${item.user.name} を編集`}
                class="m3-btn-text dads-target-xs"
              >
                編集
              </button>
            </div>
          </div>
        {/each}
      </div>

      <div class="flex flex-col sm:flex-row sm:items-center justify-between gap-2.5 pt-2 border-t border-m3-outline-variant/40">
        <div class="text-xs text-m3-on-surface-variant font-semibold">
          判定済: {checkedSampleCount}/{sampleItems.length}（一致 {matchedSampleCount} / ズレ {mismatchSampleCount}）
        </div>
        <div class="flex items-center gap-2">
          <input
            type="text"
            bind:value={auditNote}
            placeholder="メモ（任意）"
            aria-label="照合メモ"
            class="m3-input-outlined py-1.5 w-44"
          />
          <button
            type="button"
            on:click={handleSaveSpotCheck}
            disabled={isSavingAudit || checkedSampleCount === 0}
            aria-disabled={isSavingAudit || checkedSampleCount === 0}
            aria-label="スポットチェック結果を履歴へ記録"
            class="m3-btn-filled dads-target-xs"
          >
            記録
          </button>
        </div>
      </div>

      {#if mismatchSampleCount > 0}
        <div class="p-3 rounded-2xl bg-m3-warning-container/60 text-m3-on-warning-container text-xs flex flex-wrap items-center justify-between gap-2">
          <span class="font-bold">ズレが検出されました。二分探索でズレ開始番号を特定できます。</span>
          <button
            type="button"
            on:click={() => startBinarySearch(true)}
            aria-label="スポットチェック結果を引き継いで二分探索を開始"
            class="m3-btn-warning dads-target-xs"
          >
            探索
          </button>
        </div>
      {/if}
    {/if}
  </div>

  <!-- ③ 二分探索モード (フェーズ2: ズレ開始地点のピンポイント特定) -->
  <div class="p-5 bg-m3-surface-container-low rounded-3xl border border-m3-outline-variant/60 space-y-3">
    <div class="flex flex-wrap items-center justify-between gap-2">
      <div>
        <div class="font-bold text-m3-on-surface text-sm">3. ズレ開始番号の特定（二分探索）</div>
        <p class="text-[11px] text-m3-on-surface-variant mt-0.5">
          中間番号のユーザーを順番に確認し、最小回数で「正確に何番から紙台帳とズレ始めたか」を特定します。
        </p>
      </div>
      <div class="flex items-center gap-2 shrink-0">
        {#if !bsActive}
          <button
            type="button"
            on:click={() => startBinarySearch(mismatchSampleCount > 0)}
            disabled={normalUsers.length === 0}
            aria-disabled={normalUsers.length === 0}
            aria-label="二分探索を開始"
            class="m3-btn-tonal dads-target-xs"
          >
            開始
          </button>
        {:else}
          <button
            type="button"
            on:click={resetBinarySearch}
            aria-label="二分探索をリセット"
            class="m3-btn-neutral dads-target-xs"
          >
            リセット
          </button>
        {/if}
      </div>
    </div>

    {#if bsActive}
      {#if bsMidUser}
        <div class="p-4 rounded-2xl bg-m3-surface-container-lowest border border-m3-primary/35 space-y-3">
          <div class="flex flex-wrap items-center justify-between gap-2 text-xs">
            <span class="font-bold text-m3-primary">紙の登録簿と照合してください（あと約 {bsRemainingSteps} 回）</span>
            <span class="text-m3-on-surface-variant font-mono">
              探索範囲: No.{bsUsers[bsLow]?.adminNo} 〜 No.{bsUsers[bsHigh]?.adminNo}
            </span>
          </div>

          <div class="flex flex-col sm:flex-row sm:items-center justify-between gap-3">
            <div class="flex items-center gap-3">
              <div class="px-3.5 py-2 rounded-2xl bg-m3-primary text-m3-on-primary font-mono font-extrabold text-base tabular-nums">
                No.{bsMidUser.adminNo}
              </div>
              <div>
                <div class="font-bold text-sm text-m3-on-surface name-display">{bsMidUser.name}</div>
                <div class="text-xs text-m3-on-surface-variant flex flex-wrap gap-x-3 mt-0.5">
                  {#if bsMidUser.furigana}
                    <span class="name-display">{bsMidUser.furigana}</span>
                  {/if}
                  <span class="font-mono">{bsMidUser.studentNo || bsMidUser.cardId}</span>
                  <span class="font-mono">登録日: {formatShortDate(bsMidUser.createdAt)}</span>
                </div>
              </div>
            </div>

            <div class="flex items-center gap-2 shrink-0">
              <button
                type="button"
                on:click={() => answerBinarySearch(true)}
                aria-label={`No.${bsMidUser.adminNo} は紙台帳と一致`}
                class="m3-btn-filled dads-target-xs"
              >
                一致
              </button>
              <button
                type="button"
                on:click={() => answerBinarySearch(false)}
                aria-label={`No.${bsMidUser.adminNo} は紙台帳とズレあり`}
                class="m3-btn-danger dads-target-xs"
              >
                ズレ
              </button>
            </div>
          </div>
        </div>
      {:else if bsResultUser}
        <div class="p-4 rounded-2xl bg-m3-error-container/60 border border-m3-error/30 space-y-2.5">
          <div class="text-xs font-bold text-m3-on-error-container">
            特定完了：最初にズレが生じている登録番号は <span class="font-mono text-sm underline">No.{bsResultUser.adminNo}</span>（<span class="name-display">{bsResultUser.name}</span>）です（確認回数: {bsSteps}回）
          </div>
          <div class="flex flex-wrap items-center gap-2">
            <button
              type="button"
              on:click={() => applyStartNoToCompaction(bsResultUser.adminNo)}
              aria-label={`特定した No.${bsResultUser.adminNo} を部分前詰めの開始番号へ反映`}
              class="m3-btn-filled dads-target-xs"
            >
              反映
            </button>
            <button
              type="button"
              on:click={() => onEditUser(bsResultUser)}
              aria-label={`No.${bsResultUser.adminNo} ${bsResultUser.name} を編集`}
              class="m3-btn-outlined dads-target-xs"
            >
              編集
            </button>
            <button
              type="button"
              on:click={handleSaveBinarySearchResult}
              disabled={isSavingAudit}
              aria-disabled={isSavingAudit}
              aria-label="二分探索の結果を照合履歴へ記録"
              class="m3-btn-tonal dads-target-xs"
            >
              記録
            </button>
          </div>
        </div>
      {:else}
        <div class="p-4 rounded-2xl bg-m3-tertiary-container/70 text-m3-on-tertiary-container text-xs flex flex-wrap items-center justify-between gap-2">
          <span class="font-bold">探索完了：ズレは検出されませんでした（確認回数: {bsSteps}回）。</span>
          <button
            type="button"
            on:click={handleSaveBinarySearchResult}
            disabled={isSavingAudit}
            aria-disabled={isSavingAudit}
            aria-label="探索結果を履歴へ記録"
            class="m3-btn-tonal dads-target-xs"
          >
            記録
          </button>
        </div>
      {/if}
    {/if}
  </div>

  <!-- ④ 開始番号指定の部分前詰め (フェーズ2: ドライラン＋スナップショットUndo付き) -->
  <div class="p-5 bg-m3-surface-container-low rounded-3xl border border-m3-outline-variant/60 space-y-3">
    <div>
      <div class="font-bold text-m3-on-surface text-sm">4. 登録番号の部分前詰め（ドライラン＆Undo対応）</div>
      <p class="text-[11px] text-m3-on-surface-variant mt-0.5">
        指定した開始番号より前の番号は一切変えず、開始番号以降の欠番のみを安全に前詰めします。先に「試算」で差分を確認してください。
      </p>
    </div>

    <div class="flex flex-wrap items-end gap-3">
      <div>
        <label for="compact-start-no" class="block text-[11px] font-bold text-m3-on-surface-variant mb-1">開始番号（これ未満は保護）</label>
        <input
          id="compact-start-no"
          type="number"
          min="1"
          bind:value={compactStartNo}
          on:input={() => compactPreview = null}
          class="m3-input-outlined w-32 font-mono py-1.5"
        />
      </div>
      <div>
        <label for="compact-max-bound" class="block text-[11px] font-bold text-m3-on-surface-variant mb-1">上限番号（空欄＝末尾まで）</label>
        <input
          id="compact-max-bound"
          type="number"
          min="0"
          bind:value={compactMaxBound}
          on:input={() => compactPreview = null}
          placeholder="任意"
          class="m3-input-outlined w-36 font-mono py-1.5"
        />
      </div>
      <button
        type="button"
        on:click={handlePreviewCompact}
        disabled={isPreviewing || isApplying}
        aria-disabled={isPreviewing || isApplying}
        aria-label="指定範囲で部分前詰めをドライラン試算"
        class="m3-btn-outlined"
      >
        {isPreviewing ? '試算中...' : '試算'}
      </button>
      {#if compactPreview && compactPreview.changes.length > 0}
        <button
          type="button"
          on:click={handleApplyCompact}
          disabled={isApplying}
          aria-disabled={isApplying}
          aria-label={`${compactPreview.changes.length}件の登録番号前詰めを適用`}
          class="m3-btn-warning"
        >
          {isApplying ? '適用中...' : '適用'}
        </button>
      {/if}
    </div>

    {#if compactPreview && compactPreview.changes.length > 0}
      <div class="rounded-2xl border border-m3-warning/40 bg-m3-surface-container-lowest overflow-hidden">
        <div class="px-4 py-2.5 bg-m3-warning-container/50 text-m3-on-warning-container text-xs font-bold flex flex-wrap justify-between gap-2">
          <span>ドライラン結果：変更対象 {compactPreview.changes.length}件（無変更・保護 {compactPreview.unchangedCount}件）</span>
          <span class="font-mono">次回採番予定: {compactPreview.resultNextNo}</span>
        </div>
        <div class="max-h-44 overflow-y-auto">
          <table class="w-full text-left text-xs border-collapse">
            <thead class="bg-m3-surface-container-low text-m3-on-surface-variant font-bold sticky top-0">
              <tr>
                <th class="px-3.5 py-2">旧番号</th>
                <th class="px-3.5 py-2">新番号</th>
                <th class="px-3.5 py-2">氏名</th>
                <th class="px-3.5 py-2">学籍/ID</th>
              </tr>
            </thead>
            <tbody class="divide-y divide-m3-outline-variant/30">
              {#each compactPreview.changes as ch (ch.cardId)}
                <tr>
                  <td class="px-3.5 py-1.5 font-mono text-m3-on-surface-variant line-through">{ch.oldAdminNo}</td>
                  <td class="px-3.5 py-1.5 font-mono font-bold text-m3-primary">{ch.newAdminNo}</td>
                  <td class="px-3.5 py-1.5 font-semibold text-m3-on-surface name-display">{ch.name}</td>
                  <td class="px-3.5 py-1.5 font-mono text-m3-on-surface-variant">{ch.studentNo || ch.cardId}</td>
                </tr>
              {/each}
            </tbody>
          </table>
        </div>
      </div>
    {/if}

    {#if diagnosis?.latestUndoBatch}
      <div class="p-3 rounded-2xl bg-m3-secondary-container/50 text-m3-on-secondary-container text-xs flex flex-wrap items-center justify-between gap-2">
        <span>
          直前の前詰めスナップショットあり（{diagnosis.latestUndoBatch.count}件 / {formatDateTime(diagnosis.latestUndoBatch.createdAt)}）
        </span>
        <button
          type="button"
          on:click={handleUndoCompact}
          disabled={isUndoing}
          aria-disabled={isUndoing}
          aria-label="直前の登録番号前詰めを元に戻す"
          class="m3-btn-neutral dads-target-xs"
        >
          {isUndoing ? '復元中...' : '元に戻す'}
        </button>
      </div>
    {/if}
  </div>

  <!-- ⑤ 照合履歴 (フェーズ1) -->
  {#if diagnosis?.recentAudits && diagnosis.recentAudits.length > 0}
    <div class="p-4 bg-m3-surface-container-low rounded-3xl border border-m3-outline-variant/60 space-y-2">
      <div class="font-bold text-m3-on-surface text-xs">直近の照合履歴</div>
      <div class="space-y-1.5 max-h-36 overflow-y-auto">
        {#each diagnosis.recentAudits as rec (rec.id)}
          <div class="px-3 py-2 rounded-xl bg-m3-surface-container-lowest border border-m3-outline-variant/40 text-[11px] flex flex-wrap items-center justify-between gap-2">
            <div class="flex flex-wrap items-center gap-2">
              <span class="font-mono text-m3-on-surface-variant">{formatDateTime(rec.createdAt)}</span>
              <span class="px-2 py-0.5 rounded-full font-bold bg-m3-surface-container-high text-m3-on-surface-variant">
                {rec.mode === 'binary_search' ? '二分探索' : 'スポット'}
              </span>
              <span class="font-bold {rec.mismatchCount > 0 ? 'text-m3-error' : 'text-m3-primary'}">
                確認{rec.checkedCount} / 一致{rec.matchedCount} / ズレ{rec.mismatchCount}
              </span>
              {#if rec.firstMismatchNo}
                <span class="font-mono text-m3-error font-bold">開始: No.{rec.firstMismatchNo}</span>
              {/if}
            </div>
            {#if rec.note}
              <span class="text-m3-on-surface-variant truncate max-w-[240px]">{rec.note}</span>
            {/if}
          </div>
        {/each}
      </div>
    </div>
  {/if}
</div>
