# Suduq Learn / ExamPrep — UI Design System

## 1. Product character

Quietly confident, academic, and focused. The visual language should feel like a serious study tool: strong typography, generous but purposeful whitespace, clear states, and useful information density. Avoid decorative gradients, glass panels, excessive pills, oversized hero headings, and card grids that hide the primary task.

## 2. Layout

- Desktop shell: persistent left navigation, compact top bar, content max-width around 1200–1320 px.
- Mobile shell: top bar plus bottom navigation or a compact drawer; never force a desktop sidebar.
- Course pages use a stable course header with title, exam date, status, and primary action.
- Use a 4 px base spacing scale; common gaps 8, 12, 16, 24, 32, 48.
- Prefer one dominant surface and a small number of meaningful panels per screen.

## 3. Typography

Use a highly legible sans-serif for interface text and a restrained display treatment for major headings. Define tokens for font family, size, line height, weight, and letter spacing. Body text should be comfortable at 16 px; never rely on tiny muted text for essential information.

## 4. Color and meaning

Use a neutral canvas, high-contrast text, and one primary brand color with semantic accents for success, warning, danger, and information. Color must not be the only status signal. Provide light and dark themes only after contrast and component states are verified.

## 5. Core components

Build accessible primitives first: Button, Link, Input, Select, Textarea, Dialog, Drawer, Tabs, Toast, Tooltip, Table, Progress, Badge, Skeleton, EmptyState, ErrorState, FileDropzone, Citation, AudioPlayer, TranscriptSegment, QuestionCard, Flashcard, StudyPlanItem, and Chart.

Each component needs hover, focus-visible, disabled, loading, error, and mobile behavior where relevant. Use a single icon set and consistent icon sizing.

## 6. Navigation and information architecture

Global: Overview, Courses, Review, Study plan, Settings.

Inside a course: Overview, Materials, Tutor, Practice, Flashcards, Past questions, Recordings, Progress, Members (when permitted).

The course overview should answer: what should I do next, how prepared am I, which concepts need attention, and what changed recently. Use compact charts for mastery/review trends, not decorative data visualisation.

## 7. Key screens

- **Course overview:** next study action, exam countdown, preparation summary, weak topics, recent activity.
- **Materials:** processing status, searchable source list, page/slide preview, upload action.
- **Tutor:** readable conversation, source citation chips that open the exact page/slide, explicit loading/error states.
- **Practice:** one question at a time, progress indicator, keyboard-friendly answer controls, post-submit explanation.
- **Flashcards:** distraction-free recall mode with reveal and rating controls.
- **Progress:** mastery by topic, attempt trends, review backlog, and explanations of how metrics are calculated.
- **Recording/transcript:** player and synchronized transcript with search.

## 8. Data visualisation rules

Every chart must have a title, unit, time range, accessible text summary, empty state, and source/calculation explanation. Keep charts small and decision-oriented: mastery by topic, review workload, and score trend are sufficient for the first release.

## 9. States and accessibility

Design empty, loading, partial, offline/retry, permission-denied, and processing-failed states before implementation. Use semantic HTML, visible focus, keyboard navigation, reduced-motion support, captions/transcripts, alt text, error association, and contrast meeting WCAG 2.2 AA.

