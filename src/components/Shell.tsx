import { useEffect, useState, type ReactNode } from 'react'
import { Bell, Menu, Moon, Search, Sun, X } from 'lucide-react'
import { navItems } from '../data/mockData'
import { Icon } from './Icons'
import { Button } from './ui'

export function Shell({ currentPath, navigate, children, theme, toggleTheme, user, onLogout }: { currentPath: string; navigate: (path: string) => void; children: ReactNode; theme: 'light' | 'dark'; toggleTheme: () => void; user: { displayName: string; institution: string | null }; onLogout: () => void }) {
  const [mobileOpen, setMobileOpen] = useState(false)
  useEffect(() => setMobileOpen(false), [currentPath])
  const active = currentPath === '/' ? '/' : currentPath.startsWith('/course/') ? '/courses' : currentPath
  return <div className="app-shell">
    <aside className={`sidebar ${mobileOpen ? 'is-open' : ''}`}>
      <div className="brand-row"><button className="brand" onClick={() => navigate('/')} aria-label="Go to dashboard"><span className="brand-mark">E</span><span>ExamPrep</span></button><button className="mobile-close" onClick={() => setMobileOpen(false)} aria-label="Close navigation"><X size={18} /></button></div>
      <div className="workspace-switcher"><div className="avatar avatar-small">{user.displayName.split(' ').map(part => part[0]).slice(0, 2).join('')}</div><div><strong>{user.displayName}</strong><span>{user.institution || 'Student workspace'}</span></div><Icon name="ChevronsUpDown" size={15} /></div>
      <nav aria-label="Primary navigation"><div className="nav-label">Workspace</div>{navItems.map(item => <button key={item.path} className={`nav-item ${active === item.path ? 'active' : ''}`} onClick={() => navigate(item.path)}><Icon name={item.icon} size={18} /><span>{item.label}</span>{item.label === 'AI Tutor' && <span className="nav-new">New</span>}</button>)}</nav>
      <div className="sidebar-bottom"><button className={`nav-item ${active === '/settings' ? 'active' : ''}`} onClick={() => navigate('/settings')}><Icon name="Settings2" size={18} /><span>Settings</span></button><div className="help-card"><div className="help-icon"><Icon name="CircleHelp" size={17} /></div><strong>Need a hand?</strong><p>Get more from your study workspace.</p><button onClick={() => navigate('/tutor')}>Open tutor <Icon name="ArrowUpRight" size={14} /></button></div></div>
    </aside>
    {mobileOpen && <button className="mobile-scrim" onClick={() => setMobileOpen(false)} aria-label="Close menu" />}
    <div className="main-area"><header className="topbar"><div className="topbar-left"><button className="mobile-menu" aria-label="Open navigation" onClick={() => setMobileOpen(true)}><Menu size={21} /></button><div className="breadcrumb"><span>Overview</span>{currentPath.startsWith('/course/') && <><span className="breadcrumb-sep">/</span><strong>CSC 301</strong></>}</div></div><div className="topbar-actions"><label className="global-search"><Search size={16} /><input aria-label="Search ExamPrep" placeholder="Search your workspace" /><span>⌘ K</span></label><button className="icon-button notification-button" aria-label="Notifications"><Bell size={18} /><i /></button><button className="icon-button theme-button" aria-label={`Switch to ${theme === 'light' ? 'dark' : 'light'} mode`} onClick={toggleTheme}>{theme === 'light' ? <Moon size={18} /> : <Sun size={18} />}</button><button className="avatar profile-avatar" onClick={onLogout} aria-label="Log out">{user.displayName.split(' ').map(part => part[0]).slice(0, 2).join('')}</button></div></header><main className="content">{children}</main></div>
  </div>
}
