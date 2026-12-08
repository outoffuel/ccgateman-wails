<script>
  import { fly } from 'svelte/transition';

  export let id = 'fiscal-year-select';
  export let availableFiscalYears = [];
  export let selectedFiscalYear = 2026;
  export let currentFiscalYear = null;
  export let label = '表示年度';
  export let size = 'md'; // 'md' | 'sm'
  export let align = 'right'; // 'right' | 'left'
  export let onSelect = () => {};

  let isOpen = false;
  let activeIndex = -1;
  let containerEl;
  let triggerEl;

  $: years = (availableFiscalYears && availableFiscalYears.length > 0)
    ? availableFiscalYears.map((y) => Number(y))
    : [Number(selectedFiscalYear)];

  $: selectedIndex = Math.max(0, years.findIndex((y) => y === Number(selectedFiscalYear)));
  $: listboxId = `${id}-listbox`;

  function openMenu() {
    isOpen = true;
    activeIndex = selectedIndex;
  }

  function closeMenu({ restoreFocus = false } = {}) {
    isOpen = false;
    activeIndex = -1;
    if (restoreFocus) {
      triggerEl?.focus();
    }
  }

  function toggleMenu() {
    if (isOpen) {
      closeMenu();
    } else {
      openMenu();
    }
  }

  function chooseYear(fy) {
    const numFy = Number(fy);
    closeMenu({ restoreFocus: true });
    if (numFy !== Number(selectedFiscalYear)) {
      onSelect(numFy);
    }
  }

  function handleWindowPointerDown(e) {
    if (!isOpen || !containerEl) return;
    if (!containerEl.contains(e.target)) {
      closeMenu();
    }
  }

  function handleKeydown(e) {
    if (!isOpen) {
      if (e.key === 'ArrowDown' || e.key === 'ArrowUp' || e.key === 'Enter' || e.key === ' ') {
        e.preventDefault();
        openMenu();
      }
      return;
    }

    if (e.key === 'Escape') {
      e.preventDefault();
      closeMenu({ restoreFocus: true });
    } else if (e.key === 'Tab') {
      closeMenu();
    } else if (e.key === 'ArrowDown') {
      e.preventDefault();
      activeIndex = (activeIndex + 1) % years.length;
    } else if (e.key === 'ArrowUp') {
      e.preventDefault();
      activeIndex = (activeIndex - 1 + years.length) % years.length;
    } else if (e.key === 'Home') {
      e.preventDefault();
      activeIndex = 0;
    } else if (e.key === 'End') {
      e.preventDefault();
      activeIndex = years.length - 1;
    } else if (e.key === 'Enter' || e.key === ' ') {
      e.preventDefault();
      if (activeIndex >= 0 && activeIndex < years.length) {
        chooseYear(years[activeIndex]);
      }
    }
  }
</script>

<svelte:window on:pointerdown={handleWindowPointerDown} />

<div bind:this={containerEl} class="relative inline-flex items-center">
  <button
    bind:this={triggerEl}
    {id}
    type="button"
    on:click={toggleMenu}
    on:keydown={handleKeydown}
    aria-haspopup="listbox"
    aria-expanded={isOpen}
    aria-controls={listboxId}
    aria-label={`${label}: ${selectedFiscalYear}年度`}
    class="group inline-flex items-center gap-2 rounded-full border transition-colors duration-150 dads-focus whitespace-nowrap select-none {size === 'sm' ? 'px-3.5 min-h-[34px] text-xs' : 'px-4 min-h-[40px] text-xs'} {isOpen ? 'border-m3-primary bg-m3-primary-container/25 shadow-m3-2' : 'border-m3-outline-variant bg-m3-surface-container-lowest hover:border-m3-primary/50 hover:bg-m3-surface-container-low shadow-m3-1'}"
  >
    <svg class="w-3.5 h-3.5 text-m3-primary flex-shrink-0" fill="none" stroke="currentColor" viewBox="0 0 24 24" aria-hidden="true">
      <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M8 7V3m8 4V3m-9 8h10M5 21h14a2 2 0 002-2V7a2 2 0 00-2-2H5a2 2 0 00-2 2v12a2 2 0 002 2z" />
    </svg>
    <span class="font-semibold text-m3-on-surface-variant">{label}</span>
    <span class="h-3.5 w-px bg-m3-outline-variant/80" aria-hidden="true"></span>
    <span class="font-extrabold text-m3-primary tabular-nums">{selectedFiscalYear}年度</span>
    <svg
      class="w-4 h-4 text-m3-on-surface-variant group-hover:text-m3-primary transition-transform duration-200 flex-shrink-0 {isOpen ? 'rotate-180 text-m3-primary' : ''}"
      fill="none"
      stroke="currentColor"
      viewBox="0 0 24 24"
      aria-hidden="true"
    >
      <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2.2" d="M19 9l-7 7-7-7" />
    </svg>
  </button>

  {#if isOpen}
    <div
      id={listboxId}
      role="listbox"
      aria-label={label}
      in:fly={{ y: -6, duration: 150 }}
      out:fly={{ y: -4, duration: 110 }}
      class="absolute top-full mt-2 {align === 'left' ? 'left-0' : 'right-0'} z-40 min-w-[184px] max-h-64 overflow-y-auto rounded-2xl bg-m3-surface-container-lowest border border-m3-outline-variant/80 shadow-m3-3 p-1.5"
    >
      <div class="px-3 pt-1 pb-1.5 text-[10px] font-bold tracking-wider text-m3-on-surface-variant/80 select-none">
        年度を選択
      </div>
      <div class="space-y-0.5">
        {#each years as fy, idx (fy)}
          {@const isSelected = fy === Number(selectedFiscalYear)}
          {@const isCurrent = currentFiscalYear !== null && fy === Number(currentFiscalYear)}
          {@const isActive = idx === activeIndex}
          <button
            type="button"
            role="option"
            aria-selected={isSelected}
            on:click={() => chooseYear(fy)}
            on:mouseenter={() => activeIndex = idx}
            class="w-full flex items-center justify-between gap-3 px-3 py-2 rounded-xl text-xs transition-colors duration-150 text-left dads-focus {isSelected ? 'bg-m3-secondary-container text-m3-on-secondary-container font-bold' : (isActive ? 'bg-m3-surface-container-high text-m3-on-surface font-medium' : 'text-m3-on-surface font-medium hover:bg-m3-surface-container-high')}"
          >
            <span class="flex items-center gap-2">
              <span class="tabular-nums">{fy}年度</span>
              {#if isCurrent}
                <span class="px-2 py-0.5 rounded-full text-[10px] font-bold bg-m3-primary-container text-m3-on-primary-container">
                  今年度
                </span>
              {/if}
            </span>
            {#if isSelected}
              <svg class="w-4 h-4 text-m3-primary flex-shrink-0" fill="none" stroke="currentColor" viewBox="0 0 24 24" aria-hidden="true">
                <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2.5" d="M5 13l4 4L19 7" />
              </svg>
            {/if}
          </button>
        {/each}
      </div>
    </div>
  {/if}
</div>
