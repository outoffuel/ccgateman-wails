// 大阪産業大学 大学発 ⇒ JR住道駅行き シャトルバス時刻表
// 既定データは 2026年度 大学公式サイト (https://www.osaka-sandai.ac.jp/campusmap/bus.html) 準拠。
// 起動後は Go バックエンドが公式ページを定期取得・キャッシュした最新データで自動上書きされます。

export const FALLBACK_BUS_TIMETABLE = {
  sourceUrl: 'https://www.osaka-sandai.ac.jp/campusmap/bus.html',
  fetchedAt: '2026-04-01T00:00:00+09:00',
  sourceMode: 'fallback',
  weekday: {
    title: '1-A.平日（月〜金）',
    departures: [
      { hour: 7, minute: 30 }, { hour: 7, minute: 45 }, { hour: 7, minute: 55 },
      { hour: 8, minute: 0 }, { hour: 8, minute: 17 }, { hour: 8, minute: 32 }, { hour: 8, minute: 42 },
      { hour: 9, minute: 0 }, { hour: 9, minute: 15 }, { hour: 9, minute: 35 }, { hour: 9, minute: 40 }, { hour: 9, minute: 45 }, { hour: 9, minute: 50 },
      { hour: 10, minute: 0 }, { hour: 10, minute: 40 }, { hour: 10, minute: 50 },
      { hour: 11, minute: 0 }, { hour: 11, minute: 30 }, { hour: 11, minute: 45 }, { hour: 11, minute: 55 },
      { hour: 12, minute: 30 },
      { hour: 13, minute: 5 }, { hour: 13, minute: 20 }, { hour: 13, minute: 35 }, { hour: 13, minute: 45 },
      { hour: 14, minute: 10 }, { hour: 14, minute: 30 }, { hour: 14, minute: 40 },
      { hour: 15, minute: 0 }, { hour: 15, minute: 20 }, { hour: 15, minute: 40 }, { hour: 15, minute: 55 },
      { hour: 16, minute: 10 }, { hour: 16, minute: 15 }, { hour: 16, minute: 20 }, { hour: 16, minute: 30 }, { hour: 16, minute: 45 }, { hour: 16, minute: 55 },
      { hour: 17, minute: 10 }, { hour: 17, minute: 25 }, { hour: 17, minute: 40 }, { hour: 17, minute: 50 },
      { hour: 18, minute: 0 }, { hour: 18, minute: 15 }, { hour: 18, minute: 35 }, { hour: 18, minute: 50 },
      { hour: 19, minute: 10 }, { hour: 19, minute: 25 }, { hour: 19, minute: 45 },
      { hour: 20, minute: 15 }, { hour: 20, minute: 35 },
      { hour: 21, minute: 0 }, { hour: 21, minute: 50 }
    ]
  },
  weekdaySpecial: {
    title: '1-B.平日特別ダイヤ（4/2〜5/1 および 9/24〜10/2）',
    dateRanges: [
      { startMonth: 4, startDay: 2, endMonth: 5, endDay: 1 },
      { startMonth: 9, startDay: 24, endMonth: 10, endDay: 2 }
    ],
    departures: [
      { hour: 7, minute: 30 }, { hour: 7, minute: 45 }, { hour: 7, minute: 55 },
      { hour: 8, minute: 0 }, { hour: 8, minute: 17 }, { hour: 8, minute: 32 }, { hour: 8, minute: 42 },
      { hour: 9, minute: 0 }, { hour: 9, minute: 15 }, { hour: 9, minute: 35 }, { hour: 9, minute: 40 }, { hour: 9, minute: 45 }, { hour: 9, minute: 50 },
      { hour: 10, minute: 0 }, { hour: 10, minute: 40 }, { hour: 10, minute: 50 },
      { hour: 11, minute: 0 }, { hour: 11, minute: 30 }, { hour: 11, minute: 45 }, { hour: 11, minute: 55 },
      { hour: 12, minute: 30 }, { hour: 12, minute: 45 },
      { hour: 13, minute: 5 }, { hour: 13, minute: 20 }, { hour: 13, minute: 35 }, { hour: 13, minute: 45 },
      { hour: 14, minute: 10 }, { hour: 14, minute: 30 }, { hour: 14, minute: 35 }, { hour: 14, minute: 40 },
      { hour: 15, minute: 0 }, { hour: 15, minute: 20 }, { hour: 15, minute: 35 }, { hour: 15, minute: 40 }, { hour: 15, minute: 55 },
      { hour: 16, minute: 10 }, { hour: 16, minute: 15 }, { hour: 16, minute: 20 }, { hour: 16, minute: 25 }, { hour: 16, minute: 30 }, { hour: 16, minute: 45 }, { hour: 16, minute: 55 },
      { hour: 17, minute: 10 }, { hour: 17, minute: 25 }, { hour: 17, minute: 40 }, { hour: 17, minute: 50 },
      { hour: 18, minute: 0 }, { hour: 18, minute: 15 }, { hour: 18, minute: 35 }, { hour: 18, minute: 50 },
      { hour: 19, minute: 10 }, { hour: 19, minute: 25 }, { hour: 19, minute: 45 },
      { hour: 20, minute: 15 }, { hour: 20, minute: 35 },
      { hour: 21, minute: 0 }, { hour: 21, minute: 50 }
    ]
  },
  saturday: {
    title: '2.土曜日',
    departures: [
      { hour: 8, minute: 5 }, { hour: 8, minute: 32 },
      { hour: 9, minute: 5 }, { hour: 9, minute: 40 }, { hour: 9, minute: 50 },
      { hour: 10, minute: 45 },
      { hour: 11, minute: 5 }, { hour: 11, minute: 50 },
      { hour: 12, minute: 0 }, { hour: 12, minute: 25 }, { hour: 12, minute: 50 },
      { hour: 13, minute: 30 }, { hour: 13, minute: 40 },
      { hour: 14, minute: 35 },
      { hour: 15, minute: 10 }, { hour: 15, minute: 25 },
      { hour: 16, minute: 15 }, { hour: 16, minute: 35 },
      { hour: 17, minute: 0 }, { hour: 17, minute: 25 }, { hour: 17, minute: 55 },
      { hour: 18, minute: 45 },
      { hour: 19, minute: 10 }, { hour: 19, minute: 35 },
      { hour: 20, minute: 10 }
    ]
  },
  summer: {
    title: '3.夏期限定ダイヤ',
    departures: [
      { hour: 8, minute: 20 }, { hour: 8, minute: 50 },
      { hour: 9, minute: 20 }, { hour: 9, minute: 50 },
      { hour: 10, minute: 20 }, { hour: 10, minute: 50 },
      { hour: 15, minute: 0 }, { hour: 15, minute: 30 },
      { hour: 16, minute: 0 }, { hour: 16, minute: 30 },
      { hour: 17, minute: 0 }, { hour: 17, minute: 40 }
    ]
  }
};

