CREATE TABLE IF NOT EXISTS practice_sets (
 id UUID PRIMARY KEY DEFAULT gen_random_uuid(), owner_user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE, course_id UUID NOT NULL REFERENCES courses(id) ON DELETE CASCADE,
 title TEXT NOT NULL, source_scope TEXT NOT NULL DEFAULT 'course', difficulty TEXT NOT NULL CHECK(difficulty IN ('easy','medium','hard')), question_count INTEGER NOT NULL, created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE TABLE IF NOT EXISTS practice_questions (
 id UUID PRIMARY KEY DEFAULT gen_random_uuid(), set_id UUID NOT NULL REFERENCES practice_sets(id) ON DELETE CASCADE, owner_user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE, course_id UUID NOT NULL REFERENCES courses(id) ON DELETE CASCADE,
 position INTEGER NOT NULL, question_type TEXT NOT NULL CHECK(question_type IN ('multiple_choice','true_false','fill_blank','short_answer','theory','calculation','scenario')), prompt TEXT NOT NULL, options JSONB NOT NULL DEFAULT '[]', answer_key JSONB NOT NULL DEFAULT '{}', rubric JSONB NOT NULL DEFAULT '{}', marks INTEGER NOT NULL DEFAULT 1, topic TEXT, citations JSONB NOT NULL DEFAULT '[]', UNIQUE(set_id,position)
);
CREATE TABLE IF NOT EXISTS assessment_attempts (
 id UUID PRIMARY KEY DEFAULT gen_random_uuid(), owner_user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE, course_id UUID NOT NULL REFERENCES courses(id) ON DELETE CASCADE, set_id UUID NOT NULL REFERENCES practice_sets(id) ON DELETE CASCADE,
 status TEXT NOT NULL DEFAULT 'active' CHECK(status IN ('active','submitted','abandoned')), duration_seconds INTEGER NOT NULL DEFAULT 0, started_at TIMESTAMPTZ NOT NULL DEFAULT now(), submitted_at TIMESTAMPTZ, score NUMERIC(8,2), total_marks INTEGER NOT NULL DEFAULT 0, UNIQUE(owner_user_id,set_id,status)
);
CREATE TABLE IF NOT EXISTS assessment_answers (
 id UUID PRIMARY KEY DEFAULT gen_random_uuid(), attempt_id UUID NOT NULL REFERENCES assessment_attempts(id) ON DELETE CASCADE, question_id UUID NOT NULL REFERENCES practice_questions(id) ON DELETE CASCADE, owner_user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE, answer TEXT NOT NULL DEFAULT '', awarded_marks NUMERIC(8,2), feedback TEXT, missing_concepts JSONB NOT NULL DEFAULT '[]', UNIQUE(attempt_id,question_id)
);
CREATE TABLE IF NOT EXISTS flashcard_decks (id UUID PRIMARY KEY DEFAULT gen_random_uuid(), owner_user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE, course_id UUID NOT NULL REFERENCES courses(id) ON DELETE CASCADE, title TEXT NOT NULL, created_at TIMESTAMPTZ NOT NULL DEFAULT now());
CREATE TABLE IF NOT EXISTS flashcards (id UUID PRIMARY KEY DEFAULT gen_random_uuid(), deck_id UUID NOT NULL REFERENCES flashcard_decks(id) ON DELETE CASCADE, owner_user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE, front TEXT NOT NULL, back TEXT NOT NULL, topic TEXT, due_at TIMESTAMPTZ NOT NULL DEFAULT now(), interval_days INTEGER NOT NULL DEFAULT 1, ease NUMERIC(4,2) NOT NULL DEFAULT 2.5);
CREATE TABLE IF NOT EXISTS flashcard_reviews (id UUID PRIMARY KEY DEFAULT gen_random_uuid(), card_id UUID NOT NULL REFERENCES flashcards(id) ON DELETE CASCADE, owner_user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE, known BOOLEAN NOT NULL, reviewed_at TIMESTAMPTZ NOT NULL DEFAULT now());
CREATE INDEX IF NOT EXISTS practice_sets_owner_idx ON practice_sets(owner_user_id,course_id,created_at DESC);
CREATE INDEX IF NOT EXISTS assessment_attempts_resume_idx ON assessment_attempts(owner_user_id,status,started_at);
CREATE INDEX IF NOT EXISTS flashcards_due_idx ON flashcards(owner_user_id,due_at);
DO $$ DECLARE t TEXT; BEGIN FOREACH t IN ARRAY ARRAY['practice_sets','practice_questions','assessment_attempts','assessment_answers','flashcard_decks','flashcards','flashcard_reviews'] LOOP EXECUTE format('ALTER TABLE %I ENABLE ROW LEVEL SECURITY',t); EXECUTE format('DROP POLICY IF EXISTS %I ON %I',t||'_owner_policy',t); EXECUTE format('CREATE POLICY %I ON %I USING (owner_user_id = NULLIF(current_setting(''app.user_id'', true), '''')::uuid) WITH CHECK (owner_user_id = NULLIF(current_setting(''app.user_id'', true), '''')::uuid)',t||'_owner_policy',t); END LOOP; END $$;
