# ExamPrep

ExamPrep is the Suduq Learn student examination-preparation platform. The current repository contains the Phase 0 architecture documents, the Phase 1 frontend application shell, and the Phase 2 authentication/course workspace service.

## Run locally

```bash
npm install
npm run dev
```

The remaining learning surfaces use mock data from `src/data/mockData.ts`. Document processing, Gemini, and learning persistence are intentionally not connected yet; authentication and course persistence are implemented in the Go Phase 2 API.

The Phase 2 Go API is in `server/`. Apply `server/migrations/001_phase2_auth_courses.sql` to Neon, set `DATABASE_URL` to the Neon pooled connection string, then run `npm run server:start`. See `.env.example`; the frontend uses `VITE_API_BASE_URL` or defaults to `http://127.0.0.1:8787`.

## Build

```bash
npm run build
```

## Frontend structure

- `src/components/` — reusable shell and UI primitives.
- `src/data/` — clearly separated mock data and navigation definitions.
- `src/pages/` — route-level page compositions.
- `src/styles.css` — design tokens, responsive layout, light/dark themes, and component styling.
- `docs/` — approved product, architecture, schema, API, AI, UI, and roadmap documents.
## Phase 3 services

The Go API owns authenticated uploads and course-scoped retrieval. A separate Python worker handles PDF/PPTX/DOCX/TXT extraction, chunking, and Gemini embeddings. See [docs/PHASE_3_IMPLEMENTATION.md](docs/PHASE_3_IMPLEMENTATION.md).
