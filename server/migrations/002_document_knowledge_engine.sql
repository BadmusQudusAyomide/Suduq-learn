CREATE EXTENSION IF NOT EXISTS vector;

ALTER TABLE course_documents
  ADD COLUMN IF NOT EXISTS owner_user_id UUID REFERENCES users(id),
  ADD COLUMN IF NOT EXISTS original_filename TEXT,
  ADD COLUMN IF NOT EXISTS byte_size BIGINT NOT NULL DEFAULT 0,
  ADD COLUMN IF NOT EXISTS checksum_sha256 TEXT,
  ADD COLUMN IF NOT EXISTS storage_provider TEXT NOT NULL DEFAULT 'local_private',
  ADD COLUMN IF NOT EXISTS lecture_week_id UUID REFERENCES lecture_weeks(id) ON DELETE SET NULL,
  ADD COLUMN IF NOT EXISTS category TEXT NOT NULL DEFAULT 'other',
  ADD COLUMN IF NOT EXISTS status TEXT NOT NULL DEFAULT 'queued',
  ADD COLUMN IF NOT EXISTS page_count INTEGER NOT NULL DEFAULT 0,
  ADD COLUMN IF NOT EXISTS low_text_pages JSONB NOT NULL DEFAULT '[]'::jsonb,
  ADD COLUMN IF NOT EXISTS error_message TEXT,
  ADD COLUMN IF NOT EXISTS processed_at TIMESTAMPTZ;

UPDATE course_documents d
SET owner_user_id = c.owner_user_id
FROM courses c
WHERE c.id = d.course_id AND d.owner_user_id IS NULL;

ALTER TABLE course_documents
  DROP CONSTRAINT IF EXISTS course_documents_category_check,
  DROP CONSTRAINT IF EXISTS course_documents_status_check,
  ADD CONSTRAINT course_documents_category_check CHECK (category IN ('lecturer_slides','lecture_handouts','personal_notes','course_outline','past_questions','other')),
  ADD CONSTRAINT course_documents_status_check CHECK (status IN ('queued','processing','processed','failed'));

CREATE INDEX IF NOT EXISTS course_documents_owner_course_idx ON course_documents(owner_user_id, course_id, created_at DESC);

CREATE TABLE IF NOT EXISTS document_pages (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  document_id UUID NOT NULL REFERENCES course_documents(id) ON DELETE CASCADE,
  owner_user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  course_id UUID NOT NULL REFERENCES courses(id) ON DELETE CASCADE,
  page_number INTEGER,
  slide_number INTEGER,
  original_text TEXT NOT NULL DEFAULT '',
  char_count INTEGER NOT NULL DEFAULT 0,
  extraction_status TEXT NOT NULL CHECK (extraction_status IN ('extracted','low_text','empty','failed')),
  metadata JSONB NOT NULL DEFAULT '{}'::jsonb,
  created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  UNIQUE(document_id, page_number, slide_number)
);

