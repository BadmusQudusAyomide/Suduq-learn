# Phase 10 — Production Hardening Report

## Verified in this pass

- `.env` is ignored and `.env.example` contains placeholders rather than credentials.
- Passwords use bcrypt; sessions use random opaque tokens stored as hashes.
- Course and collaboration routes enforce authenticated ownership/role checks.
- New collaboration tables and AI usage table use row-level security policies.
- Upload storage uses random private keys, `0600` files, path traversal checks, extension allowlists, and document/recording size limits.
- API responses now include basic security headers and per-client request limits.
- Permission matrix tests cover owner, editor, member, and viewer actions.
- Go tests, TypeScript/Vite build, and Neon migrations were run successfully during implementation.

## Still required before real student use

- Run authenticated end-to-end tests with two real users against a staging Neon database.
- Test large files, concurrent uploads, concurrent Gemini calls, worker retries, and vector-search latency under load.
- Populate an evaluation dataset from lecturer-approved material and measure retrieval precision, citation validity, grounding, marking consistency, and transcription quality.
- Complete persistent file deletion for every derived artifact when a document or recording is deleted.
- Move local storage to private object storage with signed download URLs for multi-instance deployment.
- Add operational monitoring, database backups, alerting, job dead-letter handling, and a reverse proxy with HTTPS.
- Finish replacing legacy mock presentation sections with authenticated API data.
- Configure and verify Gemini model limits, pricing, and live audio availability in the deployment environment.

The repository should be described as a tested development/staging foundation, not as production-ready solely because it builds or starts.
