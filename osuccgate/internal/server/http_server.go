package server

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"log"
	"net"
	"net/http"
	"osuccgate/internal/bus"
	"osuccgate/internal/db"
	"osuccgate/internal/service"
	"osuccgate/internal/updater"
	"runtime/debug"
	"strconv"
	"strings"
	"sync"
	"time"
)

type HTTPServer struct {
	mu          sync.Mutex
	server      *http.Server
	cancel      context.CancelFunc
	startedAt   time.Time
	spaHandler  http.Handler
	dbManager   *db.DBManager
	gateService *service.GateService
	busManager  *bus.ScheduleManager
	updater     *updater.Updater
	adminPin    string
	appVersion  string
	port        int
	webAssets   fs.FS
}

func NewHTTPServer(dbMgr *db.DBManager, gateSvc *service.GateService, port int, pin string, webAssets fs.FS, upd *updater.Updater, version string) *HTTPServer {
	if pin == "" {
		pin = "8202"
	}
	if port <= 0 {
		port = 8080
	}
	if version == "" {
		version = "dev"
	}
	return &HTTPServer{
		dbManager:   dbMgr,
		gateService: gateSvc,
		updater:     upd,
		adminPin:    pin,
		appVersion:  version,
		port:        port,
		webAssets:   webAssets,
	}
}

func (s *HTTPServer) SetBusManager(mgr *bus.ScheduleManager) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.busManager = mgr
}

func (s *HTTPServer) Start() {
	s.mu.Lock()
	if s.cancel != nil {
		s.mu.Unlock()
		return
	}
	ctx, cancel := context.WithCancel(context.Background())
	s.cancel = cancel
	s.startedAt = time.Now()

	if s.webAssets != nil {
		if distFS, err := fs.Sub(s.webAssets, "frontend/dist"); err == nil {
			s.spaHandler = http.FileServer(http.FS(distFS))
		}
	}

	mux := s.buildMux()
	addr := fmt.Sprintf(":%d", s.port)
	s.server = &http.Server{
		Addr:              addr,
		Handler:           s.withRecover(mux),
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      60 * time.Second,
		IdleTimeout:       60 * time.Second,
		MaxHeaderBytes:    1 << 20,
	}
	srv := s.server
	s.mu.Unlock()

	go s.serveLoop(ctx, srv, addr)
}

func (s *HTTPServer) buildMux() *http.ServeMux {
	mux := http.NewServeMux()

	handleWithCORS := func(pattern string, handler http.HandlerFunc) {
		mux.HandleFunc(pattern, func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Access-Control-Allow-Origin", "*")
			w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
			w.Header().Set("Access-Control-Allow-Headers", "Content-Type, X-Admin-PIN")
			if r.Method == http.MethodOptions {
				w.WriteHeader(http.StatusOK)
				return
			}
			handler(w, r)
		})
	}

	// APIルート
	handleWithCORS("/api/health", s.handleHealth)
	handleWithCORS("/api/bus/timetable", s.handleBusTimetable)
	handleWithCORS("/api/bus/schedule", s.handleBusSchedule)
	handleWithCORS("/api/bus/refresh", s.handleRefreshBusTimetable)
	handleWithCORS("/api/bus/schedule/refresh", s.handleRefreshBusSchedule)
	handleWithCORS("/api/auth/verify", s.handleVerifyPIN)
	handleWithCORS("/api/fiscal-years", s.handleGetFiscalYears)
	handleWithCORS("/api/stats", s.handleGetStats)
	handleWithCORS("/api/monthly-stats", s.handleGetMonthlyStats)
	handleWithCORS("/api/users", s.handleUsers)
	handleWithCORS("/api/users/find-past", s.handleFindPastUser)
	handleWithCORS("/api/users/", s.handleUserByID)
	handleWithCORS("/api/logs", s.handleLogs)
	handleWithCORS("/api/inside", s.handleInsideUsers)
	handleWithCORS("/api/force-exit", s.handleForceExit)
	handleWithCORS("/api/export/csv", s.handleExportCSV)
	handleWithCORS("/api/import/users", s.handleImportUsers)
	handleWithCORS("/api/import/logs", s.handleImportLogs)
	handleWithCORS("/api/version", s.handleGetVersion)
	handleWithCORS("/api/system/update-status", s.handleGetVersion)
	handleWithCORS("/api/system/check-update", s.handleCheckUpdate)
	handleWithCORS("/api/system/apply-update", s.handleApplyUpdate)
	handleWithCORS("/api/ledger/diagnose", s.handleDiagnoseLedger)
	handleWithCORS("/api/ledger/audit", s.handleSaveLedgerAudit)
	handleWithCORS("/api/ledger/compact/preview", s.handlePreviewCompactAdminNos)
	handleWithCORS("/api/ledger/compact/apply", s.handleApplyCompactAdminNos)
	handleWithCORS("/api/ledger/compact/undo", s.handleUndoCompactAdminNos)

	// Web管理者画面 SPA
	mux.HandleFunc("/", s.handleWebAdminSPA)
	return mux
}

