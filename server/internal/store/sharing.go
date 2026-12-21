package store

import (
	"context"
	"fmt"
	"github.com/jackc/pgx/v5"
	"time"
)

type CourseMember struct {
	ID           string    `json:"id"`
	UserID       string    `json:"userId"`
	Email        string    `json:"email"`
	DisplayName  string    `json:"displayName"`
	Role         string    `json:"role"`
	SharingOptIn bool      `json:"sharingOptIn"`
	JoinedAt     time.Time `json:"joinedAt"`
}
type CourseInvitation struct {
	ID        string     `json:"id"`
	CourseID  string     `json:"courseId"`
	Code      string     `json:"code"`
	Role      string     `json:"role"`
	ExpiresAt time.Time  `json:"expiresAt"`
	RevokedAt *time.Time `json:"revokedAt"`
}
type SharedMaterial struct {
	ID         string    `json:"id"`
	CourseID   string    `json:"courseId"`
	UploadedBy string    `json:"uploadedBy"`
	Title      string    `json:"title"`
	StorageKey string    `json:"storageKey"`
	MimeType   string    `json:"mimeType"`
	CreatedAt  time.Time `json:"createdAt"`
}
type DiscussionPost struct {
	ID           string    `json:"id"`
	AuthorUserID string    `json:"authorUserId"`
	DisplayName  string    `json:"displayName"`
	Body         string    `json:"body"`
	CreatedAt    time.Time `json:"createdAt"`
}
type GroupSession struct {
	ID              string    `json:"id"`
	CourseID        string    `json:"courseId"`
	HostUserID      string    `json:"hostUserId"`
	Title           string    `json:"title"`
	StartsAt        time.Time `json:"startsAt"`
	DurationMinutes int       `json:"durationMinutes"`
}
type LeaderboardEntry struct {
	UserID      string  `json:"userId"`
	DisplayName string  `json:"displayName"`
	Score       float64 `json:"score"`
}

