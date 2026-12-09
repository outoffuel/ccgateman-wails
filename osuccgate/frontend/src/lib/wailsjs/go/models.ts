export namespace bus {
	
	export class CalendarSyncStatus {
	    fiscalYear: number;
	    sourceUrl: string;
	    fetchedAt: string;
	    sourceMode: string;
	    dayCount: number;
	    lastError?: string;
	
	    static createFrom(source: any = {}) {
	        return new CalendarSyncStatus(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.fiscalYear = source["fiscalYear"];
	        this.sourceUrl = source["sourceUrl"];
	        this.fetchedAt = source["fetchedAt"];
	        this.sourceMode = source["sourceMode"];
	        this.dayCount = source["dayCount"];
	        this.lastError = source["lastError"];
	    }
	}
	export class ResolvedSchedule {
	    date: string;
	    weekday: string;
	    status: string;
	    scheduleKey: string;
	    scheduleLabel: string;
	    decisionSource: string;
	    reason: string;
	    departures: DepartureTime[];
	
	    static createFrom(source: any = {}) {
	        return new ResolvedSchedule(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.date = source["date"];
	        this.weekday = source["weekday"];
	        this.status = source["status"];
	        this.scheduleKey = source["scheduleKey"];
	        this.scheduleLabel = source["scheduleLabel"];
	        this.decisionSource = source["decisionSource"];
	        this.reason = source["reason"];
	        this.departures = this.convertValues(source["departures"], DepartureTime);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class DateRange {
	    startMonth: number;
	    startDay: number;
	    endMonth: number;
	    endDay: number;
	
	    static createFrom(source: any = {}) {
	        return new DateRange(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.startMonth = source["startMonth"];
	        this.startDay = source["startDay"];
	        this.endMonth = source["endMonth"];
	        this.endDay = source["endDay"];
	    }
	}
	export class DepartureTime {
	    hour: number;
	    minute: number;
	
	    static createFrom(source: any = {}) {
	        return new DepartureTime(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.hour = source["hour"];
	        this.minute = source["minute"];
	    }
	}
	export class TimetableSchedule {
	    title: string;
	    departures: DepartureTime[];
	    dateRanges?: DateRange[];
	
	    static createFrom(source: any = {}) {
	        return new TimetableSchedule(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.title = source["title"];
	        this.departures = this.convertValues(source["departures"], DepartureTime);
	        this.dateRanges = this.convertValues(source["dateRanges"], DateRange);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class TimetableData {
	    sourceUrl: string;
	    fetchedAt: string;
	    sourceMode: string;
	    weekday: TimetableSchedule;
	    weekdaySpecial: TimetableSchedule;
	    saturday: TimetableSchedule;
	    summer: TimetableSchedule;
	    lastError?: string;
	
	    static createFrom(source: any = {}) {
	        return new TimetableData(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.sourceUrl = source["sourceUrl"];
	        this.fetchedAt = source["fetchedAt"];
	        this.sourceMode = source["sourceMode"];
	        this.weekday = this.convertValues(source["weekday"], TimetableSchedule);
	        this.weekdaySpecial = this.convertValues(source["weekdaySpecial"], TimetableSchedule);
	        this.saturday = this.convertValues(source["saturday"], TimetableSchedule);
	        this.summer = this.convertValues(source["summer"], TimetableSchedule);
	        this.lastError = source["lastError"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class BusScheduleBundle {
	    timetable?: TimetableData;
	    resolved: ResolvedSchedule;
	    academicCalendar: CalendarSyncStatus;
	    busCalendar: CalendarSyncStatus;
	
	    static createFrom(source: any = {}) {
	        return new BusScheduleBundle(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.timetable = this.convertValues(source["timetable"], TimetableData);
	        this.resolved = this.convertValues(source["resolved"], ResolvedSchedule);
	        this.academicCalendar = this.convertValues(source["academicCalendar"], CalendarSyncStatus);
	        this.busCalendar = this.convertValues(source["busCalendar"], CalendarSyncStatus);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	
	
	
	
	

}

export namespace db {
	
	export class AccessLog {
	    id: number;
	    cardId: string;
	    userName: string;
	    roleName: string;
	    roleCode: number;
	    studentNo: string;
	    purpose: string;
	    eventType: string;
	    // Go type: time
	    timestamp: any;
	    durationSecond: number;
	    durationText: string;
	
	    static createFrom(source: any = {}) {
	        return new AccessLog(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.cardId = source["cardId"];
	        this.userName = source["userName"];
	        this.roleName = source["roleName"];
	        this.roleCode = source["roleCode"];
	        this.studentNo = source["studentNo"];
	        this.purpose = source["purpose"];
	        this.eventType = source["eventType"];
	        this.timestamp = this.convertValues(source["timestamp"], null);
	        this.durationSecond = source["durationSecond"];
	        this.durationText = source["durationText"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class AdminNoChange {
	    cardId: string;
	    studentNo: string;
	    name: string;
	    oldAdminNo: string;
	    newAdminNo: string;
	
	    static createFrom(source: any = {}) {
	        return new AdminNoChange(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.cardId = source["cardId"];
	        this.studentNo = source["studentNo"];
	        this.name = source["name"];
	        this.oldAdminNo = source["oldAdminNo"];
	        this.newAdminNo = source["newAdminNo"];
	    }
	}
	export class ChartPoint {
	    label: string;
	    entries: number;
	    exits: number;
	
	    static createFrom(source: any = {}) {
	        return new ChartPoint(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.label = source["label"];
	        this.entries = source["entries"];
	        this.exits = source["exits"];
	    }
	}
	export class CompactionPreview {
	    fiscalYear: number;
	    startNo: number;
	    maxBound: number;
	    changes: AdminNoChange[];
	    unchangedCount: number;
	    resultNextNo: number;
	
	    static createFrom(source: any = {}) {
	        return new CompactionPreview(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.fiscalYear = source["fiscalYear"];
	        this.startNo = source["startNo"];
	        this.maxBound = source["maxBound"];
	        this.changes = this.convertValues(source["changes"], AdminNoChange);
	        this.unchangedCount = source["unchangedCount"];
	        this.resultNextNo = source["resultNextNo"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class CompactionResult {
	    batchId: string;
	    fiscalYear: number;
	    updatedCount: number;
	    changes: AdminNoChange[];
	
	    static createFrom(source: any = {}) {
	        return new CompactionResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.batchId = source["batchId"];
	        this.fiscalYear = source["fiscalYear"];
	        this.updatedCount = source["updatedCount"];
	        this.changes = this.convertValues(source["changes"], AdminNoChange);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class DashboardStats {
	    fiscalYear: number;
	    currentInsideCount: number;
	    totalUserCount: number;
	    todayLogCount: number;
	    todayEntryCount: number;
	    todayExitCount: number;
	    weekLogCount: number;
	    weekEntryCount: number;
	    weekExitCount: number;
	    monthLogCount: number;
	    monthEntryCount: number;
	    monthExitCount: number;
	    yearLogCount: number;
	    yearEntryCount: number;
	    yearExitCount: number;
	    weekChart: ChartPoint[];
	    monthChart: ChartPoint[];
	    yearChart: ChartPoint[];
	
	    static createFrom(source: any = {}) {
	        return new DashboardStats(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.fiscalYear = source["fiscalYear"];
	        this.currentInsideCount = source["currentInsideCount"];
	        this.totalUserCount = source["totalUserCount"];
	        this.todayLogCount = source["todayLogCount"];
	        this.todayEntryCount = source["todayEntryCount"];
	        this.todayExitCount = source["todayExitCount"];
	        this.weekLogCount = source["weekLogCount"];
	        this.weekEntryCount = source["weekEntryCount"];
	        this.weekExitCount = source["weekExitCount"];
	        this.monthLogCount = source["monthLogCount"];
	        this.monthEntryCount = source["monthEntryCount"];
	        this.monthExitCount = source["monthExitCount"];
	        this.yearLogCount = source["yearLogCount"];
	        this.yearEntryCount = source["yearEntryCount"];
	        this.yearExitCount = source["yearExitCount"];
	        this.weekChart = this.convertValues(source["weekChart"], ChartPoint);
	        this.monthChart = this.convertValues(source["monthChart"], ChartPoint);
	        this.yearChart = this.convertValues(source["yearChart"], ChartPoint);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class LedgerAuditRecord {
	    id: number;
	    fiscalYear: number;
	    checkedCount: number;
	    matchedCount: number;
	    mismatchCount: number;
	    mode: string;
	    firstMismatchNo: string;
	    note: string;
	    createdAt: string;
	
	    static createFrom(source: any = {}) {
	        return new LedgerAuditRecord(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.fiscalYear = source["fiscalYear"];
	        this.checkedCount = source["checkedCount"];
	        this.matchedCount = source["matchedCount"];
	        this.mismatchCount = source["mismatchCount"];
	        this.mode = source["mode"];
	        this.firstMismatchNo = source["firstMismatchNo"];
	        this.note = source["note"];
	        this.createdAt = source["createdAt"];
	    }
	}
	export class UndoBatchSummary {
	    batchId: string;
	    fiscalYear: number;
	    count: number;
	    createdAt: string;
	
	    static createFrom(source: any = {}) {
	        return new UndoBatchSummary(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.batchId = source["batchId"];
	        this.fiscalYear = source["fiscalYear"];
	        this.count = source["count"];
	        this.createdAt = source["createdAt"];
	    }
	}
	export class LedgerOrderInversion {
	    prevAdminNo: string;
	    prevName: string;
	    prevCreatedAt: string;
	    currAdminNo: string;
	    currName: string;
	    currCreatedAt: string;
	
	    static createFrom(source: any = {}) {
	        return new LedgerOrderInversion(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.prevAdminNo = source["prevAdminNo"];
	        this.prevName = source["prevName"];
	        this.prevCreatedAt = source["prevCreatedAt"];
	        this.currAdminNo = source["currAdminNo"];
	        this.currName = source["currName"];
	        this.currCreatedAt = source["currCreatedAt"];
	    }
	}
	export class LedgerSampleUser {
	    cardId: string;
	    studentNo: string;
	    name: string;
	    furigana: string;
	    roleName: string;
	    adminNo: string;
	    adminNoInt: number;
	    createdAt: string;
	
	    static createFrom(source: any = {}) {
	        return new LedgerSampleUser(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.cardId = source["cardId"];
	        this.studentNo = source["studentNo"];
	        this.name = source["name"];
	        this.furigana = source["furigana"];
	        this.roleName = source["roleName"];
	        this.adminNo = source["adminNo"];
	        this.adminNoInt = source["adminNoInt"];
	        this.createdAt = source["createdAt"];
	    }
	}
	export class LedgerDiagnosis {
	    fiscalYear: number;
	    totalUsers: number;
	    numericUsers: number;
	    normalBandMax: number;
	    specialBandNumbers: number[];
	    missingNumbers: number[];
	    duplicateNumbers: string[];
	    emptyAdminNoUsers: LedgerSampleUser[];
	    orderInversions: LedgerOrderInversion[];
	    orderedUsers: LedgerSampleUser[];
	    lastAudit?: LedgerAuditRecord;
	    daysSinceLastAudit: number;
	    recentAudits: LedgerAuditRecord[];
	    latestUndoBatch?: UndoBatchSummary;
	
	    static createFrom(source: any = {}) {
	        return new LedgerDiagnosis(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.fiscalYear = source["fiscalYear"];
	        this.totalUsers = source["totalUsers"];
	        this.numericUsers = source["numericUsers"];
	        this.normalBandMax = source["normalBandMax"];
	        this.specialBandNumbers = source["specialBandNumbers"];
	        this.missingNumbers = source["missingNumbers"];
	        this.duplicateNumbers = source["duplicateNumbers"];
	        this.emptyAdminNoUsers = this.convertValues(source["emptyAdminNoUsers"], LedgerSampleUser);
	        this.orderInversions = this.convertValues(source["orderInversions"], LedgerOrderInversion);
	        this.orderedUsers = this.convertValues(source["orderedUsers"], LedgerSampleUser);
	        this.lastAudit = this.convertValues(source["lastAudit"], LedgerAuditRecord);
	        this.daysSinceLastAudit = source["daysSinceLastAudit"];
	        this.recentAudits = this.convertValues(source["recentAudits"], LedgerAuditRecord);
	        this.latestUndoBatch = this.convertValues(source["latestUndoBatch"], UndoBatchSummary);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	
	
	export class MonthlyStatRow {
	    yearMonth: string;
	    roleOtherCount: number;
	    role0Count: number;
	    role1Count: number;
	    role9Count: number;
	    monthlyTotal: number;
	    monthlyExitCount: number;
	    monthlyLogTotal: number;
	    fiscalYear: number;
	    fiscalYearCumulativeTotal: number;
	    quarterPeriod: string;
	    quarterTotal: number;
	
	    static createFrom(source: any = {}) {
	        return new MonthlyStatRow(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.yearMonth = source["yearMonth"];
	        this.roleOtherCount = source["roleOtherCount"];
	        this.role0Count = source["role0Count"];
	        this.role1Count = source["role1Count"];
	        this.role9Count = source["role9Count"];
	        this.monthlyTotal = source["monthlyTotal"];
	        this.monthlyExitCount = source["monthlyExitCount"];
	        this.monthlyLogTotal = source["monthlyLogTotal"];
	        this.fiscalYear = source["fiscalYear"];
	        this.fiscalYearCumulativeTotal = source["fiscalYearCumulativeTotal"];
	        this.quarterPeriod = source["quarterPeriod"];
	        this.quarterTotal = source["quarterTotal"];
	    }
	}
	export class MonthlyStatsResponse {
	    rows: MonthlyStatRow[];
	
	    static createFrom(source: any = {}) {
	        return new MonthlyStatsResponse(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.rows = this.convertValues(source["rows"], MonthlyStatRow);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class RegisteredUser {
	    cardId: string;
	    fiscalYear: number;
	    name: string;
	    furigana: string;
	    gender: string;
	    roleName: string;
	    roleCode: number;
	    studentNo: string;
	    adminNo: string;
	    purpose: string;
	    contact: string;
	    // Go type: time
	    createdAt: any;
	    // Go type: time
	    updatedAt: any;
	
	    static createFrom(source: any = {}) {
	        return new RegisteredUser(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.cardId = source["cardId"];
	        this.fiscalYear = source["fiscalYear"];
	        this.name = source["name"];
	        this.furigana = source["furigana"];
	        this.gender = source["gender"];
	        this.roleName = source["roleName"];
	        this.roleCode = source["roleCode"];
	        this.studentNo = source["studentNo"];
	        this.adminNo = source["adminNo"];
	        this.purpose = source["purpose"];
	        this.contact = source["contact"];
	        this.createdAt = this.convertValues(source["createdAt"], null);
	        this.updatedAt = this.convertValues(source["updatedAt"], null);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	
	export class UndoCompactionResult {
	    batchId: string;
	    fiscalYear: number;
	    restoredCount: number;
	
	    static createFrom(source: any = {}) {
	        return new UndoCompactionResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.batchId = source["batchId"];
	        this.fiscalYear = source["fiscalYear"];
	        this.restoredCount = source["restoredCount"];
	    }
	}
	export class UserStatus {
	    cardId: string;
	    userName: string;
	    roleName: string;
	    studentNo: string;
	    currentStatus: string;
	    // Go type: time
	    lastEventTime: any;
	    stayDuration: string;
	
	    static createFrom(source: any = {}) {
	        return new UserStatus(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.cardId = source["cardId"];
	        this.userName = source["userName"];
	        this.roleName = source["roleName"];
	        this.studentNo = source["studentNo"];
	        this.currentStatus = source["currentStatus"];
	        this.lastEventTime = this.convertValues(source["lastEventTime"], null);
	        this.stayDuration = source["stayDuration"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}

}

export namespace service {
	
	export class SwipeResponse {
	    success: boolean;
	    errorMessage?: string;
	    cardId: string;
	    userName: string;
	    roleName: string;
	    roleCode: number;
	    studentNo: string;
	    eventType: string;
	    timestamp: string;
	    durationText: string;
	    soundType: string;
	    isDebounced: boolean;
	
	    static createFrom(source: any = {}) {
	        return new SwipeResponse(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.success = source["success"];
	        this.errorMessage = source["errorMessage"];
	        this.cardId = source["cardId"];
	        this.userName = source["userName"];
	        this.roleName = source["roleName"];
	        this.roleCode = source["roleCode"];
	        this.studentNo = source["studentNo"];
	        this.eventType = source["eventType"];
	        this.timestamp = source["timestamp"];
	        this.durationText = source["durationText"];
	        this.soundType = source["soundType"];
	        this.isDebounced = source["isDebounced"];
	    }
	}

}

export namespace updater {
	
	export class ReleaseInfo {
	    version: string;
	    currentVersion: string;
	    hasUpdate: boolean;
	    releaseUrl: string;
	    releaseName: string;
	    publishedAt: string;
	    assetUrl?: string;
	    assetName?: string;
	
	    static createFrom(source: any = {}) {
	        return new ReleaseInfo(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.version = source["version"];
	        this.currentVersion = source["currentVersion"];
	        this.hasUpdate = source["hasUpdate"];
	        this.releaseUrl = source["releaseUrl"];
	        this.releaseName = source["releaseName"];
	        this.publishedAt = source["publishedAt"];
	        this.assetUrl = source["assetUrl"];
	        this.assetName = source["assetName"];
	    }
	}

}

