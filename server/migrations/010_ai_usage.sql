CREATE TABLE IF NOT EXISTS ai_usage (id UUID PRIMARY KEY DEFAULT gen_random_uuid(), owner_user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE, course_id UUID REFERENCES courses(id) ON DELETE CASCADE, feature TEXT NOT NULL, model TEXT NOT NULL, input_tokens INTEGER NOT NULL DEFAULT 0, output_tokens INTEGER NOT NULL DEFAULT 0, created_at TIMESTAMPTZ NOT NULL DEFAULT now());
CREATE INDEX IF NOT EXISTS ai_usage_owner_created_idx ON ai_usage(owner_user_id,created_at DESC);
ALTER TABLE ai_usage ENABLE ROW LEVEL SECURITY;
DROP POLICY IF EXISTS ai_usage_owner_policy ON ai_usage;
CREATE POLICY ai_usage_owner_policy ON ai_usage USING (owner_user_id=NULLIF(current_setting('app.user_id',true),'')::uuid) WITH CHECK (owner_user_id=NULLIF(current_setting('app.user_id',true),'')::uuid);
