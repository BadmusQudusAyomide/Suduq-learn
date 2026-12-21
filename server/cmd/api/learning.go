package main

import (
	"examprep/server/internal/store"
	"net/http"
	"strconv"
	"strings"
	"time"
)

func (h *Handler) learningRoutes(w http.ResponseWriter, r *http.Request) {
	u, ok := h.user(w, r)
	if !ok {
		return
	}
	p := strings.Split(strings.Trim(strings.TrimPrefix(r.URL.Path, "/api/v1/"), "/"), "/")
	if len(p) == 2 && p[0] == "learning" && p[1] == "overview" && r.Method == http.MethodGet {
		today := time.Now()
		tasks, e := h.db.ListStudyTasks(r.Context(), u.ID, today.AddDate(0, 0, -30), today.AddDate(0, 0, 14))
		if e != nil {
			h.handleError(w, e)
			return
		}
		h.json(w, 200, map[string]any{"data": map[string]any{"tasks": tasks, "generatedAt": today}})
		return
	}
	if len(p) >= 3 && p[0] == "courses" {
		cid := p[1]
		switch p[2] {
		case "flashcard-reviews":
			if r.Method == http.MethodPost {
				var in struct {
					TopicID *string `json:"topicId"`
					Known   bool    `json:"known"`
				}
				if !h.decode(w, r, &in) {
					return
				}
				if e := h.db.RecordLearningEvent(r.Context(), u.ID, cid, store.LearningEventInput{TopicID: in.TopicID, EventType: "flashcard_review", Correct: &in.Known, Difficulty: "medium"}); e != nil {
					h.handleError(w, e)
					return
				}
				if e := h.db.RecalculateMastery(r.Context(), u.ID, cid); e != nil {
					h.handleError(w, e)
					return
				}
				w.WriteHeader(204)
				return
			}
		case "mastery":
			if r.Method == http.MethodGet {
				m, e := h.db.ListMastery(r.Context(), u.ID, cid)
				if e != nil {
					h.handleError(w, e)
					return
				}
				h.json(w, 200, map[string]any{"data": map[string]any{"mastery": m, "formula": "35% accuracy + 15% difficulty + 20% recall + 20% recency + 10% consistency"}})
				return
			}
		case "learning-events":
			if r.Method == http.MethodPost {
				var in store.LearningEventInput
				if !h.decode(w, r, &in) {
					return
				}
				if e := h.db.RecordLearningEvent(r.Context(), u.ID, cid, in); e != nil {
					h.handleError(w, e)
					return
				}
				if e := h.db.RecalculateMastery(r.Context(), u.ID, cid); e != nil {
					h.handleError(w, e)
					return
				}
				w.WriteHeader(204)
				return
			}
		case "study-plan":
			if len(p) == 3 && r.Method == http.MethodGet {
				from := time.Now()
				tasks, e := h.db.ListStudyTasks(r.Context(), u.ID, from, from.AddDate(0, 0, 14))
				if e != nil {
					h.handleError(w, e)
					return
				}
				h.json(w, 200, map[string]any{"data": map[string]any{"tasks": tasks}})
				return
			}
			if len(p) == 4 && p[3] == "generate" && r.Method == http.MethodPost {
				var in struct {
					Days         int `json:"days"`
					DailyMinutes int `json:"dailyMinutes"`
				}
				_ = h.decode(w, r, &in)
				if in.Days == 0 {
					in.Days = 7
				}
				if in.DailyMinutes == 0 {
					in.DailyMinutes = 60
				}
				tasks, e := h.db.GenerateStudyPlan(r.Context(), u.ID, in.Days, in.DailyMinutes)
				if e != nil {
					h.handleError(w, e)
					return
				}
				h.json(w, 201, map[string]any{"data": map[string]any{"tasks": tasks}})
				return
			}
		case "study-time":
			if r.Method == http.MethodPost {
				var in struct {
					StartedAt time.Time `json:"startedAt"`
					EndedAt   time.Time `json:"endedAt"`
				}
				if !h.decode(w, r, &in) {
					return
				}
				if in.EndedAt.Before(in.StartedAt) {
					h.error(w, 400, "INVALID_TIME_RANGE")
					return
				}
				if e := h.db.RecordLearningEvent(r.Context(), u.ID, cid, store.LearningEventInput{EventType: "study_session", Score: floatPtr(float64(in.EndedAt.Sub(in.StartedAt).Minutes())), Metadata: map[string]any{"startedAt": in.StartedAt, "endedAt": in.EndedAt}}); e != nil {
					h.handleError(w, e)
					return
				}
				w.WriteHeader(204)
				return
			}
		}
	}
	if len(p) == 2 && p[0] == "study-tasks" && (r.Method == http.MethodPatch || r.Method == http.MethodPost) {
		var in struct {
			Status string `json:"status"`
		}
		if !h.decode(w, r, &in) {
			return
		}
		if e := h.db.CompleteStudyTask(r.Context(), u.ID, p[1], in.Status); e != nil {
			h.handleError(w, e)
			return
		}
		w.WriteHeader(204)
		return
	}
	h.error(w, 404, "NOT_FOUND")
}
func floatPtr(v float64) *float64 { return &v }

var _ = strconv.Itoa
