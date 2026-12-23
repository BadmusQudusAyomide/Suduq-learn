import { Card, EmptyState, SectionHeader } from '../components/ui'
import { TutorChat } from './TutorChat'
import { PracticeCenter } from './PracticeCenter'
import { LectureStudio } from './LectureStudio'
import { VoiceTutor } from './VoiceTutor'
import { StudyPlanner } from './StudyPlanner'
import { SharedCourses } from './SharedCourses'
import { FlashcardsPageLive, PerformancePageLive } from './LearningPages'

const pages: Record<string, { eyebrow: string; title: string; desc: string }> = {
  tutor: { eyebrow: 'Course intelligence', title: 'AI Tutor', desc: 'Get clear, source-grounded help across your course materials.' },
  voice: { eyebrow: 'Learn out loud', title: 'Voice Tutor', desc: 'Have a focused spoken study session when your eyes need a break.' },
  lectures: { eyebrow: 'Your lecture library', title: 'Lecture Studio', desc: 'Upload recordings and turn them into searchable study material.' },
  practice: { eyebrow: 'Build confidence', title: 'Practice Centre', desc: 'Test what you know with questions designed around your weak spots.' },
  flashcards: { eyebrow: 'Active recall', title: 'Flashcards', desc: 'Turn review into a steady, low-friction daily habit.' },
  planner: { eyebrow: 'Your next best step', title: 'Study Planner', desc: 'A realistic plan that adapts to your exam dates and progress.' },
  performance: { eyebrow: 'See your progress', title: 'My Performance', desc: 'Understand what is sticking and where your effort will go furthest.' },
  shared: { eyebrow: 'Learn together', title: 'Shared Courses', desc: 'Course materials your classmates have invited you to use.' },
}

export function FeaturePage({ kind, navigate }: { kind: string; navigate: (path: string) => void }) {
  if (kind === 'tutor') return <TutorChat />
  if (kind === 'voice') return <VoiceTutor />
  if (kind === 'practice') return <PracticeCenter />
  if (kind === 'flashcards') return <FlashcardsPageLive navigate={navigate} />
  if (kind === 'planner') return <StudyPlanner />
  if (kind === 'performance') return <PerformancePageLive />
  if (kind === 'lectures') return <LectureStudio />
  if (kind === 'shared') return <SharedCourses />
  const page = pages[kind] ?? pages.tutor
  return <div className="page"><SectionHeader eyebrow={page.eyebrow} title={page.title} description={page.desc} /><Card><EmptyState icon="Sparkles" title="This area is ready for your workspace" description="Choose a course to begin working with your private learning data." /></Card></div>
}
