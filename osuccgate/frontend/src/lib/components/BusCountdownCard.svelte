<script>
  import { onMount, onDestroy } from 'svelte';
  import { getBusDisplayStatus, getJSTParts } from '../utils/busTimetable.js';
  import { GetBusScheduleInfo } from '../adminApi.js';

  let scheduleBundle = null;
  let now = new Date();
  let lastLoadedJSTDate = '';
  let clockTimer = null;
  let syncTimer = null;
  let followUpTimer1 = null;
  let followUpTimer2 = null;

  $: busInfo = getBusDisplayStatus(now, scheduleBundle);

  async function loadScheduleInfo() {
    try {
      const bundle = await GetBusScheduleInfo();
      if (bundle && bundle.resolved) {
        scheduleBundle = bundle;
        lastLoadedJSTDate = bundle.resolved.date || getJSTParts(new Date()).dateKey;
      }
    } catch (err) {
      console.warn('Failed to fetch bus schedule info from backend:', err);
    }
  }

  function formatSourceBadge(info) {
    if (!info) return '';
    if (info.decisionSource === 'bus_calendar') {
      return '公式バス年間カレンダー・時刻表連携';
    }
    if (info.decisionSource === 'academic_calendar') {
      return '大学公式学年暦・時刻表連携';
    }
    return '大学公式データ未取得または対象外';
  }

  function scheduleBadgeClass(scheduleType) {
    switch (scheduleType) {
      case 'summer':
        return 'bg-m3-tertiary-container text-m3-on-tertiary-container';
      case 'saturday':
      case 'weekday_special':
        return 'bg-m3-warning-container text-m3-on-warning-container';
      case 'unknown':
        return 'bg-m3-error-container text-m3-on-error-container';
      default:
        return 'bg-m3-secondary-container text-m3-on-secondary-container';
    }
  }

  onMount(() => {
    now = new Date();
    lastLoadedJSTDate = getJSTParts(now).dateKey;
    loadScheduleInfo();
    // 起動直後のバックエンドPDF/HTML同期完了を拾うためのフォローアップ取得
    followUpTimer1 = setTimeout(loadScheduleInfo, 8000);
    followUpTimer2 = setTimeout(loadScheduleInfo, 25000);

    clockTimer = setInterval(() => {
      const current = new Date();
      now = current;
      const curJSTDate = getJSTParts(current).dateKey;
      if (curJSTDate !== lastLoadedJSTDate) {
        lastLoadedJSTDate = curJSTDate;
        loadScheduleInfo();
      }
    }, 1000);

    syncTimer = setInterval(loadScheduleInfo, 60 * 60 * 1000);
  });

  onDestroy(() => {
    if (clockTimer) clearInterval(clockTimer);
    if (syncTimer) clearInterval(syncTimer);
    if (followUpTimer1) clearTimeout(followUpTimer1);
    if (followUpTimer2) clearTimeout(followUpTimer2);
  });
</script>

