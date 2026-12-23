import { useEffect, useState } from 'react'
import { Shell } from './components/Shell'
import { Dashboard } from './pages/Dashboard'
import { CoursesPage } from './pages/Courses'
import { CourseDetail } from './pages/CourseDetail'
import { FeaturePage } from './pages/FeaturePages'
import { SettingsPage } from './pages/Settings'
import { AuthPage } from './pages/Auth'
import { api, type SessionUser } from './lib/api'

function getPath() { return window.location.pathname.replace(/\/$/, '') || '/' }

export default function App() {
  const [path, setPath] = useState(getPath)
  const [user, setUser] = useState<SessionUser | null>(null)
  const [authLoading, setAuthLoading] = useState(true)
  const [theme, setTheme] = useState<'light' | 'dark'>(() => (localStorage.getItem('examprep-theme') as 'light' | 'dark') || 'light')
  useEffect(() => { document.documentElement.dataset.theme = theme; localStorage.setItem('examprep-theme', theme) }, [theme])
  useEffect(() => { api.me().then(result => setUser(result.user)).catch(() => setUser(null)).finally(() => setAuthLoading(false)) }, [])
  const navigate = (nextPath: string) => { window.history.pushState({}, '', nextPath); setPath(nextPath); window.scrollTo({ top: 0, behavior: 'smooth' }) }
  useEffect(() => { const onPop = () => setPath(getPath()); window.addEventListener('popstate', onPop); return () => window.removeEventListener('popstate', onPop) }, [])
  if (authLoading) return <div className="auth-loading"><div className="brand"><span className="brand-mark">SL</span><span>Suduq Learn</span></div><span>Loading your private workspace…</span></div>
  if (!user) return <AuthPage onAuthenticated={setUser} />
  const content = path === '/' ? <Dashboard navigate={navigate} user={user} /> : path === '/courses' ? <CoursesPage navigate={navigate} /> : path.startsWith('/course/') ? <CourseDetail courseId={path.split('/')[2]} navigate={navigate} /> : path === '/settings' ? <SettingsPage user={user} onUserUpdated={setUser} onLogout={() => { api.logout().finally(() => setUser(null)) }} /> : <FeaturePage kind={path.slice(1)} navigate={navigate} />
  return <Shell currentPath={path} navigate={navigate} user={user} onLogout={() => { api.logout().finally(() => setUser(null)) }} theme={theme} toggleTheme={() => setTheme(theme === 'light' ? 'dark' : 'light')}>{content}</Shell>
}
