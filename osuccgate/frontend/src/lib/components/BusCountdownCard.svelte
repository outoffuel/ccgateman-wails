<script>
  import { onMount, onDestroy } from 'svelte';
  import { BUS_DIRECTIONS, getBusStatus } from '../utils/busTimetable.js';

  export let onInteraction = () => {};

  let direction = 'up'; // デフォルトはキャンパス発「大学 ⇒ 住道」
  let now = new Date();
  let timerId = null;

  $: busInfo = getBusStatus(direction, now);

  function selectDirection(dir) {
    direction = dir;
    onInteraction();
  }

  onMount(() => {
    now = new Date();
    timerId = setInterval(() => {
      now = new Date();
    }, 1000);
  });

  onDestroy(() => {
    if (timerId) clearInterval(timerId);
  });
</script>

<section
  aria-label="シャトルバス発車案内"
  class="w-full max-w-3xl bg-m3-surface-container-lowest rounded-[28px] border border-m3-outline-variant shadow-m3-1 px-6 py-4 sm:px-8 sm:py-5 text-left"
>
  <!-- 上段: タイトル・現在時刻・ダイヤ種別・方向切替セグメント -->
  <div class="flex flex-wrap items-center justify-between gap-2.5 pb-3.5 border-b border-m3-outline-variant/50">
    <div class="flex flex-wrap items-center gap-2">
      <div class="w-8 h-8 rounded-xl bg-m3-primary-container text-m3-primary flex items-center justify-center shrink-0">
        <svg class="w-4 h-4" fill="none" stroke="currentColor" viewBox="0 0 24 24" aria-hidden="true">
          <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M8 17h.01M16 17h.01M6 19v1a1 1 0 001 1h1a1 1 0 001-1v-1m6 0v1a1 1 0 001 1h1a1 1 0 001-1v-1M5 11h14M6 4h12a2 2 0 012 2v11a2 2 0 01-2 2H6a2 2 0 01-2-2V6a2 2 0 012-2z" />
        </svg>
      </div>
      <div class="flex flex-wrap items-center gap-2">
        <span class="text-sm font-extrabold text-m3-on-surface tracking-tight">シャトルバス</span>
        <span class="px-2.5 py-0.5 rounded-full text-[11px] font-bold {busInfo.scheduleType === 'sunday' ? 'bg-m3-error-container text-m3-on-error-container' : (busInfo.scheduleType === 'saturday' ? 'bg-m3-warning-container text-m3-on-warning-container' : 'bg-m3-secondary-container text-m3-on-secondary-container')}">
          {busInfo.scheduleLabel}
        </span>
        <span class="text-xs font-mono font-semibold text-m3-on-surface-variant tabular-nums">
          {busInfo.dateLabel} {busInfo.timeLabel}
        </span>
      </div>
    </div>

    <!-- 方向切替 (M3 Segmented Control / 改行防止) -->
    <div
      role="tablist"
      aria-label="バス運行方向"
      class="inline-flex flex-nowrap shrink-0 rounded-full border border-m3-outline/60 overflow-hidden text-xs font-bold divide-x divide-m3-outline/50 bg-m3-surface-container-low"
    >
      <button
        type="button"
        role="tab"
        aria-selected={direction === 'up'}
        aria-label="大学から住道駅方面の時刻表を表示"
        on:click|stopPropagation={() => selectDirection('up')}
        class="px-3.5 py-1.5 whitespace-nowrap shrink-0 transition-colors duration-150 dads-focus {direction === 'up' ? 'bg-m3-primary text-m3-on-primary' : 'text-m3-on-surface-variant hover:bg-m3-surface-container-high'}"
      >
        {BUS_DIRECTIONS.up.shortLabel}
      </button>
      <button
        type="button"
        role="tab"
        aria-selected={direction === 'down'}
        aria-label="住道駅から大学方面の時刻表を表示"
        on:click|stopPropagation={() => selectDirection('down')}
        class="px-3.5 py-1.5 whitespace-nowrap shrink-0 transition-colors duration-150 dads-focus {direction === 'down' ? 'bg-m3-primary text-m3-on-primary' : 'text-m3-on-surface-variant hover:bg-m3-surface-container-high'}"
      >
        {BUS_DIRECTIONS.down.shortLabel}
      </button>
    </div>
  </div>

  <!-- 下段: 次のバス・カウントダウン・その次のバス -->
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
  {:else}
    <div class="pt-3.5">
      <div class="rounded-2xl bg-m3-surface-container-low border border-m3-outline-variant/50 px-5 py-4 flex flex-wrap items-center justify-between gap-2">
        <span class="text-sm sm:text-base font-bold text-m3-on-surface">{busInfo.statusText}</span>
        <span class="text-xs text-m3-on-surface-variant">次のバス・その次のバス：ありません</span>
      </div>
    </div>
  {/if}

  <p class="text-[11px] text-m3-on-surface-variant/80 mt-2.5 text-right">
    ※夏休み等の特別ダイヤには対応しておりません（通常・土曜ダイヤ基準）
  </p>
</section>
