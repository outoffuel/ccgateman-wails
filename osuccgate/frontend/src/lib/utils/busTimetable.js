// 大阪産業大学 大学発 ⇒ JR住道駅行き シャトルバス運行表示ユーティリティ
// ダイヤ種別（平日・平日特別・土曜・夏期・運休・運行ダイヤ未確認）の判定は
// Go バックエンドの独立判定関数 ResolveBusSchedule（JST基準）に一元化されており、
// フロントエンドでは具体的な年度日程のハードコードや推測を行いません。

const JST_TIMEZONE = 'Asia/Tokyo';
const WEEKDAY_MAP = {
  Sun: '日',
  Mon: '月',
  Tue: '火',
  Wed: '水',
  Thu: '木',
  Fri: '金',
  Sat: '土'
};

const jstPartsFormatter = new Intl.DateTimeFormat('en-US', {
  timeZone: JST_TIMEZONE,
  year: 'numeric',
  month: '2-digit',
  day: '2-digit',
  weekday: 'short',
  hour: '2-digit',
  minute: '2-digit',
  second: '2-digit',
  hour12: false
});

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

/**
 * 任意の Date を日本標準時（JST）の各要素に分解する
 */
export function getJSTParts(now = new Date()) {
  const parts = jstPartsFormatter.formatToParts(now);
  const map = {};
  for (const p of parts) {
    map[p.type] = p.value;
  }
  const year = Number(map.year);
  const month = Number(map.month);
  const day = Number(map.day);
  // hour12: false 環境での "24" 表記を 0 に正規化
  const hour = Number(map.hour) % 24;
  const minute = Number(map.minute);
  const second = Number(map.second);
  const weekday = WEEKDAY_MAP[map.weekday] || '';

  return {
    year,
    month,
    day,
    hour,
    minute,
    second,
    weekday,
    dateKey: `${year}-${pad2(month)}-${pad2(day)}`,
    dateLabel: `${year}/${pad2(month)}/${pad2(day)}(${weekday})`,
    timeLabel: `${pad2(hour)}:${pad2(minute)}:${pad2(second)}`,
    nowSec: hour * 3600 + minute * 60 + second
  };
}

/**
 * バックエンドの判定結果（BusScheduleBundle）と現在のJST時刻からカウントダウン表示状態を算出する
 * @param {Date} now 現在時刻
 * @param {Object|null} scheduleBundle バックエンド GetBusScheduleInfo() の戻り値
 */
export function getBusDisplayStatus(now = new Date(), scheduleBundle = null) {
  const jst = getJSTParts(now);
  const resolved = scheduleBundle?.resolved || null;
  const timetable = scheduleBundle?.timetable || null;
  const academic = scheduleBundle?.academicCalendar || null;
  const busCal = scheduleBundle?.busCalendar || null;

  const base = {
    dateKey: jst.dateKey,
    dateLabel: jst.dateLabel,
    timeLabel: jst.timeLabel,
    timetableMode: timetable?.sourceMode || 'fallback',
    timetableFetchedAt: timetable?.fetchedAt || '',
    academicMode: academic?.sourceMode || 'unavailable',
    busCalMode: busCal?.sourceMode || 'unavailable',
    decisionSource: resolved?.decisionSource || 'unknown',
    reason: resolved?.reason || '',
    nextTime: null,
    nextNextTime: null,
    remainingSec: 0,
    countdownText: '--:--:--',
    isLastBus: false,
    isDepartingSoon: false
  };

  // バックエンド未応答またはJST日付が切り替わった直後は推測せず「運行ダイヤ未確認」
  if (!resolved || (resolved.date && resolved.date !== jst.dateKey)) {
    return {
      ...base,
      status: 'unknown',
      scheduleType: 'unknown',
      scheduleLabel: '運行ダイヤ未確認',
      statusText: '運行ダイヤ未確認'
    };
  }

  // 休講日・休日・運休日（時刻表非表示）
  if (resolved.status === 'no_service') {
    return {
      ...base,
      status: 'no_service',
      scheduleType: 'no_service',
      scheduleLabel: resolved.scheduleLabel || '運休',
      statusText: resolved.reason || '本日は運休です'
    };
  }

  // 学年暦・公式バスカレンダーから判定不能な場合（推測せず「運行ダイヤ未確認」）
  if (resolved.status !== 'operating') {
    return {
      ...base,
      status: 'unknown',
      scheduleType: 'unknown',
      scheduleLabel: '運行ダイヤ未確認',
      statusText: '運行ダイヤ未確認'
    };
  }

  const departures = Array.isArray(resolved.departures) ? resolved.departures : [];
  if (departures.length === 0) {
    return {
      ...base,
      status: 'unknown',
      scheduleType: 'unknown',
      scheduleLabel: '運行ダイヤ未確認',
      statusText: '運行ダイヤ未確認'
    };
  }

  let nextIdx = -1;
  for (let i = 0; i < departures.length; i++) {
    const depSec = departures[i].hour * 3600 + departures[i].minute * 60;
    if (depSec > jst.nowSec) {
      nextIdx = i;
      break;
    }
  }

  const scheduleType = resolved.scheduleKey || 'weekday';
  const scheduleLabel = resolved.scheduleLabel || '平日ダイヤ';

  if (nextIdx === -1) {
    return {
      ...base,
      status: 'finished',
      scheduleType,
      scheduleLabel,
      statusText: '本日の運行は終了しました'
    };
  }

  const nextDep = departures[nextIdx];
  const nextDepSec = nextDep.hour * 3600 + nextDep.minute * 60;
  const remainingSec = Math.max(0, nextDepSec - jst.nowSec);
  const hasNextNext = nextIdx + 1 < departures.length;
  const nextNextTime = hasNextNext
    ? formatBusTime(departures[nextIdx + 1].hour, departures[nextIdx + 1].minute)
    : null;

  return {
    ...base,
    status: 'operating',
    scheduleType,
    scheduleLabel,
    statusText: `残り ${formatCountdownHMS(remainingSec)}`,
    nextTime: formatBusTime(nextDep.hour, nextDep.minute),
    nextNextTime,
    remainingSec,
    countdownText: formatCountdownHMS(remainingSec),
    isLastBus: !hasNextNext,
    isDepartingSoon: remainingSec > 0 && remainingSec <= 300
  };
}
