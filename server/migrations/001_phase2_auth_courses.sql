CREATE EXTENSION IF NOT EXISTS pgcrypto;

CREATE TABLE IF NOT EXISTS users (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(), email TEXT NOT NULL, password_hash TEXT NOT NULL, display_name TEXT NOT NULL,
  institution TEXT, timezone TEXT NOT NULL DEFAULT 'Africa/Lagos', created_at TIMESTAMPTZ NOT NULL DEFAULT now(), updated_at TIMESTAMPTZ NOT NULL DEFAULT now(), deleted_at TIMESTAMPTZ
);
CREATE UNIQUE INDEX IF NOT EXISTS users_email_unique ON users (lower(email)) WHERE deleted_at IS NULL;

CREATE TABLE IF NOT EXISTS sessions (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(), user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE, token_hash TEXT NOT NULL UNIQUE,
  expires_at TIMESTAMPTZ NOT NULL, created_at TIMESTAMPTZ NOT NULL DEFAULT now(), last_seen_at TIMESTAMPTZ NOT NULL DEFAULT now(), revoked_at TIMESTAMPTZ
);
CREATE INDEX IF NOT EXISTS sessions_active_lookup ON sessions (token_hash, expires_at) WHERE revoked_at IS NULL;

CREATE TABLE IF NOT EXISTS password_reset_tokens (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(), user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE, token_hash TEXT NOT NULL UNIQUE,
  expires_at TIMESTAMPTZ NOT NULL, used_at TIMESTAMPTZ, created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS courses (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(), owner_user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  code TEXT NOT NULL, title TEXT NOT NULL, description TEXT, credit_units INTEGER NOT NULL DEFAULT 3 CHECK (credit_units > 0 AND credit_units <= 30),
  lecturer_name TEXT, exam_at TIMESTAMPTZ, status TEXT NOT NULL DEFAULT 'active' CHECK (status IN ('active', 'archived')),
  created_at TIMESTAMPTZ NOT NULL DEFAULT now(), updated_at TIMESTAMPTZ NOT NULL DEFAULT now(), archived_at TIMESTAMPTZ, deleted_at TIMESTAMPTZ
);
CREATE INDEX IF NOT EXISTS courses_owner_active ON courses (owner_user_id, updated_at DESC) WHERE deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS courses_owner_code ON courses (owner_user_id, lower(code)) WHERE deleted_at IS NULL;

CREATE TABLE IF NOT EXISTS course_topics (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(), course_id UUID NOT NULL REFERENCES courses(id) ON DELETE CASCADE, name TEXT NOT NULL, sort_order INTEGER NOT NULL DEFAULT 0,
  created_at TIMESTAMPTZ NOT NULL DEFAULT now(), UNIQUE(course_id, name)
);
CREATE TABLE IF NOT EXISTS lecture_weeks (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(), course_id UUID NOT NULL REFERENCES courses(id) ON DELETE CASCADE, week_number INTEGER NOT NULL CHECK (week_number > 0), title TEXT NOT NULL, notes TEXT,
  UNIQUE(course_id, week_number)
);
CREATE TABLE IF NOT EXISTS course_documents (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(), course_id UUID NOT NULL REFERENCES courses(id) ON DELETE CASCADE, title TEXT NOT NULL, storage_key TEXT NOT NULL, mime_type TEXT NOT NULL, created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE TABLE IF NOT EXISTS course_past_questions (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(), course_id UUID NOT NULL REFERENCES courses(id) ON DELETE CASCADE, title TEXT NOT NULL, storage_key TEXT NOT NULL, created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE TABLE IF NOT EXISTS course_recordings (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(), course_id UUID NOT NULL REFERENCES courses(id) ON DELETE CASCADE, title TEXT NOT NULL, storage_key TEXT NOT NULL, created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE TABLE IF NOT EXISTS personal_notes (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(), user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE, course_id UUID NOT NULL REFERENCES courses(id) ON DELETE CASCADE, title TEXT NOT NULL, body TEXT NOT NULL, created_at TIMESTAMPTZ NOT NULL DEFAULT now(), updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS personal_notes_owner_course ON personal_notes (user_id, course_id, updated_at DESC);
CREATE TABLE IF NOT EXISTS learning_progress (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(), user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE, course_id UUID NOT NULL REFERENCES courses(id) ON DELETE CASCADE, topic_id UUID REFERENCES course_topics(id) ON DELETE SET NULL,
  mastery NUMERIC(5,2) NOT NULL DEFAULT 0 CHECK (mastery >= 0 AND mastery <= 100), updated_at TIMESTAMPTZ NOT NULL DEFAULT now(), UNIQUE(user_id, course_id, topic_id)
);
CREATE INDEX IF NOT EXISTS progress_owner_course ON learning_progress (user_id, course_id);

ALTER TABLE courses ENABLE ROW LEVEL SECURITY;
ALTER TABLE course_topics ENABLE ROW LEVEL SECURITY;
ALTER TABLE lecture_weeks ENABLE ROW LEVEL SECURITY;
ALTER TABLE course_documents ENABLE ROW LEVEL SECURITY;
ALTER TABLE course_past_questions ENABLE ROW LEVEL SECURITY;
ALTER TABLE course_recordings ENABLE ROW LEVEL SECURITY;
ALTER TABLE personal_notes ENABLE ROW LEVEL SECURITY;
ALTER TABLE learning_progress ENABLE ROW LEVEL SECURITY;

DROP POLICY IF EXISTS courses_owner_policy ON courses;
CREATE POLICY courses_owner_policy ON courses USING (owner_user_id = NULLIF(current_setting('app.user_id', true), '')::uuid);
DROP POLICY IF EXISTS course_topics_owner_policy ON course_topics;
CREATE POLICY course_topics_owner_policy ON course_topics USING (EXISTS (SELECT 1 FROM courses c WHERE c.id = course_id AND c.owner_user_id = NULLIF(current_setting('app.user_id', true), '')::uuid));
DROP POLICY IF EXISTS lecture_weeks_owner_policy ON lecture_weeks;
CREATE POLICY lecture_weeks_owner_policy ON lecture_weeks USING (EXISTS (SELECT 1 FROM courses c WHERE c.id = course_id AND c.owner_user_id = NULLIF(current_setting('app.user_id', true), '')::uuid));
DROP POLICY IF EXISTS course_documents_owner_policy ON course_documents;
CREATE POLICY course_documents_owner_policy ON course_documents USING (EXISTS (SELECT 1 FROM courses c WHERE c.id = course_id AND c.owner_user_id = NULLIF(current_setting('app.user_id', true), '')::uuid));
DROP POLICY IF EXISTS course_past_questions_owner_policy ON course_past_questions;
CREATE POLICY course_past_questions_owner_policy ON course_past_questions USING (EXISTS (SELECT 1 FROM courses c WHERE c.id = course_id AND c.owner_user_id = NULLIF(current_setting('app.user_id', true), '')::uuid));
DROP POLICY IF EXISTS course_recordings_owner_policy ON course_recordings;
CREATE POLICY course_recordings_owner_policy ON course_recordings USING (EXISTS (SELECT 1 FROM courses c WHERE c.id = course_id AND c.owner_user_id = NULLIF(current_setting('app.user_id', true), '')::uuid));
DROP POLICY IF EXISTS personal_notes_owner_policy ON personal_notes;
CREATE POLICY personal_notes_owner_policy ON personal_notes USING (user_id = NULLIF(current_setting('app.user_id', true), '')::uuid);
DROP POLICY IF EXISTS learning_progress_owner_policy ON learning_progress;
CREATE POLICY learning_progress_owner_policy ON learning_progress USING (user_id = NULLIF(current_setting('app.user_id', true), '')::uuid);
