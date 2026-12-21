# Phase 8 — Personal Learning Engine

Phase 8 adds a private learning-event ledger, explainable topic mastery, adaptive review scheduling, and study-plan task APIs.

## Mastery model

Mastery is recalculated from the student's own events. It combines accuracy (35%), difficulty-adjusted performance (15%), recall performance (20%), recency of successful recall (20%), and consistency across study dates (10%). A topic also exposes its component scores, attempt count, confidence band, and next review date. The result is a preparation signal, not a guaranteed examination grade.

## Privacy and ownership

Migration `007_learning_engine.sql` adds row-level-security-protected tables for learning events, topic mastery, study tasks, and study-time sessions. Every query and write carries the authenticated owner ID and course scope. No learning history, mastery result, or task belongs to a course globally.

## API surface

- `GET /api/v1/learning/overview`
- `GET /api/v1/courses/:courseId/mastery`
- `POST /api/v1/courses/:courseId/learning-events`
- `GET /api/v1/courses/:courseId/study-plan`
- `POST /api/v1/courses/:courseId/study-plan/generate`
- `PATCH /api/v1/study-tasks/:taskId`
- `POST /api/v1/courses/:courseId/study-time`

The planner prioritises lower mastery topics and limits generated work to the requested daily capacity. Its UI explains that missed work is re-prioritised rather than blindly stacked onto the next day.

## Frontend

The Study Planner page now loads private tasks from the API, supports completion, loading and error states, and remains usable when no plan exists. The dashboard shell and existing course pages remain compatible with mock data until their remaining backend integrations are migrated.
