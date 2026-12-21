# Phase 9 — Course Sharing and Study Collaboration

Phase 9 adds optional collaboration without changing independent course ownership. A course remains owned by its creator; other students receive a separate membership record through an expiring invitation.

## Permissions

- Owner: invitations, member management, shared uploads, and all shared views.
- Editor: shared-material uploads and shared views.
- Member: shared views, discussion, and group-session participation.
- Viewer: shared views only.

Personal notes, attempts, mastery, weaknesses, study plans, and private tutor conversations are not included in membership queries.

## API

- `POST /api/v1/courses/:courseId/invitations`
- `DELETE /api/v1/courses/:courseId/invitations/:id`
- `POST /api/v1/sharing/join`
- `GET/PATCH/DELETE /api/v1/courses/:courseId/members[/:memberId]`
- `POST /api/v1/courses/:courseId/leave`
- `GET/POST /api/v1/courses/:courseId/shared-materials`
- `GET/POST /api/v1/courses/:courseId/discussion`

The migration applies row-level security and a security-definer access function for shared records. Optional group study sessions and leaderboard scores are supported; leaderboard scores are recorded only when the member has explicitly opted in.
