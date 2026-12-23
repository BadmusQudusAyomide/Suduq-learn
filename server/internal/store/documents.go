package store

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
)

type Document struct {
	ID string `json:"id"`; CourseID string `json:"courseId"`; OwnerUserID string `json:"ownerUserId"`
	Title string `json:"title"`; OriginalFilename string `json:"originalFilename"`; StorageKey string `json:"storageKey"`
	MimeType string `json:"mimeType"`; Category string `json:"category"`; LectureWeekID *string `json:"lectureWeekId"`
	ByteSize int64 `json:"byteSize"`; Status string `json:"status"`; PageCount int `json:"pageCount"`
	LowTextPages []byte `json:"lowTextPages"`; ErrorMessage *string `json:"errorMessage"`; CreatedAt time.Time `json:"createdAt"`; ProcessedAt *time.Time `json:"processedAt"`
}
type DocumentJob struct { ID string `json:"id"`; DocumentID string `json:"documentId"`; Status string `json:"status"`; Attempts int `json:"attempts"`; ErrorMessage *string `json:"errorMessage"`; CreatedAt time.Time `json:"createdAt"`; CompletedAt *time.Time `json:"completedAt"` }
type RetrievalChunk struct { ID string `json:"id"`; DocumentID string `json:"documentId"`; DocumentTitle string `json:"documentTitle"`; PageNumber *int `json:"pageNumber"`; SlideNumber *int `json:"slideNumber"`; Text string `json:"text"`; Score float64 `json:"score"`; Citation Citation `json:"citation"` }
type Citation struct { DocumentID string `json:"documentId"`; DocumentTitle string `json:"documentTitle"`; PageNumber *int `json:"pageNumber"`; SlideNumber *int `json:"slideNumber"` }

func scanDocument(row pgx.Row) (*Document, error) { var d Document; err := row.Scan(&d.ID,&d.CourseID,&d.OwnerUserID,&d.Title,&d.OriginalFilename,&d.StorageKey,&d.MimeType,&d.Category,&d.LectureWeekID,&d.ByteSize,&d.Status,&d.PageCount,&d.LowTextPages,&d.ErrorMessage,&d.CreatedAt,&d.ProcessedAt); return &d, err }
const documentSelect = `SELECT id, course_id, owner_user_id, title, COALESCE(original_filename,''), storage_key, mime_type, category, lecture_week_id, byte_size, status, page_count, low_text_pages, error_message, created_at, processed_at FROM course_documents`

func (s *Store) CreateDocument(ctx context.Context, userID, courseID, title, filename, storageKey, mimeType, category string, weekID *string, size int64, checksum string) (*Document, *DocumentJob, error) {
	if _, err := s.GetCourse(ctx, userID, courseID); err != nil { return nil, nil, fmt.Errorf("COURSE_FORBIDDEN") }
	var d *Document
	err := s.WithUser(ctx, userID, func(tx pgx.Tx) error {
		row := tx.QueryRow(ctx, `INSERT INTO course_documents (course_id, owner_user_id, title, original_filename, storage_key, mime_type, category, lecture_week_id, byte_size, checksum_sha256, status) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,'queued') RETURNING id, course_id, owner_user_id, title, COALESCE(original_filename,''), storage_key, mime_type, category, lecture_week_id, byte_size, status, page_count, low_text_pages, error_message, created_at, processed_at`, courseID,userID,title,filename,storageKey,mimeType,category,weekID,size,checksum)
		var err error; d, err = scanDocument(row); if err != nil { return err }
		return nil
	})
	if err != nil { return nil,nil,err }
	var job DocumentJob
	err = s.WithUser(ctx, userID, func(tx pgx.Tx) error { return tx.QueryRow(ctx, `INSERT INTO document_jobs (document_id, owner_user_id) VALUES ($1,$2) RETURNING id, document_id, status, attempts, error_message, created_at, completed_at`, d.ID,userID).Scan(&job.ID,&job.DocumentID,&job.Status,&job.Attempts,&job.ErrorMessage,&job.CreatedAt,&job.CompletedAt) })
	if err != nil { return nil,nil,err }; return d,&job,nil
}
func (s *Store) ListDocuments(ctx context.Context, userID, courseID string) ([]Document,error) { if _,err:=s.GetCourse(ctx,userID,courseID);err!=nil{return nil,fmt.Errorf("COURSE_FORBIDDEN")}; rows,err:=s.Pool.Query(ctx,documentSelect+` WHERE owner_user_id=$1 AND course_id=$2 ORDER BY created_at DESC`,userID,courseID);if err!=nil{return nil,err};defer rows.Close();out:=[]Document{};for rows.Next(){d,err:=scanDocument(rows);if err!=nil{return nil,err};out=append(out,*d)};return out,rows.Err() }
func (s *Store) GetDocument(ctx context.Context,userID,documentID string)(*Document,error){return scanDocument(s.Pool.QueryRow(ctx,documentSelect+` WHERE id=$1 AND owner_user_id=$2`,documentID,userID))}
func (s *Store) DeleteDocument(ctx context.Context, userID, documentID string) (string, error) {
	var storageKey string
	err := s.WithUser(ctx, userID, func(tx pgx.Tx) error {
		return tx.QueryRow(ctx, `DELETE FROM course_documents WHERE id=$1 AND owner_user_id=$2 RETURNING storage_key`, documentID, userID).Scan(&storageKey)
	})
	if err != nil { return "", err }
	return storageKey, nil
}
func (s *Store) GetJob(ctx context.Context,userID,jobID string)(*DocumentJob,error){var j DocumentJob;err:=s.Pool.QueryRow(ctx,`SELECT id,document_id,status,attempts,error_message,created_at,completed_at FROM document_jobs WHERE id=$1 AND owner_user_id=$2`,jobID,userID).Scan(&j.ID,&j.DocumentID,&j.Status,&j.Attempts,&j.ErrorMessage,&j.CreatedAt,&j.CompletedAt);return &j,err}

func (s *Store) SearchChunks(ctx context.Context, userID, courseID, query, vector string, limit int) ([]RetrievalChunk,error) {
	if _,err:=s.GetCourse(ctx,userID,courseID);err!=nil{return nil,fmt.Errorf("COURSE_FORBIDDEN")};if limit<1||limit>20{limit=8}
	rows,err:=s.Pool.Query(ctx,`SELECT c.id,c.document_id,d.title,c.page_number,c.slide_number,c.original_text,(0.7*(1-(c.embedding <=> $3::vector))+0.3*ts_rank_cd(to_tsvector('simple',c.original_text),plainto_tsquery('simple',$4))) AS score FROM document_chunks c JOIN course_documents d ON d.id=c.document_id WHERE c.owner_user_id=$1 AND c.course_id=$2 AND c.embedding IS NOT NULL AND c.extraction_status='extracted' ORDER BY score DESC LIMIT $5`,userID,courseID,vector,query,limit);if err!=nil{return nil,err};defer rows.Close();out:=[]RetrievalChunk{};for rows.Next(){var c RetrievalChunk;if err:=rows.Scan(&c.ID,&c.DocumentID,&c.DocumentTitle,&c.PageNumber,&c.SlideNumber,&c.Text,&c.Score);err!=nil{return nil,err};c.Citation=Citation{DocumentID:c.DocumentID,DocumentTitle:c.DocumentTitle,PageNumber:c.PageNumber,SlideNumber:c.SlideNumber};out=append(out,c)};return out,rows.Err()
}
