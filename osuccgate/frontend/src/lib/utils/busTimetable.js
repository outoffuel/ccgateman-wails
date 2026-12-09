// 大阪産業大学 シャトルバス時刻表 (2025/05/08 反映版 bus_all.js 準拠)
// 形式: [時, 分] の昇順配列

// 上り: 大学 ⇒ 住道 (平日・58便)
const UP_WEEKDAY = [
  [7, 35], [7, 45], [7, 55],
  [8, 5], [8, 10], [8, 22], [8, 32], [8, 42],
  [9, 0], [9, 15], [9, 35], [9, 40], [9, 45], [9, 50],
  [10, 0], [10, 40], [10, 50],
  [11, 0], [11, 30], [11, 45], [11, 55],
  [12, 30],
  [13, 5], [13, 20], [13, 35], [13, 45],
  [14, 10], [14, 30], [14, 40],
  [15, 0], [15, 20], [15, 40], [15, 55],
  [16, 10], [16, 15], [16, 20], [16, 30], [16, 45], [16, 55],
  [17, 10], [17, 25], [17, 40], [17, 50],
  [18, 0], [18, 10], [18, 20], [18, 35], [18, 50],
  [19, 5], [19, 20], [19, 40],
  [20, 0], [20, 20], [20, 40], [20, 50],
  [21, 10], [21, 25],
  [22, 0]
];

// 上り: 大学 ⇒ 住道 (土曜・41便)
const UP_SATURDAY = [
  [7, 50],
  [8, 5], [8, 32], [8, 50],
  [9, 0], [9, 20], [9, 40], [9, 50],
  [10, 10], [10, 30], [10, 50],
  [11, 25], [11, 55],
  [12, 15], [12, 30], [12, 45],
  [13, 10], [13, 30], [13, 50],
  [14, 20], [14, 30],
  [15, 10], [15, 25], [15, 40],
  [16, 0], [16, 20], [16, 40],
  [17, 0], [17, 25], [17, 45],
  [18, 15], [18, 35], [18, 50],
  [19, 5], [19, 25], [19, 50],
  [20, 0], [20, 15], [20, 35],
  [21, 0], [21, 45]
];

// 下り: 住道 ⇒ 大学 (平日・59便)
const DOWN_WEEKDAY = [
  [7, 15], [7, 25], [7, 35], [7, 45], [7, 50],
  [8, 5], [8, 15], [8, 25], [8, 30], [8, 35], [8, 40], [8, 50],
  [9, 0], [9, 10], [9, 25], [9, 40],
  [10, 0], [10, 5], [10, 10], [10, 15], [10, 25],
  [11, 5], [11, 25], [11, 30],
  [12, 0], [12, 10], [12, 20], [12, 55],
  [13, 30], [13, 45],
  [14, 0], [14, 10], [14, 35], [14, 55],
  [15, 5], [15, 25], [15, 50],
  [16, 5], [16, 20], [16, 30], [16, 35], [16, 40], [16, 50],
  [17, 5], [17, 15], [17, 30], [17, 45],
  [18, 0], [18, 10], [18, 20], [18, 30], [18, 40],
  [19, 10], [19, 40],
  [20, 0], [20, 20], [20, 40],
  [21, 0], [21, 30]
];

// 下り: 住道 ⇒ 大学 (土曜・41便)
const DOWN_SATURDAY = [
  [7, 30], [7, 45],
  [8, 15], [8, 30], [8, 40], [8, 55],
  [9, 15], [9, 25], [9, 45],
  [10, 5], [10, 15], [10, 35], [10, 55],
  [11, 15], [11, 50],
  [12, 20], [12, 40], [12, 55],
  [13, 10], [13, 35], [13, 55],
  [14, 15], [14, 45], [14, 55],
  [15, 35], [15, 50],
  [16, 5], [16, 20], [16, 40],
  [17, 0], [17, 20], [17, 45],
  [18, 5], [18, 35], [18, 55],
  [19, 10], [19, 25], [19, 45],
  [20, 10], [20, 25],
  [21, 20]
];

const WEEKDAY_LABELS = ['日', '月', '火', '水', '木', '金', '土'];

