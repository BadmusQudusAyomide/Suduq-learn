package store

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
)

func (s *Store) RecordAIUsage(ctx context.Context, uid, cid, feature, model string, inputTokens, outputTokens int) error {
	_, err := s.Pool.Exec(ctx, `INSERT INTO ai_usage(owner_user_id,course_id,feature,model,input_tokens,output_tokens) VALUES($1,$2,$3,$4,$5,$6)`, uid, cid, feature, model, inputTokens, outputTokens)
	return err
}

type TutorConversation struct {
	ID        string    `json:"id"`
	CourseID  string    `json:"courseId"`
	Title     string    `json:"title"`
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}
type TutorMessage struct {
	ID              string          `json:"id"`
	ConversationID  string          `json:"conversationId"`
	Role            string          `json:"role"`
	Content         string          `json:"content"`
	ExplanationMode string          `json:"explanationMode,omitempty"`
	Citations       json.RawMessage `json:"citations"`
	Model           string          `json:"model,omitempty"`
	CreatedAt       time.Time       `json:"createdAt"`
}

func (s *Store) CreateConversation(ctx context.Context, userID, courseID, title string) (*TutorConversation, error) {
	if _, err := s.GetCourse(ctx, userID, courseID); err != nil {
		return nil, fmt.Errorf("COURSE_FORBIDDEN")
	}
	var c TutorConversation
	err := s.WithUser(ctx, userID, func(tx pgx.Tx) error {
		return tx.QueryRow(ctx, `INSERT INTO tutor_conversations(owner_user_id,course_id,title) VALUES($1,$2,$3) RETURNING id,course_id,title,created_at,updated_at`, userID, courseID, title).Scan(&c.ID, &c.CourseID, &c.Title, &c.CreatedAt, &c.UpdatedAt)
	})
	return &c, err
}
func (s *Store) ListConversations(ctx context.Context, userID, courseID string) ([]TutorConversation, error) {
	if _, err := s.GetCourse(ctx, userID, courseID); err != nil {
		return nil, fmt.Errorf("COURSE_FORBIDDEN")
	}
	rows, err := s.Pool.Query(ctx, `SELECT id,course_id,title,created_at,updated_at FROM tutor_conversations WHERE owner_user_id=$1 AND course_id=$2 AND deleted_at IS NULL ORDER BY updated_at DESC`, userID, courseID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []TutorConversation{}
	for rows.Next() {
		var c TutorConversation
		if err := rows.Scan(&c.ID, &c.CourseID, &c.Title, &c.CreatedAt, &c.UpdatedAt); err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}
func (s *Store) Conversation(ctx context.Context, userID, conversationID string) (*TutorConversation, error) {
	var c TutorConversation
	err := s.Pool.QueryRow(ctx, `SELECT id,course_id,title,created_at,updated_at FROM tutor_conversations WHERE id=$1 AND owner_user_id=$2 AND deleted_at IS NULL`, conversationID, userID).Scan(&c.ID, &c.CourseID, &c.Title, &c.CreatedAt, &c.UpdatedAt)
	return &c, err
}
func (s *Store) RenameConversation(ctx context.Context, userID, id, title string) error {
	_, err := s.Pool.Exec(ctx, `UPDATE tutor_conversations SET title=$1,updated_at=now() WHERE id=$2 AND owner_user_id=$3 AND deleted_at IS NULL`, title, id, userID)
	return err
}
func (s *Store) DeleteConversation(ctx context.Context, userID, id string) error {
	_, err := s.Pool.Exec(ctx, `UPDATE tutor_conversations SET deleted_at=now(),updated_at=now() WHERE id=$1 AND owner_user_id=$2 AND deleted_at IS NULL`, id, userID)
	return err
}
func (s *Store) Messages(ctx context.Context, userID, conversationID string) ([]TutorMessage, error) {
	rows, err := s.Pool.Query(ctx, `SELECT id,conversation_id,role,content,COALESCE(explanation_mode,''),citations,COALESCE(model,''),created_at FROM tutor_messages WHERE conversation_id=$1 AND owner_user_id=$2 ORDER BY created_at`, conversationID, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []TutorMessage{}
	for rows.Next() {
		var m TutorMessage
		if err := rows.Scan(&m.ID, &m.ConversationID, &m.Role, &m.Content, &m.ExplanationMode, &m.Citations, &m.Model, &m.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, m)
	}
	return out, rows.Err()
}
func (s *Store) AddMessage(ctx context.Context, userID, conversationID, courseID, role, content, mode, model string, citations any) (*TutorMessage, error) {
	raw, _ := json.Marshal(citations)
	var m TutorMessage
	err := s.WithUser(ctx, userID, func(tx pgx.Tx) error {
		return tx.QueryRow(ctx, `INSERT INTO tutor_messages(conversation_id,owner_user_id,course_id,role,content,explanation_mode,model,citations) VALUES($1,$2,$3,$4,$5,$6,$7,$8) RETURNING id,conversation_id,role,content,COALESCE(explanation_mode,''),citations,COALESCE(model,''),created_at`, conversationID, userID, courseID, role, content, mode, model, raw).Scan(&m.ID, &m.ConversationID, &m.Role, &m.Content, &m.ExplanationMode, &m.Citations, &m.Model, &m.CreatedAt)
	})
	if err == nil {
		_, _ = s.Pool.Exec(ctx, `UPDATE tutor_conversations SET updated_at=now() WHERE id=$1 AND owner_user_id=$2`, conversationID, userID)
		if role == "assistant" { _ = s.RecordAIUsage(ctx, userID, courseID, "tutor", model, 0, 0) }
	}
	return &m, err
}
