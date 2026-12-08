/**
 * 登録番号 (No / adminNo) の半角数字正規化
 * 全角数字を半角へ変換し前後空白を除去する
 */
export function normalizeAdminNo(value) {
  if (value === null || value === undefined) return '';
  return String(value)
    .replace(/[０-９]/g, (ch) => String.fromCharCode(ch.charCodeAt(0) - 0xfee0))
    .trim();
}

export function getUserKey(user) {
  if (!user) return '';
  return String(user.cardId || user.studentNo || '').trim().toUpperCase();
}

export function isFacultyUser(user) {
  if (!user) return false;
  return Number(user.roleCode) === 0 || String(user.roleName || '').trim() === '教職員';
}

/**
 * 登録番号変更時の重複チェーンを再帰的に解決する純粋関数
 *
 * @param {Array<Object>} allUsers 対象年度の既存ユーザー一覧
 * @param {Object} rootDraft 編集画面で入力された対象ユーザー情報（oldAdminNo, adminNo を含む）
 * @param {Record<string, string>} overrideMap 押し出された各ユーザー(key)に対して入力された新Noマップ
 */
export function resolveAdminNoChain(allUsers, rootDraft, overrideMap = {}) {
  const users = Array.isArray(allUsers) ? allUsers : [];
  const rootKey = getUserKey(rootDraft);
  const rootOldNo = normalizeAdminNo(rootDraft?.oldAdminNo ?? '');
  const rootNewNo = normalizeAdminNo(rootDraft?.adminNo ?? '');

  const steps = [
    {
      key: rootKey,
      user: rootDraft,
      oldAdminNo: rootOldNo,
      newAdminNo: rootNewNo,
      isRoot: true,
      triggeredByNo: '',
      triggeredByName: '',
      error: ''
    }
  ];

  const inChain = new Set([rootKey]);

  // 幅優先／連鎖順に重複をたどり、押し出されるユーザーを再帰的にチェーンへ追加
  for (let i = 0; i < steps.length; i++) {
    const current = steps[i];
    const targetNo = current.newAdminNo;
    if (!targetNo) continue;

    for (const candidate of users) {
      const candKey = getUserKey(candidate);
      if (!candKey || inChain.has(candKey)) continue;
      if (normalizeAdminNo(candidate.adminNo) === targetNo) {
        inChain.add(candKey);
        const hasOverride = Object.prototype.hasOwnProperty.call(overrideMap, candKey);
        const assignedNo = hasOverride ? normalizeAdminNo(overrideMap[candKey]) : '';
        steps.push({
          key: candKey,
          user: candidate,
          oldAdminNo: normalizeAdminNo(candidate.adminNo),
          newAdminNo: assignedNo,
          isRoot: false,
          triggeredByNo: targetNo,
          triggeredByName: current.user?.name || current.user?.studentNo || '対象ユーザー',
          error: ''
        });
      }
    }
  }

  // バリデーション（空欄・数値形式・チェーン内重複）
  const newNoCounts = new Map();
  for (const step of steps) {
    if (step.newAdminNo) {
      newNoCounts.set(step.newAdminNo, (newNoCounts.get(step.newAdminNo) || 0) + 1);
    }
  }

  for (const step of steps) {
    if (!step.newAdminNo) {
      step.error = '新しい登録番号を入力してください';
    } else if (!/^[1-9]\d*$/.test(step.newAdminNo)) {
      step.error = '1以上の半角数字を入力してください';
    } else if ((newNoCounts.get(step.newAdminNo) || 0) > 1) {
      step.error = `No.${step.newAdminNo} が変更一覧内で重複しています`;
    }
  }

  // 現在占有されている番号（チェーン外ユーザー + チェーン内の変更先番号）
  const occupiedFinal = new Set();
  for (const u of users) {
    const k = getUserKey(u);
    if (k && !inChain.has(k)) {
      const n = normalizeAdminNo(u.adminNo);
      if (n) occupiedFinal.add(n);
    }
  }
  for (const step of steps) {
    if (step.newAdminNo) occupiedFinal.add(step.newAdminNo);
  }

  // チェーン内の変更で空いた元の番号（入替・玉突き解消のワンクリック候補）
  const freedNos = [];
  const freedSeen = new Set();
  for (const step of steps) {
    if (step.oldAdminNo && !occupiedFinal.has(step.oldAdminNo) && !freedSeen.has(step.oldAdminNo)) {
      freedSeen.add(step.oldAdminNo);
      freedNos.push(step.oldAdminNo);
    }
  }

  // 学生向け最小空き番号 (1..+) と 教職員向け最大空き番号 (999..-)
  let nextStudentFree = 1;
  while (occupiedFinal.has(String(nextStudentFree))) {
    nextStudentFree++;
  }
  let nextFacultyFree = 999;
  while (nextFacultyFree >= 1 && occupiedFinal.has(String(nextFacultyFree))) {
    nextFacultyFree--;
  }

  const hasCollisions = steps.length > 1;
  const canCommit = steps.length > 0 && steps.every((s) => s.newAdminNo !== '' && !s.error);

  return {
    steps,
    hasCollisions,
    canCommit,
    freedNos,
    nextStudentFreeNo: String(nextStudentFree),
    nextFacultyFreeNo: nextFacultyFree >= 1 ? String(nextFacultyFree) : String(nextStudentFree)
  };
}

/**
 * 確定した変更チェーンから SaveUser 用のペイロード配列を構築する
 */
export function buildBatchSavePayload(steps, fallbackFiscalYear) {
  return (steps || []).map((step) => {
    const u = step.user || {};
    return {
      cardId: u.cardId || u.studentNo,
      fiscalYear: u.fiscalYear || fallbackFiscalYear,
      studentNo: u.studentNo || u.cardId,
      name: u.name || '',
      furigana: u.furigana || '',
      gender: u.gender || '',
      roleName: u.roleName || '学生',
      roleCode: Number(u.roleCode ?? 1),
      adminNo: normalizeAdminNo(step.newAdminNo),
      contact: u.contact || '',
      purpose: u.purpose || ''
    };
  });
}
