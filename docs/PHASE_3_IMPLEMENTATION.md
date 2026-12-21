# Phase 3 — Document Processing and Gemini Knowledge Engine

## Delivered

- Neon migration `002_document_knowledge_engine.sql` enables `pgvector` and creates private document pages, chunks, processing jobs, and AI usage records.
- Uploads accept PDF, PPTX, DOCX, and TXT through the Go API. Files are stored under generated private keys with a 50 MB default limit and SHA-256 checksum.
- Upload requests return `202 Accepted` with a document and queued job. The request never performs extraction or embedding work.
- The Python worker extracts PDF pages and PowerPoint slides, preserves locations, creates logical pages for DOCX/TXT, chunks text, calls Gemini embeddings, and records processing failures without logging document contents.
- Retrieval is course- and owner-scoped and combines cosine similarity with PostgreSQL keyword ranking. Results carry citations from database page/slide metadata.
- Row-level security policies protect documents, pages, chunks, jobs, and AI runs using `app.user_id`.
- Worker tests cover PDF extraction, PPTX slide preservation, DOCX/TXT extraction, chunk metadata, ranking, citation validity, and missing-information behavior.

## API surface

- `POST /api/v1/courses/{courseId}/documents` — multipart upload (`file`, `category`, optional `title`, `lectureWeekId`).
- `GET /api/v1/courses/{courseId}/documents` — owner-scoped document list.
- `GET /api/v1/documents/{documentId}` — document status.
- `GET /api/v1/jobs/{jobId}` — processing status.
- `POST /api/v1/courses/{courseId}/knowledge` — semantic and keyword retrieval (`query`, optional `limit`).

## Configuration

Set `GEMINI_API_KEY` before starting the worker or calling knowledge retrieval. Model and vector dimensions are configurable with `GEMINI_EMBEDDING_MODEL` and `GEMINI_EMBEDDING_DIMENSIONS`; the default is `gemini-embedding-2` at 768 dimensions. The database migration and worker must use the same dimension setting.

Start the services with:

```text
npm run server:start
npm run worker:start
```

## Verification

- `npm run db:migrate` applied both migrations to Neon successfully.
- `go test ./...` passes.
- `python -m pytest worker/tests -q` passes all 4 tests.
- The live Gemini embedding call remains intentionally unexecuted until `GEMINI_API_KEY` is configured; this avoids an unapproved billable external call. The request/retry adapter and worker path are ready for that smoke test.

## Official Gemini decisions

The implementation follows Google's current embedding guidance: document text is sent with a document prefix, queries use the search-query prefix, and output dimensionality is explicitly configured. See [Gemini embeddings](https://ai.google.dev/gemini-api/docs/embeddings) and [Gemini document processing](https://ai.google.dev/gemini-api/docs/document-processing).
