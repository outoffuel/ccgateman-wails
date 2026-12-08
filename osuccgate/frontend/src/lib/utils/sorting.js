const collator = new Intl.Collator('ja', { numeric: true });

/**
 * リストを指定キーと方向でソートする
 * @template T
 * @param {T[]} list 
 * @param {string} key 
 * @param {'asc'|'desc'} dir 
 * @returns {T[]}
 */
export function sortList(list, key, dir) {
  if (!list || list.length === 0) return [];
  return [...list].sort((a, b) => {
    let valA = a[key] ?? '';
    let valB = b[key] ?? '';
    const emptyA = valA === '' || valA === null || valA === undefined;
    const emptyB = valB === '' || valB === null || valB === undefined;
    if (emptyA && emptyB) return 0;
    if (emptyA) return 1;
    if (emptyB) return -1;

    let res = 0;
    if (typeof valA === 'number' && typeof valB === 'number') {
      res = valA - valB;
    } else if (key === 'adminNo') {
      const numA = Number(valA);
      const numB = Number(valB);
      if (Number.isFinite(numA) && Number.isFinite(numB)) {
        res = numA - numB;
      } else {
        res = collator.compare(String(valA), String(valB));
      }
    } else {
      res = collator.compare(String(valA), String(valB));
    }
    return dir === 'asc' ? res : -res;
  });
}
