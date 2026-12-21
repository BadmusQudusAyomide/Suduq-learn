package store

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"time"
)

type LearningEventInput struct {
	TopicID         *string        `json:"topicId"`
	EventType       string         `json:"eventType"`
	Correct         *bool          `json:"correct"`
	Difficulty      string         `json:"difficulty"`
	Score           *float64       `json:"score"`
	MaxScore        *float64       `json:"maxScore"`
	ResponseSeconds *int           `json:"responseSeconds"`
	Metadata        map[string]any `json:"metadata"`
}
type Mastery struct {
	TopicID      string    `json:"topicId"`
	TopicName    string    `json:"topicName"`
	Accuracy     float64   `json:"accuracy"`
	Difficulty   float64   `json:"difficulty"`
	Recall       float64   `json:"recall"`
	Recency      float64   `json:"recency"`
	Consistency  float64   `json:"consistency"`
	Mastery      float64   `json:"mastery"`
	Confidence   string    `json:"confidence"`
	Attempts     int       `json:"attempts"`
	NextReviewAt time.Time `json:"nextReviewAt"`
}
type StudyTask struct {
	ID               string    `json:"id"`
	CourseID         string    `json:"courseId"`
	TopicID          *string   `json:"topicId,omitempty"`
	Title            string    `json:"title"`
	Type             string    `json:"type"`
	ScheduledDate    time.Time `json:"scheduledDate"`
	EstimatedMinutes int       `json:"estimatedMinutes"`
	Priority         int       `json:"priority"`
	Status           string    `json:"status"`
}

func (s *Store) RecordTopicEvent(ctx context.Context, uid, cid, topic, eventType string, score, max float64, correct bool) error {
	var topicID *string
	_ = s.Pool.QueryRow(ctx, `SELECT id FROM course_topics WHERE course_id=$1 AND lower(name)=lower($2) LIMIT 1`, cid, topic).Scan(&topicID)
	return s.RecordLearningEvent(ctx, uid, cid, LearningEventInput{TopicID: topicID, EventType: eventType, Correct: &correct, Difficulty: "medium", Score: &score, MaxScore: &max})
}

func (s *Store) RecordLearningEvent(ctx context.Context, uid, cid string, input LearningEventInput) error {
	if _, err := s.GetCourse(ctx, uid, cid); err != nil {
		return fmt.Errorf("COURSE_FORBIDDEN")
	}
	meta, _ := json.Marshal(input.Metadata)
	if input.Metadata == nil {
		meta = []byte(`{}`)
	}
	_, err := s.Pool.Exec(ctx, `INSERT INTO learning_events(owner_user_id,course_id,topic_id,event_type,correct,difficulty,score,max_score,response_seconds,metadata) VALUES($1,$2,$3,$4,$5,NULLIF($6,''),$7,$8,$9,$10)`, uid, cid, input.TopicID, input.EventType, input.Correct, input.Difficulty, input.Score, input.MaxScore, input.ResponseSeconds, meta)
	return err
}

