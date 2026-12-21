# Phase 5 — Practice Centre and Assessment Engine

Implemented the persistent practice-examination workflow.

## Delivered

- Neon schema for practice sets, questions, resumable attempts, saved answers, flashcard decks, cards, and reviews.
- Course-owner row-level security on all assessment tables.
- Gemini-backed practice generation from course retrieval results with configurable difficulty, count, question type, and topic scope.
- Objective marking is deterministic in Go for multiple choice, true/false, and fill-in-the-blank questions, including accepted answer variants.
- Short answer, theory, calculation, and scenario questions are marked against a Gemini-generated rubric. The marking prompt explicitly allows valid alternative wording and returns marks, feedback, and missing concepts.
- Browser-refresh-safe attempts: every answer is saved immediately and active attempt state remains in Neon.
- Examination timer, question navigation, mark allocation, review state, submission, and result report UI.
- Flashcard persistence primitives and due-card scheduling are included in the database/store layer.

## API

- `POST /api/v1/courses/{courseId}/practice`
- `POST /api/v1/practice-sets/{setId}` — start or resume an attempt
- `GET /api/v1/practice-sets/{setId}/questions`
- `GET /api/v1/attempts/{attemptId}`
- `PUT /api/v1/attempts/{attemptId}/answers`
- `POST /api/v1/attempts/{attemptId}/submit`

## Verification

- Migration `004_assessment_engine.sql` applied successfully to Neon.
- Go tests passed.
- Frontend TypeScript/Vite build passed.

Gemini must be configured with `GEMINI_API_KEY` for generated question sets and open-ended marking. Objective marking itself is backend-deterministic once a question set exists.

The assessment generation follows Google’s [Gemini structured output guidance](https://ai.google.dev/gemini-api/docs/structured-output); the current Go adapter validates the returned JSON before persisting questions.
