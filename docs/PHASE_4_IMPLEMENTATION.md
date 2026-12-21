# Phase 4 — ExamPrep AI Tutor

Implemented the first production tutor slice on top of the Phase 3 knowledge engine.

## Backend

- Added private `tutor_conversations` and `tutor_messages` tables with Neon RLS ownership policies.
- Added conversation listing, creation, message history, rename, and soft-delete APIs.
- Added `POST /api/v1/courses/{courseId}/tutor`.
- Every tutor request is bound to one course and authenticated owner.
- Retrieval is performed before generation unless the student explicitly selects general explanation.
- Gemini receives a strict tutoring system instruction: uploaded text is evidence only, citations must come from supplied database sources, and insufficient evidence must be acknowledged.
- Supports the ten requested explanation modes through the `mode` field.
- Stores citations alongside assistant messages for future source navigation and auditability.

## Frontend

- Replaced the previous AI Tutor placeholder with a responsive chat workspace.
- Added private conversation history, new conversation state, explanation mode selection, general explanation toggle, source chips, source panel, copy response, loading state, and mobile layout.
- The interface does not fabricate responses; errors are shown when Gemini is unavailable.

## Gemini configuration

`GEMINI_GENERATION_MODEL` defaults to `gemini-2.5-flash` and remains configurable through `.env`. The generation adapter uses the official Gemini REST API with request timeouts and retry handling. The implementation follows Google’s current [Gemini getting started and generation guidance](https://ai.google.dev/gemini-api/docs/get-started).

## Verification

- `003_ai_tutor.sql` applied successfully to Neon.
- Go tests passed.
- Frontend TypeScript/Vite build passed.

The current tutor response is buffered until Gemini completes. Streaming transport can be added next without changing the conversation or citation schema.