func (s *Store) RecalculateMastery(ctx context.Context, uid, cid string) error {
	if _, err := s.GetCourse(ctx, uid, cid); err != nil {
		return fmt.Errorf("COURSE_FORBIDDEN")
	}
	rows, err := s.Pool.Query(ctx, `SELECT t.id,t.name,COALESCE(e.event_type,''),e.correct,COALESCE(e.difficulty,''),e.score,e.max_score,e.occurred_at FROM course_topics t LEFT JOIN learning_events e ON e.topic_id=t.id AND e.owner_user_id=$1 AND e.course_id=$2 WHERE t.course_id=$2 ORDER BY t.sort_order,t.name`, uid, cid)
	if err != nil {
		return err
	}
	defer rows.Close()
	type sample struct {
		id, name, kind, difficulty string
		correct                    *bool
		score, max                 *float64
		at                         *time.Time
	}
	grouped := map[string][]sample{}
	for rows.Next() {
		var x sample
		if err := rows.Scan(&x.id, &x.name, &x.kind, &x.correct, &x.difficulty, &x.score, &x.max, &x.at); err != nil {
			return err
		}
		grouped[x.id] = append(grouped[x.id], x)
	}
	if err := rows.Err(); err != nil {
		return err
	}
	for id, events := range grouped {
		var accuracy, recall, diff float64
		var scored, recalls, successes int
		dates := map[string]bool{}
		var last *time.Time
		for _, e := range events {
			if e.kind == "quiz_answer" || e.kind == "theory_mark" {
				v := 0.0
				if e.max != nil && *e.max > 0 && e.score != nil {
					v = *e.score / *e.max
				} else if e.correct != nil && *e.correct {
					v = 1
				}
				accuracy += v
				scored++
				if e.difficulty == "hard" {
					diff += 1
				} else if e.difficulty == "medium" {
					diff += .75
				} else {
					diff += .5
				}
				if v >= .6 {
					successes++
					if last == nil || e.at.After(*last) {
						z := *e.at
						last = &z
					}
				}
				if e.at != nil {
					dates[e.at.Format("2006-01-02")] = true
				}
			}
			if e.kind == "flashcard_review" {
				if e.correct != nil {
					recalls++
					if *e.correct {
						recall++
					}
				}
			}
		}
		if scored == 0 {
			scored = 1
		}
		if recalls == 0 {
			recall = accuracy / float64(scored)
		} else {
			recall /= float64(recalls)
		}
		acc := accuracy / float64(scored)
		difficulty := diff / float64(scored)
		recency := 0.0
		if last != nil {
			recency = math.Max(0, math.Exp(-time.Since(*last).Hours()/24/21))
		}
		consistency := math.Min(1, float64(len(dates))/math.Max(1, float64(scored)))
		mastery := 100 * (.35*acc + .15*difficulty + .2*recall + .2*recency + .1*consistency)
		if mastery > 100 {
			mastery = 100
		}
		confidence := "building"
		if mastery >= 75 {
			confidence = "strong"
		} else if mastery >= 50 {
			confidence = "developing"
		}
		days := 1 + int((100-mastery)/12)
		if days < 1 {
			days = 1
		}
		next := time.Now().AddDate(0, 0, days)
		_, err = s.Pool.Exec(ctx, `INSERT INTO topic_mastery(owner_user_id,course_id,topic_id,accuracy_score,difficulty_score,recall_score,recency_score,consistency_score,mastery_score,confidence_level,attempts,last_success_at,next_review_at) VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13) ON CONFLICT(owner_user_id,course_id,topic_id) DO UPDATE SET accuracy_score=EXCLUDED.accuracy_score,difficulty_score=EXCLUDED.difficulty_score,recall_score=EXCLUDED.recall_score,recency_score=EXCLUDED.recency_score,consistency_score=EXCLUDED.consistency_score,mastery_score=EXCLUDED.mastery_score,confidence_level=EXCLUDED.confidence_level,attempts=EXCLUDED.attempts,last_success_at=EXCLUDED.last_success_at,next_review_at=EXCLUDED.next_review_at,updated_at=now()`, uid, cid, id, acc*100, difficulty*100, recall*100, recency*100, consistency*100, mastery, confidence, scored+recalls, last, next)
		if err != nil {
			return err
		}
	}
	return nil
}

func (s *Store) ListMastery(ctx context.Context, uid, cid string) ([]Mastery, error) {
	if err := s.RecalculateMastery(ctx, uid, cid); err != nil {
		return nil, err
	}
	rows, e := s.Pool.Query(ctx, `SELECT m.topic_id,t.name,m.accuracy_score,m.difficulty_score,m.recall_score,m.recency_score,m.consistency_score,m.mastery_score,m.confidence_level,m.attempts,m.next_review_at FROM topic_mastery m JOIN course_topics t ON t.id=m.topic_id WHERE m.owner_user_id=$1 AND m.course_id=$2 ORDER BY m.mastery_score`, uid, cid)
	if e != nil {
		return nil, e
	}
	defer rows.Close()
	out := []Mastery{}
	for rows.Next() {
		var m Mastery
		if e := rows.Scan(&m.TopicID, &m.TopicName, &m.Accuracy, &m.Difficulty, &m.Recall, &m.Recency, &m.Consistency, &m.Mastery, &m.Confidence, &m.Attempts, &m.NextReviewAt); e != nil {
			return nil, e
		}
		out = append(out, m)
	}
	return out, rows.Err()
}