func (s *HTTPServer) withRecover(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if rec := recover(); rec != nil {
				log.Printf("[HTTP Server] Panic recovered on %s %s: %v\n%s", r.Method, r.URL.Path, rec, string(debug.Stack()))
				http.Error(w, "Internal Server Error", http.StatusInternalServerError)
			}
		}()
		next.ServeHTTP(w, r)
	})
}

// serveLoop ポート競合（自動更新直後の再起動等）や一時的なエラー時に自動でリトライし、HTTPサーバの永久停止を防ぐ
func (s *HTTPServer) serveLoop(ctx context.Context, srv *http.Server, addr string) {
	backoff := 1 * time.Second
	const maxBackoff = 5 * time.Second

	for {
		if ctx.Err() != nil {
			return
		}

		lc := net.ListenConfig{KeepAlive: 30 * time.Second}
		ln, err := lc.Listen(ctx, "tcp", addr)
		if err != nil {
			if ctx.Err() != nil {
				return
			}
			log.Printf("[HTTP Server] Listen failed on %s: %v (retrying in %v)", addr, err, backoff)
			select {
			case <-ctx.Done():
				return
			case <-time.After(backoff):
			}
			if backoff < maxBackoff {
				backoff += time.Second
			}
			continue
		}

		backoff = 1 * time.Second
		log.Printf("[HTTP Server] Admin Web Server running on http://0.0.0.0:%d", s.port)

		err = srv.Serve(ln)
		if ctx.Err() != nil || errors.Is(err, http.ErrServerClosed) {
			return
		}
		if err != nil {
			log.Printf("[HTTP Server] Serve exited unexpectedly: %v (restarting in %v)", err, backoff)
			select {
			case <-ctx.Done():
				return
			case <-time.After(backoff):
			}
		}
	}
}

func (s *HTTPServer) Stop() {
	s.mu.Lock()
	cancel := s.cancel
	srv := s.server
	s.cancel = nil
	s.server = nil
	s.mu.Unlock()

	if cancel != nil {
		cancel()
	}
	if srv != nil {
		ctx, shutdownCancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer shutdownCancel()
		_ = srv.Shutdown(ctx)
	}
}

func (s *HTTPServer) handleHealth(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
		return
	}
	uptimeSec := int64(0)
	if !s.startedAt.IsZero() {
		uptimeSec = int64(time.Since(s.startedAt).Seconds())
	}
	s.jsonResponse(w, http.StatusOK, map[string]interface{}{
		"status":    "ok",
		"version":   s.appVersion,
		"uptimeSec": uptimeSec,
	})
}

func (s *HTTPServer) handleBusTimetable(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
		return
	}
	s.mu.Lock()
	mgr := s.busManager
	s.mu.Unlock()
	if mgr == nil {
		s.jsonResponse(w, http.StatusOK, bus.DefaultTimetable())
		return
	}
	s.jsonResponse(w, http.StatusOK, mgr.Timetable.GetTimetable())
}