const WEEKDAY_LABELS = ['日', '月', '火', '水', '木', '金', '土'];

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

export function isDateInRanges(now, dateRanges) {
  if (!Array.isArray(dateRanges) || dateRanges.length === 0) return false;
  const cur = (now.getMonth() + 1) * 100 + now.getDate();
  return dateRanges.some((r) => {
    const start = r.startMonth * 100 + r.startDay;
    const end = r.endMonth * 100 + r.endDay;
    return cur >= start && cur <= end;
  });
}

/**
 * 大学発 ⇒ JR住道駅着 の現在運行ステータスを算出する
 * @param {Date} now 現在日時
 * @param {Object} timetableData バックエンド取得またはフォールバックの時刻表データ
 */
export function getCampusToSuminodoBusStatus(now = new Date(), timetableData = FALLBACK_BUS_TIMETABLE) {
  const data = (timetableData && timetableData.weekday?.departures?.length > 0)
    ? timetableData
    : FALLBACK_BUS_TIMETABLE;

  const day = now.getDay(); // 0: 日, 1..5: 平日, 6: 土
  const nowSec = now.getHours() * 3600 + now.getMinutes() * 60 + now.getSeconds();
  const clock = formatNowClock(now);

  if (day === 0) {
    return {
      scheduleType: 'sunday',
      scheduleLabel: '日曜運休',
      status: 'no_service',
      statusText: '本日の運行はありません（日曜運休）',
      nextTime: null,
      nextNextTime: null,
      remainingSec: 0,
      countdownText: '--:--:--',
      isLastBus: false,
      isDepartingSoon: false,
      sourceMode: data.sourceMode || 'fallback',
      fetchedAt: data.fetchedAt || '',
      ...clock
    };
  }

  let scheduleType = 'weekday';
  let scheduleLabel = '平日ダイヤ';
  let departures = data.weekday?.departures || [];

  if (day === 6) {
    scheduleType = 'saturday';
    scheduleLabel = '土曜ダイヤ';
    departures = data.saturday?.departures || [];
  } else if (
    data.weekdaySpecial?.departures?.length > 0 &&
    isDateInRanges(now, data.weekdaySpecial.dateRanges)
  ) {
    scheduleType = 'weekday_special';
    scheduleLabel = '平日特別ダイヤ';
    departures = data.weekdaySpecial.departures;
  }

  let nextIdx = -1;
  for (let i = 0; i < departures.length; i++) {
    const depSec = departures[i].hour * 3600 + departures[i].minute * 60;
    if (depSec > nowSec) {
      nextIdx = i;
      break;
    }
  }

  if (nextIdx === -1) {
    return {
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
      sourceMode: data.sourceMode || 'fallback',
      fetchedAt: data.fetchedAt || '',
      ...clock
    };
  }

  const nextDep = departures[nextIdx];
  const nextDepSec = nextDep.hour * 3600 + nextDep.minute * 60;
  const remainingSec = Math.max(0, nextDepSec - nowSec);
  const hasNextNext = nextIdx + 1 < departures.length;
  const nextNextTime = hasNextNext
    ? formatBusTime(departures[nextIdx + 1].hour, departures[nextIdx + 1].minute)
    : null;

  return {
    scheduleType,
    scheduleLabel,
    status: 'operating',
    statusText: `残り ${formatCountdownHMS(remainingSec)}`,
    nextTime: formatBusTime(nextDep.hour, nextDep.minute),
    nextNextTime,
    remainingSec,
    countdownText: formatCountdownHMS(remainingSec),
    isLastBus: !hasNextNext,
    isDepartingSoon: remainingSec > 0 && remainingSec <= 300,
    sourceMode: data.sourceMode || 'fallback',
    fetchedAt: data.fetchedAt || '',
    ...clock
  };
}
