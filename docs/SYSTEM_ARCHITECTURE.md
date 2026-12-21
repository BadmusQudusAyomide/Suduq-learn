# Suduq Learn / ExamPrep — System Architecture

## 1. Architecture summary

Use a modular monolith for the initial product, with a separate Python worker service for document/media processing. This keeps the first deployment understandable while preserving boundaries that can later become services.

```text
Browser (React/Vite)
        │ HTTPS / SSE / WebSocket
Go API application ───── PostgreSQL + pgvector
        │                    │
        ├── Object storage adapter (Cloudinary initially)
        ├── Gemini adapter (server-side only)
        ├── Job queue / worker coordination
        └── Auth/session and authorization
                 │
       Python processing workers
       parse → normalize → chunk → embed → transcribe
```

## 2. Proposed components

### Web application

React, Vite, TypeScript, accessible component primitives, route-level data loading, and responsive layouts. It talks only to the Go API and never receives Gemini credentials.

### Go API

Modules: identity, courses, sharing, materials, tutor, assessments, learning analytics, study plans, media, jobs, notifications, and administration. Use explicit service interfaces and repositories rather than a large undifferentiated handler package.

### PostgreSQL

System of record for identities, authorization, course entities, source metadata, learning records, jobs, and audit events. Enable pgvector for semantic retrieval. Use row-level security as a defense-in-depth measure, while keeping application authorization explicit and tested.

### Object storage

Use a storage interface with Cloudinary as the first adapter. Store private originals and derived artifacts with signed, time-limited URLs. Keep object keys and provider IDs in PostgreSQL; do not make provider URLs the domain model.

### Queue and workers

Use a durable queue with retries, visibility timeouts, dead-letter handling, and idempotency keys. The Python worker handles CPU- and library-heavy parsing/transcription. Go owns job creation and state transitions.

### Gemini integration

One server-side adapter owns model calls, structured output validation, retries, quotas, safety policy, prompt templates, and usage logging. Configuration supplies separate generation, embedding, transcription/document, and live model identifiers.

## 3. Trust boundaries

- Browser is untrusted.
- API validates every resource access against membership and role.
- Worker consumes signed job payloads and rechecks authorization-relevant ownership before writing.
- Gemini receives only the minimum source context required for the operation.
- Private object URLs are short-lived.
- Admin access to private content is explicit, audited, and minimized.

## 4. Deployment shape

Start with one Go API process, one Python worker deployment, PostgreSQL, queue, Cloudinary, and centralized logs/metrics. Separate web, API, worker, and database environments. Add horizontal scaling after measuring queue depth, AI latency, and database contention.

## 5. Architectural decisions

- **Modular monolith first:** avoids premature distributed-systems cost while enforcing domain boundaries.
- **Async processing:** uploads, parsing, embeddings, transcription, and large generation must not block HTTP requests.
- **Hybrid retrieval:** exact source metadata plus pgvector similarity, followed by citation-aware Gemini generation.
- **Immutable learning events:** derived weakness/mastery views can be recomputed without losing history.
- **Provider adapters:** Cloudinary and Gemini can be replaced without rewriting domain code.

## 6. Operational requirements

Use migrations, health/readiness checks, graceful shutdown, database connection limits, request correlation IDs, structured JSON logs, OpenTelemetry-compatible tracing, queue metrics, Gemini token/cost metrics, and alerting for failed jobs and authorization anomalies.

## 7. Known uncertainties

- Cloudinary may be suitable for originals and delivery, but retention, large audio handling, and regional/privacy requirements must be validated before production.
- The exact queue technology is not selected because the repository is empty; Redis-backed jobs are a practical first option, while a managed queue may be preferable at scale.
- Gemini model names and API versions change. Keep them in configuration and run a model-capability smoke test during deployment.

