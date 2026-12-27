import { useState, useEffect } from 'react'
import { Link, Navigate, useNavigate } from 'react-router-dom'
import { format } from 'date-fns'
import AppHeader from '../components/AppHeader'
import Avatar from '../components/Avatar'
import { getMe, updateMe, changePassword } from '../api/userApi'
import { listWorkspaces } from '../api/workspaceApi'
import { getActiveWorkspaceId, setActiveWorkspaceId, signOut } from '../api/client'

function Section({ title, description, children }) {
  return (
    <section className='account-section'>
      <header>
        <h2>{title}</h2>
        <p>{description}</p>
      </header>
      <div>{children}</div>
    </section>
  )
}

// Shows the outcome of a save: { ok, text } or null
function Result({ result }) {
  return result && <div className={`alert py-2 ${result.ok ? 'alert-success' : 'alert-danger'}`} role='status'>{result.text}</div>
}

function NameForm({ user, onSaved }) {
  const [firstName, setFirstName] = useState(user.first_name)
  const [lastName, setLastName] = useState(user.last_name)
  const [saving, setSaving] = useState(false)
  const [result, setResult] = useState(null)

  const first = firstName.trim(), last = lastName.trim()
  const unchanged = first === user.first_name && last === user.last_name

  const handleSubmit = async (e) => {
    e.preventDefault()
    setSaving(true)
    setResult(null)
    try {
      const updated = await updateMe(first, last)
      if (updated) {
        onSaved(updated)
        setResult({ ok: true, text: 'Profile saved' })
      }
    } catch (err) {
      setResult({ ok: false, text: err.message })
    } finally {
      setSaving(false)
    }
  }

  return (
    <form onSubmit={handleSubmit}>
      <Result result={result} />
      <div className='field-pair mb-3'>
        <div>
          <label className='form-label' htmlFor='first-name'>First name</label>
          <input id='first-name' className='form-control' value={firstName} maxLength={50} required autoComplete='given-name'
            onChange={(e) => setFirstName(e.target.value)} />
        </div>
        <div>
          <label className='form-label' htmlFor='last-name'>Last name</label>
          <input id='last-name' className='form-control' value={lastName} maxLength={50} required autoComplete='family-name'
            onChange={(e) => setLastName(e.target.value)} />
        </div>
      </div>
      <button type='submit' className='btn btn-primary' disabled={saving || unchanged || !first || !last}>
        {saving ? 'Saving…' : 'Save changes'}
      </button>
    </form>
  )
}

function PasswordForm({ email }) {
  const empty = { current: '', next: '', repeat: '' }
  const [form, setForm] = useState(empty)
  const [saving, setSaving] = useState(false)
  const [result, setResult] = useState(null)

  const handleSubmit = async (e) => {
    e.preventDefault()
    if (form.next !== form.repeat) {
      setResult({ ok: false, text: "The new passwords don't match" })
      return
    }
    setSaving(true)
    setResult(null)
    try {
      if (await changePassword(form.current, form.next)) {
        setForm(empty)
        setResult({ ok: true, text: 'Password changed' })
      }
    } catch (err) {
      setResult({ ok: false, text: err.message })
    } finally {
      setSaving(false)
    }
  }

  const field = (key, label, autoComplete) => (
    <div>
      <label className='form-label' htmlFor={`password-${key}`}>{label}</label>
      <input id={`password-${key}`} type='password' className='form-control' value={form[key]} required autoComplete={autoComplete}
        minLength={key === 'current' ? undefined : 8}
        onChange={(e) => setForm({ ...form, [key]: e.target.value })} />
    </div>
  )

  return (
    <form onSubmit={handleSubmit}>
      <Result result={result} />
      {/* lets password managers match the change to the right account */}
      <input type='email' value={email} autoComplete='username' readOnly hidden />
      <div className='mb-3'>{field('current', 'Current password', 'current-password')}</div>
      <div className='field-pair mb-3'>
        {field('next', 'New password', 'new-password')}
        {field('repeat', 'Repeat new password', 'new-password')}
      </div>
      <button type='submit' className='btn btn-primary' disabled={saving || !form.current || !form.next || !form.repeat}>
        {saving ? 'Changing…' : 'Change password'}
      </button>
    </form>
  )
}

export default function AccountPage() {
  const navigate = useNavigate()
  const signedIn = Boolean(localStorage.getItem('token'))
  const [user, setUser] = useState(null)
  const [workspaces, setWorkspaces] = useState([])
  const [error, setError] = useState('')

  useEffect(() => {
    if (!signedIn) return
    Promise.all([getMe(), listWorkspaces()])
      .then(([me, list]) => {
        setUser(me)
        setWorkspaces(list?.workspaces ?? [])
      })
      .catch(err => setError(err.message))
  }, [signedIn])

  if (!signedIn) return <Navigate to='/' replace />

  const openWorkspace = (id) => {
    setActiveWorkspaceId(id)
    navigate('/')
  }

  return (
    <>
      <AppHeader user={user} />
      <main className='account'>
        <Link to='/' className='btn btn-sm btn-quiet'>Back to calendar</Link>
        {error && <div className='alert alert-danger mt-4' role='alert'>Couldn't load your account: {error}</div>}
        {!user && !error && (
          <div className='text-center py-5'>
            <div className='spinner-border' role='status'><span className='visually-hidden'>Loading...</span></div>
          </div>
        )}
        {user && (
          <>
            <div className='identity'>
              <Avatar user={user} large />
              <div>
                <h1>{user.first_name} {user.last_name}</h1>
                <div className='secondary-color'>Member since {format(new Date(user.created_at), 'd MMMM yyyy')}</div>
              </div>
            </div>

            <Section title='Profile' description='Your name is shown to people in your workspaces.'>
              <NameForm user={user} onSaved={setUser} />
            </Section>

            <Section title='Email' description='Used to sign in and to receive invitations.'>
              <div className='d-flex align-items-center flex-wrap gap-2'>
                <span className='text-break'>{user.email}</span>
                <span className={`pill ${user.is_email_verified ? 'accent' : ''}`}>{user.is_email_verified ? 'Verified' : 'Not verified'}</span>
              </div>
            </Section>

            <Section title='Password' description='Use at least 8 characters.'>
              <PasswordForm email={user.email} />
            </Section>

            <Section title='Workspaces' description='Workspaces you own or have joined.'>
              {workspaces.length === 0 && <p className='secondary-color m-0'>You don't belong to any workspace yet.</p>}
              {workspaces.map(w => (
                <div key={w.id} className='row-item'>
                  <div>
                    <div className='text-truncate fw-medium'>{w.name}</div>
                    <div className='secondary-color small text-truncate'>
                      {w.is_owner ? 'You own this workspace' : `Owned by ${w.owner?.first_name} ${w.owner?.last_name}`}
                      {w.id === getActiveWorkspaceId() && ', currently open'}
                    </div>
                  </div>
                  <button type='button' className='btn btn-sm btn-quiet' onClick={() => openWorkspace(w.id)} aria-label={`Open ${w.name}`}>Open</button>
                </div>
              ))}
            </Section>

            <Section title='Sign out' description='Ends your session in this browser.'>
              <button type='button' className='btn btn-quiet' onClick={signOut}>Sign out</button>
            </Section>
          </>
        )}
      </main>
    </>
  )
}
