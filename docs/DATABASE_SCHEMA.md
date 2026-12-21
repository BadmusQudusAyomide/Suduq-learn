# Suduq Learn / ExamPrep — Database Schema

PostgreSQL is the source of truth. All tables should use UUID/UUIDv7-style IDs, UTC timestamps, soft deletion where recovery matters, and foreign keys. Names below are logical; exact SQL types and indexes belong in migrations.

## 1. Identity and authorization

### `users`

`id`, `email`, `display_name`, `avatar_url`, `locale`, `timezone`, `created_at`, `updated_at`, `deleted_at`.

### `auth_identities`

`id`, `user_id`, `provider`, `provider_subject`, `email_verified_at`, timestamps. Unique `(provider, provider_subject)`.

### `sessions`

`id`, `user_id`, `token_hash`, `expires_at`, `revoked_at`, device metadata, timestamps.

### `courses`

`id`, `owner_user_id`, `code`, `title`, `institution`, `department`, `description`, `exam_at`, `status`, `settings_json`, timestamps, `archived_at`.

### `course_members`

`course_id`, `user_id`, `role` (`owner`, `manager`, `contributor`, `viewer`), `joined_at`, `revoked_at`. Unique `(course_id, user_id)`. Owner is also represented here or enforced by a database rule; choose one canonical implementation and test it.

### `course_invitations`

`id`, `course_id`, inviter, invitee email, role, token hash, status, expires_at, accepted_by, timestamps. Never expose raw token after creation.

## 2. Materials and retrieval

### `files`

`id`, `owner_user_id`, `storage_provider`, `provider_key`, `mime_type`, `byte_size`, checksum, status, retention policy, timestamps.

### `course_materials`

`id`, `course_id`, `file_id`, `uploaded_by`, `title`, `material_type`, `visibility`, `processing_status`, `page_count`, `metadata_json`, timestamps.

### `material_pages`

`id`, `material_id`, `page_number`, `slide_number`, `text`, `layout_json`, `thumbnail_file_id`, checksum.

### `material_chunks`

`id`, `material_id`, `page_id`, `chunk_index`, `text`, token estimate, `embedding vector(...)`, metadata JSON, embedding model, timestamps. Index with pgvector (HNSW or IVFFlat after measuring data size).

### `source_citations`

Reusable citation references: `id`, `material_id`, `page_id`, locator JSON, quoted text, checksum. Generated responses refer to these IDs rather than inventing citation URLs.

## 3. Tutor and AI audit

### `tutor_threads`, `tutor_messages`

Thread belongs to `course_id` and `user_id`. Messages store role, sanitized content, status, model config snapshot, token usage, and timestamps. Assistant messages have a child `tutor_message_citations` table linking to source citations.

### `ai_runs`

Operation type, requested by, course, provider, model ID, prompt/template version, input/output token counts, latency, status, error class, and cost estimate. Do not store secrets or unnecessary raw prompts.

## 4. Practice and learning

### `question_sets`, `questions`, `question_options`

Question sets belong to course/material context. Questions have type, difficulty, source citations, rubric JSON, answer JSON, and generation provenance. Options are separate for objective questions.

### `assessment_attempts`, `assessment_responses`, `assessment_feedback`

Attempt belongs to user and course. Responses preserve submitted answer, answer key version, marks, and feedback. Feedback includes rubric criteria and cited evidence where applicable.

### `flashcard_decks`, `flashcards`, `flashcard_reviews`

Deck and card belong to course; reviews belong to user. Store scheduling fields (due date, interval, ease/stability, repetitions, last rating) and an algorithm version.

### `learning_events`, `user_course_metrics`, `weaknesses`

Append-only events record practice, review, and tutor actions. Metrics and weaknesses are derived per `(user_id, course_id)`, never at course-global scope.

### `study_plans`, `study_plan_items`

Private to `(user_id, course_id)`. Items include target concept, activity type, scheduled window, priority, completion state, and originating weakness/event IDs.

## 5. Past questions, media, and jobs

### `past_question_sets`, `past_questions`

Store exam metadata, extracted question text, topic classification, marks, year, source citations, and confidence.

### `recordings`, `transcripts`, `transcript_segments`

Recording belongs to user/course and references a private file. Transcript stores language, model, status, and version. Segments store start/end milliseconds, speaker label if available, text, and source recording offset.

### `jobs`

`id`, type, deduplication key, entity IDs, status, attempt count, payload JSON, progress, error JSON, available_at, started_at, completed_at. Enforce idempotency in workers.

### `notifications`, `audit_logs`

Notifications are user-scoped. Audit logs capture invitation changes, sharing changes, deletion/export, admin access, and security-relevant AI operations.

## 6. Privacy invariants

1. Every personal learning table has `user_id` and `course_id` or reaches them through a constrained foreign-key path.
2. Course membership grants access to course/material rows only.
3. No query for course analytics may omit the requesting user filter.
4. Vector search always filters by authorized course/material IDs before similarity ranking.
5. Material sharing never joins to another user's attempts, weaknesses, or plan.

