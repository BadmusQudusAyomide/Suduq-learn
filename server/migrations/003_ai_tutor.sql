CREATE TABLE IF NOT EXISTS tutor_conversations (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  owner_user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  course_id UUID NOT NULL REFERENCES courses(id) ON DELETE CASCADE,
  title TEXT NOT NULL DEFAULT 'New conversation',
  created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  deleted_at TIMESTAMPTZ
);
CREATE INDEX IF NOT EXISTS tutor_conversations_owner_course_idx ON tutor_conversations(owner_user_id, course_id, updated_at DESC);

CREATE TABLE IF NOT EXISTS tutor_messages (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  conversation_id UUID NOT NULL REFERENCES tutor_conversations(id) ON DELETE CASCADE,
  owner_user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  course_id UUID NOT NULL REFERENCES courses(id) ON DELETE CASCADE,
  role TEXT NOT NULL CHECK (role IN ('user','assistant')),
  content TEXT NOT NULL,
  explanation_mode TEXT,
  citations JSONB NOT NULL DEFAULT '[]'::jsonb,
  model TEXT,
  input_tokens INTEGER NOT NULL DEFAULT 0,
  output_tokens INTEGER NOT NULL DEFAULT 0,
  created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS tutor_messages_conversation_idx ON tutor_messages(conversation_id, created_at);

ALTER TABLE tutor_conversations ENABLE ROW LEVEL SECURITY;
ALTER TABLE tutor_messages ENABLE ROW LEVEL SECURITY;
DROP POLICY IF EXISTS tutor_conversations_owner_policy ON tutor_conversations;
CREATE POLICY tutor_conversations_owner_policy ON tutor_conversations
  USING (owner_user_id = NULLIF(current_setting('app.user_id', true), '')::uuid)
  WITH CHECK (owner_user_id = NULLIF(current_setting('app.user_id', true), '')::uuid);
DROP POLICY IF EXISTS tutor_messages_owner_policy ON tutor_messages;
CREATE POLICY tutor_messages_owner_policy ON tutor_messages
  USING (owner_user_id = NULLIF(current_setting('app.user_id', true), '')::uuid)
  WITH CHECK (owner_user_id = NULLIF(current_setting('app.user_id', true), '')::uuid);
