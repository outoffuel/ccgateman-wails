<script>
  import { tick } from 'svelte';
  import { normalizeIdentifierInput, normalizeNameInput } from '../../utils/format.js';
  import {
    normalizeAdminNo,
    isFacultyUser,
    resolveAdminNoChain,
    buildBatchSavePayload
  } from '../../utils/adminNoChain.js';

  export let isOpen = false;
  export let mode = 'create'; // 'create' | 'edit' | 'renewal'
  export let initialUser = null;
  export let existingUsers = [];
  export let fiscalYear = 0;
  export let currentFiscalYear = 2026;
  export let onClose = () => {};
  export let onSave = async () => {};

  let formStudentNo = '';
  let formName = '';
  let formFurigana = '';
  let formGender = '男';
  let formRoleName = '学生';
  let formRoleCode = 1;
  let formCardId = '';
  let formContact = '';
  let formPurpose = '';
  let formAdminNo = '';
  let originalAdminNo = '';
  let formError = '';
  let isSaving = false;

  // 登録番号 (No) 変更確認＆再帰的重複解消モーダル状態
  let isConfirmOpen = false;
  let pendingRootDraft = null;
  let chainOverrides = {};
  let confirmError = '';

  $: effectiveFiscalYear = mode === 'edit'
    ? (initialUser?.fiscalYear || fiscalYear || currentFiscalYear)
    : currentFiscalYear;

  $: chainResult = isConfirmOpen && pendingRootDraft
    ? resolveAdminNoChain(existingUsers, pendingRootDraft, chainOverrides)
    : null;

  let studentNoInput;
  let nameInput;
  let wasOpen = false;

  function initForm() {
    if (mode === 'edit' && initialUser) {
      formStudentNo = normalizeIdentifierInput(initialUser.studentNo || '');
      formName = normalizeNameInput(initialUser.name || '');
      formFurigana = normalizeNameInput(initialUser.furigana || '');
      formGender = initialUser.gender || '男';
      formRoleName = initialUser.roleName || '学生';
      formRoleCode = initialUser.roleCode ?? (initialUser.roleName === '教職員' ? 0 : initialUser.roleName === '学生スタッフ' ? 9 : 1);
      formCardId = normalizeIdentifierInput(initialUser.cardId || '');
      formContact = initialUser.contact || '';
      formPurpose = initialUser.purpose || '';
      formAdminNo = normalizeAdminNo(initialUser.adminNo || '');
      originalAdminNo = formAdminNo;
    } else if (mode === 'renewal' && initialUser) {
      // 過去年度からの更新: 前年度の登録情報を引き継ぎ、管理番号は今年度の連番で自動採番するため空欄にする
      formStudentNo = normalizeIdentifierInput(initialUser.studentNo || '');
      formName = normalizeNameInput(initialUser.name || '');
      formFurigana = normalizeNameInput(initialUser.furigana || '');
      formGender = initialUser.gender || '男';
      formRoleName = initialUser.roleName || '学生';
      formRoleCode = initialUser.roleCode ?? (initialUser.roleName === '教職員' ? 0 : initialUser.roleName === '学生スタッフ' ? 9 : 1);
      formCardId = normalizeIdentifierInput(initialUser.cardId || '');
      formContact = initialUser.contact || '';
      formPurpose = initialUser.purpose || '';
      formAdminNo = ''; // 今年度の新規採番
      originalAdminNo = '';
    } else if (mode === 'create' && initialUser) {
      // 未登録カードからの新規登録: 渡されたカードID/学籍番号を自動セット
      formStudentNo = normalizeIdentifierInput(initialUser.studentNo || initialUser.cardId || '');
      formName = normalizeNameInput(initialUser.name || '');
      formFurigana = normalizeNameInput(initialUser.furigana || '');
      formGender = initialUser.gender || '男';
      formRoleName = initialUser.roleName || '学生';
      formRoleCode = initialUser.roleCode ?? 1;
      formCardId = normalizeIdentifierInput(initialUser.cardId || '');
      formContact = initialUser.contact || '';
      formPurpose = initialUser.purpose || '';
      formAdminNo = '';
      originalAdminNo = '';
    } else {
      formStudentNo = '';
      formName = '';
      formFurigana = '';
      formGender = '男';
      formRoleName = '学生';
      formRoleCode = 1;
      formCardId = '';
      formContact = '';
      formPurpose = '';
      formAdminNo = '';
      originalAdminNo = '';
    }
    formError = '';
    confirmError = '';
    isConfirmOpen = false;
    pendingRootDraft = null;
    chainOverrides = {};
    isSaving = false;

    // 開いた直後に適切な入力欄にフォーカスを当てる (WebKitGTK/Linux対応)
    tick().then(() => {
      if (formStudentNo && !formName) {
        nameInput?.focus();
      } else {
        studentNoInput?.focus();
      }
    });
    setTimeout(() => {
      if (formStudentNo && !formName) {
        nameInput?.focus();
      } else {
        studentNoInput?.focus();
      }
    }, 60);
  }

  // モーダルが「閉じた状態から開いた瞬間」のみ初期化を実行 (入力中の上書きリセットを防止)
  $: if (isOpen && !wasOpen) {
    wasOpen = true;
    initForm();
  } else if (!isOpen && wasOpen) {
    wasOpen = false;
  }

  function handleRoleChange() {
    if (formRoleName === '教職員') formRoleCode = 0;
    else if (formRoleName === '学生スタッフ') formRoleCode = 9;
    else formRoleCode = 1;
  }

  // 学籍番号・カードID入力時に小文字・全角英数字を半角大文字へ強制変換（IME変換中は待機）
  function handleStudentNoInput(e) {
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
    formStudentNo = upper;
  }

  function handleStudentNoCommit() {
    formStudentNo = normalizeIdentifierInput(formStudentNo);
  }

  function handleCardIdInput(e) {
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
    formCardId = upper;
  }

  function handleCardIdCommit() {
    formCardId = normalizeIdentifierInput(formCardId);
  }

  // 氏名・フリガナの空白正規化（IME入力を邪魔しないよう blur / 送信時に全角スペース→半角スペース1つへ統一）
  function handleNameBlur() {
    formName = normalizeNameInput(formName);
  }

  function handleFuriganaBlur() {
    formFurigana = normalizeNameInput(formFurigana);
  }

  function handleAdminNoInput(e) {
    if (e.isComposing) return;
    formAdminNo = normalizeAdminNo(e.currentTarget.value);
  }

  function handleAdminNoBlur() {
    formAdminNo = normalizeAdminNo(formAdminNo);
  }

  function handleChainStepInput(step, value) {
    const normalized = normalizeAdminNo(value);
    if (step.isRoot) {
      pendingRootDraft = { ...pendingRootDraft, adminNo: normalized };
      formAdminNo = normalized;
    } else {
      chainOverrides = { ...chainOverrides, [step.key]: normalized };
    }
    confirmError = '';
  }

  function closeConfirmModal() {
    if (isSaving) return;
    isConfirmOpen = false;
    confirmError = '';
  }

  async function handleConfirmCommit() {
    if (!chainResult || !chainResult.canCommit) return;
    const payload = buildBatchSavePayload(chainResult.steps, effectiveFiscalYear);

    isSaving = true;
    confirmError = '';
    try {
      await onSave(payload.length === 1 ? payload[0] : payload);
      isConfirmOpen = false;
      onClose();
    } catch (err) {
      confirmError = '保存に失敗しました: ' + (err?.message || err);
    } finally {
      isSaving = false;
    }
  }

  async function handleSubmit() {
    const normalizedStudentNo = normalizeIdentifierInput(formStudentNo).trim();
    const normalizedCardId = normalizeIdentifierInput(formCardId).trim();
    const normalizedName = normalizeNameInput(formName);
    const normalizedFurigana = normalizeNameInput(formFurigana);
    const normalizedAdminNo = normalizeAdminNo(formAdminNo);
    formStudentNo = normalizedStudentNo;
    formCardId = normalizedCardId;
    formName = normalizedName;
    formFurigana = normalizedFurigana;
    formAdminNo = normalizedAdminNo;

    if (!normalizedStudentNo) {
      formError = '学籍番号 / 職員番号は必須です';
      return;
    }
    if (!normalizedName) {
      formError = '氏名は必須です';
      return;
    }
    if (normalizedAdminNo !== '' && !/^[1-9]\d*$/.test(normalizedAdminNo)) {
      formError = '登録番号 (No) は1以上の半角数字で入力してください';
      return;
    }

    const finalCardId = normalizedCardId || normalizedStudentNo;
    const userData = {
      cardId: finalCardId,
      fiscalYear: effectiveFiscalYear,
      studentNo: normalizedStudentNo,
      name: normalizedName,
      furigana: normalizedFurigana,
      gender: formGender,
      roleName: formRoleName,
      roleCode: Number(formRoleCode),
      adminNo: normalizedAdminNo,
      contact: formContact.trim(),
      purpose: formPurpose.trim()
    };

    // 編集時に登録番号(No)が変更された場合、または新規/更新時に手動指定された場合は確認＆重複解消モーダルを開く
    const adminNoChanged = mode === 'edit'
      ? normalizedAdminNo !== originalAdminNo && normalizedAdminNo !== ''
      : normalizedAdminNo !== '';

    if (adminNoChanged) {
      pendingRootDraft = {
        ...userData,
        oldAdminNo: originalAdminNo
      };
      chainOverrides = {};
      confirmError = '';
      formError = '';
      isConfirmOpen = true;
      return;
    }

    isSaving = true;
    formError = '';
    try {
      await onSave(userData);
      onClose();
    } catch (err) {
      formError = '保存に失敗しました: ' + (err?.message || err);
    } finally {
      isSaving = false;
    }
  }
