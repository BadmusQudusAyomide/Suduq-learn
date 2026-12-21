CREATE TABLE IF NOT EXISTS learning_events (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(), owner_user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  course_id UUID NOT NULL REFERENCES courses(id) ON DELETE CASCADE, topic_id UUID REFERENCES course_topics(id) ON DELETE SET NULL,
  event_type TEXT NOT NULL CHECK (event_type IN ('quiz_answer','theory_mark','flashcard_review','study_session','revision_complete')),
  correct BOOLEAN, difficulty TEXT CHECK (difficulty IN ('easy','medium','hard')), score NUMERIC(8,2), max_score NUMERIC(8,2),
  response_seconds INTEGER, metadata JSONB NOT NULL DEFAULT '{}', occurred_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS learning_events_owner_course ON learning_events(owner_user_id,course_id,occurred_at DESC);

CREATE TABLE IF NOT EXISTS topic_mastery (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(), owner_user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  course_id UUID NOT NULL REFERENCES courses(id) ON DELETE CASCADE, topic_id UUID NOT NULL REFERENCES course_topics(id) ON DELETE CASCADE,
  accuracy_score NUMERIC(5,2) NOT NULL DEFAULT 0, difficulty_score NUMERIC(5,2) NOT NULL DEFAULT 0,
  recall_score NUMERIC(5,2) NOT NULL DEFAULT 0, recency_score NUMERIC(5,2) NOT NULL DEFAULT 0,
  consistency_score NUMERIC(5,2) NOT NULL DEFAULT 0, mastery_score NUMERIC(5,2) NOT NULL DEFAULT 0,
  confidence_level TEXT NOT NULL DEFAULT 'building', attempts INTEGER NOT NULL DEFAULT 0,
  last_success_at TIMESTAMPTZ, next_review_at TIMESTAMPTZ NOT NULL DEFAULT now(), updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  UNIQUE(owner_user_id,course_id,topic_id)
);
CREATE INDEX IF NOT EXISTS topic_mastery_owner_course ON topic_mastery(owner_user_id,course_id,next_review_at);

CREATE TABLE IF NOT EXISTS study_tasks (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(), owner_user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  course_id UUID NOT NULL REFERENCES courses(id) ON DELETE CASCADE, topic_id UUID REFERENCES course_topics(id) ON DELETE SET NULL,
  task_type TEXT NOT NULL CHECK (task_type IN ('review','practice','flashcard','study')), title TEXT NOT NULL,
  scheduled_date DATE NOT NULL, estimated_minutes INTEGER NOT NULL CHECK (estimated_minutes > 0), priority INTEGER NOT NULL DEFAULT 50,
  status TEXT NOT NULL DEFAULT 'pending' CHECK (status IN ('pending','completed','skipped')), source TEXT NOT NULL DEFAULT 'planner',
  created_at TIMESTAMPTZ NOT NULL DEFAULT now(), completed_at TIMESTAMPTZ
);
CREATE INDEX IF NOT EXISTS study_tasks_owner_date ON study_tasks(owner_user_id,scheduled_date,status);
CREATE TABLE IF NOT EXISTS study_time_sessions (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(), owner_user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  course_id UUID NOT NULL REFERENCES courses(id) ON DELETE CASCADE, started_at TIMESTAMPTZ NOT NULL, ended_at TIMESTAMPTZ NOT NULL,
  duration_seconds INTEGER NOT NULL CHECK (duration_seconds >= 0)
);
ALTER TABLE learning_events ENABLE ROW LEVEL SECURITY;
ALTER TABLE topic_mastery ENABLE ROW LEVEL SECURITY;
ALTER TABLE study_tasks ENABLE ROW LEVEL SECURITY;
ALTER TABLE study_time_sessions ENABLE ROW LEVEL SECURITY;
DO $$ DECLARE t TEXT; BEGIN FOREACH t IN ARRAY ARRAY['learning_events','topic_mastery','study_tasks','study_time_sessions'] LOOP EXECUTE format('DROP POLICY IF EXISTS %I ON %I',t||'_owner_policy',t); EXECUTE format('CREATE POLICY %I ON %I USING (owner_user_id = NULLIF(current_setting(''app.user_id'', true), '''')::uuid) WITH CHECK (owner_user_id = NULLIF(current_setting(''app.user_id'', true), '''')::uuid)',t||'_owner_policy',t); END LOOP; END $$;
