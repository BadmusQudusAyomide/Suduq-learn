# Suduq Learn / ExamPrep — API Design

Use versioned REST for resource operations, SSE for streamed tutor output/job progress, and WebSocket/WebRTC-compatible session negotiation for live voice. JSON uses consistent `data`, `meta`, and `error` envelopes. Every request has a correlation ID.

## 1. Authentication

```text
POST   /api/v1/auth/register
POST   /api/v1/auth/login
POST   /api/v1/auth/logout
GET    /api/v1/me
PATCH  /api/v1/me
```

Prefer secure, httpOnly session cookies for the browser. If a separate mobile client requires tokens, use short-lived access tokens and rotating refresh tokens.

## 2. Courses and sharing

```text
GET    /api/v1/courses
POST   /api/v1/courses
GET    /api/v1/courses/{courseId}
PATCH  /api/v1/courses/{courseId}
DELETE /api/v1/courses/{courseId}
GET    /api/v1/courses/{courseId}/members
POST   /api/v1/courses/{courseId}/invitations
POST   /api/v1/invitations/{token}/accept
PATCH  /api/v1/courses/{courseId}/members/{userId}
DELETE /api/v1/courses/{courseId}/members/{userId}
```

Every endpoint performs membership and role checks server-side. Invitation tokens are single-use and expire.

## 3. Materials and jobs

```text
POST   /api/v1/courses/{courseId}/materials/upload-init
POST   /api/v1/courses/{courseId}/materials
GET    /api/v1/courses/{courseId}/materials
GET    /api/v1/materials/{materialId}
DELETE /api/v1/materials/{materialId}
GET    /api/v1/materials/{materialId}/pages/{pageNumber}
GET    /api/v1/jobs/{jobId}
GET    /api/v1/jobs/{jobId}/events       # SSE
```

Use direct-to-storage upload when possible, with an API-issued signed upload target and a completion callback. The API creates the processing job only after checksum/type validation.

## 4. Tutor

```text
POST   /api/v1/courses/{courseId}/tutor/threads
GET    /api/v1/courses/{courseId}/tutor/threads
GET    /api/v1/tutor/threads/{threadId}
POST   /api/v1/tutor/threads/{threadId}/messages
POST   /api/v1/tutor/threads/{threadId}/messages:stream  # SSE
```

Request fields include question, source scope, response mode (`explain`, `hint`, `practice`), and optional selected citation context. Response events include text deltas, citations, usage, and final status. The server must not stream uncited claims as if they were sourced.

## 5. Practice

```text
POST   /api/v1/courses/{courseId}/question-sets:generate
GET    /api/v1/courses/{courseId}/question-sets
POST   /api/v1/question-sets/{setId}/attempts
POST   /api/v1/attempts/{attemptId}/responses
POST   /api/v1/attempts/{attemptId}:submit
GET    /api/v1/attempts/{attemptId}
POST   /api/v1/courses/{courseId}/flashcard-decks:generate
GET    /api/v1/courses/{courseId}/review/next
POST   /api/v1/flashcards/{cardId}/reviews
POST   /api/v1/courses/{courseId}/theory-submissions
```

Generation and marking that may take more than a short request should return `202 Accepted` with a job ID. Attempts use optimistic locking/version fields to prevent duplicate submissions.

## 6. Past questions and study plans

```text
POST   /api/v1/courses/{courseId}/past-questions/upload-init
GET    /api/v1/courses/{courseId}/past-questions
POST   /api/v1/past-questions/{id}:classify
POST   /api/v1/courses/{courseId}/study-plans:generate
GET    /api/v1/courses/{courseId}/study-plan
PATCH  /api/v1/study-plan-items/{id}
```

## 7. Recordings and voice

```text
POST   /api/v1/courses/{courseId}/recordings/upload-init
POST   /api/v1/recordings/{recordingId}:process
GET    /api/v1/recordings/{recordingId}
GET    /api/v1/recordings/{recordingId}/transcript
POST   /api/v1/courses/{courseId}/voice-sessions
POST   /api/v1/voice-sessions/{sessionId}:token
```

The live-session endpoint returns a short-lived, scoped session credential or server-mediated connection details; Gemini API keys are never sent to the browser.

## 8. Errors and security

Use stable machine-readable codes such as `COURSE_FORBIDDEN`, `MATERIAL_NOT_READY`, `QUOTA_EXCEEDED`, and `AI_TEMPORARILY_UNAVAILABLE`. Avoid leaking whether another user's resource exists. Apply request size limits, rate limits, content validation, CSRF protection for cookie-authenticated mutations, and idempotency keys on uploads, generation, and submission.