func (s *HTTPServer) handleBusSchedule(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
		return
	}
	s.mu.Lock()
	mgr := s.busManager
	s.mu.Unlock()
	if mgr == nil {
		tt := bus.DefaultTimetable()
		s.jsonResponse(w, http.StatusOK, &bus.BusScheduleBundle{
			Timetable: tt,
			Resolved:  bus.ResolveBusSchedule(bus.NowJST(), tt, nil, nil),
		})
		return
	}
	s.jsonResponse(w, http.StatusOK, mgr.GetBundle(bus.NowJST()))
}

func (s *HTTPServer) handleRefreshBusTimetable(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
		return
	}
	if !s.checkPIN(r) {
		http.Error(w, "Unauthorized PIN", http.StatusUnauthorized)
		return
	}
	s.mu.Lock()
	mgr := s.busManager
	s.mu.Unlock()
	if mgr == nil {
		s.jsonResponse(w, http.StatusOK, bus.DefaultTimetable())
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 45*time.Second)
	defer cancel()
	bundle, err := mgr.RefreshManual(ctx)
	if err != nil {
		status := http.StatusInternalServerError
		if errors.Is(err, bus.ErrRefreshCooldown) {
			status = http.StatusTooManyRequests
		}
		http.Error(w, err.Error(), status)
		return
	}
	s.jsonResponse(w, http.StatusOK, bundle.Timetable)
}

func (s *HTTPServer) handleRefreshBusSchedule(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
		return
	}
	if !s.checkPIN(r) {
		http.Error(w, "Unauthorized PIN", http.StatusUnauthorized)
		return
	}
	s.mu.Lock()
	mgr := s.busManager
	s.mu.Unlock()
	if mgr == nil {
		tt := bus.DefaultTimetable()
		s.jsonResponse(w, http.StatusOK, &bus.BusScheduleBundle{
			Timetable: tt,
			Resolved:  bus.ResolveBusSchedule(bus.NowJST(), tt, nil, nil),
		})
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 45*time.Second)
	defer cancel()
	bundle, err := mgr.RefreshManual(ctx)
	if err != nil {
		status := http.StatusInternalServerError
		if errors.Is(err, bus.ErrRefreshCooldown) {
			status = http.StatusTooManyRequests
		}
		http.Error(w, err.Error(), status)
		return
	}
	s.jsonResponse(w, http.StatusOK, bundle)
}

func (s *HTTPServer) checkPIN(r *http.Request) bool {
	pin := r.Header.Get("X-Admin-PIN")
	if pin == "" {
		pin = r.URL.Query().Get("pin")
	}
	return pin == s.adminPin
}

func (s *HTTPServer) handleVerifyPIN(w http.ResponseWriter, r *http.Request) {
	var body struct {
		PIN string `json:"pin"`
	}
	_ = json.NewDecoder(r.Body).Decode(&body)

	valid := (body.PIN == s.adminPin)
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": valid,
	})
}

func (s *HTTPServer) handleGetFiscalYears(w http.ResponseWriter, r *http.Request) {
	if !s.checkPIN(r) {
		http.Error(w, "Unauthorized PIN", http.StatusUnauthorized)
		return
	}
	years, err := s.dbManager.GetAvailableFiscalYears()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(years)
}

func (s *HTTPServer) handleFindPastUser(w http.ResponseWriter, r *http.Request) {
	if !s.checkPIN(r) {
		http.Error(w, "Unauthorized PIN", http.StatusUnauthorized)
		return
	}
	identifier := r.URL.Query().Get("identifier")
	if identifier == "" {
		identifier = r.URL.Query().Get("cardId")
	}
	if identifier == "" {
		http.Error(w, "Identifier is required", http.StatusBadRequest)
		return
	}
	u, err := s.dbManager.FindUserInAnyFiscalYear(identifier)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(u)
}

func (s *HTTPServer) handleGetStats(w http.ResponseWriter, r *http.Request) {
	if !s.checkPIN(r) {
		http.Error(w, "Unauthorized PIN", http.StatusUnauthorized)
		return
	}
	var fy int
	if fyStr := r.URL.Query().Get("fiscalYear"); fyStr != "" {
		fy, _ = strconv.Atoi(fyStr)
	} else if yStr := r.URL.Query().Get("year"); yStr != "" {
		fy, _ = strconv.Atoi(yStr)
	}

	stats, err := s.dbManager.GetDashboardStats(fy)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(stats)
}

