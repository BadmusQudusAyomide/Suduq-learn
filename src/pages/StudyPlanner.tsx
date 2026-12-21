import { useEffect, useState } from 'react'
import { CalendarDays, CheckCircle2, Clock3, RefreshCw } from 'lucide-react'
import { api, type StudyTask } from '../lib/api'
import { Badge, Button, Card, EmptyState, SectionHeader, Skeleton } from '../components/ui'

export function StudyPlanner() {
  const [tasks, setTasks] = useState<StudyTask[]>([])
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState(false)
  const load = () => { setLoading(true); api.learningOverview().then(data => setTasks(data.tasks)).catch(() => setError(true)).finally(() => setLoading(false)) }
  useEffect(load, [])
  const complete = (task: StudyTask) => api.completeStudyTask(task.id, 'completed').then(load)
  const today = new Date().toISOString().slice(0, 10)
  const visible = tasks.filter(task => task.status !== 'completed')
  return <div className="page"><SectionHeader eyebrow="Your next best step" title="Study Planner" description="An adaptive plan that protects your available time and brings weak topics back sooner." action={<Button variant="secondary" icon="RefreshCw" onClick={load}>Refresh plan</Button>} />
    {error && <Card><EmptyState icon="AlertCircle" title="Planner unavailable" description="We could not load your private study plan. Check the API connection and try again." action={<Button onClick={() => { setError(false); load() }}>Try again</Button>} /></Card>}
    <div className="planner-layout"><Card className="planner-focus"><div className="planner-date"><span>TODAY</span><strong>{new Date().getDate()}</strong><small>{new Date().toLocaleDateString(undefined, { month: 'long', year: 'numeric' })}</small></div><div><Badge tone="blue">Adaptive plan</Badge><h2>One useful session at a time</h2><p>Tasks are prioritised by mastery, due reviews and upcoming exams.</p></div><CalendarDays size={24} className="muted-icon" /></Card><Card><div className="card-header"><div><h3>Upcoming study tasks</h3><p>{visible.length ? 'Complete a task to update your learning profile.' : 'Your plan is clear for now.'}</p></div></div>{loading ? <><Skeleton /><Skeleton /><Skeleton /></> : visible.length ? <div className="plan-list">{visible.map(task => <label className={`plan-row ${task.scheduledDate.slice(0, 10) === today ? 'is-today' : ''}`} key={task.id}><button className="task-check" aria-label={`Complete ${task.title}`} onClick={() => complete(task)}><CheckCircle2 size={19} /></button><span><strong>{task.title}</strong><small>{new Date(task.scheduledDate).toLocaleDateString(undefined, { weekday: 'short', month: 'short', day: 'numeric' })} · {task.estimatedMinutes} min</small></span><Badge tone={task.priority > 70 ? 'orange' : 'neutral'}>{task.type}</Badge></label>)}</div> : <EmptyState icon="CalendarDays" title="No tasks scheduled" description="Generate a plan from a course workspace once your topics and exam date are set." />}</Card></div><Card className="planner-note"><Clock3 size={18} /><span><strong>How planning works</strong><small>Missed work is re-prioritised into open capacity. The planner does not stack every missed task onto tomorrow.</small></span></Card></div>
}
