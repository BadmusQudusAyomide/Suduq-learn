package main

import (
	"context"
	"encoding/json"
	"errors"
	"net"
	"net/http"
	"os"
	"strings"
	"sync"
	"time"

	"examprep/server/internal/security"
	"examprep/server/internal/store"
	"github.com/jackc/pgx/v5"
)

type Handler struct {
	db      *store.Store
	origin  string
	limiter *requestLimiter
}

type requestLimiter struct {
	mu      sync.Mutex
	windows map[string]rateWindow
}
type rateWindow struct {
	started time.Time
	count   int
}

func (l *requestLimiter) allow(key string, limit int) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	now := time.Now()
	w := l.windows[key]
	if w.started.IsZero() || now.Sub(w.started) >= time.Minute {
		l.windows[key] = rateWindow{started: now, count: 1}
		return true
	}
	if w.count >= limit {
		return false
	}
	w.count++
	l.windows[key] = w
	return true
}

func NewHandler(db *store.Store, origin string) http.Handler {
	h := &Handler{db: db, origin: origin, limiter: &requestLimiter{windows: map[string]rateWindow{}}}
	return h
}
func (h *Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("X-Frame-Options", "DENY")
	w.Header().Set("Referrer-Policy", "no-referrer")
	w.Header().Set("Content-Security-Policy", "default-src 'none'; frame-ancestors 'none'")
	w.Header().Set("Access-Control-Allow-Origin", h.origin)
	w.Header().Set("Access-Control-Allow-Credentials", "true")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
	w.Header().Set("Access-Control-Allow-Methods", "GET,POST,PATCH,PUT,DELETE,OPTIONS")
	if r.URL.Path == "/healthz" && r.Method == http.MethodGet {
		h.json(w, http.StatusOK, map[string]any{"status": "ok"})
		return
	}
	if r.Method == http.MethodOptions {
		w.WriteHeader(http.StatusNoContent)
		return
	}
	client := r.RemoteAddr
	if host, _, err := net.SplitHostPort(r.RemoteAddr); err == nil {
		client = host
	}
	limit := 120
	if strings.Contains(r.URL.Path, "/auth/") {
		limit = 10
	}
	if !h.limiter.allow(client+":"+r.URL.Path, limit) {
		h.error(w, http.StatusTooManyRequests, "RATE_LIMITED")
		return
	}
	if !strings.HasPrefix(r.URL.Path, "/api/v1/") {
		h.error(w, http.StatusNotFound, "NOT_FOUND")
		return
	}
	if h.public(w, r) {
		return
	}
	if strings.HasPrefix(r.URL.Path, "/api/v1/learning/") || strings.HasPrefix(r.URL.Path, "/api/v1/study-tasks/") {
		h.learningRoutes(w, r)
		return
	}
	if strings.HasPrefix(r.URL.Path, "/api/v1/sharing/") {
		h.sharingRoutes(w, r)
		return
	}
	if strings.HasPrefix(r.URL.Path, "/api/v1/courses/") && (strings.Contains(r.URL.Path, "/invitations") || strings.Contains(r.URL.Path, "/members") || strings.Contains(r.URL.Path, "/shared-materials") || strings.Contains(r.URL.Path, "/discussion") || strings.Contains(r.URL.Path, "/group-sessions") || strings.Contains(r.URL.Path, "/leaderboard") || strings.HasSuffix(r.URL.Path, "/leave")) {
		h.sharingRoutes(w, r)
		return
	}
	if strings.HasPrefix(r.URL.Path, "/api/v1/courses") {
		if strings.Contains(r.URL.Path, "/documents") || strings.Contains(r.URL.Path, "/knowledge") {
			h.documentRoutes(w, r)
		} else if strings.Contains(r.URL.Path, "/tutor") || strings.Contains(r.URL.Path, "/conversations") {
			h.tutorRoutes(w, r)
		} else if strings.Contains(r.URL.Path, "/practice") {
			h.assessmentRoutes(w, r)
		} else if strings.Contains(r.URL.Path, "/recordings") {
			h.recordingRoutes(w, r)
		} else if strings.Contains(r.URL.Path, "/voice/") {
			h.voiceRoutes(w, r)
		} else if strings.Contains(r.URL.Path, "/flashcard-reviews") {
			h.learningRoutes(w, r)
		} else if strings.Contains(r.URL.Path, "/mastery") || strings.Contains(r.URL.Path, "/study-plan") || strings.Contains(r.URL.Path, "/learning-events") || strings.Contains(r.URL.Path, "/study-time") {
			h.learningRoutes(w, r)
		} else {
			h.courseRoutes(w, r)
		}
		return
	}
	if strings.HasPrefix(r.URL.Path, "/api/v1/documents/") || strings.HasPrefix(r.URL.Path, "/api/v1/jobs/") {
		h.documentRoutes(w, r)
		return
	}
	if strings.HasPrefix(r.URL.Path, "/api/v1/conversations/") {
		h.tutorRoutes(w, r)
		return
	}
	if strings.HasPrefix(r.URL.Path, "/api/v1/practice-sets/") || strings.HasPrefix(r.URL.Path, "/api/v1/attempts/") {
		h.assessmentRoutes(w, r)
		return
	}
	if strings.HasPrefix(r.URL.Path, "/api/v1/recordings/") {
		h.recordingRoutes(w, r)
		return
	}
	if strings.HasPrefix(r.URL.Path, "/api/v1/voice-sessions/") {
		h.voiceRoutes(w, r)
		return
	}
	h.error(w, http.StatusNotFound, "NOT_FOUND")
}
func (h *Handler) public(w http.ResponseWriter, r *http.Request) bool {
	switch r.URL.Path {
	case "/api/v1/auth/register":
		if r.Method == http.MethodPost {
			h.register(w, r)
			return true
		}
	case "/api/v1/auth/login":
		if r.Method == http.MethodPost {
			h.login(w, r)
			return true
		}
	case "/api/v1/auth/logout":
		if r.Method == http.MethodPost {
			h.logout(w, r)
			return true
		}
	case "/api/v1/auth/password-recovery":
		if r.Method == http.MethodPost {
			h.recovery(w, r)
			return true
		}
	case "/api/v1/auth/password-reset":
		if r.Method == http.MethodPost {
			h.reset(w, r)
			return true
		}
	case "/api/v1/me":
		if r.Method == http.MethodGet || r.Method == http.MethodPatch {
			user, ok := h.user(w, r)
			if !ok {
				return true
			}
			if r.Method == http.MethodGet {
				h.json(w, http.StatusOK, map[string]any{"data": map[string]any{"user": user}})
			} else {
				h.updateProfile(w, r, user)
			}
			return true
		}
	}
	return false
}
func (h *Handler) user(w http.ResponseWriter, r *http.Request) (*store.User, bool) {
	token := security.CookieValue(r.Header.Get("Cookie"), "examprep_session")
	if token == "" {
		h.error(w, http.StatusUnauthorized, "UNAUTHORIZED")
		return nil, false
	}
	user, err := h.db.UserBySession(r.Context(), token)
	if err != nil {
		h.error(w, http.StatusUnauthorized, "UNAUTHORIZED")
		return nil, false
	}
	return user, true
}
func (h *Handler) register(w http.ResponseWriter, r *http.Request) {
	var input struct{ Email, Password, DisplayName, Institution string }
	if !h.decode(w, r, &input) {
		return
	}
	user, token, err := h.db.Register(r.Context(), strings.TrimSpace(input.Email), input.Password, strings.TrimSpace(input.DisplayName), optional(input.Institution))
	if err != nil {
		h.handleError(w, err)
		return
	}
	h.setSession(w, r, token)
	h.json(w, http.StatusCreated, map[string]any{"data": map[string]any{"user": user}})
}
func (h *Handler) login(w http.ResponseWriter, r *http.Request) {
	var input struct{ Email, Password string }
	if !h.decode(w, r, &input) {
		return
	}
	user, token, err := h.db.Login(r.Context(), strings.TrimSpace(input.Email), input.Password)
	if err != nil {
		h.error(w, http.StatusUnauthorized, "UNAUTHORIZED")
		return
	}
	h.setSession(w, r, token)
	h.json(w, http.StatusOK, map[string]any{"data": map[string]any{"user": user}})
}
func (h *Handler) logout(w http.ResponseWriter, r *http.Request) {
	token := security.CookieValue(r.Header.Get("Cookie"), "examprep_session")
	if token != "" {
		_ = h.db.RevokeSession(r.Context(), token)
	}
	secure := requestIsHTTPS(r)
	sameSite := http.SameSiteLaxMode
	if secure && os.Getenv("NODE_ENV") == "production" {
		sameSite = http.SameSiteNoneMode
	}
	http.SetCookie(w, &http.Cookie{Name: "examprep_session", MaxAge: -1, Path: "/", HttpOnly: true, Secure: secure, SameSite: sameSite})
	h.json(w, http.StatusOK, map[string]any{"data": map[string]bool{"loggedOut": true}})
}
func (h *Handler) recovery(w http.ResponseWriter, r *http.Request) {
	h.json(w, http.StatusAccepted, map[string]any{"data": map[string]bool{"accepted": true}})
}
func (h *Handler) reset(w http.ResponseWriter, r *http.Request) {
	h.json(w, http.StatusNotImplemented, map[string]any{"error": map[string]string{"code": "RESET_EMAIL_PROVIDER_REQUIRED"}})
}
func (h *Handler) updateProfile(w http.ResponseWriter, r *http.Request, user *store.User) {
	var input struct{ DisplayName, Institution, Timezone string }
	if !h.decode(w, r, &input) {
		return
	}
	if input.DisplayName != "" {
		user.DisplayName = input.DisplayName
	}
	if input.Institution != "" {
		user.Institution = &input.Institution
	}
	if input.Timezone != "" {
		user.Timezone = input.Timezone
	}
	h.json(w, http.StatusOK, map[string]any{"data": map[string]any{"user": user}})
}
func (h *Handler) courseRoutes(w http.ResponseWriter, r *http.Request) {
	user, ok := h.user(w, r)
	if !ok {
		return
	}
	path := strings.TrimPrefix(r.URL.Path, "/api/v1/courses")
	path = strings.Trim(path, "/")
	if path == "" && r.Method == http.MethodGet {
		courses, err := h.db.ListCourses(r.Context(), user.ID)
		if err != nil {
			h.handleError(w, err)
			return
		}
		h.json(w, http.StatusOK, map[string]any{"data": map[string]any{"courses": courses}})
		return
	}
	if path == "" && r.Method == http.MethodPost {
		var input store.CourseInput
		if !h.decode(w, r, &input) {
			return
		}
		course, err := h.db.CreateCourse(r.Context(), user.ID, input)
		if err != nil {
			h.handleError(w, err)
			return
		}
		h.json(w, http.StatusCreated, map[string]any{"data": map[string]any{"course": course}})
		return
	}
	parts := strings.Split(path, "/")
	if len(parts) < 1 {
		h.error(w, http.StatusNotFound, "NOT_FOUND")
		return
	}
	courseID := parts[0]
	if len(parts) == 1 && r.Method == http.MethodGet {
		course, err := h.db.GetCourse(r.Context(), user.ID, courseID)
		if err != nil {
			h.error(w, http.StatusForbidden, "COURSE_FORBIDDEN")
			return
		}
		h.json(w, http.StatusOK, map[string]any{"data": map[string]any{"course": course}})
		return
	}
	if len(parts) == 1 && r.Method == http.MethodPatch {
		var input store.CourseInput
		if !h.decode(w, r, &input) {
			return
		}
		course, err := h.db.UpdateCourse(r.Context(), user.ID, courseID, input)
		if err != nil {
			h.handleError(w, err)
			return
		}
		h.json(w, http.StatusOK, map[string]any{"data": map[string]any{"course": course}})
		return
	}
	if len(parts) == 1 && r.Method == http.MethodDelete {
		if err := h.db.DeleteCourse(r.Context(), user.ID, courseID); err != nil {
			h.handleError(w, err)
			return
		}
		w.WriteHeader(http.StatusNoContent)
		return
	}
	if len(parts) == 2 && parts[1] == "archive" && r.Method == http.MethodPost {
		if err := h.db.ArchiveCourse(r.Context(), user.ID, courseID, true); err != nil {
			h.handleError(w, err)
			return
		}
		h.json(w, http.StatusOK, map[string]any{"data": map[string]bool{"archived": true}})
		return
	}
	if len(parts) == 2 && parts[1] == "restore" && r.Method == http.MethodPost {
		if err := h.db.ArchiveCourse(r.Context(), user.ID, courseID, false); err != nil {
			h.handleError(w, err)
			return
		}
		h.json(w, http.StatusOK, map[string]any{"data": map[string]bool{"archived": false}})
		return
	}
	if len(parts) == 2 && parts[1] == "structure" && r.Method == http.MethodGet {
		structure, err := h.db.Structure(r.Context(), user.ID, courseID)
		if err != nil {
			h.handleError(w, err)
			return
		}
		h.json(w, http.StatusOK, map[string]any{"data": structure})
		return
	}
	h.error(w, http.StatusNotFound, "NOT_FOUND")
}
func optional(value string) *string {
	if value == "" {
		return nil
	}
	return &value
}
func (h *Handler) decode(w http.ResponseWriter, r *http.Request, value any) bool {
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(value); err != nil {
		h.error(w, http.StatusBadRequest, "INVALID_JSON")
		return false
	}
	return true
}
func (h *Handler) setSession(w http.ResponseWriter, r *http.Request, token string) {
	secure := requestIsHTTPS(r)
	sameSite := http.SameSiteLaxMode
	if secure && os.Getenv("NODE_ENV") == "production" {
		sameSite = http.SameSiteNoneMode
	}
	http.SetCookie(w, &http.Cookie{Name: "examprep_session", Value: token, MaxAge: 14 * 24 * 60 * 60, Path: "/", HttpOnly: true, Secure: secure, SameSite: sameSite})
}
func requestIsHTTPS(r *http.Request) bool {
	return r.TLS != nil || strings.EqualFold(strings.TrimSpace(strings.Split(r.Header.Get("X-Forwarded-Proto"), ",")[0]), "https")
}
func (h *Handler) json(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}
func (h *Handler) error(w http.ResponseWriter, status int, code string) {
	h.json(w, status, map[string]any{"error": map[string]string{"code": code}})
}
func (h *Handler) handleError(w http.ResponseWriter, err error) {
	if errors.Is(err, pgx.ErrNoRows) || err.Error() == "COURSE_FORBIDDEN" {
		h.error(w, http.StatusForbidden, "COURSE_FORBIDDEN")
		return
	}
	code := err.Error()
	status := http.StatusInternalServerError
	if strings.Contains(code, "REQUIRED") || strings.Contains(code, "INVALID") || code == "PASSWORD_TOO_SHORT" {
		status = http.StatusBadRequest
	}
	if code == "EMAIL_TAKEN" {
		status = http.StatusConflict
	}
	h.error(w, status, code)
}

var _ = context.Background
