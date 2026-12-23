import { useEffect, useState } from 'react'
import { Bell, LockKeyhole, Moon, UserRound } from 'lucide-react'
import { Button, Card, SectionHeader, Toggle } from '../components/ui'
import { api, type SessionUser } from '../lib/api'

type Props = { user: SessionUser; onUserUpdated: (user: SessionUser) => void; onLogout: () => void }

export function SettingsPage({ user, onUserUpdated, onLogout }: Props) {
  const [displayName, setDisplayName] = useState(user.displayName)
  const [institution, setInstitution] = useState(user.institution ?? '')
  const [timezone, setTimezone] = useState(user.timezone || 'Africa/Lagos')
  const [notifications, setNotifications] = useState(() => localStorage.getItem('sl-study-reminders') !== 'off')
  const [weekly, setWeekly] = useState(() => localStorage.getItem('sl-weekly-summary') !== 'off')
  const [saving, setSaving] = useState(false)
  const [message, setMessage] = useState('')
  const [error, setError] = useState('')
  useEffect(() => { setDisplayName(user.displayName); setInstitution(user.institution ?? ''); setTimezone(user.timezone || 'Africa/Lagos') }, [user])
  const save = async () => {
    setSaving(true); setMessage(''); setError('')
    try { const result = await api.updateProfile({ displayName: displayName.trim(), institution: institution.trim(), timezone: timezone.trim() }); onUserUpdated(result.user); setMessage('Profile saved.') }
    catch { setError('We could not save your profile. Please try again.') }
    finally { setSaving(false) }
  }
  const setStudyReminders = (value: boolean) => { setNotifications(value); localStorage.setItem('sl-study-reminders', value ? 'on' : 'off') }
  const setWeeklySummary = (value: boolean) => { setWeekly(value); localStorage.setItem('sl-weekly-summary', value ? 'on' : 'off') }
  return <div className="page settings-page"><SectionHeader eyebrow="Your account" title="Settings" description="Make Suduq Learn work well for your study rhythm."/><div className="settings-layout"><nav className="settings-nav"><button className="active"><UserRound size={17}/> Profile</button><button><Bell size={17}/> Notifications</button><button><LockKeyhole size={17}/> Privacy</button><button><Moon size={17}/> Appearance</button></nav><div className="settings-content"><Card><div className="settings-heading"><div className="avatar avatar-large">{user.displayName.slice(0, 2).toUpperCase()}</div><div><h2>Profile</h2><p>Your personal details and study preferences.</p></div></div><div className="settings-fields"><label className="field"><span>Full name</span><input value={displayName} onChange={event => setDisplayName(event.target.value)} autoComplete="name" placeholder="Your full name"/></label><label className="field"><span>Email address</span><input value={user.email} readOnly type="email" autoComplete="email"/></label><label className="field"><span>Institution</span><input value={institution} onChange={event => setInstitution(event.target.value)} placeholder="Your institution"/></label><label className="field"><span>Timezone</span><input value={timezone} onChange={event => setTimezone(event.target.value)} placeholder="Africa/Lagos"/></label></div><div className="settings-footer"><span className={error ? 'error-text' : 'success-text'}>{error || message || 'Changes are saved to your private profile.'}</span><Button disabled={saving || !displayName.trim()} onClick={save}>{saving ? 'Saving…' : 'Save changes'}</Button></div></Card><Card><div className="card-header"><div><h3>Notifications</h3><p>These preferences are saved on this device.</p></div></div><div className="setting-row"><span><strong>Study reminders</strong><small>A gentle nudge when a planned session is waiting.</small></span><Toggle checked={notifications} onChange={setStudyReminders} label="Study reminders"/></div><div className="setting-row"><span><strong>Weekly progress summary</strong><small>A short reflection on your learning week.</small></span><Toggle checked={weekly} onChange={setWeeklySummary} label="Weekly progress summary"/></div></Card><Card className="danger-card"><div className="card-header"><div><h3>Sign out</h3><p>End your current Suduq Learn session on this device.</p></div><Button variant="danger" icon="LogOut" onClick={onLogout}>Log out</Button></div></Card></div></div></div>
}
