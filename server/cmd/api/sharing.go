package main

import (
	"net/http"
	"strings"
	"time"
)

func (h *Handler) sharingRoutes(w http.ResponseWriter, r *http.Request) {
	u, ok := h.user(w, r)
	if !ok {
		return
	}
	p := strings.Split(strings.Trim(strings.TrimPrefix(r.URL.Path, "/api/v1/"), "/"), "/")
	if len(p) == 2 && p[0] == "sharing" && p[1] == "join" && r.Method == http.MethodPost {
		var in struct {
			Code string `json:"code"`
		}
		if !h.decode(w, r, &in) {
			return
		}
		cid, e := h.db.JoinCourse(r.Context(), u.ID, strings.TrimSpace(in.Code))
		if e != nil {
			h.handleError(w, e)
			return
		}
		h.json(w, 201, map[string]any{"data": map[string]any{"courseId": cid}})
		return
	}
	if len(p) >= 3 && p[0] == "courses" {
		cid := p[1]
		switch p[2] {
		case "invitations":
			if len(p) == 3 && r.Method == http.MethodPost {
				var in struct {
					Role string `json:"role"`
					Days int    `json:"days"`
				}
				if !h.decode(w, r, &in) {
					return
				}
				x, e := h.db.CreateInvitation(r.Context(), u.ID, cid, in.Role, in.Days)
				if e != nil {
					h.handleError(w, e)
					return
				}
				h.json(w, 201, map[string]any{"data": map[string]any{"invitation": x}})
				return
			}
			if len(p) == 4 && r.Method == http.MethodDelete {
				if e := h.db.RevokeInvitation(r.Context(), u.ID, p[3]); e != nil {
					h.handleError(w, e)
					return
				}
				w.WriteHeader(204)
				return
			}
		case "members":
			if r.Method == http.MethodGet {
				m, e := h.db.ListMembers(r.Context(), u.ID, cid)
				if e != nil {
					h.handleError(w, e)
					return
				}
				h.json(w, 200, map[string]any{"data": map[string]any{"members": m}})
				return
			}
			if len(p) == 4 && r.Method == http.MethodPatch {
				var in struct {
					Role string `json:"role"`
				}
				if !h.decode(w, r, &in) {
					return
				}
				if e := h.db.ChangeMember(r.Context(), u.ID, cid, p[3], in.Role); e != nil {
					h.handleError(w, e)
					return
				}
				w.WriteHeader(204)
				return
			}
			if len(p) == 4 && r.Method == http.MethodDelete {
				if e := h.db.RemoveMember(r.Context(), u.ID, cid, p[3]); e != nil {
					h.handleError(w, e)
					return
				}
				w.WriteHeader(204)
				return
			}
		case "leave":
			if r.Method == http.MethodPost {
				if e := h.db.LeaveCourse(r.Context(), u.ID, cid); e != nil {
					h.handleError(w, e)
					return
				}
				w.WriteHeader(204)
				return
			}
		case "shared-materials":
			if r.Method == http.MethodGet {
				m, e := h.db.ListSharedMaterials(r.Context(), u.ID, cid)
				if e != nil {
					h.handleError(w, e)
					return
				}
				h.json(w, 200, map[string]any{"data": map[string]any{"materials": m}})
				return
			}
			if r.Method == http.MethodPost {
				var in struct {
					Title      string `json:"title"`
					StorageKey string `json:"storageKey"`
					MimeType   string `json:"mimeType"`
				}
				if !h.decode(w, r, &in) {
					return
				}
				m, e := h.db.CreateSharedMaterial(r.Context(), u.ID, cid, in.Title, in.StorageKey, in.MimeType)
				if e != nil {
					h.handleError(w, e)
					return
				}
				h.json(w, 201, map[string]any{"data": map[string]any{"material": m}})
				return
			}
		case "discussion":
			if r.Method == http.MethodGet {
				d, e := h.db.ListDiscussion(r.Context(), u.ID, cid)
				if e != nil {
					h.handleError(w, e)
					return
				}
				h.json(w, 200, map[string]any{"data": map[string]any{"posts": d}})
				return
			}
			if r.Method == http.MethodPost {
				var in struct {
					Body string `json:"body"`
				}
				if !h.decode(w, r, &in) {
					return
				}
				if strings.TrimSpace(in.Body) == "" {
					h.error(w, 400, "BODY_REQUIRED")
					return
				}
				if e := h.db.CreateDiscussion(r.Context(), u.ID, cid, in.Body); e != nil {
					h.handleError(w, e)
					return
				}
				w.WriteHeader(201)
				return
			}
		case "group-sessions":
			if r.Method == http.MethodGet {
				x, e := h.db.ListGroupSessions(r.Context(), u.ID, cid)
				if e != nil {
					h.handleError(w, e)
					return
				}
				h.json(w, 200, map[string]any{"data": map[string]any{"sessions": x}})
				return
			}
			if r.Method == http.MethodPost {
				var in struct {
					Title           string    `json:"title"`
					StartsAt        time.Time `json:"startsAt"`
					DurationMinutes int       `json:"durationMinutes"`
				}
				if !h.decode(w, r, &in) {
					return
				}
				x, e := h.db.CreateGroupSession(r.Context(), u.ID, cid, in.Title, in.StartsAt, in.DurationMinutes)
				if e != nil {
					h.handleError(w, e)
					return
				}
				h.json(w, 201, map[string]any{"data": map[string]any{"session": x}})
				return
			}
		case "leaderboard":
			if r.Method == http.MethodGet {
				x, e := h.db.Leaderboard(r.Context(), u.ID, cid)
				if e != nil {
					h.handleError(w, e)
					return
				}
				h.json(w, 200, map[string]any{"data": map[string]any{"entries": x, "optInRequired": true}})
				return
			}
		case "leaderboard-score":
			if r.Method == http.MethodPost {
				var in struct {
					SessionID string  `json:"sessionId"`
					Score     float64 `json:"score"`
				}
				if !h.decode(w, r, &in) {
					return
				}
				if e := h.db.RecordLeaderboard(r.Context(), u.ID, cid, in.SessionID, in.Score); e != nil {
					h.handleError(w, e)
					return
				}
				w.WriteHeader(204)
				return
			}
		}
	}
	h.error(w, 404, "NOT_FOUND")
}
