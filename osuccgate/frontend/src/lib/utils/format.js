/**
 * 学籍番号・カードID等の英数字識別子を正規化する
 * - 全角英数字（０-９、Ａ-Ｚ、ａ-ｚ）を半角へ変換
 * - 小文字アルファベット（a-z）を必ず大文字（A-Z）へ変換
 * @param {string} value
 * @returns {string}
 */
export function normalizeIdentifierInput(value) {
  if (value == null) return '';
  return String(value)
    .replace(/[Ａ-Ｚａ-ｚ０-９]/g, (ch) => String.fromCharCode(ch.charCodeAt(0) - 0xFEE0))
    .toUpperCase();
}

/**
 * 氏名・フリガナの空白を正規化する（IME確定後・blur・保存時に使用）
 * - 全角スペースおよび連続空白を半角スペース1つへ統一
 * - 前後の不要な空白を削除
 * @param {string} value
 * @returns {string}
 */
export function normalizeNameInput(value) {
  if (value == null) return '';
  return String(value)
    .replace(/[\s\u3000]+/g, ' ')
    .trim();
}

/**
 * 検索照合用の正規化文字列を生成する
 * - 半角/全角スペースをすべて除去し、小文字へ統一
 * - 「山田太郎」と「山田 太郎」「山田　太郎」を同一視して検索漏れを防ぐ
 * @param {string} value
 * @returns {string}
 */
export function normalizeSearchText(value) {
  if (value == null) return '';
  return String(value)
    .replace(/[\s\u3000]+/g, '')
    .toLowerCase();
}
