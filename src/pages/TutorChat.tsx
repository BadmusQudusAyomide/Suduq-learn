import { useEffect, useRef, useState } from 'react'
import { BookOpen, Copy, Plus, Send, Sparkles } from 'lucide-react'
import { api, type CourseSummary, type TutorCitation, type TutorConversation, type TutorMessage } from '../lib/api'
import { Badge, Button, Card, SectionHeader } from '../components/ui'

const modes = [['simple', 'Simple English'], ['analogy', 'Analogy'], ['steps', 'Step-by-step'], ['worked', 'Worked example'], ['compare', 'Compare'], ['exam', 'Exam-focused'], ['askback', 'Ask-back'], ['alternative', 'Explain differently'], ['yoruba', 'Yoruba'], ['pidgin', 'Nigerian Pidgin']]

function inlineText(text: string) {
  return text.split(/(\[Source \d+\])/g).map((part, i) => part.match(/^\[Source \d+\]$/) ? <sup className="source-chip" key={i}>{part.replace(/\D/g, '')}</sup> : <span key={i}>{part}</span>)
}

function renderRichText(text: string) {
  return text.split(/```/).map((block, index) => {
    if (index % 2 === 1) return <pre className="tutor-code" key={index}><code>{block.trim()}</code></pre>
    return block.split(/\n\s*\n/).filter(Boolean).map((paragraph, paragraphIndex) => {
      const lines = paragraph.split('\n')
      if (lines.every(line => line.trim().startsWith('- '))) return <ul key={`${index}-${paragraphIndex}`}>{lines.map(line => <li key={line}>{inlineText(line.trim().slice(2))}</li>)}</ul>
      return <p key={`${index}-${paragraphIndex}`}>{lines.map((line, lineIndex) => <span key={lineIndex}>{inlineText(line)}{lineIndex < lines.length - 1 && <br />}</span>)}</p>
    })
  })
}

export function TutorChat() {
  const [courses, setCourses] = useState<CourseSummary[]>([])
  const [courseId, setCourseId] = useState('')
  const [conversations, setConversations] = useState<TutorConversation[]>([])
  const [conversation, setConversation] = useState<TutorConversation | null>(null)
  const [messages, setMessages] = useState<TutorMessage[]>([])
  const [input, setInput] = useState('')
  const [mode, setMode] = useState('simple')
  const [general, setGeneral] = useState(false)
  const [loading, setLoading] = useState(true)
  const [sending, setSending] = useState(false)
  const [error, setError] = useState('')
  const [selected, setSelected] = useState<TutorCitation | null>(null)
  const endOfMessages = useRef<HTMLDivElement>(null)

  useEffect(() => { api.courses().then(result => { setCourses(result.courses); setCourseId(result.courses[0]?.id ?? '') }).catch(() => setError('We could not load your courses. Please try again.')) }, [])
  useEffect(() => {
    if (!courseId) { setLoading(false); return }
    setLoading(true); setConversation(null); setMessages([]); setSelected(null)
    api.tutorConversations(courseId).then(result => {
      setConversations(result.conversations)
      if (!result.conversations[0]) return
      setConversation(result.conversations[0])
      return api.tutorMessages(result.conversations[0].id).then(messagesResult => setMessages(messagesResult.messages))
    }).catch(() => setError('We could not load your conversations.')).finally(() => setLoading(false))
  }, [courseId])
  useEffect(() => { endOfMessages.current?.scrollIntoView({ behavior: 'smooth' }) }, [messages, sending])

  const course = courses.find(item => item.id === courseId)
  const newChat = () => { setConversation(null); setMessages([]); setInput(''); setSelected(null); setError('') }
  const openConversation = (item: TutorConversation) => { setConversation(item); setError(''); api.tutorMessages(item.id).then(result => setMessages(result.messages)).catch(() => setError('We could not load that conversation.')) }
  const send = async () => {
    if (!input.trim() || sending || !courseId) return
    const question = input.trim(); setInput(''); setSending(true); setError('')
    try {
      const result = await api.askTutor(courseId, { conversationId: conversation?.id, message: question, mode, general })
      setConversation(result.conversation); setMessages(previous => [...previous, { id: `local-user-${Date.now()}`, conversationId: result.conversation.id, role: 'user', content: question, citations: [], createdAt: new Date().toISOString() }, result.message])
      setConversations(previous => [result.conversation, ...previous.filter(item => item.id !== result.conversation.id)])
    } catch (reason) { setError(reason instanceof Error && reason.message === 'GEMINI_API_KEY_REQUIRED' ? 'The AI service is not configured yet.' : 'The tutor could not complete that answer. Please try again.') } finally { setSending(false) }
  }

  return <div className="page tutor-workspace">
    <SectionHeader eyebrow="Course intelligence" title="AI Tutor" description="Have a real conversation with your course-aware study partner." action={<Button variant="secondary" icon="Plus" onClick={newChat}>New conversation</Button>} />
    <div className="tutor-course-bar card"><div><span className="eyebrow">Current course</span><strong>{course ? `${course.code} · ${course.title}` : 'Choose a course to begin'}</strong></div><select value={courseId} onChange={event => setCourseId(event.target.value)} aria-label="Choose course"><option value="">Select course</option>{courses.map(item => <option key={item.id} value={item.id}>{item.code} · {item.title}</option>)}</select></div>
    {error && <div className="tutor-error" role="alert">{error}</div>}
    <div className="tutor-layout"><aside className="tutor-history"><button className="new-chat-button" onClick={newChat}><Plus size={16} /> New conversation</button><span className="history-label">Recent conversations</span>{loading ? <span className="muted">Loading…</span> : conversations.map(item => <button className={`history-item ${conversation?.id === item.id ? 'selected' : ''}`} key={item.id} onClick={() => openConversation(item)}>{item.title}</button>)}{!loading && !conversations.length && <span className="muted">Your private conversations will appear here.</span>}</aside>
      <Card className="tutor-chat-card"><div className="chat-context"><span><BookOpen size={15} /> {course ? `${course.code} · ${course.title}` : 'No course selected'}</span><Badge tone="blue">Private workspace</Badge></div><div className="chat-messages">
        {!messages.length && !sending && <div className="chat-welcome"><div className="tutor-orb"><Sparkles size={22} /></div><h2>What are you working through?</h2><p>Ask about your uploaded materials, request an explanation style, or ask for a general explanation.</p><div className="suggestion-grid">{['Explain this week in simple English', 'Give me an example', 'Test me on this topic'].map(question => <button key={question} onClick={() => setInput(question)}>{question}</button>)}</div></div>}
        {messages.map(message => <div className={`chat-message ${message.role}`} key={message.id}><div className="message-label">{message.role === 'assistant' ? <><Sparkles size={14} /> Suduq Tutor</> : 'You'}</div><div className="message-body">{renderRichText(message.content)}</div>{message.citations?.length > 0 && <div className="message-sources"><span>Sources</span>{message.citations.map(citation => <button key={citation.id} onClick={() => setSelected(citation)}>[{citation.id}] {citation.documentTitle} · {citation.pageNumber ? `p. ${citation.pageNumber}` : `slide ${citation.slideNumber}`}</button>)}</div>}{message.role === 'assistant' && <button className="copy-button" onClick={() => navigator.clipboard?.writeText(message.content)} aria-label="Copy response"><Copy size={14} /></button>}</div>)}
        {sending && <div className="chat-message assistant"><div className="message-label"><Sparkles size={14} /> Suduq Tutor</div><div className="typing-dots"><i /><i /><i /></div></div>}<div ref={endOfMessages} />
      </div><div className="tutor-controls"><select value={mode} onChange={event => setMode(event.target.value)} aria-label="Explanation mode">{modes.map(([id, label]) => <option value={id} key={id}>{label}</option>)}</select><label><input type="checkbox" checked={general} onChange={event => setGeneral(event.target.checked)} /> General explanation</label></div><div className="chat-composer"><textarea value={input} onChange={event => setInput(event.target.value)} onKeyDown={event => { if (event.key === 'Enter' && !event.shiftKey) { event.preventDefault(); send() } }} placeholder="Message Suduq Tutor…" aria-label="Ask the AI tutor" disabled={!courseId} /><button onClick={send} disabled={sending || !input.trim() || !courseId} aria-label="Send question"><Send size={17} /></button></div><small className="privacy-note">Suduq Tutor uses your selected course as its boundary. Check important answers against the cited materials.</small></Card>
      {selected && <aside className="source-panel"><div className="source-panel-head"><strong>Source</strong><button onClick={() => setSelected(null)} aria-label="Close source">×</button></div><div className="source-icon"><BookOpen size={19} /></div><h3>{selected.documentTitle}</h3><p>{selected.pageNumber ? `Page ${selected.pageNumber}` : `Slide ${selected.slideNumber}`}</p><p className="source-note">This citation came from the evidence retrieved for this answer.</p></aside>}
    </div>
  </div>
}