<!-- 休講日・休日・運休日と確実に判定された場合はバス時刻表を表示しない -->
{#if busInfo.status !== 'no_service'}
  <section
    aria-label="大学発JR住道駅行きシャトルバス発車案内"
    class="w-full max-w-3xl bg-m3-surface-container-lowest rounded-[28px] border border-m3-outline-variant shadow-m3-1 px-6 py-4 sm:px-8 sm:py-5 text-left"
  >
    <!-- 上段: 路線タイトル・ダイヤ種別・現在時刻（JST） -->
    <div class="flex flex-wrap items-center justify-between gap-2.5 pb-3.5 border-b border-m3-outline-variant/50">
      <div class="flex flex-wrap items-center gap-2.5">
        <div class="w-9 h-9 rounded-xl bg-m3-primary-container text-m3-primary flex items-center justify-center shrink-0">
          <svg class="w-5 h-5" fill="none" stroke="currentColor" viewBox="0 0 24 24" aria-hidden="true">
            <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M8 17h.01M16 17h.01M6 19v1a1 1 0 001 1h1a1 1 0 001-1v-1m6 0v1a1 1 0 001 1h1a1 1 0 001-1v-1M5 11h14M6 4h12a2 2 0 012 2v11a2 2 0 01-2 2H6a2 2 0 01-2-2V6a2 2 0 012-2z" />
          </svg>
        </div>
        <div class="flex flex-wrap items-center gap-2">
          <span class="text-sm sm:text-base font-extrabold text-m3-on-surface tracking-tight">
            シャトルバス（大学発 ⇒ JR住道駅着）
          </span>
          <span class="px-2.5 py-0.5 rounded-full text-[11px] font-bold {scheduleBadgeClass(busInfo.scheduleType)}">
            {busInfo.scheduleLabel}
          </span>
        </div>
      </div>

      <div class="text-xs sm:text-sm font-mono font-bold text-m3-on-surface-variant tabular-nums">
        {busInfo.dateLabel} {busInfo.timeLabel}
      </div>
    </div>

    <!-- 下段: 運行中 / 終了 / 運行ダイヤ未確認 -->
    {#if busInfo.status === 'operating'}
      <div class="grid grid-cols-1 sm:grid-cols-3 gap-3 pt-3.5 items-stretch">
        <!-- 次のバス -->
        <div class="rounded-2xl bg-m3-surface-container-low border border-m3-outline-variant/50 px-4 py-3 flex flex-col justify-center">
          <div class="flex items-center gap-1.5 text-[11px] font-bold text-m3-on-surface-variant">
            <span>次のバス</span>
            {#if busInfo.isLastBus}
              <span class="px-2 py-0.5 rounded-full text-[10px] font-bold bg-m3-error-container text-m3-on-error-container">最終便</span>
            {/if}
          </div>
          <div class="mt-1 flex items-baseline gap-1">
            <span class="text-2xl sm:text-3xl font-extrabold font-mono text-m3-on-surface tabular-nums">
              {busInfo.nextTime}
            </span>
            <span class="text-xs font-bold text-m3-on-surface-variant">発</span>
          </div>
        </div>

        <!-- カウントダウン -->
        <div class="rounded-2xl border px-4 py-3 flex flex-col justify-center {busInfo.isDepartingSoon ? 'bg-m3-warning-container/70 border-m3-warning/40 text-m3-on-warning-container' : 'bg-m3-primary-container/60 border-m3-primary/25 text-m3-on-primary-container'}">
          <div class="flex items-center justify-between gap-1 text-[11px] font-bold">
            <span>発車まで</span>
            {#if busInfo.isDepartingSoon}
              <span class="px-2 py-0.5 rounded-full text-[10px] font-extrabold bg-m3-warning text-m3-on-warning">まもなく</span>
            {/if}
          </div>
          <div class="mt-1 text-2xl sm:text-3xl font-black font-mono tracking-tight tabular-nums">
            {busInfo.countdownText}
          </div>
        </div>

        <!-- その次のバス -->
        <div class="rounded-2xl bg-m3-surface-container-low border border-m3-outline-variant/50 px-4 py-3 flex flex-col justify-center">
          <div class="text-[11px] font-bold text-m3-on-surface-variant">その次のバス</div>
          {#if busInfo.nextNextTime}
            <div class="mt-1 flex items-baseline gap-1">
              <span class="text-2xl sm:text-3xl font-extrabold font-mono text-m3-on-surface tabular-nums">
                {busInfo.nextNextTime}
              </span>
              <span class="text-xs font-bold text-m3-on-surface-variant">発</span>
            </div>
          {:else}
            <div class="mt-1 text-base font-bold text-m3-on-surface-variant">ありません</div>
          {/if}
        </div>
      </div>
    {:else if busInfo.status === 'finished'}
      <div class="pt-3.5">
        <div class="rounded-2xl bg-m3-surface-container-low border border-m3-outline-variant/50 px-5 py-4 flex flex-wrap items-center justify-between gap-2">
          <span class="text-sm sm:text-base font-bold text-m3-on-surface">{busInfo.statusText}</span>
          <span class="text-xs text-m3-on-surface-variant">次のバス・その次のバス：ありません</span>
        </div>
      </div>
    {:else}
      <!-- 運行ダイヤ未確認（推測して時刻表を表示しない） -->
      <div class="pt-3.5">
        <div class="rounded-2xl bg-m3-error-container/50 border border-m3-error/30 px-5 py-4 flex flex-wrap items-center justify-between gap-2">
          <span class="text-sm sm:text-base font-extrabold text-m3-on-error-container">運行ダイヤ未確認</span>
          <span class="text-xs text-m3-on-surface-variant">大学公式サイトの最新運行日程をご確認ください</span>
        </div>
      </div>
    {/if}

    <div class="mt-2.5 flex flex-wrap items-center justify-between gap-2 text-[11px] text-m3-on-surface-variant/80">
      <span>※最新の運行変更は大学公式案内をご確認ください（JST基準）</span>
      <span class="font-mono">{formatSourceBadge(busInfo)}</span>
    </div>
  </section>
{/if}
