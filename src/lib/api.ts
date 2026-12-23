export type SessionUser = { id: string; email: string; displayName: string; institution: string | null; timezone: string }
// Production uses the same-origin Vercel proxy so the session cookie is first-party.
// Local development can still point directly at the Go API.
const API_BASE = import.meta.env.PROD ? '' : (import.meta.env.VITE_API_BASE_URL ?? 'http://127.0.0.1:8787')
export const apiBase = API_BASE
async function request<T>(path: string, init: RequestInit = {}) { const headers = new Headers(init.headers); if (!(init.body instanceof FormData)) headers.set('Content-Type','application/json'); const response = await fetch(`${API_BASE}${path}`, { ...init, credentials: 'include', headers }); const payload = await response.json().catch(() => ({})); if (!response.ok) throw new Error(payload.error?.code ?? 'REQUEST_FAILED'); return payload.data as T }
export const api = {
  me: () => request<{ user: SessionUser }>('/api/v1/me'),
  updateProfile: (input: { displayName: string; institution: string; timezone: string }) => request<{ user: SessionUser }>('/api/v1/me', { method: 'PATCH', body: JSON.stringify(input) }),
  courses: () => request<{ courses: CourseSummary[] }>('/api/v1/courses'),
  createCourse: (input: { code: string; title: string; examAt?: string }) => request<{ course: CourseSummary }>('/api/v1/courses', { method: 'POST', body: JSON.stringify(input) }),
  deleteCourse: (courseId: string) => request<void>(`/api/v1/courses/${courseId}`, { method: 'DELETE' }),
  login: (email: string, password: string) => request<{ user: SessionUser }>('/api/v1/auth/login', { method: 'POST', body: JSON.stringify({ email, password }) }),
  register: (input: { email: string; password: string; displayName: string; institution: string }) => request<{ user: SessionUser }>('/api/v1/auth/register', { method: 'POST', body: JSON.stringify(input) }),
  recover: (email: string) => request<{ accepted: boolean }>('/api/v1/auth/password-recovery', { method: 'POST', body: JSON.stringify({ email }) }),
  logout: () => request<{ loggedOut: boolean }>('/api/v1/auth/logout', { method: 'POST' }),
  tutorConversations: (courseId: string) => request<{ conversations: TutorConversation[] }>(`/api/v1/courses/${courseId}/conversations`),
  tutorMessages: (conversationId: string) => request<{ messages: TutorMessage[] }>(`/api/v1/conversations/${conversationId}/messages`),
  askTutor: (courseId: string, input: { conversationId?: string; message: string; mode: string; general?: boolean }) => request<{ conversation: TutorConversation; message: TutorMessage; citations: TutorCitation[] }>(`/api/v1/courses/${courseId}/tutor`, { method: 'POST', body: JSON.stringify(input) }),
  createTutorConversation: (courseId: string) => request<{ conversation: TutorConversation }>(`/api/v1/courses/${courseId}/conversations`, { method: 'POST', body: JSON.stringify({}) }),
  deleteTutorConversation: (id: string) => request<void>(`/api/v1/conversations/${id}`, { method: 'DELETE' }),
  renameTutorConversation: (id: string, title: string) => request<void>(`/api/v1/conversations/${id}`, { method: 'PATCH', body: JSON.stringify({ title }) }),
  generatePractice: (courseId: string, input: { title?: string; difficulty: string; count: number; type: string; topic: string }) => request<{ practiceSet: PracticeSet; questions: PracticeQuestion[] }>(`/api/v1/courses/${courseId}/practice`, { method: 'POST', body: JSON.stringify(input) }),
  startAttempt: (setId: string, courseId: string) => request<{ attempt: Attempt }>(`/api/v1/practice-sets/${setId}`, { method: 'POST', body: JSON.stringify({ courseId }) }),
  getAttempt: (id: string) => request<{ attempt: Attempt; questions: PracticeQuestion[]; answers: Record<string, string> }>(`/api/v1/attempts/${id}`),
  saveAnswer: (attemptId: string, questionId: string, answer: string) => request<void>(`/api/v1/attempts/${attemptId}/answers`, { method: 'PUT', body: JSON.stringify({ questionId, answer }) }),
  submitAttempt: (id: string) => request<{ score: number; totalMarks: number; feedback: Record<string, { awardedMarks: number; feedback: string }> }>(`/api/v1/attempts/${id}/submit`, { method: 'POST', body: '{}' }),
  recordings: (courseId: string) => request<{ recordings: Recording[] }>(`/api/v1/courses/${courseId}/recordings`),
  recording: (id: string) => request<{ recording: Recording; segments: TranscriptSegment[] }>(`/api/v1/recordings/${id}`),
  voiceToken: (courseId: string, mode: string, topic: string) => request<{ session: { id: string }; token: string; model: string }>(`/api/v1/courses/${courseId}/voice/token`, { method: 'POST', body: JSON.stringify({ mode, topic }) }),
  endVoice: (id: string) => request<void>(`/api/v1/voice-sessions/${id}`, { method: 'DELETE' }),
  uploadRecording: (courseId: string, form: FormData) => request<{ recording: Recording }>(`/api/v1/courses/${courseId}/recordings`, { method: 'POST', body: form, headers: {} }),
  documents: (courseId: string) => request<{ documents: CourseDocument[] }>(`/api/v1/courses/${courseId}/documents`),
  uploadDocument: (courseId: string, form: FormData) => request<{ document: CourseDocument; job: DocumentJob }>(`/api/v1/courses/${courseId}/documents`, { method: 'POST', body: form, headers: {} }),
  deleteDocument: (documentId: string) => request<{ deleted: boolean }>(`/api/v1/documents/${documentId}`, { method: 'DELETE' }),
  learningOverview: () => request<{ tasks: StudyTask[]; generatedAt: string }>('/api/v1/learning/overview'),
  courseMastery: (courseId: string) => request<{ mastery: TopicMastery[]; formula: string }>(`/api/v1/courses/${courseId}/mastery`),
  generateStudyPlan: (courseId: string, days = 7, dailyMinutes = 60) => request<{ tasks: StudyTask[] }>(`/api/v1/courses/${courseId}/study-plan/generate`, { method: 'POST', body: JSON.stringify({ days, dailyMinutes }) }),
  completeStudyTask: (id: string, status: 'completed' | 'skipped') => request<void>(`/api/v1/study-tasks/${id}`, { method: 'PATCH', body: JSON.stringify({ status }) }),
  joinSharedCourse: (code: string) => request<{ courseId: string }>('/api/v1/sharing/join', { method: 'POST', body: JSON.stringify({ code }) }),
  sharedMembers: (courseId: string) => request<{ members: CourseMember[] }>(`/api/v1/courses/${courseId}/members`),
  sharedMaterials: (courseId: string) => request<{ materials: SharedMaterial[] }>(`/api/v1/courses/${courseId}/shared-materials`),
}
export type TutorConversation = { id: string; courseId: string; title: string; updatedAt: string }
export type TutorCitation = { id: number; documentId: string; documentTitle: string; pageNumber?: number; slideNumber?: number }
export type TutorMessage = { id: string; conversationId: string; role: 'user' | 'assistant'; content: string; citations: TutorCitation[]; createdAt: string }
export type CourseSummary = { id: string; code: string; title: string; description?: string | null; creditUnits?: number; lecturerName?: string | null; examAt?: string | null; status: string }
export type PracticeSet = { id: string; courseId: string; title: string; difficulty: string; questionCount: number }
export type PracticeQuestion = { id: string; position: number; type: string; prompt: string; options: string[]; marks: number; topic?: string }
export type Attempt = { id: string; setId: string; status: string; durationSeconds: number; startedAt: string; score?: number; totalMarks: number }
export type Recording = { id: string; courseId: string; title: string; originalFilename: string; processingStatus: string; transcriptStatus: string; durationSeconds?: number; createdAt: string }
export type CourseDocument = { id: string; courseId: string; ownerUserId: string; title: string; originalFilename: string; mimeType: string; category: string; status: string; pageCount?: number; lowTextPages?: number[]; errorMessage?: string | null; createdAt: string; processedAt?: string | null }
export type DocumentJob = { id: string; documentId: string; status: string; attempts: number; errorMessage?: string | null; createdAt: string; completedAt?: string | null }
export type TranscriptSegment = { id: string; startSeconds: number; endSeconds: number; text: string; speakerLabel?: string }
export type StudyTask = { id: string; courseId: string; topicId?: string; title: string; type: string; scheduledDate: string; estimatedMinutes: number; priority: number; status: string }
export type TopicMastery = { topicId: string; topicName: string; accuracy: number; difficulty: number; recall: number; recency: number; consistency: number; mastery: number; confidence: string; attempts: number; nextReviewAt: string }
export type CourseMember = { id: string; userId: string; email: string; displayName: string; role: 'owner' | 'editor' | 'member' | 'viewer'; sharingOptIn: boolean; joinedAt: string }
export type SharedMaterial = { id: string; courseId: string; uploadedBy: string; title: string; storageKey: string; mimeType: string; createdAt: string }
