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
