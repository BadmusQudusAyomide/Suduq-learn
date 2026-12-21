# Suduq Learn / ExamPrep — Product Requirements

## 1. Purpose

Suduq Learn (SL) is a personalised examination-preparation platform for university students. It turns course materials and past questions into a private, source-grounded study environment that helps a student understand concepts, practise, identify weaknesses, and prepare deliberately for an examination.

This document is a Phase 0 product baseline. It describes the first production architecture, not every possible future feature.

## 2. Product principles

- **Private by default:** a course, its materials, progress, attempts, weaknesses, and study plans belong to an owner unless explicitly shared.
- **Grounded over impressive:** answers should cite course sources and clearly distinguish source evidence from inference.
- **Practice is measurable:** quizzes, flashcards, theory answers, and past-question work produce durable progress records.
- **Assist, do not replace learning:** the tutor should explain, question, hint, and assess rather than simply reveal answers.
- **Accessible and calm:** the interface should support focused study, mobile use, keyboard navigation, and slow or failed network conditions.

## 3. Personas and permissions

### Student

Creates courses, uploads materials, studies, asks the tutor questions, practises, reviews analytics, and builds study plans.

### Invited collaborator

Gets only the permissions granted for a specific course: viewer, contributor, or manager. Collaboration never grants access to another student's personal progress or plans.

### Platform administrator

Handles abuse reports, operational settings, model configuration, quotas, and support workflows. Administrators should not casually read private course content; access must be audited and limited.

## 4. MVP scope

1. Authentication and account settings.
2. Independent course workspaces with course metadata, exam date, and ownership.
3. Upload and process PDF, PowerPoint, and common lecture document formats.
4. Source-grounded course chat with page/slide citations.
5. Generated quizzes with marking and attempt history.
6. Flashcards, spaced-review scheduling, and active-recall sessions.
7. Past examination question upload, classification, and practice mode.
8. Theory-answer submission with rubric-based feedback.
9. Study plan generation and editable tasks.
10. Lecture recording upload, asynchronous transcription, searchable transcript, and transcript-linked notes.
11. Course invitations and material sharing with private personal progress.
12. Usage limits, job status, error states, audit logs, and deletion/export controls.

## 5. Later scope

- Browser-based real-time voice tutor.
- Shared annotation and discussion threads.
- Institution-level course templates.
- Mobile-native clients.
- Offline downloads and advanced cohort analytics.

## 6. Core user journeys

### Create and prepare a course

Sign up → create course → add exam date and learning preferences → upload material → monitor processing → inspect extracted sources → ask grounded questions → generate a study plan.

### Practise

Choose quiz, flashcards, past questions, or theory answer → complete attempt → receive marking and explanations → record mastery and weaknesses → schedule review.

### Collaborate safely

Owner creates invitation → recipient accepts → role grants access to shared course/materials only → each person retains private attempts, mastery, weaknesses, and plan.

## 7. Functional requirements

### Course workspaces

- A student can create, rename, archive, and delete courses.
- Course identity is scoped by an immutable owner/workspace ID, not by course code; two CSC 301 courses are independent.
- Materials have visibility and sharing policy separate from personal learning data.

### AI tutor

- Answers are grounded in selected course sources when available.
- Citations identify document, page or slide, and a source fragment ID.
- The tutor says when evidence is insufficient.
- Conversations are private to their owner unless a future explicit sharing feature says otherwise.

### Assessments and learning data

- Generated content is versioned with its prompt/model metadata.
- Attempts are immutable event records with derived summaries.
- Marking feedback is explainable and never silently overwrites a prior attempt.
- Students can correct an inaccurate weakness signal or dismiss it.

### Media

- Uploads are virus-scanned, type-validated, size-limited, and stored privately.
- Lecture audio is processed asynchronously and is never required to be sent to the browser through the API server.
- Transcripts retain time ranges and, where available, speaker segments.

## 8. Non-functional requirements

- Tenant isolation at every authorization boundary.
- PostgreSQL transactions for ownership, invitations, attempts, and job state.
- Idempotent background jobs and safe retry policies.
- Structured logs, request IDs, metrics, tracing, and AI usage accounting.
- Encryption in transit and at rest; secrets only in a secrets manager/environment.
- WCAG 2.2 AA target for core flows.
- Initial target: p95 API latency under 500 ms for non-AI reads; streaming for long AI responses.
- Rate limits and spend limits per user, course, and operation.

## 9. Success measures

- Time from course creation to first useful grounded answer.
- Material processing success rate and citation accuracy.
- Practice completion and review retention.
- Improvement in repeated past-question performance.
- Tutor helpfulness and groundedness ratings.
- Voice/transcription job completion rate.
- Zero cross-course or cross-user private-data leaks.

## 10. Open product decisions

- Initial institution/country and grading conventions.
- Supported file-size and audio-duration limits by plan.
- Whether collaboration is MVP or a controlled beta.
- Whether generated quizzes are editable before publication.
- Subscription, payment, and quota policy.