func (s *HTTPServer) handleGetMonthlyStats(w http.ResponseWriter, r *http.Request) {
	if !s.checkPIN(r) {
		http.Error(w, "Unauthorized PIN", http.StatusUnauthorized)
		return
	}
	var fy int
	if fyStr := r.URL.Query().Get("fiscalYear"); fyStr != "" {
		fy, _ = strconv.Atoi(fyStr)
	} else if yStr := r.URL.Query().Get("year"); yStr != "" {
		fy, _ = strconv.Atoi(yStr)
	}

	stats, err := s.dbManager.GetMonthlyStats(fy)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(stats)
}

func (s *HTTPServer) handleUsers(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		if !s.checkPIN(r) {
			http.Error(w, "Unauthorized PIN", http.StatusUnauthorized)
			return
		}
		var fy int
		if fyStr := r.URL.Query().Get("fiscalYear"); fyStr != "" {
			fy, _ = strconv.Atoi(fyStr)
		} else if yStr := r.URL.Query().Get("year"); yStr != "" {
			fy, _ = strconv.Atoi(yStr)
		}
		users, err := s.dbManager.GetAllUsers(fy)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(users)

	case http.MethodPost:
		if !s.checkPIN(r) {
			http.Error(w, "Unauthorized PIN", http.StatusUnauthorized)
			return
		}
		var u db.RegisteredUser
		if err := json.NewDecoder(r.Body).Decode(&u); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		if u.CardID == "" || u.Name == "" {
			http.Error(w, "CardID and Name are required", http.StatusBadRequest)
			return
		}
		if err := s.dbManager.UpsertUser(&u); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]bool{"success": true})

	default:
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
}

func (s *HTTPServer) handleUserByID(w http.ResponseWriter, r *http.Request) {
	cardID := strings.TrimPrefix(r.URL.Path, "/api/users/")
	if cardID == "" {
		http.Error(w, "Invalid card ID", http.StatusBadRequest)
		return
	}

	if r.Method == http.MethodDelete {
		if !s.checkPIN(r) {
			http.Error(w, "Unauthorized PIN", http.StatusUnauthorized)
			return
		}
		var fy int
		if fyStr := r.URL.Query().Get("fiscalYear"); fyStr != "" {
			fy, _ = strconv.Atoi(fyStr)
		} else if yStr := r.URL.Query().Get("year"); yStr != "" {
			fy, _ = strconv.Atoi(yStr)
		}
		if err := s.dbManager.DeleteUser(cardID, fy); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]bool{"success": true})
		return
	}

	http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
}

func (s *HTTPServer) handleLogs(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		if !s.checkPIN(r) {
			http.Error(w, "Unauthorized PIN", http.StatusUnauthorized)
			return
		}
		limit := 100
		if lStr := r.URL.Query().Get("limit"); lStr != "" {
			if l, err := strconv.Atoi(lStr); err == nil && l > 0 {
				limit = l
			}
		}
		var fy int
		if fyStr := r.URL.Query().Get("fiscalYear"); fyStr != "" {
			fy, _ = strconv.Atoi(fyStr)
		} else if yStr := r.URL.Query().Get("year"); yStr != "" {
			fy, _ = strconv.Atoi(yStr)
		}
		logs, err := s.dbManager.GetRecentLogs(limit, fy)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(logs)

	case http.MethodDelete:
		if !s.checkPIN(r) {
			http.Error(w, "Unauthorized PIN", http.StatusUnauthorized)
			return
		}
		if err := s.dbManager.ClearAllLogs(); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]bool{"success": true})

	default:
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
}

func (s *HTTPServer) handleInsideUsers(w http.ResponseWriter, r *http.Request) {
	if !s.checkPIN(r) {
		http.Error(w, "Unauthorized PIN", http.StatusUnauthorized)
		return
	}
	users, err := s.dbManager.GetCurrentInsideUsers()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(users)
}

