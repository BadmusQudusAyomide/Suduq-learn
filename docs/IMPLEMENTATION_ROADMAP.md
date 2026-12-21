# Suduq Learn / ExamPrep — Implementation Roadmap

## Phase 0 — Discovery and blueprint

Completed by these documents. Confirm product decisions, infrastructure budget, supported institutions/file types, privacy posture, and the first release boundary.

## Phase 1 — Foundation and vertical slice

1. Create repository structure, local development environment, CI, formatting, linting, migrations, and secrets conventions.
2. Implement Go API shell, React/Vite shell, PostgreSQL connection, queue abstraction, object-storage abstraction, and health checks.
3. Implement authentication, sessions, users, courses, membership, and ownership tests.
4. Build a vertical slice: create course → upload one PDF → process → retrieve a page → ask one grounded question with a citation.
5. Add request IDs, audit events, usage logging, and authorization test fixtures.

Exit criteria: two users can create identically named courses with no data crossover; a source citation resolves to the correct page; failed jobs are retryable.

## Phase 2 — Materials and tutor quality

1. Add PDF and PowerPoint ingestion, normalized pages/slides, chunking, embeddings, pgvector retrieval, and reindexing.
2. Add material search, previews, processing progress, retry/delete flows, and file security checks.
3. Add tutor threads, streaming, citations, prompt-injection defenses, and feedback collection.

Exit criteria: representative lecture packs produce stable citations and acceptable retrieval quality measured by a small evaluation set.

## Phase 3 — Practice loop

1. Add question-set generation, schema validation, editing, quiz attempts, marking, and feedback.
2. Add flashcards, review scheduling, and immutable learning events.
3. Add topic mastery, weaknesses, and progress views with privacy tests.

Exit criteria: a student can study, submit, review feedback, and see a useful next action without manual database intervention.

## Phase 4 — Past questions and study planning

1. Parse and classify past questions with source links.
2. Add past-question practice and theory-answer evaluation.
3. Generate editable plans from exam date, availability, progress, and weaknesses.

Exit criteria: plan suggestions are explainable, editable, and never expose another user's learning data.

## Phase 5 — Recordings and asynchronous transcription

1. Add recording upload, audio validation, object storage, and processing jobs.
2. Use Gemini audio capabilities through the Python worker; persist transcript segments and timestamps.
3. Add synchronized player, search, summaries, and transcript-linked tutor context.

Exit criteria: supported recordings complete asynchronously with clear failure/retry states and accurate playback offsets.

## Phase 6 — Collaboration and real-time voice

1. Add invitation-based material sharing, role management, revocation, and audit history.
2. Add a server-mediated Gemini Live session using short-lived credentials/negotiation.
3. Add voice transcript persistence only when the user chooses to save it.

Exit criteria: collaboration cannot access private progress; voice sessions respect quotas, disconnects, consent, and model availability.

## Phase 7 — Hardening and launch

Load testing, security review, authorization/property tests, privacy review, backups/restore drills, cost controls, accessibility audit, observability, support tooling, and staged rollout.

## Recommended implementation order

Identity and course isolation → material upload/processing → citation-grounded tutor → practice/learning loop → past questions/study plans → recordings/transcription → collaboration → real-time voice → scale and polish.

## Main technical risks

- Cross-tenant data leakage through retrieval filters or derived analytics.
- Citation hallucination or weak document parsing, especially in slides and scanned PDFs.
- Gemini model/API changes, quota limits, latency, and cost.
- Long-running worker failures and duplicate processing.
- Audio quality, language/accent variation, and browser real-time transport complexity.
- Cloudinary retention/large-file/privacy fit.
- AI marking being over-trusted by students.
- Scope expansion before the core study loop is reliable.

