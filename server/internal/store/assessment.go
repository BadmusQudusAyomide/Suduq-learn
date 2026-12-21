package store

import (
	"context"
	"encoding/json"
	"fmt"
	"github.com/jackc/pgx/v5"
	"time"
)

type PracticeSet struct {
	ID            string    `json:"id"`
	CourseID      string    `json:"courseId"`
	Title         string    `json:"title"`
	Difficulty    string    `json:"difficulty"`
	QuestionCount int       `json:"questionCount"`
	CreatedAt     time.Time `json:"createdAt"`
}
type PracticeQuestion struct {
	ID        string          `json:"id"`
	Position  int             `json:"position"`
	Type      string          `json:"type"`
	Prompt    string          `json:"prompt"`
	Options   json.RawMessage `json:"options"`
	AnswerKey json.RawMessage `json:"answerKey,omitempty"`
	Rubric    json.RawMessage `json:"rubric,omitempty"`
	Marks     int             `json:"marks"`
	Topic     string          `json:"topic,omitempty"`
	Citations json.RawMessage `json:"citations"`
}
type Attempt struct {
	ID              string     `json:"id"`
	SetID           string     `json:"setId"`
	Status          string     `json:"status"`
	DurationSeconds int        `json:"durationSeconds"`
	StartedAt       time.Time  `json:"startedAt"`
	SubmittedAt     *time.Time `json:"submittedAt"`
	Score           *float64   `json:"score"`
	TotalMarks      int        `json:"totalMarks"`
}

