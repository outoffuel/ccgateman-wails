<script>
  import { tick } from 'svelte';
  import { normalizeIdentifierInput } from '../../utils/format.js';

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
      formName = initialUser.name || '';
      formFurigana = initialUser.furigana || '';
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
      formName = initialUser.name || '';
      formFurigana = initialUser.furigana || '';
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
      formName = initialUser.name || '';
      formFurigana = initialUser.furigana || '';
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

  // 学籍番号入力時に小文字・全角英数字をリアルタイムで半角大文字へ強制変換（IME変換中は待機）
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

  async function handleSubmit() {
    const normalizedStudentNo = normalizeIdentifierInput(formStudentNo).trim();
    const normalizedCardId = normalizeIdentifierInput(formCardId).trim();
    formStudentNo = normalizedStudentNo;
    formCardId = normalizedCardId;

    if (!normalizedStudentNo) {
      formError = '学籍番号 / 職員番号は必須です';
      return;
    }
    if (!formName.trim()) {
      formError = '氏名は必須です';
      return;
    }

    const finalCardId = normalizedCardId || normalizedStudentNo;
    const userData = {
      cardId: finalCardId,
      fiscalYear: currentFiscalYear,
      studentNo: normalizedStudentNo,
      name: formName.trim(),
      furigana: formFurigana.trim(),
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
  <div 
    class="fixed inset-0 z-50 flex items-center justify-center bg-slate-900/50 backdrop-blur-xs p-4 select-auto"
    on:click|self={onClose}
  >
    <div 
      class="bg-white rounded-2xl shadow-2xl border border-slate-200 w-full max-w-lg overflow-hidden max-h-[90vh] flex flex-col select-text"
      on:click|stopPropagation
    >
      <!-- モーダルヘッダー -->
      <div class="px-6 py-4 border-b border-slate-100 flex items-center justify-between bg-slate-50">
        <h3 class="text-base font-bold text-slate-800">
          {mode === 'create' ? '利用者新規登録' : (mode === 'renewal' ? `利用者登録の更新（${currentFiscalYear}年度）` : '利用者情報の編集')}
        </h3>
        <button
          type="button"
          on:click={onClose}
          aria-label="閉じる"
          class="dads-focus text-slate-600 hover:text-slate-900 hover:bg-slate-200/70 p-2 rounded-full transition"
        >
          <svg class="w-5 h-5" fill="none" stroke="currentColor" viewBox="0 0 24 24">
            <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M6 18L18 6M6 6l12 12"/>
          </svg>
        </button>
      </div>

      <!-- フォームスクロール領域 -->
      <form on:submit|preventDefault={handleSubmit} class="p-6 space-y-4 overflow-y-auto flex-1">
        {#if formError}
          <div class="p-3 rounded-lg bg-rose-50 border border-rose-200 text-xs text-rose-600 font-semibold">
            {formError}
          </div>
        {/if}

        <!-- 1. 学籍番号 / 職員番号 (必須) -->
        <div>
          <label for="form-student-no" class="block text-xs font-bold text-slate-700 mb-1">
            学籍番号 / 職員番号 <span class="text-rose-600">*</span>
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
            placeholder="例: A0012345（小文字は自動で半角大文字に変換されます）" 
            class="dads-focus w-full text-xs px-3.5 py-2.5 border border-slate-400 rounded-lg focus:border-[#0017C1] font-mono uppercase" 
          />
          <p class="text-[11px] text-slate-500 mt-1">※アルファベットは入力時に自動で半角大文字へ変換して保存されます</p>
        </div>

        <!-- 2. 氏名 (必須) -->
        <div>
          <label for="form-name" class="block text-xs font-bold text-slate-700 mb-1">
            氏名 <span class="text-rose-500">*</span>
          </label>
          <input 
            id="form-name"
            type="text" 
            bind:this={nameInput}
            bind:value={formName} 
            required 
            placeholder="例: 山田 太郎" 
            class="w-full text-xs px-3.5 py-2.5 border border-slate-300 rounded-lg focus:outline-none focus:ring-2 focus:ring-blue-500/20" 
          />
        </div>

        <!-- 3. フリガナ -->
        <div>
          <label for="form-furigana" class="block text-xs font-bold text-slate-700 mb-1">フリガナ</label>
          <input 
            id="form-furigana"
            type="text" 
            bind:value={formFurigana} 
            placeholder="例: ヤマダ タロウ" 
            class="w-full text-xs px-3.5 py-2.5 border border-slate-300 rounded-lg focus:outline-none focus:ring-2 focus:ring-blue-500/20" 
          />
        </div>

        <!-- 4. 性別 (ドロップダウン: 男, 女) & 5. 区分 (ドロップダウン: 学生, 教職員, 学生スタッフ) -->
        <div class="grid grid-cols-2 gap-4">
          <div>
            <label for="form-gender" class="block text-xs font-bold text-slate-700 mb-1">性別</label>
            <select 
              id="form-gender"
              bind:value={formGender} 
              class="w-full text-xs px-3.5 py-2.5 border border-slate-300 rounded-lg bg-white focus:outline-none focus:ring-2 focus:ring-blue-500/20"
            >
              <option value="男">男</option>
              <option value="女">女</option>
            </select>
          </div>

          <div>
            <label for="form-role" class="block text-xs font-bold text-slate-700 mb-1">区分</label>
            <select 
              id="form-role"
              bind:value={formRoleName} 
              on:change={handleRoleChange}
              class="w-full text-xs px-3.5 py-2.5 border border-slate-300 rounded-lg bg-white focus:outline-none focus:ring-2 focus:ring-blue-500/20 font-medium"
            >
              <option value="学生">学生</option>
              <option value="教職員">教職員</option>
              <option value="学生スタッフ">学生スタッフ</option>
            </select>
          </div>
        </div>

        <!-- 6. カードID (任意・空なら学籍番号と同じ) -->
        <div>
          <label for="form-card-id" class="block text-xs font-bold text-slate-700 mb-1">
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
            class="dads-focus w-full text-xs px-3.5 py-2.5 border border-slate-400 rounded-lg focus:border-[#0017C1] font-mono uppercase" 
          />
          <p class="text-[11px] text-slate-500 mt-1">※PaSoRiのNFC IDm番号や個別カード番号を別途割り当てる場合に入力</p>
        </div>

        <!-- 7. 連絡先 (04prompt) -->
        <div>
          <label for="form-contact" class="block text-xs font-bold text-slate-700 mb-1">連絡先 (任意)</label>
          <input 
            id="form-contact"
            type="text" 
            bind:value={formContact} 
            placeholder="例: 090-xxxx-xxxx / user@example.com" 
            class="w-full text-xs px-3.5 py-2.5 border border-slate-300 rounded-lg focus:outline-none focus:ring-2 focus:ring-blue-500/20" 
          />
        </div>

        <!-- 8. 利用目的 (04prompt) -->
        <div>
          <label for="form-purpose" class="block text-xs font-bold text-slate-700 mb-1">利用目的 (任意)</label>
          <input 
            id="form-purpose"
            type="text" 
            bind:value={formPurpose} 
            placeholder="例: 卒業研究 / 自習 / TA業務" 
            class="w-full text-xs px-3.5 py-2.5 border border-slate-300 rounded-lg focus:outline-none focus:ring-2 focus:ring-blue-500/20" 
          />
        </div>

        <!-- フッターボタン (DADS × MD3: 簡潔なアクションラベル) -->
        <div class="pt-4 border-t border-slate-100 flex items-center justify-end gap-3 sticky bottom-0 bg-white">
          <button 
            type="button" 
            on:click={onClose} 
            class="dads-btn dads-btn-neutral dads-btn-sm"
          >
            キャンセル
          </button>
          <button 
            type="submit" 
            disabled={isSaving}
            aria-disabled={isSaving}
            aria-label={mode === 'create' ? '利用者を登録' : (mode === 'renewal' ? '今年度登録を更新' : '利用者情報を保存')}
            class="dads-btn dads-btn-primary dads-btn-sm"
          >
            {isSaving ? '保存中...' : (mode === 'create' ? '登録' : (mode === 'renewal' ? '更新' : '保存'))}
          </button>
        </div>
      </form>
    </div>
  </div>
{/if}

