import {
  ApplyCompactAdminNos as wailsApplyCompactAdminNos,
  ApplyUpdate as wailsApplyUpdate,
  CheckUpdate as wailsCheckUpdate,
  ClearAllLogs as wailsClearAllLogs,
  DeleteUser as wailsDeleteUser,
  DiagnoseLedger as wailsDiagnoseLedger,
  ExportFiscalYearLogsCSV as wailsExportFiscalYearLogsCSV,
  FindUserInAnyFiscalYear as wailsFindUserInAnyFiscalYear,
  ForceExitAllInside as wailsForceExitAllInside,
  GetAllUsers as wailsGetAllUsers,
  GetAppVersion as wailsGetAppVersion,
  GetAvailableFiscalYears as wailsGetAvailableFiscalYears,
  GetBusScheduleInfo as wailsGetBusScheduleInfo,
  GetBusTimetable as wailsGetBusTimetable,
  GetCurrentFiscalYear as wailsGetCurrentFiscalYear,
  GetCurrentInsideUsers as wailsGetCurrentInsideUsers,
  GetDashboardStats as wailsGetDashboardStats,
  GetMonthlyStats as wailsGetMonthlyStats,
  GetRecentLogs as wailsGetRecentLogs,
  ImportLogsCSV as wailsImportLogsCSV,
  ImportUsersCSV as wailsImportUsersCSV,
  PreviewCompactAdminNos as wailsPreviewCompactAdminNos,
  RefreshBusScheduleInfo as wailsRefreshBusScheduleInfo,
  RefreshBusTimetable as wailsRefreshBusTimetable,
  SaveCSVContent as wailsSaveCSVContent,
  SaveLedgerAudit as wailsSaveLedgerAudit,
  SaveUser as wailsSaveUser,
  ToggleFullscreen as wailsToggleFullscreen,
  UndoLastCompactAdminNos as wailsUndoLastCompactAdminNos,
  VerifyPIN as wailsVerifyPIN
} from './wailsjs/go/main/App.js';

function isWailsAvailable() {
  return typeof window !== 'undefined' && Boolean(window.go?.main?.App);
}

async function request(path, options = {}) {
  const { timeoutMs = 12000, ...fetchOptions } = options;
  const headers = new Headers(fetchOptions.headers || {});
  const pin = sessionStorage.getItem('admin_pin');
  if (pin) headers.set('X-Admin-PIN', pin);

  const controller = new AbortController();
  const timerId = timeoutMs > 0 ? setTimeout(() => controller.abort(), timeoutMs) : null;

  try {
    const response = await fetch(`${window.location.origin}${path}`, {
      ...fetchOptions,
      headers,
      signal: controller.signal
    });
    if (!response.ok) {
      const message = await response.text();
      throw new Error(message || `HTTP ${response.status}`);
    }
    return response;
  } catch (err) {
    if (err?.name === 'AbortError') {
      throw new Error('サーバーからの応答がタイムアウトしました');
    }
    throw err;
  } finally {
    if (timerId !== null) clearTimeout(timerId);
  }
}

async function requestJSON(path, options) {
  return (await request(path, options)).json();
}

function selectCSVAndImport(endpoint, label) {
  return new Promise((resolve, reject) => {
    const input = document.createElement('input');
    input.type = 'file';
    input.accept = '.csv,text/csv';
    input.addEventListener('change', async () => {
      const file = input.files?.[0];
      input.remove();
      if (!file) {
        resolve('');
        return;
      }

      try {
        const result = await requestJSON(endpoint, {
          method: 'POST',
          headers: { 'Content-Type': 'text/csv' },
          body: file,
          timeoutMs: 60000
        });
        resolve(result.message || `${label}をインポートしました`);
      } catch (error) {
        reject(error);
      }
    }, { once: true });
    input.click();
  });
}

export function VerifyPIN(pin) {
  if (isWailsAvailable()) return wailsVerifyPIN(pin);
  return requestJSON('/api/auth/verify', {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ pin })
  }).then(result => result.success);
}

export function GetAvailableFiscalYears() {
  return isWailsAvailable()
    ? wailsGetAvailableFiscalYears()
    : requestJSON('/api/fiscal-years');
}