func (s *Store) CanCourseRole(ctx context.Context, uid, cid string, roles ...string) (bool, error) {
	if c, e := s.GetCourse(ctx, uid, cid); e == nil && c.OwnerUserID == uid {
		return true, nil
	}
	var ok bool
	e := s.Pool.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM course_members WHERE user_id=$1 AND course_id=$2 AND role=ANY($3))`, uid, cid, roles).Scan(&ok)
	return ok, e
}
func (s *Store) CreateInvitation(ctx context.Context, uid, cid, role string, days int) (*CourseInvitation, error) {
	ok, e := s.CanCourseRole(ctx, uid, cid, "owner")
	if e != nil || !ok {
		return nil, fmt.Errorf("COURSE_FORBIDDEN")
	}
	if role != "editor" && role != "member" && role != "viewer" {
		role = "member"
	}
	if days < 1 || days > 90 {
		days = 7
	}
	var out CourseInvitation
	e = s.Pool.QueryRow(ctx, `INSERT INTO course_invitations(course_id,created_by,code,role,expires_at) VALUES($1,$2,encode(gen_random_bytes(9),'hex'),$3,now()+make_interval(days=>$4)) RETURNING id,course_id,code,role,expires_at,revoked_at`, cid, uid, role, days).Scan(&out.ID, &out.CourseID, &out.Code, &out.Role, &out.ExpiresAt, &out.RevokedAt)
	return &out, e
}
func (s *Store) RevokeInvitation(ctx context.Context, uid, id string) error {
	_, e := s.Pool.Exec(ctx, `UPDATE course_invitations i SET revoked_at=now() FROM courses c WHERE i.id=$1 AND i.course_id=c.id AND c.owner_user_id=$2`, id, uid)
	return e
}
func (s *Store) JoinCourse(ctx context.Context, uid, code string) (string, error) {
	var cid, role string
	var expires time.Time
	var revoked *time.Time
	e := s.Pool.QueryRow(ctx, `SELECT course_id,role,expires_at,revoked_at FROM course_invitations WHERE code=$1`, code).Scan(&cid, &role, &expires, &revoked)
	if e != nil {
		return "", fmt.Errorf("INVITATION_NOT_FOUND")
	}
	if revoked != nil || expires.Before(time.Now()) {
		return "", fmt.Errorf("INVITATION_EXPIRED")
	}
	_, e = s.Pool.Exec(ctx, `INSERT INTO course_members(course_id,user_id,role) VALUES($1,$2,$3) ON CONFLICT(course_id,user_id) DO UPDATE SET role=EXCLUDED.role`, cid, uid, role)
	return cid, e
}
func (s *Store) ListMembers(ctx context.Context, uid, cid string) ([]CourseMember, error) {
	ok, e := s.CanCourseRole(ctx, uid, cid, "owner", "editor", "member", "viewer")
	if e != nil || !ok {
		return nil, fmt.Errorf("COURSE_FORBIDDEN")
	}
	rows, e := s.Pool.Query(ctx, `SELECT cm.id,cm.user_id,u.email,u.display_name,cm.role,cm.sharing_opt_in,cm.joined_at FROM course_members cm JOIN users u ON u.id=cm.user_id WHERE cm.course_id=$1 ORDER BY cm.joined_at`, cid)
	if e != nil {
		return nil, e
	}
	defer rows.Close()
	out := []CourseMember{}
	for rows.Next() {
		var m CourseMember
		if e := rows.Scan(&m.ID, &m.UserID, &m.Email, &m.DisplayName, &m.Role, &m.SharingOptIn, &m.JoinedAt); e != nil {
			return nil, e
		}
		out = append(out, m)
	}
	return out, rows.Err()
}
func (s *Store) ChangeMember(ctx context.Context, uid, cid, memberID, role string) error {
	ok, e := s.CanCourseRole(ctx, uid, cid, "owner")
	if e != nil || !ok {
		return fmt.Errorf("COURSE_FORBIDDEN")
	}
	if role != "editor" && role != "member" && role != "viewer" {
		return fmt.Errorf("INVALID_ROLE")
	}
	_, e = s.Pool.Exec(ctx, `UPDATE course_members SET role=$1 WHERE id=$2 AND course_id=$3 AND role <> 'owner'`, role, memberID, cid)
	return e
}
func (s *Store) RemoveMember(ctx context.Context, uid, cid, memberID string) error {
	ok, e := s.CanCourseRole(ctx, uid, cid, "owner")
	if e != nil || !ok {
		return fmt.Errorf("COURSE_FORBIDDEN")
	}
	_, e = s.Pool.Exec(ctx, `DELETE FROM course_members WHERE id=$1 AND course_id=$2 AND role <> 'owner'`, memberID, cid)
	return e
}
func (s *Store) LeaveCourse(ctx context.Context, uid, cid string) error {
	_, e := s.Pool.Exec(ctx, `DELETE FROM course_members WHERE user_id=$1 AND course_id=$2 AND role <> 'owner'`, uid, cid)
	return e
}
func (s *Store) ListSharedMaterials(ctx context.Context, uid, cid string) ([]SharedMaterial, error) {
	ok, e := s.CanCourseRole(ctx, uid, cid, "owner", "editor", "member", "viewer")
	if e != nil || !ok {
		return nil, fmt.Errorf("COURSE_FORBIDDEN")
	}
	rows, e := s.Pool.Query(ctx, `SELECT id,course_id,uploaded_by,title,storage_key,mime_type,created_at FROM shared_materials WHERE course_id=$1 ORDER BY created_at DESC`, cid)
	if e != nil {
		return nil, e
	}
	defer rows.Close()
	out := []SharedMaterial{}
	for rows.Next() {
		var m SharedMaterial
		if e := rows.Scan(&m.ID, &m.CourseID, &m.UploadedBy, &m.Title, &m.StorageKey, &m.MimeType, &m.CreatedAt); e != nil {
			return nil, e
		}
		out = append(out, m)
	}
	return out, rows.Err()
}
func (s *Store) CreateSharedMaterial(ctx context.Context, uid, cid, title, key, mime string) (*SharedMaterial, error) {
	ok, e := s.CanCourseRole(ctx, uid, cid, "owner", "editor")
	if e != nil || !ok {
		return nil, fmt.Errorf("COURSE_FORBIDDEN")
	}
	var m SharedMaterial
	e = s.Pool.QueryRow(ctx, `INSERT INTO shared_materials(course_id,uploaded_by,title,storage_key,mime_type) VALUES($1,$2,$3,$4,$5) RETURNING id,course_id,uploaded_by,title,storage_key,mime_type,created_at`, cid, uid, title, key, mime).Scan(&m.ID, &m.CourseID, &m.UploadedBy, &m.Title, &m.StorageKey, &m.MimeType, &m.CreatedAt)
	return &m, e
}
func (s *Store) ListDiscussion(ctx context.Context, uid, cid string) ([]DiscussionPost, error) {
	if ok, _ := s.CanCourseRole(ctx, uid, cid, "owner", "editor", "member", "viewer"); !ok {
		return nil, fmt.Errorf("COURSE_FORBIDDEN")
	}
	rows, e := s.Pool.Query(ctx, `SELECT d.id,d.author_user_id,u.display_name,d.body,d.created_at FROM group_discussions d JOIN users u ON u.id=d.author_user_id WHERE d.course_id=$1 ORDER BY d.created_at DESC`, cid)
	if e != nil {
		return nil, e
	}
	defer rows.Close()
	out := []DiscussionPost{}
	for rows.Next() {
		var p DiscussionPost
		if e := rows.Scan(&p.ID, &p.AuthorUserID, &p.DisplayName, &p.Body, &p.CreatedAt); e != nil {
			return nil, e
		}
		out = append(out, p)
	}
	return out, rows.Err()
}
func (s *Store) CreateDiscussion(ctx context.Context, uid, cid, body string) error {
	if ok, _ := s.CanCourseRole(ctx, uid, cid, "owner", "editor", "member", "viewer"); !ok {
		return fmt.Errorf("COURSE_FORBIDDEN")
	}
	_, e := s.Pool.Exec(ctx, `INSERT INTO group_discussions(course_id,author_user_id,body) VALUES($1,$2,$3)`, cid, uid, body)
	return e
}
func (s *Store) CreateGroupSession(ctx context.Context, uid, cid, title string, starts time.Time, duration int) (*GroupSession, error) {
	if ok, _ := s.CanCourseRole(ctx, uid, cid, "owner", "editor", "member"); !ok {
		return nil, fmt.Errorf("COURSE_FORBIDDEN")
	}
	var x GroupSession
	e := s.Pool.QueryRow(ctx, `INSERT INTO group_study_sessions(course_id,host_user_id,title,starts_at,duration_minutes) VALUES($1,$2,$3,$4,$5) RETURNING id,course_id,host_user_id,title,starts_at,duration_minutes`, cid, uid, title, starts, duration).Scan(&x.ID, &x.CourseID, &x.HostUserID, &x.Title, &x.StartsAt, &x.DurationMinutes)
	return &x, e
}
func (s *Store) ListGroupSessions(ctx context.Context, uid, cid string) ([]GroupSession, error) {
	if ok, _ := s.CanCourseRole(ctx, uid, cid, "owner", "editor", "member", "viewer"); !ok {
		return nil, fmt.Errorf("COURSE_FORBIDDEN")
	}
	rows, e := s.Pool.Query(ctx, `SELECT id,course_id,host_user_id,title,starts_at,duration_minutes FROM group_study_sessions WHERE course_id=$1 ORDER BY starts_at`, cid)
	if e != nil {
		return nil, e
	}
	defer rows.Close()
	out := []GroupSession{}
	for rows.Next() {
		var x GroupSession
		if e := rows.Scan(&x.ID, &x.CourseID, &x.HostUserID, &x.Title, &x.StartsAt, &x.DurationMinutes); e != nil {
			return nil, e
		}
		out = append(out, x)
	}
	return out, rows.Err()
}
func (s *Store) RecordLeaderboard(ctx context.Context, uid, cid, session string, score float64) error {
	if ok, _ := s.CanCourseRole(ctx, uid, cid, "owner", "editor", "member"); !ok {
		return fmt.Errorf("COURSE_FORBIDDEN")
	}
	var sid any
	if session != "" {
		sid = session
	}
	_, e := s.Pool.Exec(ctx, `INSERT INTO group_leaderboard_scores(course_id,user_id,session_id,score) SELECT $1,$2,$3,$4 WHERE EXISTS(SELECT 1 FROM course_members WHERE course_id=$1 AND user_id=$2 AND sharing_opt_in=true)`, cid, uid, sid, score)
	return e
}
func (s *Store) Leaderboard(ctx context.Context, uid, cid string) ([]LeaderboardEntry, error) {
	if ok, _ := s.CanCourseRole(ctx, uid, cid, "owner", "editor", "member", "viewer"); !ok {
		return nil, fmt.Errorf("COURSE_FORBIDDEN")
	}
	rows, e := s.Pool.Query(ctx, `SELECT s.user_id,u.display_name,SUM(s.score) FROM group_leaderboard_scores s JOIN users u ON u.id=s.user_id JOIN course_members cm ON cm.course_id=s.course_id AND cm.user_id=s.user_id WHERE s.course_id=$1 AND cm.sharing_opt_in=true GROUP BY s.user_id,u.display_name ORDER BY SUM(s.score) DESC LIMIT 50`, cid)
	if e != nil {
		return nil, e
	}
	defer rows.Close()
	out := []LeaderboardEntry{}
	for rows.Next() {
		var x LeaderboardEntry
		if e := rows.Scan(&x.UserID, &x.DisplayName, &x.Score); e != nil {
			return nil, e
		}
		out = append(out, x)
	}
	return out, rows.Err()
}

var _ pgx.Tx