export const BUS_DIRECTIONS = {
  up: { id: 'up', label: '大学 ⇒ 住道', shortLabel: '大学⇒住道' },
  down: { id: 'down', label: '住道 ⇒ 大学', shortLabel: '住道⇒大学' }
};

function pad2(n) {
  return String(Math.max(0, Math.floor(n))).padStart(2, '0');
}

export function formatBusTime(hour, minute) {
  return `${pad2(hour)}:${pad2(minute)}`;
}

export function formatCountdownHMS(totalSeconds) {
  const sec = Math.max(0, Math.floor(totalSeconds));
  const h = Math.floor(sec / 3600);
  const m = Math.floor((sec % 3600) / 60);
  const s = sec % 60;
  return `${pad2(h)}:${pad2(m)}:${pad2(s)}`;
}

export function formatNowClock(now) {
  const y = now.getFullYear();
  const mo = pad2(now.getMonth() + 1);
  const d = pad2(now.getDate());
  const w = WEEKDAY_LABELS[now.getDay()];
  const h = pad2(now.getHours());
  const mi = pad2(now.getMinutes());
  const s = pad2(now.getSeconds());
  return {
    dateLabel: `${y}/${mo}/${d}(${w})`,
    timeLabel: `${h}:${mi}:${s}`
  };
}

/**
 * 指定日時・方向におけるシャトルバス運行ステータスを算出する
 * @param {'up' | 'down'} direction 'up': 大学⇒住道, 'down': 住道⇒大学
 * @param {Date} now 現在日時
 */
export function getBusStatus(direction = 'up', now = new Date()) {
  const day = now.getDay(); // 0: 日, 1..5: 平日, 6: 土
  const nowSec = now.getHours() * 3600 + now.getMinutes() * 60 + now.getSeconds();
  const clock = formatNowClock(now);

  if (day === 0) {
    return {
      direction,
      scheduleType: 'sunday',
      scheduleLabel: '日曜運休',
      status: 'no_service', // 'operating' | 'finished' | 'no_service'
      statusText: '本日の運行はありません',
      nextTime: null,
      nextNextTime: null,
      remainingSec: 0,
      countdownText: '--:--:--',
      isLastBus: false,
      isDepartingSoon: false,
      ...clock
    };
  }

  const isSat = day === 6;
  const table = direction === 'down'
    ? (isSat ? DOWN_SATURDAY : DOWN_WEEKDAY)
    : (isSat ? UP_SATURDAY : UP_WEEKDAY);
  const scheduleType = isSat ? 'saturday' : 'weekday';
  const scheduleLabel = isSat ? '土曜ダイヤ' : '平日ダイヤ';

  // 現在時刻より後の最初の便を検索
  let nextIdx = -1;
  for (let i = 0; i < table.length; i++) {
    const depSec = table[i][0] * 3600 + table[i][1] * 60;
    if (depSec > nowSec) {
      nextIdx = i;
      break;
    }
  }

  if (nextIdx === -1) {
    return {
      direction,
      scheduleType,
      scheduleLabel,
      status: 'finished',
      statusText: '本日の運行は終了しました',
      nextTime: null,
      nextNextTime: null,
      remainingSec: 0,
      countdownText: '--:--:--',
      isLastBus: false,
      isDepartingSoon: false,
      ...clock
    };
  }

  const [nextH, nextM] = table[nextIdx];
  const nextDepSec = nextH * 3600 + nextM * 60;
  const remainingSec = Math.max(0, nextDepSec - nowSec);
  const hasNextNext = nextIdx + 1 < table.length;
  const nextNextTime = hasNextNext
    ? formatBusTime(table[nextIdx + 1][0], table[nextIdx + 1][1])
    : null;

  return {
    direction,
    scheduleType,
    scheduleLabel,
    status: 'operating',
    statusText: `残り ${formatCountdownHMS(remainingSec)}`,
    nextTime: formatBusTime(nextH, nextM),
    nextNextTime,
    remainingSec,
    countdownText: formatCountdownHMS(remainingSec),
    isLastBus: !hasNextNext,
    isDepartingSoon: remainingSec > 0 && remainingSec <= 300, // 5分以内
    ...clock
  };
}