CREATE TABLE IF NOT EXISTS document_chunks (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  document_id UUID NOT NULL REFERENCES course_documents(id) ON DELETE CASCADE,
  page_id UUID REFERENCES document_pages(id) ON DELETE SET NULL,
  owner_user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  course_id UUID NOT NULL REFERENCES courses(id) ON DELETE CASCADE,
  lecture_week_id UUID REFERENCES lecture_weeks(id) ON DELETE SET NULL,
  category TEXT NOT NULL,
  page_number INTEGER,
  slide_number INTEGER,
  original_text TEXT NOT NULL,
  embedding vector(768),
  extraction_status TEXT NOT NULL DEFAULT 'extracted' CHECK (extraction_status IN ('extracted','low_text','empty','failed')),
  created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS document_chunks_owner_course_idx ON document_chunks(owner_user_id, course_id);
CREATE INDEX IF NOT EXISTS document_chunks_document_idx ON document_chunks(document_id);
CREATE INDEX IF NOT EXISTS document_chunks_embedding_hnsw_idx ON document_chunks USING hnsw (embedding vector_cosine_ops);

CREATE TABLE IF NOT EXISTS document_jobs (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  document_id UUID NOT NULL REFERENCES course_documents(id) ON DELETE CASCADE,
  owner_user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  job_type TEXT NOT NULL DEFAULT 'process_document',
  status TEXT NOT NULL DEFAULT 'queued' CHECK (status IN ('queued','processing','completed','failed')),
  attempts INTEGER NOT NULL DEFAULT 0,
  max_attempts INTEGER NOT NULL DEFAULT 3,
  available_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  started_at TIMESTAMPTZ,
  completed_at TIMESTAMPTZ,
  error_message TEXT,
  created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  UNIQUE(document_id, job_type)
);

CREATE INDEX IF NOT EXISTS document_jobs_queue_idx ON document_jobs(status, available_at, created_at);

CREATE TABLE IF NOT EXISTS ai_runs (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  owner_user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  course_id UUID REFERENCES courses(id) ON DELETE SET NULL,
  document_id UUID REFERENCES course_documents(id) ON DELETE SET NULL,
  operation TEXT NOT NULL,
  provider TEXT NOT NULL DEFAULT 'google_gemini',
  model TEXT NOT NULL,
  status TEXT NOT NULL CHECK (status IN ('succeeded','failed')),
  input_tokens INTEGER NOT NULL DEFAULT 0,
  output_tokens INTEGER NOT NULL DEFAULT 0,
  cost_usd NUMERIC(12,6),
  latency_ms INTEGER,
  error_code TEXT,
  metadata JSONB NOT NULL DEFAULT '{}'::jsonb,
  created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

ALTER TABLE course_documents ENABLE ROW LEVEL SECURITY;
ALTER TABLE document_pages ENABLE ROW LEVEL SECURITY;
ALTER TABLE document_chunks ENABLE ROW LEVEL SECURITY;
ALTER TABLE document_jobs ENABLE ROW LEVEL SECURITY;
ALTER TABLE ai_runs ENABLE ROW LEVEL SECURITY;

DROP POLICY IF EXISTS course_documents_owner_policy ON course_documents;
CREATE POLICY course_documents_owner_policy ON course_documents
  USING (owner_user_id = NULLIF(current_setting('app.user_id', true), '')::uuid)
  WITH CHECK (owner_user_id = NULLIF(current_setting('app.user_id', true), '')::uuid);

DROP POLICY IF EXISTS document_pages_owner_policy ON document_pages;
CREATE POLICY document_pages_owner_policy ON document_pages
  USING (owner_user_id = NULLIF(current_setting('app.user_id', true), '')::uuid)
  WITH CHECK (owner_user_id = NULLIF(current_setting('app.user_id', true), '')::uuid);

DROP POLICY IF EXISTS document_chunks_owner_policy ON document_chunks;
CREATE POLICY document_chunks_owner_policy ON document_chunks
  USING (owner_user_id = NULLIF(current_setting('app.user_id', true), '')::uuid)
  WITH CHECK (owner_user_id = NULLIF(current_setting('app.user_id', true), '')::uuid);

DROP POLICY IF EXISTS document_jobs_owner_policy ON document_jobs;
CREATE POLICY document_jobs_owner_policy ON document_jobs
  USING (owner_user_id = NULLIF(current_setting('app.user_id', true), '')::uuid)
  WITH CHECK (owner_user_id = NULLIF(current_setting('app.user_id', true), '')::uuid);

DROP POLICY IF EXISTS ai_runs_owner_policy ON ai_runs;
CREATE POLICY ai_runs_owner_policy ON ai_runs
  USING (owner_user_id = NULLIF(current_setting('app.user_id', true), '')::uuid)
  WITH CHECK (owner_user_id = NULLIF(current_setting('app.user_id', true), '')::uuid);
