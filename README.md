# ExamPrep

ExamPrep is the Suduq Learn student examination-preparation platform. It contains the React/Vite frontend, Go API, Neon PostgreSQL migrations, Python document/recording workers, Gemini integration, personal learning engine, and optional course collaboration.

## Run locally

```bash
npm install
Copy-Item .env.example .env
# Edit .env with DATABASE_URL and Gemini credentials.
npm run db:migrate
npm run server:start
npm run dev
```

Some legacy presentation sections still use clearly isolated fallback data from `src/data/mockData.ts`; do not treat those values as persisted student data. Authenticated course, document, tutor, assessment, learning-plan, recording, voice-token, and sharing APIs are served by the Go API.

The Go API is in `server/`. The migration runner applies all numbered migrations, including the current Phase 10 usage table. Keep `.env` out of source control; `.gitignore` excludes it and `.env.example` contains placeholders only. The frontend uses `VITE_API_BASE_URL` or defaults to `http://127.0.0.1:8787`.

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

## Verification

```bash
npm run build
npm run test:server
python -m pytest worker/tests -q
```

For production, put the API behind HTTPS, configure a fixed `WEB_ORIGIN`, use a managed/private storage backend, run workers separately, and test with real lecture materials before allowing examination use.
