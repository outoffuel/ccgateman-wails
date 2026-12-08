<script>
  import { tick } from 'svelte';
  import { normalizeIdentifierInput, normalizeNameInput } from '../../utils/format.js';

  export let isOpen = false;
  export let mode = 'create'; // 'create' | 'edit' | 'renewal'
  export let initialUser = null;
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
  let formError = '';
  let isSaving = false;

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
      formAdminNo = initialUser.adminNo || '';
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
    }
    formError = '';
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

  async function handleSubmit() {
    const normalizedStudentNo = normalizeIdentifierInput(formStudentNo).trim();
    const normalizedCardId = normalizeIdentifierInput(formCardId).trim();
    const normalizedName = normalizeNameInput(formName);
    const normalizedFurigana = normalizeNameInput(formFurigana);
    formStudentNo = normalizedStudentNo;
    formCardId = normalizedCardId;
    formName = normalizedName;
    formFurigana = normalizedFurigana;

    if (!normalizedStudentNo) {
      formError = '学籍番号 / 職員番号は必須です';
      return;
    }
    if (!normalizedName) {
      formError = '氏名は必須です';
      return;
    }

    const finalCardId = normalizedCardId || normalizedStudentNo;
    const userData = {
      cardId: finalCardId,
      fiscalYear: currentFiscalYear,
      studentNo: normalizedStudentNo,
      name: normalizedName,
      furigana: normalizedFurigana,
      gender: formGender,
      roleName: formRoleName,
      roleCode: Number(formRoleCode),
      adminNo: formAdminNo.trim(),
      contact: formContact.trim(),
      purpose: formPurpose.trim()
    };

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

        <!-- 1. 学籍番号 / 職員番号 (必須) -->
        <div>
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
          <p class="text-[11px] text-m3-on-surface-variant/80 mt-1 ml-1">※アルファベットは入力時に自動で半角大文字へ変換して保存されます（カードID未入力時は照合に使用）</p>
        </div>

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
