CREATE TABLE IF NOT EXISTS group_quiz_sessions (id UUID PRIMARY KEY DEFAULT gen_random_uuid(), course_id UUID NOT NULL REFERENCES courses(id) ON DELETE CASCADE, host_user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE, title TEXT NOT NULL, created_at TIMESTAMPTZ NOT NULL DEFAULT now());
CREATE TABLE IF NOT EXISTS group_leaderboard_scores (id UUID PRIMARY KEY DEFAULT gen_random_uuid(), course_id UUID NOT NULL REFERENCES courses(id) ON DELETE CASCADE, user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE, session_id UUID REFERENCES group_quiz_sessions(id) ON DELETE SET NULL, score NUMERIC(8,2) NOT NULL, recorded_at TIMESTAMPTZ NOT NULL DEFAULT now());
ALTER TABLE group_quiz_sessions ENABLE ROW LEVEL SECURITY;
ALTER TABLE group_leaderboard_scores ENABLE ROW LEVEL SECURITY;
DROP POLICY IF EXISTS group_quiz_sessions_policy ON group_quiz_sessions;
DROP POLICY IF EXISTS group_leaderboard_scores_policy ON group_leaderboard_scores;
CREATE POLICY group_quiz_sessions_policy ON group_quiz_sessions USING (app_can_access_course(course_id)) WITH CHECK (app_can_access_course(course_id));
CREATE POLICY group_leaderboard_scores_policy ON group_leaderboard_scores USING (app_can_access_course(course_id)) WITH CHECK (app_can_access_course(course_id));