func (s *HTTPServer) handleForceExit(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if !s.checkPIN(r) {
		http.Error(w, "Unauthorized PIN", http.StatusUnauthorized)
		return
	}
	count, err := s.gateService.ForceExitAllInside()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"count":   count,
	})
}

func (s *HTTPServer) handleExportCSV(w http.ResponseWriter, r *http.Request) {
	if !s.checkPIN(r) {
		http.Error(w, "Unauthorized PIN", http.StatusUnauthorized)
		return
	}
	yearStr := r.URL.Query().Get("year")
	year, err := strconv.Atoi(yearStr)
	if err != nil || year < 2000 {
		year = time.Now().Year()
	}

	csvBytes, err := s.gateService.GenerateFiscalYearCSV(year)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	fileName := fmt.Sprintf("access_logs_%d_fiscal_year.csv", year)
	w.Header().Set("Content-Type", "text/csv; charset=utf-8")
	w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=\"%s\"", fileName))
	w.Header().Set("Content-Length", strconv.Itoa(len(csvBytes)))
	w.Write(csvBytes)
}

func (s *HTTPServer) handleImportUsers(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if !s.checkPIN(r) {
		http.Error(w, "Unauthorized PIN", http.StatusUnauthorized)
		return
	}

	data, err := readUploadedCSV(w, r)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	imported, total, err := s.gateService.ImportUsersCSV(data)
	writeImportResponse(w, imported, total, err, "利用者")
}

func (s *HTTPServer) handleImportLogs(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if !s.checkPIN(r) {
		http.Error(w, "Unauthorized PIN", http.StatusUnauthorized)
		return
	}

	data, err := readUploadedCSV(w, r)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	imported, total, err := s.gateService.ImportLogsCSV(data)
	writeImportResponse(w, imported, total, err, "入退室ログ")
}

func readUploadedCSV(w http.ResponseWriter, r *http.Request) ([]byte, error) {
	if strings.HasPrefix(r.Header.Get("Content-Type"), "multipart/form-data") {
		file, _, err := r.FormFile("file")
		if err != nil {
			return nil, fmt.Errorf("File not provided: %w", err)
		}
		defer file.Close()
		return io.ReadAll(file)
	}
	return io.ReadAll(r.Body)
}

func writeImportResponse(w http.ResponseWriter, imported, total int, err error, label string) {
	w.Header().Set("Content-Type", "application/json")
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"success": false,
			"error":   err.Error(),
		})
		return
	}
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success":  true,
		"imported": imported,
		"total":    total,
		"message":  fmt.Sprintf("%d 件の%sを登録・更新しました", imported, label),
	})
}

func (s *HTTPServer) jsonResponse(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(data)
}

func (s *HTTPServer) handleWebAdminSPA(w http.ResponseWriter, r *http.Request) {
	if s.spaHandler != nil {
		s.spaHandler.ServeHTTP(w, r)
		return
	}
	if s.webAssets == nil {
		http.Error(w, "Admin frontend is unavailable", http.StatusInternalServerError)
		return
	}
	distFS, err := fs.Sub(s.webAssets, "frontend/dist")
	if err != nil {
		http.Error(w, "Admin frontend is unavailable", http.StatusInternalServerError)
		return
	}
	http.FileServer(http.FS(distFS)).ServeHTTP(w, r)
}

func (s *HTTPServer) handleGetVersion(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
		return
	}
	s.jsonResponse(w, http.StatusOK, map[string]string{
		"version": s.appVersion,
	})
}