export function GetCurrentFiscalYear() {
  if (isWailsAvailable()) {
    return wailsGetCurrentFiscalYear();
  }
  const now = new Date();
  const y = now.getFullYear();
  return now.getMonth() < 3 ? y - 1 : y;
}

export function FindUserInAnyFiscalYear(identifier) {
  return isWailsAvailable()
    ? wailsFindUserInAnyFiscalYear(identifier)
    : requestJSON(`/api/users/find-past?identifier=${encodeURIComponent(identifier)}`);
}

export function GetDashboardStats(fiscalYear = 0) {
  return isWailsAvailable()
    ? wailsGetDashboardStats(fiscalYear)
    : requestJSON(`/api/stats${fiscalYear ? `?fiscalYear=${encodeURIComponent(fiscalYear)}` : ''}`);
}

export function GetMonthlyStats(fiscalYear = 0) {
  return isWailsAvailable()
    ? wailsGetMonthlyStats(fiscalYear)
    : requestJSON(`/api/monthly-stats${fiscalYear ? `?fiscalYear=${encodeURIComponent(fiscalYear)}` : ''}`);
}

export function GetAllUsers(fiscalYear = 0) {
  return isWailsAvailable()
    ? wailsGetAllUsers(fiscalYear)
    : requestJSON(`/api/users${fiscalYear ? `?fiscalYear=${encodeURIComponent(fiscalYear)}` : ''}`);
}

export function GetRecentLogs(limit, fiscalYear = 0) {
  const fyParam = fiscalYear ? `&fiscalYear=${encodeURIComponent(fiscalYear)}` : '';
  return isWailsAvailable()
    ? wailsGetRecentLogs(limit, fiscalYear)
    : requestJSON(`/api/logs?limit=${encodeURIComponent(limit)}${fyParam}`);
}

export function GetCurrentInsideUsers() {
  return isWailsAvailable() ? wailsGetCurrentInsideUsers() : requestJSON('/api/inside');
}

export function SaveUser(user) {
  if (isWailsAvailable()) return wailsSaveUser(user);
  return request('/api/users', {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify(user)
  });
}

export function DeleteUser(cardId, fiscalYear = 0) {
  const fyParam = fiscalYear ? `?fiscalYear=${encodeURIComponent(fiscalYear)}` : '';
  return isWailsAvailable()
    ? wailsDeleteUser(cardId, fiscalYear)
    : request(`/api/users/${encodeURIComponent(cardId)}${fyParam}`, { method: 'DELETE' });
}

export function ClearAllLogs() {
  return isWailsAvailable()
    ? wailsClearAllLogs()
    : request('/api/logs', { method: 'DELETE' });
}

export async function ForceExitAllInside() {
  if (isWailsAvailable()) return wailsForceExitAllInside();
  const result = await requestJSON('/api/force-exit', { method: 'POST' });
  return result.count;
}

export async function ExportFiscalYearLogsCSV(year) {
  if (isWailsAvailable()) return wailsExportFiscalYearLogsCSV(year);

  const response = await request(`/api/export/csv?year=${encodeURIComponent(year)}`, { timeoutMs: 60000 });
  const blob = await response.blob();
  const filename = `access_logs_${year}_fiscal_year.csv`;
  const url = URL.createObjectURL(blob);
  const link = document.createElement('a');
  link.href = url;
  link.download = filename;
  link.click();
  URL.revokeObjectURL(url);
  return filename;
}

export async function SaveCSVContent(defaultFilename, content) {
  if (isWailsAvailable()) {
    return wailsSaveCSVContent(defaultFilename, content);
  }
  const utf8BOM = '\uFEFF';
  const csvWithBOM = content.startsWith(utf8BOM) ? content : utf8BOM + content;
  const blob = new Blob([csvWithBOM], { type: 'text/csv;charset=utf-8;' });
  const url = URL.createObjectURL(blob);
  const link = document.createElement('a');
  link.setAttribute('href', url);
  link.setAttribute('download', defaultFilename);
  document.body.appendChild(link);
  link.click();
  document.body.removeChild(link);
  URL.revokeObjectURL(url);
  return defaultFilename;
}

