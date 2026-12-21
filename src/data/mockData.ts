export type Course = {
  id: string
  code: string
  title: string
  faculty: string
  examDate: string
  progress: number
  topics: number
  color: string
  accent: string
  nextAction: string
}

export type NavItem = {
  label: string
  path: string
  icon: string
  section?: string
}

export const courses: Course[] = [
  {
    id: 'csc301', code: 'CSC 301', title: 'Operating Systems', faculty: 'Computer Science', examDate: 'May 18, 2025', progress: 68, topics: 12, color: '#edf1ff', accent: '#4f63d8', nextAction: 'Review process scheduling',
  },
  {
    id: 'mth204', code: 'MTH 204', title: 'Linear Algebra', faculty: 'Mathematics', examDate: 'May 24, 2025', progress: 42, topics: 9, color: '#eef7f4', accent: '#238a76', nextAction: 'Practise eigenvalues',
  },
  {
    id: 'gst212', code: 'GST 212', title: 'Entrepreneurship', faculty: 'General Studies', examDate: 'June 02, 2025', progress: 27, topics: 8, color: '#fff4e7', accent: '#c87527', nextAction: 'Finish market research notes',
  },
]

export const navItems: NavItem[] = [
  { label: 'Dashboard', path: '/', icon: 'LayoutDashboard' },
  { label: 'My Courses', path: '/courses', icon: 'Library' },
  { label: 'AI Tutor', path: '/tutor', icon: 'Sparkles' },
  { label: 'Voice Tutor', path: '/voice', icon: 'AudioLines' },
  { label: 'Lecture Studio', path: '/lectures', icon: 'Mic2' },
  { label: 'Practice Centre', path: '/practice', icon: 'ClipboardCheck' },
  { label: 'Flashcards', path: '/flashcards', icon: 'Layers3' },
  { label: 'Study Planner', path: '/planner', icon: 'CalendarDays' },
  { label: 'My Performance', path: '/performance', icon: 'ChartNoAxesCombined' },
  { label: 'Shared Courses', path: '/shared', icon: 'UsersRound' },
]

export const tasks = [
  { title: 'Review process scheduling', course: 'CSC 301', detail: '12 flashcards · 15 min', type: 'Review', done: false },
  { title: 'Complete eigenvalues quiz', course: 'MTH 204', detail: '8 questions · 20 min', type: 'Practice', done: false },
  { title: 'Listen to market research lecture', course: 'GST 212', detail: 'Lecture 04 · 34 min left', type: 'Lecture', done: true },
]

export const recentActivity = [
  { title: 'Finished a practice set', subtitle: 'Memory management · CSC 301', time: '24 min ago', score: '8/10', tone: 'good' },
  { title: 'Reviewed 18 flashcards', subtitle: 'Vector spaces · MTH 204', time: 'Yesterday', score: '92%', tone: 'good' },
  { title: 'New lecture processed', subtitle: 'Market research · GST 212', time: 'Yesterday', score: 'Ready', tone: 'info' },
]

export const topics = [
  { name: 'Process scheduling', course: 'CSC 301', mastery: 54, color: '#4f63d8' },
  { name: 'Eigenvalues & vectors', course: 'MTH 204', mastery: 61, color: '#238a76' },
  { name: 'Market research', course: 'GST 212', mastery: 39, color: '#c87527' },
]
