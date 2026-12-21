import { useEffect, useState } from 'react'
import { CalendarDays, CheckCircle2, Clock3 } from 'lucide-react'
import { api, type CourseSummary, type StudyTask } from '../lib/api'
import { Badge, Button, Card, EmptyState, SectionHeader, Skeleton } from '../components/ui'

export function StudyPlanner() {
  const [tasks, setTasks] = useState<StudyTask[]>([])
  const [courses, setCourses] = useState<CourseSummary[]>([])
  const [selectedCourse, setSelectedCourse] = useState('')
  const [loading, setLoading] = useState(true)
  const [generating, setGenerating] = useState(false)
  const [error, setError] = useState('')

  const load = () => {
    setLoading(true)
    api.learningOverview().then(data => setTasks(data.tasks)).catch(reason => setError(reason instanceof Error && reason.message === 'UNAUTHORIZED' ? 'Your session has expired. Sign in again to view your private study plan.' : 'We could not load your private study plan. Check the API connection and try again.')).finally(() => setLoading(false))
  }

  useEffect(() => { load(); api.courses().then(data => { setCourses(data.courses); setSelectedCourse(data.courses[0]?.id ?? '') }).catch(() => undefined) }, [])

  const generate = () => {
    if (!selectedCourse) return
    setGenerating(true); setError('')
    api.generateStudyPlan(selectedCourse, 7, 60).then(result => setTasks(previous => [...result.tasks, ...previous])).catch(() => setError('We could not generate a plan yet. Add a course topic and examination date first.')).finally(() => setGenerating(false))
  }
  const complete = (task: StudyTask) => api.completeStudyTask(task.id, 'completed').then(load)
  const today = new Date().toISOString().slice(0, 10)
  const visible = tasks.filter(task => task.status !== 'completed')
  const action = <div className="planner-actions"><Button variant="secondary" icon="RefreshCw" onClick={load}>Refresh</Button><Button icon="Sparkles" onClick={generate} disabled={!selectedCourse || generating}>{generating ? 'Generating…' : 'Generate plan'}</Button></div>

  return <div className="page"><SectionHeader eyebrow="Your next best step" title="Study Planner" description="An adaptive plan that protects your available time and brings weak topics back sooner." action={action} />
    {error && <Card><EmptyState icon="AlertCircle" title={error.includes('session') ? 'Session expired' : 'Planner unavailable'} description={error} /></Card>}
    <div className="planner-layout"><Card className="planner-focus"><div className="planner-date"><span>TODAY</span><strong>{new Date().getDate()}</strong><small>{new Date().toLocaleDateString(undefined, { month: 'long', year: 'numeric' })}</small></div><div><Badge tone="blue">Adaptive plan</Badge><h2>One useful session at a time</h2><p>Tasks are prioritised by mastery, due reviews and upcoming exams.</p></div><CalendarDays size={24} className="muted-icon" /></Card><Card><div className="card-header"><div><h3>Upcoming study tasks</h3><p>{visible.length ? 'Complete a task to update your learning profile.' : 'Generate a plan around one of your courses.'}</p></div>{courses.length > 0 && <select className="planner-course-select" value={selectedCourse} onChange={event => setSelectedCourse(event.target.value)} aria-label="Course for study plan">{courses.map(course => <option key={course.id} value={course.id}>{course.code} · {course.title}</option>)}</select>}</div>{loading ? <><Skeleton /><Skeleton /><Skeleton /></> : visible.length ? <div className="plan-list">{visible.map(task => <label className={`plan-row ${task.scheduledDate.slice(0, 10) === today ? 'is-today' : ''}`} key={task.id}><button className="task-check" aria-label={`Complete ${task.title}`} onClick={() => complete(task)}><CheckCircle2 size={19} /></button><span><strong>{task.title}</strong><small>{new Date(task.scheduledDate).toLocaleDateString(undefined, { weekday: 'short', month: 'short', day: 'numeric' })} · {task.estimatedMinutes} min</small></span><Badge tone={task.priority > 70 ? 'orange' : 'neutral'}>{task.type}</Badge></label>)}</div> : <EmptyState icon="CalendarDays" title="No tasks scheduled" description={courses.length ? 'Choose a course and generate your first adaptive study plan.' : 'Create a course before generating a study plan.'} action={courses.length ? <Button icon="Sparkles" onClick={generate}>Generate plan</Button> : undefined} />}</Card></div><Card className="planner-note"><Clock3 size={18} /><span><strong>How planning works</strong><small>Missed work is re-prioritised into open capacity. The planner does not stack every missed task onto tomorrow.</small></span></Card></div>
}