</script>

{#if isOpen}
  <!-- M3 Dialog Scrim (No backdrop-blur for smooth rendering) -->
  <div 
    class="fixed inset-0 z-50 flex items-center justify-center bg-black/50 p-4 select-auto animate-fade"
    on:click|self={onClose}
  >
    <!-- M3 Dialog Container (rounded-[28px]) -->
    <div 
      class="bg-m3-surface-container-lowest rounded-[28px] shadow-m3-3 border border-m3-outline-variant w-full max-w-lg overflow-hidden max-h-[90vh] flex flex-col select-text"
      on:click|stopPropagation
    >
      <!-- モーダルヘッダー -->
      <div class="px-7 pt-6 pb-4 border-b border-m3-outline-variant flex items-center justify-between bg-m3-surface-container-low">
        <div class="flex items-center gap-3">
          <div class="w-10 h-10 rounded-2xl bg-m3-primary-container text-m3-on-primary-container flex items-center justify-center flex-shrink-0">
            <svg class="w-5 h-5" fill="none" stroke="currentColor" viewBox="0 0 24 24">
              <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M16 7a4 4 0 11-8 0 4 4 0 018 0zM12 14a7 7 0 00-7 7h14a7 7 0 00-7-7z"/>
            </svg>
          </div>
          <div>
            <h3 class="text-base font-bold text-m3-on-surface">
              {mode === 'create' ? '利用者新規登録' : (mode === 'renewal' ? `利用者登録の更新（${currentFiscalYear}年度）` : '利用者情報の編集')}
            </h3>
            <p class="text-[11px] text-m3-on-surface-variant font-medium">
              {currentFiscalYear}年度の利用者マスターとして保存されます
            </p>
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

      <!-- フォームスクロール領域 (M3 Outlined Text Fields) -->
      <form on:submit|preventDefault={handleSubmit} class="px-7 py-6 space-y-4 overflow-y-auto flex-1">
        {#if formError}
          <div class="p-3.5 rounded-2xl bg-m3-error-container text-m3-on-error-container text-xs font-bold">
            {formError}
          </div>
        {/if}

        <!-- 1. 学籍番号 / 職員番号 (必須) & 登録番号 (No) -->
        <div class="grid grid-cols-1 sm:grid-cols-3 gap-3">
          <div class="sm:col-span-2">
            <label for="form-student-no" class="block text-xs font-bold text-m3-on-surface-variant mb-1.5 ml-1">
              学籍番号 / 職員番号 <span class="text-m3-error">*</span>
            </label>
            <input
              id="form-student-no"
              type="text"
              bind:this={studentNoInput}
              value={formStudentNo}
              on:input={handleStudentNoInput}
              on:compositionend={handleStudentNoInput}
              on:blur={handleStudentNoCommit}
              required
              autocapitalize="characters"
              placeholder="例: A0012345"
              class="m3-input-outlined font-mono uppercase"
            />
          </div>

          <div>
            <label for="form-admin-no" class="block text-xs font-bold text-m3-on-surface-variant mb-1.5 ml-1">
              登録番号 (No)
            </label>
            <input
              id="form-admin-no"
              type="text"
              inputmode="numeric"
              value={formAdminNo}
              on:input={handleAdminNoInput}
              on:blur={handleAdminNoBlur}
              placeholder={mode === 'edit' ? '例: 101' : '自動採番'}
              class="m3-input-outlined font-mono"
            />
          </div>
        </div>
        <p class="text-[11px] text-m3-on-surface-variant/80 -mt-2 ml-1">
          ※学籍番号の英字は自動で大文字変換されます。登録番号を変更すると確認画面が開き、重複時は連鎖的に変更先を指定できます。
        </p>

        <!-- 2. 氏名 (必須・単一フィールド＋DADSサポートテキスト＋IME確定後スペース正規化) -->
        <div>
          <label for="form-name" class="block text-xs font-bold text-m3-on-surface-variant mb-1.5 ml-1">
            氏名 <span class="text-m3-error">*</span>
          </label>
          <input 
            id="form-name"
            type="text" 
            bind:this={nameInput}
            bind:value={formName}
            on:blur={handleNameBlur}
            required 
            placeholder="例: 山田 太郎 / NGUYEN VAN AN" 
            class="m3-input-outlined name-display" 
          />
          <p class="text-[11px] text-m3-on-surface-variant/80 mt-1 ml-1">
            例：山田 太郎 / NGUYEN VAN AN（語の区切りはスペースを入力。全角・連続スペースは自動で半角スペース1つへ統一されます）
          </p>
        </div>

        <!-- 3. フリガナ -->
        <div>
          <label for="form-furigana" class="block text-xs font-bold text-m3-on-surface-variant mb-1.5 ml-1">フリガナ</label>
          <input 
            id="form-furigana"
            type="text" 
            bind:value={formFurigana}
            on:blur={handleFuriganaBlur}
            placeholder="例: ヤマダ タロウ / グエン バン アン" 
            class="m3-input-outlined name-display" 
          />
        </div>

        <!-- 4. 性別 & 5. 区分 -->
        <div class="grid grid-cols-2 gap-4">
          <div>
            <label for="form-gender" class="block text-xs font-bold text-m3-on-surface-variant mb-1.5 ml-1">性別</label>
            <select 
              id="form-gender"
              bind:value={formGender} 
              class="m3-input-outlined"
            >
              <option value="男">男</option>
              <option value="女">女</option>
            </select>
          </div>

          <div>
            <label for="form-role" class="block text-xs font-bold text-m3-on-surface-variant mb-1.5 ml-1">区分</label>
            <select 
              id="form-role"
              bind:value={formRoleName} 
              on:change={handleRoleChange}
              class="m3-input-outlined font-semibold"
            >
              <option value="学生">学生</option>
              <option value="教職員">教職員</option>
              <option value="学生スタッフ">学生スタッフ</option>
            </select>
          </div>
        </div>

        <!-- 6. カードID (任意・空なら学籍番号と同じ) -->
        <div>
          <label for="form-card-id" class="block text-xs font-bold text-m3-on-surface-variant mb-1.5 ml-1">
            カードID (任意 / NFC・磁気併用時)
          </label>
          <input 
            id="form-card-id"
            type="text" 
            value={formCardId}
            on:input={handleCardIdInput}
            on:compositionend={handleCardIdInput}
            on:blur={handleCardIdCommit}
            autocapitalize="characters"
            placeholder="未入力の場合は学籍番号と同じ値が自動適用されます" 
            class="m3-input-outlined font-mono uppercase" 
          />
          <p class="text-[11px] text-m3-on-surface-variant/80 mt-1 ml-1">※PaSoRiのNFC IDm番号や個別カード番号を別途割り当てる場合に入力</p>
        </div>

        <!-- 7. 連絡先 -->
        <div>
          <label for="form-contact" class="block text-xs font-bold text-m3-on-surface-variant mb-1.5 ml-1">連絡先 (任意)</label>
          <input 
            id="form-contact"
            type="text" 
            bind:value={formContact} 
            placeholder="例: 090-xxxx-xxxx / user@example.com" 
            class="m3-input-outlined" 
          />
        </div>

        <!-- 8. 利用目的 -->
        <div>
          <label for="form-purpose" class="block text-xs font-bold text-m3-on-surface-variant mb-1.5 ml-1">利用目的 (任意)</label>
          <input 
            id="form-purpose"
            type="text" 
            bind:value={formPurpose} 
            placeholder="例: 卒業研究 / 自習 / TA業務" 
            class="m3-input-outlined" 
          />
        </div>

        <!-- M3 × DADS Dialog Actions (簡潔なアクションラベル) -->
        <div class="pt-4 border-t border-m3-outline-variant/40 flex items-center justify-end gap-3 sticky bottom-0 bg-m3-surface-container-lowest">
          <button 
            type="button" 
            on:click={onClose} 
            class="m3-btn-neutral"
          >
            キャンセル
          </button>
          <button 
            type="submit" 
            disabled={isSaving}
            aria-disabled={isSaving}
            aria-label={mode === 'create' ? '利用者を新規登録' : (mode === 'renewal' ? '今年度として利用者登録を更新' : '利用者情報を保存')}
            class="m3-btn-filled px-6"
          >
            {isSaving ? '保存中...' : (mode === 'create' ? '登録' : (mode === 'renewal' ? '更新' : '保存'))}
          </button>
        </div>
      </form>
    </div>
  </div>

  <!-- 登録番号 (No) 変更確認＆再帰的重複解消モーダル -->
  {#if isConfirmOpen && chainResult}
    <div
      class="fixed inset-0 z-[60] flex items-center justify-center bg-black/55 p-4 select-auto animate-fade"
      on:click|self={closeConfirmModal}
    >
      <div
        role="dialog"
        aria-modal="true"
        aria-labelledby="confirm-admin-no-title"
        class="bg-m3-surface-container-lowest rounded-[28px] shadow-m3-3 border border-m3-outline-variant w-full max-w-xl overflow-hidden max-h-[88vh] flex flex-col select-text"
        on:click|stopPropagation
      >
        <div class="px-6 pt-5 pb-4 border-b border-m3-outline-variant bg-m3-surface-container-low flex items-center justify-between gap-3">
          <div>
            <div class="flex items-center gap-2">
              <h4 id="confirm-admin-no-title" class="text-base font-bold text-m3-on-surface">
                登録番号 (No) の変更確認
              </h4>
              {#if chainResult.hasCollisions}
                <span class="px-2.5 py-0.5 rounded-full text-[11px] font-bold bg-m3-warning-container text-m3-on-warning-container">
                  重複連鎖 {chainResult.steps.length}件
                </span>
              {:else}
                <span class="px-2.5 py-0.5 rounded-full text-[11px] font-bold bg-m3-tertiary-container text-m3-on-tertiary-container">
                  重複なし
                </span>
              {/if}
            </div>
            <p class="text-xs text-m3-on-surface-variant mt-0.5">
              {#if chainResult.hasCollisions}
                変更先の番号が既存ユーザーと重複しています。押し出されたユーザーの新しい番号を指定してください（さらに重複する場合は自動で下に続きます）。
              {:else}
                以下の内容で登録番号を変更します。問題なければ「保存」を押してください。
              {/if}
            </p>
          </div>
          <button
            type="button"
            on:click={closeConfirmModal}
            aria-label="確認画面を閉じる"
            class="dads-focus p-2 rounded-full text-m3-on-surface-variant hover:text-m3-on-surface hover:bg-m3-surface-container-high transition-colors duration-150"
          >
            <svg class="w-5 h-5" fill="none" stroke="currentColor" viewBox="0 0 24 24" aria-hidden="true">
              <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M6 18L18 6M6 6l12 12"/>
            </svg>
          </button>
        </div>

        <div class="px-6 py-5 space-y-3 overflow-y-auto flex-1">
          {#if confirmError}
            <div role="alert" class="p-3 rounded-2xl bg-m3-error-container text-m3-on-error-container text-xs font-bold">
              {confirmError}
            </div>
          {/if}

          {#each chainResult.steps as step, idx (step.key)}
            {@const suggestedFree = isFacultyUser(step.user) ? chainResult.nextFacultyFreeNo : chainResult.nextStudentFreeNo}
            <div class="p-4 rounded-2xl border transition-colors duration-150 space-y-2.5 {step.error ? 'bg-m3-error-container/35 border-m3-error/50' : (step.isRoot ? 'bg-m3-primary-container/25 border-m3-primary/40' : 'bg-m3-surface-container-low border-m3-outline-variant')}">
              <div class="flex flex-wrap items-center justify-between gap-2">
                <div class="flex flex-wrap items-center gap-2 min-w-0">
                  <span class="px-2 py-0.5 rounded-full text-[10px] font-bold {step.isRoot ? 'bg-m3-primary text-m3-on-primary' : 'bg-m3-warning-container text-m3-on-warning-container'}">
                    {step.isRoot ? '編集対象' : `重複 #${idx}`}
                  </span>
                  <span class="font-bold text-xs text-m3-on-surface name-display">{step.user.name}</span>
                  <span class="text-[11px] font-mono text-m3-on-surface-variant">{step.user.studentNo || step.user.cardId}</span>
                  <span class="px-2 py-0.5 rounded-full text-[10px] font-bold bg-m3-surface-container-high text-m3-on-surface-variant">
                    {step.user.roleName || '学生'}
                  </span>
                </div>
                <span class="text-xs font-mono text-m3-on-surface-variant">
                  現在: <strong class="text-m3-on-surface">{step.oldAdminNo ? `No.${step.oldAdminNo}` : '新規'}</strong>
                </span>
              </div>

              {#if !step.isRoot}
                <p class="text-[11px] text-m3-on-warning-container font-medium">
                  「<span class="name-display">{step.triggeredByName}</span>」の変更先（No.{step.triggeredByNo}）と重複しています。新しい番号を指定してください。
                </p>
              {/if}

              <div class="flex flex-wrap items-center gap-2">
                <label for={`chain-no-${idx}`} class="text-xs font-bold text-m3-on-surface-variant whitespace-nowrap">
                  変更後 No:
                </label>
                <input
                  id={`chain-no-${idx}`}
                  type="text"
                  inputmode="numeric"
                  value={step.newAdminNo}
                  on:input={(e) => handleChainStepInput(step, e.currentTarget.value)}
                  placeholder="番号を入力"
                  class="m3-input-outlined font-mono w-28 py-1.5"
                />

                {#if !step.isRoot}
                  {#each chainResult.freedNos as freedNo (freedNo)}
                    <button
                      type="button"
                      on:click={() => handleChainStepInput(step, freedNo)}
                      aria-label={`${step.user.name}の新しい番号に空いた No.${freedNo} を設定`}
                      class="m3-btn-tonal dads-target-xs"
                    >
                      No.{freedNo}
                    </button>
                  {/each}
                  {#if !chainResult.freedNos.includes(suggestedFree)}
                    <button
                      type="button"
                      on:click={() => handleChainStepInput(step, suggestedFree)}
                      aria-label={`${step.user.name}の新しい番号に空き番号 No.${suggestedFree} を設定`}
                      class="m3-btn-neutral dads-target-xs"
                    >
                      空き(No.{suggestedFree})
                    </button>
                  {/if}
                {/if}
              </div>

              {#if step.error}
                <p class="text-[11px] font-bold text-m3-error">{step.error}</p>
              {/if}
            </div>
          {/each}
        </div>

        <div class="px-6 py-4 border-t border-m3-outline-variant/40 bg-m3-surface-container-low flex items-center justify-between gap-3">
          <span class="text-xs text-m3-on-surface-variant font-medium">
            更新対象: <strong class="text-m3-on-surface">{chainResult.steps.length}</strong> 件
          </span>
          <div class="flex items-center gap-2.5">
            <button
              type="button"
              on:click={closeConfirmModal}
              disabled={isSaving}
              aria-disabled={isSaving}
              class="m3-btn-neutral"
            >
              戻る
            </button>
            <button
              type="button"
              on:click={handleConfirmCommit}
              disabled={isSaving || !chainResult.canCommit}
              aria-disabled={isSaving || !chainResult.canCommit}
              aria-label={`登録番号変更（${chainResult.steps.length}件）を確定して保存`}
              class="m3-btn-filled px-6"
            >
              {isSaving ? '保存中...' : '保存'}
            </button>
          </div>
        </div>
      </div>
    </div>
  {/if}
{/if}

<style>
  .animate-fade {
    animation: fadeIn 0.2s cubic-bezier(0.2, 0, 0, 1);
  }
  @keyframes fadeIn {
    from { opacity: 0; transform: scale(0.97); }
    to { opacity: 1; transform: scale(1); }
  }
</style>