func (s *Store) ListStudyTasks(ctx context.Context, uid string, from, to time.Time) ([]StudyTask, error) {
	rows, e := s.Pool.Query(ctx, `SELECT id,course_id,topic_id,title,task_type,scheduled_date,estimated_minutes,priority,status FROM study_tasks WHERE owner_user_id=$1 AND scheduled_date BETWEEN $2 AND $3 AND status <> 'completed' ORDER BY scheduled_date,priority DESC`, uid, from, to)
	if e != nil {
		return nil, e
	}
	defer rows.Close()
	out := []StudyTask{}
	for rows.Next() {
		var t StudyTask
		if e := rows.Scan(&t.ID, &t.CourseID, &t.TopicID, &t.Title, &t.Type, &t.ScheduledDate, &t.EstimatedMinutes, &t.Priority, &t.Status); e != nil {
			return nil, e
		}
		out = append(out, t)
	}
	return out, rows.Err()
}
func (s *Store) CompleteStudyTask(ctx context.Context, uid, id, status string) error {
	if status != "completed" && status != "skipped" {
		return fmt.Errorf("INVALID_TASK_STATUS")
	}
	_, e := s.Pool.Exec(ctx, `UPDATE study_tasks SET status=$1,completed_at=CASE WHEN $1='completed' THEN now() ELSE completed_at END WHERE id=$2 AND owner_user_id=$3`, status, id, uid)
	return e
}
func (s *Store) GenerateStudyPlan(ctx context.Context, uid string, days, daily int) ([]StudyTask, error) {
	if days < 1 || days > 60 || daily < 10 || daily > 720 {
		return nil, fmt.Errorf("INVALID_PLAN_LIMITS")
	}
	rows, e := s.Pool.Query(ctx, `SELECT c.id,c.title,t.id,t.name,COALESCE(m.mastery_score,0),c.exam_at FROM courses c JOIN course_topics t ON t.course_id=c.id LEFT JOIN topic_mastery m ON m.topic_id=t.id AND m.owner_user_id=$1 WHERE c.owner_user_id=$1 AND c.status='active' AND c.deleted_at IS NULL ORDER BY COALESCE(m.mastery_score,0),c.exam_at NULLS LAST`, uid)
	if e != nil {
		return nil, e
	}
	defer rows.Close()
	type candidate struct {
		cid, title, tid, topic string
		mastery                float64
		exam                   *time.Time
	}
	cs := []candidate{}
	for rows.Next() {
		var c candidate
		if e := rows.Scan(&c.cid, &c.title, &c.tid, &c.topic, &c.mastery, &c.exam); e != nil {
			return nil, e
		}
		cs = append(cs, c)
	}
	out := []StudyTask{}
	used := map[string]int{}
	for i, c := range cs {
		day := i % days
		date := time.Now().AddDate(0, 0, day)
		mins := 15
		if c.mastery < 40 {
			mins = 25
		}
		if used[date.Format("2006-01-02")]+mins > daily {
			continue
		}
		used[date.Format("2006-01-02")] += mins
		var t StudyTask
		_, e = s.Pool.Exec(ctx, `INSERT INTO study_tasks(owner_user_id,course_id,topic_id,task_type,title,scheduled_date,estimated_minutes,priority,source) VALUES($1,$2,$3,'review',$4,$5,$6,$7,'adaptive-planner')`, uid, c.cid, c.tid, "Review "+c.topic, date, mins, 100-int(c.mastery))
		if e != nil {
			return nil, e
		}
		if e = s.Pool.QueryRow(ctx, `SELECT id,course_id,topic_id,title,task_type,scheduled_date,estimated_minutes,priority,status FROM study_tasks WHERE owner_user_id=$1 ORDER BY created_at DESC LIMIT 1`, uid).Scan(&t.ID, &t.CourseID, &t.TopicID, &t.Title, &t.Type, &t.ScheduledDate, &t.EstimatedMinutes, &t.Priority, &t.Status); e != nil {
			return nil, e
		}
		out = append(out, t)
	}
	return out, nil
}