func (s *Store) CreatePracticeSet(ctx context.Context, uid, cid, title, difficulty string, count int, questions []PracticeQuestion) (*PracticeSet, error) {
	if _, e := s.GetCourse(ctx, uid, cid); e != nil {
		return nil, fmt.Errorf("COURSE_FORBIDDEN")
	}
	var out PracticeSet
	e := s.WithUser(ctx, uid, func(tx pgx.Tx) error {
		if e := tx.QueryRow(ctx, `INSERT INTO practice_sets(owner_user_id,course_id,title,difficulty,question_count) VALUES($1,$2,$3,$4,$5) RETURNING id,course_id,title,difficulty,question_count,created_at`, uid, cid, title, difficulty, count).Scan(&out.ID, &out.CourseID, &out.Title, &out.Difficulty, &out.QuestionCount, &out.CreatedAt); e != nil {
			return e
		}
		for i, q := range questions {
			_, e := tx.Exec(ctx, `INSERT INTO practice_questions(set_id,owner_user_id,course_id,position,question_type,prompt,options,answer_key,rubric,marks,topic,citations) VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12)`, out.ID, uid, cid, i+1, q.Type, q.Prompt, q.Options, q.AnswerKey, q.Rubric, q.Marks, q.Topic, q.Citations)
			if e != nil {
				return e
			}
		}
		return nil
	})
	return &out, e
}
func (s *Store) Questions(ctx context.Context, uid, setID string) ([]PracticeQuestion, error) {
	rows, e := s.Pool.Query(ctx, `SELECT id,position,question_type,prompt,options,answer_key,rubric,marks,COALESCE(topic,''),citations FROM practice_questions WHERE owner_user_id=$1 AND set_id=$2 ORDER BY position`, uid, setID)
	if e != nil {
		return nil, e
	}
	defer rows.Close()
	out := []PracticeQuestion{}
	for rows.Next() {
		var q PracticeQuestion
		if e := rows.Scan(&q.ID, &q.Position, &q.Type, &q.Prompt, &q.Options, &q.AnswerKey, &q.Rubric, &q.Marks, &q.Topic, &q.Citations); e != nil {
			return nil, e
		}
		out = append(out, q)
	}
	return out, rows.Err()
}
func (s *Store) StartAttempt(ctx context.Context, uid, cid, setID string) (*Attempt, error) {
	var a Attempt
	e := s.WithUser(ctx, uid, func(tx pgx.Tx) error {
		return tx.QueryRow(ctx, `INSERT INTO assessment_attempts(owner_user_id,course_id,set_id,total_marks) SELECT $1,$2,$3,COALESCE(sum(marks),0) FROM practice_questions WHERE set_id=$3 RETURNING id,set_id,status,duration_seconds,started_at,submitted_at,score,total_marks`, uid, cid, setID).Scan(&a.ID, &a.SetID, &a.Status, &a.DurationSeconds, &a.StartedAt, &a.SubmittedAt, &a.Score, &a.TotalMarks)
	})
	return &a, e
}
func (s *Store) Attempt(ctx context.Context, uid, id string) (*Attempt, error) {
	var a Attempt
	e := s.Pool.QueryRow(ctx, `SELECT id,set_id,status,duration_seconds,started_at,submitted_at,score,total_marks FROM assessment_attempts WHERE id=$1 AND owner_user_id=$2`, id, uid).Scan(&a.ID, &a.SetID, &a.Status, &a.DurationSeconds, &a.StartedAt, &a.SubmittedAt, &a.Score, &a.TotalMarks)
	return &a, e
}
func (s *Store) SaveAnswer(ctx context.Context, uid, attemptID, questionID, answer string) error {
	_, e := s.Pool.Exec(ctx, `INSERT INTO assessment_answers(attempt_id,question_id,owner_user_id,answer) SELECT $1,$2,$3,$4 WHERE EXISTS(SELECT 1 FROM assessment_attempts WHERE id=$1 AND owner_user_id=$3 AND status='active') ON CONFLICT(attempt_id,question_id) DO UPDATE SET answer=EXCLUDED.answer`, attemptID, questionID, uid, answer)
	return e
}
func (s *Store) Answers(ctx context.Context, uid, attemptID string) (map[string]string, error) {
	rows, e := s.Pool.Query(ctx, `SELECT question_id,answer FROM assessment_answers WHERE attempt_id=$1 AND owner_user_id=$2`, attemptID, uid)
	if e != nil {
		return nil, e
	}
	defer rows.Close()
	out := map[string]string{}
	for rows.Next() {
		var id, a string
		if e := rows.Scan(&id, &a); e != nil {
			return nil, e
		}
		out[id] = a
	}
	return out, rows.Err()
}
func (s *Store) SubmitAttempt(ctx context.Context, uid, attemptID string, score float64, feedback map[string]map[string]any) error {
	e := s.WithUser(ctx, uid, func(tx pgx.Tx) error {
		for q, v := range feedback {
			raw, _ := json.Marshal(v["missingConcepts"])
			_, e := tx.Exec(ctx, `UPDATE assessment_answers SET awarded_marks=$1,feedback=$2,missing_concepts=$3 WHERE attempt_id=$4 AND question_id=$5 AND owner_user_id=$6`, v["awardedMarks"], v["feedback"], raw, attemptID, q, uid)
			if e != nil {
				return e
			}
		}
		_, e := tx.Exec(ctx, `UPDATE assessment_attempts SET status='submitted',submitted_at=now(),score=$1 WHERE id=$2 AND owner_user_id=$3`, score, attemptID, uid)
		if e != nil {
			return e
		}
		rows, e := tx.Query(ctx, `SELECT a.course_id,q.topic,q.marks,COALESCE(a.awarded_marks,0) FROM assessment_attempts a JOIN practice_questions q ON q.set_id=a.set_id LEFT JOIN assessment_answers aa ON aa.attempt_id=a.id AND aa.question_id=q.id WHERE a.id=$1 AND a.owner_user_id=$2 AND q.topic IS NOT NULL`, attemptID, uid)
		if e != nil {
			return e
		}
		defer rows.Close()
		for rows.Next() {
			var cid, topic string
			var max, got float64
			if e := rows.Scan(&cid, &topic, &max, &got); e != nil {
				return e
			}
			_, e = tx.Exec(ctx, `INSERT INTO learning_events(owner_user_id,course_id,topic_id,event_type,correct,difficulty,score,max_score) SELECT $1,$2,t.id,CASE WHEN q.question_type IN ('theory','calculation','scenario','short_answer') THEN 'theory_mark' ELSE 'quiz_answer' END,$4>=$5,'medium',$4,$5 FROM course_topics t JOIN practice_questions q ON lower(q.topic)=lower(t.name) WHERE t.course_id=$2 AND q.topic=$3 LIMIT 1`, uid, cid, topic, got, max)
			if e != nil {
				return e
			}
		}
		return rows.Err()
	})
	return e
}