export function ImportUsersCSV() {
  return isWailsAvailable()
    ? wailsImportUsersCSV()
    : selectCSVAndImport('/api/import/users', '利用者CSV');
}

export function ImportLogsCSV() {
  return isWailsAvailable()
    ? wailsImportLogsCSV()
    : selectCSVAndImport('/api/import/logs', '入退室ログCSV');
}

export function ToggleFullscreen() {
  if (isWailsAvailable()) return wailsToggleFullscreen();
  return document.fullscreenElement
    ? document.exitFullscreen()
    : document.documentElement.requestFullscreen();
}

export function GetAppVersion() {
  if (isWailsAvailable()) return wailsGetAppVersion();
  return requestJSON('/api/version').then(res => res.version).catch(() => 'dev');
}

export function CheckUpdate() {
  if (isWailsAvailable()) return wailsCheckUpdate();
  return requestJSON('/api/system/check-update', { method: 'POST', timeoutMs: 35000 });
}

export function ApplyUpdate() {
  if (isWailsAvailable()) return wailsApplyUpdate();
  return requestJSON('/api/system/apply-update', { method: 'POST', timeoutMs: 60000 });
}

export function DiagnoseLedger(fiscalYear = 0, maxNormalNo = 0) {
  if (isWailsAvailable()) return wailsDiagnoseLedger(fiscalYear, maxNormalNo);
  const params = new URLSearchParams();
  if (fiscalYear) params.set('fiscalYear', String(fiscalYear));
  if (maxNormalNo) params.set('maxNormalNo', String(maxNormalNo));
  const qs = params.toString();
  return requestJSON(`/api/ledger/diagnose${qs ? `?${qs}` : ''}`);
}

export function SaveLedgerAudit({
  fiscalYear = 0,
  checkedCount = 0,
  matchedCount = 0,
  mismatchCount = 0,
  mode = 'spot_check',
  firstMismatchNo = '',
  note = ''
}) {
  if (isWailsAvailable()) {
    return wailsSaveLedgerAudit(
      fiscalYear,
      checkedCount,
      matchedCount,
      mismatchCount,
      mode,
      firstMismatchNo,
      note
    );
  }
  return requestJSON('/api/ledger/audit', {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({
      fiscalYear,
      checkedCount,
      matchedCount,
      mismatchCount,
      mode,
      firstMismatchNo,
      note
    })
  });
}

export function PreviewCompactAdminNos(fiscalYear = 0, startNo = 1, maxBound = 0) {
  if (isWailsAvailable()) return wailsPreviewCompactAdminNos(fiscalYear, startNo, maxBound);
  const params = new URLSearchParams({
    fiscalYear: String(fiscalYear || 0),
    startNo: String(startNo || 1),
    maxBound: String(maxBound || 0)
  });
  return requestJSON(`/api/ledger/compact/preview?${params.toString()}`);
}

export function ApplyCompactAdminNos(fiscalYear = 0, startNo = 1, maxBound = 0) {
  if (isWailsAvailable()) return wailsApplyCompactAdminNos(fiscalYear, startNo, maxBound);
  return requestJSON('/api/ledger/compact/apply', {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ fiscalYear, startNo, maxBound })
  });
}

export function UndoLastCompactAdminNos(fiscalYear = 0) {
  if (isWailsAvailable()) return wailsUndoLastCompactAdminNos(fiscalYear);
  return requestJSON('/api/ledger/compact/undo', {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ fiscalYear })
  });
}

export function GetBusTimetable() {
  if (isWailsAvailable()) return wailsGetBusTimetable();
  return requestJSON('/api/bus/timetable');
}

export function GetBusScheduleInfo() {
  if (isWailsAvailable()) return wailsGetBusScheduleInfo();
  return requestJSON('/api/bus/schedule');
}

export function RefreshBusTimetable() {
  if (isWailsAvailable()) return wailsRefreshBusTimetable();
  return requestJSON('/api/bus/refresh', { method: 'POST', timeoutMs: 45000 });
}

export function RefreshBusScheduleInfo() {
  if (isWailsAvailable()) return wailsRefreshBusScheduleInfo();
  return requestJSON('/api/bus/schedule/refresh', { method: 'POST', timeoutMs: 45000 });
}
