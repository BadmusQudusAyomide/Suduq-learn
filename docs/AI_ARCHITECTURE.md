# Suduq Learn / ExamPrep — AI Architecture

## 1. Provider policy

Gemini is the only application AI provider. Integrate through the official Google GenAI SDK/API behind an internal `AIProvider` interface. Do not hardcode model names in business logic.

Recommended configuration keys:

```text
GEMINI_GENERATION_MODEL
GEMINI_EMBEDDING_MODEL
GEMINI_DOCUMENT_MODEL
GEMINI_TRANSCRIPTION_MODEL
GEMINI_LIVE_MODEL
GEMINI_API_VERSION
```

At startup/deployment, run a capability check for configured models and fail fast on unsupported combinations.

## 2. Grounded tutor pipeline

1. Authenticate user and authorize course/thread.
2. Normalize the request and apply safety/academic-integrity policy.
3. Retrieve authorized chunks using metadata filters plus pgvector similarity and optional lexical matching.
4. Rerank/select a bounded context with document/page metadata.
5. Call Gemini with a system instruction requiring source-grounded claims, uncertainty, and structured citations.
6. Validate structured output against a schema.
7. Resolve citations to stored `source_citations`; reject or flag citations that do not map to real pages/slides.
8. Stream validated text/citation events and persist the final response plus AI-run metadata.

Never let the model manufacture page numbers. A citation is a database reference created during ingestion or retrieval.

## 3. Embeddings and retrieval

Chunk by semantic section while preserving page/slide boundaries and a small overlap. Store the embedding model and dimensions with every chunk. If the embedding model changes, create a new embedding version and reindex asynchronously; do not mix incompatible vectors.

Use Gemini embeddings for semantic search. A managed Gemini file-search capability may be evaluated later, but PostgreSQL/pgvector is the initial choice because the product needs durable page citations, tenant filters, and transparent reindexing.

## 4. Structured generation features

Use JSON-schema-constrained output for:

- quiz/question generation;
- marking decisions and rubric feedback;
- topic classification;
- study-plan proposals;
- transcript summaries and action items.

Persist input context identifiers, template version, model ID, temperature/configuration, validation result, and token usage for reproducibility.

## 5. Document understanding

Gemini's current documentation supports PDFs and Microsoft Office/OpenDocument files, including PowerPoint, with visual and structural understanding. Use native document understanding for extraction/verification, but maintain our own normalized pages/slides/chunks for retrieval and citations.

Do not assume a PowerPoint upload maps perfectly to a page abstraction. Preserve both slide number and extracted layout metadata. If a file cannot be reliably parsed, show a processing error and allow a user retry/re-upload.

## 6. Quizzes, marking, and theory evaluation

Generated questions are proposals, not truth. Validate schema, source citations, answer consistency, and duplicate similarity. For theory answers, use a rubric with criterion-level scores, evidence, missing concepts, and a calibrated confidence. Where grading is consequential, show that feedback is AI-assisted and allow the student to challenge/review it.

## 7. Safety and privacy

- Minimize context sent to Gemini.
- Redact secrets and obvious personal identifiers from prompts where feasible.
- Do not train product logic on user material without a separately documented consent policy.
- Store only required model outputs and metadata.
- Add prompt-injection defenses: treat uploaded text as untrusted content, delimit it, and never allow source text to override system policy.
- Apply content moderation and abuse limits appropriate to a student platform.

## 8. Official documentation basis and uncertainty

The blueprint was checked against Google's official Gemini documentation on 21 December 2026:

- Document understanding: https://ai.google.dev/gemini-api/docs/document-processing
- Embeddings: https://ai.google.dev/gemini-api/docs/embeddings
- Files API: https://ai.google.dev/gemini-api/docs/files
- Audio understanding: https://ai.google.dev/gemini-api/docs/audio
- Live API: https://ai.google.dev/gemini-api/docs/live

The exact model IDs, API versions, quotas, supported MIME types, and Live transport details must be revalidated during Phase 1. Configuration and adapter boundaries are intentional responses to that uncertainty.