func (s *HTTPServer) handleCheckUpdate(w http.ResponseWriter, r *http.Request) {
	if !s.checkPIN(r) {
		http.Error(w, "Unauthorized: Invalid PIN", http.StatusUnauthorized)
		return
	}
	if s.updater == nil {
		s.jsonResponse(w, http.StatusServiceUnavailable, map[string]string{
			"error": "Updater is not configured",
		})
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
	defer cancel()

	info, err := s.updater.CheckForUpdate(ctx)
	if err != nil {
		s.jsonResponse(w, http.StatusInternalServerError, map[string]string{
			"error": err.Error(),
		})
		return
	}
	s.jsonResponse(w, http.StatusOK, info)
}

func (s *HTTPServer) handleApplyUpdate(w http.ResponseWriter, r *http.Request) {
	if !s.checkPIN(r) {
		http.Error(w, "Unauthorized: Invalid PIN", http.StatusUnauthorized)
		return
	}
	if s.updater == nil {
		s.jsonResponse(w, http.StatusServiceUnavailable, map[string]string{
			"error": "Updater is not configured",
		})
		return
	}

	checkCtx, checkCancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer checkCancel()

	info, err := s.updater.CheckForUpdate(checkCtx)
	if err != nil {
		s.jsonResponse(w, http.StatusInternalServerError, map[string]string{
			"error": fmt.Sprintf("Failed to check release: %v", err),
		})
		return
	}
	if !info.HasUpdate || info.AssetURL == "" {
		s.jsonResponse(w, http.StatusBadRequest, map[string]string{
			"error": "No update asset available for this system",
		})
		return
	}

	s.jsonResponse(w, http.StatusOK, map[string]string{
		"message": "Update started. The application will restart automatically.",
	})

	go func() {
		time.Sleep(500 * time.Millisecond)
		updateCtx, updateCancel := context.WithTimeout(context.Background(), 3*time.Minute)
		defer updateCancel()
		if err := s.updater.ApplyUpdate(updateCtx, info); err != nil {
			log.Printf("[HTTP Server] Error applying update: %v", err)
		}
	}()
}

func (s *HTTPServer) handleDiagnoseLedger(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if !s.checkPIN(r) {
		http.Error(w, "Unauthorized PIN", http.StatusUnauthorized)
		return
	}
	fy, _ := strconv.Atoi(r.URL.Query().Get("fiscalYear"))
	maxNormalNo, _ := strconv.Atoi(r.URL.Query().Get("maxNormalNo"))
	diag, err := s.dbManager.DiagnoseLedger(fy, maxNormalNo)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	s.jsonResponse(w, http.StatusOK, diag)
}

func (s *HTTPServer) handleSaveLedgerAudit(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if !s.checkPIN(r) {
		http.Error(w, "Unauthorized PIN", http.StatusUnauthorized)
		return
	}
	var req db.LedgerAuditRecord
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	saved, err := s.dbManager.SaveLedgerAudit(&req)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	s.jsonResponse(w, http.StatusOK, saved)
}

func (s *HTTPServer) handlePreviewCompactAdminNos(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if !s.checkPIN(r) {
		http.Error(w, "Unauthorized PIN", http.StatusUnauthorized)
		return
	}
	fy, _ := strconv.Atoi(r.URL.Query().Get("fiscalYear"))
	startNo, _ := strconv.Atoi(r.URL.Query().Get("startNo"))
	maxBound, _ := strconv.Atoi(r.URL.Query().Get("maxBound"))
	preview, err := s.dbManager.PreviewCompactAdminNos(fy, startNo, maxBound)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	s.jsonResponse(w, http.StatusOK, preview)
}

func (s *HTTPServer) handleApplyCompactAdminNos(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if !s.checkPIN(r) {
		http.Error(w, "Unauthorized PIN", http.StatusUnauthorized)
		return
	}
	var body struct {
		FiscalYear int `json:"fiscalYear"`
		StartNo    int `json:"startNo"`
		MaxBound   int `json:"maxBound"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	res, err := s.dbManager.ApplyCompactAdminNos(body.FiscalYear, body.StartNo, body.MaxBound)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	s.jsonResponse(w, http.StatusOK, res)
}

func (s *HTTPServer) handleUndoCompactAdminNos(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if !s.checkPIN(r) {
		http.Error(w, "Unauthorized PIN", http.StatusUnauthorized)
		return
	}
	var body struct {
		FiscalYear int `json:"fiscalYear"`
	}
	_ = json.NewDecoder(r.Body).Decode(&body)
	res, err := s.dbManager.UndoLastCompactAdminNos(body.FiscalYear)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	s.jsonResponse(w, http.StatusOK, res)
}
