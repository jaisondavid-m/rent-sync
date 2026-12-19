import { useEffect, useMemo, useState } from 'react'
import { BuildingIcon, HomeIcon, WrenchIcon } from '../../components/icons/Icons.jsx'
import { postAuth } from '../../shared/api/auth.js'
import './auth.css'

const passwordRules = [
  { label: '12 characters', test: (value) => value.length >= 12 },
  { label: 'Upper and lowercase', test: (value) => /[a-z]/.test(value) && /[A-Z]/.test(value) },
  { label: 'A number or symbol', test: (value) => /[\d\W]/.test(value) },
]

function passwordScore(password) {
  if (!password) return 0
  return passwordRules.reduce((score, rule) => score + Number(rule.test(password)), 0)
}

function AuthPage({ page }) {
  const [view, setView] = useState(page)
  const [role, setRole] = useState('OWNER')
  const [showPassword, setShowPassword] = useState(false)
  const [showConfirmation, setShowConfirmation] = useState(false)
  const [loading, setLoading] = useState(false)
  const [demoLoadingRole, setDemoLoadingRole] = useState('')
  const [demoEnabled, setDemoEnabled] = useState(false)
  const [error, setError] = useState('')
  const [notice, setNotice] = useState('')
  const [values, setValues] = useState({
    fullName: '',
    email: '',
    phone: '',
    password: '',
    confirmPassword: '',
    invitationCode: '',
  })

  const strength = useMemo(() => passwordScore(values.password), [values.password])
  const [token] = useState(() => new URLSearchParams(window.location.search).get('token') || '')

  useEffect(() => {
    if (token) {
      window.history.replaceState(null, '', window.location.pathname)
    }
  }, [token])

  useEffect(() => {
    if (view !== 'login') return
    let active = true
    fetch('/api/v1/auth/demo', { credentials: 'include' })
      .then((res) => (res.ok ? res.json() : { enabled: false }))
      .then((data) => {
        if (active) setDemoEnabled(Boolean(data?.enabled))
      })
      .catch(() => {
        if (active) setDemoEnabled(false)
      })
    return () => {
      active = false
    }
  }, [view])

  async function loginDemo(demoRole) {
    setError('')
    setNotice('')
    setDemoLoadingRole(demoRole)
    try {
      await postAuth('demo-login', { role: demoRole })
      window.location.assign('/')
    } catch (requestError) {
      setError(requestError.message)
      setDemoLoadingRole('')
    }
  }

  function updateValue(event) {
    const { name, value } = event.target
    setValues((current) => ({ ...current, [name]: value }))
  }

  async function verifyEmail() {
    setError('')
    setLoading(true)
    try {
      if (!token) {
        setError('This verification link is missing its token.')
        return
      }
      const result = await postAuth('verify-email', { token })
      setNotice(result.message)
    } catch (requestError) {
      setError(requestError.message)
    } finally {
      setLoading(false)
    }
  }

  async function submit(event) {
    event.preventDefault()
    setError('')
    setNotice('')
    if (!event.currentTarget.checkValidity()) {
      setError('Please complete each required field with a valid value.')
      event.currentTarget.querySelector(':invalid')?.focus()
      return
    }
    if (['register', 'reset-password'].includes(view) && values.password !== values.confirmPassword) {
      setError('Your passwords do not match.')
      return
    }
    setLoading(true)

    try {
      if (view === 'login') {
        await postAuth('login', { email: values.email, password: values.password })
        window.location.assign('/')
        return
      }

      if (view === 'register') {
        const result = await postAuth('register', {
          ...values,
          role,
        })
        setNotice(result.message)
        return
      }

      if (view === 'forgot') {
        const result = await postAuth('forgot-password', { email: values.email })
        setNotice(result.message)
        return
      }

      if (view === 'resend') {
        const result = await postAuth('resend-verification', { email: values.email })
        setNotice(result.message)
        return
      }

      if (view === 'reset-password') {
        const result = await postAuth('reset-password', {
          token,
          password: values.password,
          confirmPassword: values.confirmPassword,
        })
        setNotice(result.message)
      }
    } catch (requestError) {
      setError(requestError.message)
    } finally {
      setLoading(false)
    }
  }

  const title = {
    login: 'Welcome back',
    register: 'Create your account',
    forgot: 'Reset your password',
    resend: 'Get a new verification link',
    'verify-email': loading ? 'Verifying your email' : 'Email verification',
    'reset-password': 'Choose a new password',
  }[view]

  const subtitle = {
    login: 'Sign in to manage your rental portfolio.',
    register: 'A calmer way to manage every part of your rental portfolio.',
    forgot: 'Enter your email and we’ll send reset instructions if an account exists.',
    resend: 'We’ll send a fresh verification link if your account needs one.',
    'verify-email': 'We’re confirming your email address.',
    'reset-password': 'Choose a strong password you have not used before.',
  }[view]

  return (
    <main className="auth-page">
      <section className="auth-panel" aria-labelledby="auth-title">
        <a className="auth-brand" href="/login" aria-label="RentSync sign in">
          <span className="auth-brand-mark" aria-hidden="true">r</span>
          <span>rent<span>sync</span></span>
        </a>

        <div className="auth-form-wrap">
          <p className="auth-eyebrow">Property management, in sync</p>
          <h1 id="auth-title">{title}</h1>
          <p className="auth-subtitle">{subtitle}</p>

          {view === 'verify-email' ? (
            <div className="auth-message-state" aria-live="polite">
              {loading ? <span className="auth-spinner" aria-hidden="true" /> : null}
              {!notice ? (
                <button className="auth-submit" disabled={loading} onClick={verifyEmail} type="button">
                  {loading ? 'Verifying…' : 'Verify email address'}
                </button>
              ) : null}
              {error ? <p className="auth-error" role="alert">{error}</p> : null}
              {notice ? <p className="auth-success" role="status">{notice}</p> : null}
              {notice ? <a className="auth-submit-link" href="/login">Continue to sign in</a> : null}
            </div>
          ) : (
            <form className="auth-form" onSubmit={submit} noValidate>
              {view === 'register' ? (
                <>
                  <fieldset className="role-selector">
                    <legend>I’m joining as</legend>
                    <div className="role-options">
                      <button
                        aria-pressed={role === 'OWNER'}
                        className={role === 'OWNER' ? 'role-option is-selected' : 'role-option'}
                        onClick={() => setRole('OWNER')}
                        type="button"
                      >
                        <span className="role-option-title">Property owner</span>
                        <span className="role-option-description">I manage rental properties</span>
                      </button>
                      <button
                        aria-pressed={role === 'TENANT'}
                        className={role === 'TENANT' ? 'role-option is-selected' : 'role-option'}
                        onClick={() => setRole('TENANT')}
                        type="button"
                      >
                        <span className="role-option-title">Tenant</span>
                        <span className="role-option-description">I rent a home</span>
                      </button>
                      <button
                        aria-pressed={role === 'CONTRACTOR'}
                        className={role === 'CONTRACTOR' ? 'role-option is-selected' : 'role-option'}
                        onClick={() => setRole('CONTRACTOR')}
                        type="button"
                      >
                        <span className="role-option-title">Contractor</span>
                        <span className="role-option-description">I fulfill repair jobs</span>
                      </button>
                    </div>
                  </fieldset>

                  <label className="auth-field">
                    <span>Full name</span>
                    <input
                      autoComplete="name"
                      maxLength={120}
                      name="fullName"
                      onChange={updateValue}
                      required
                      value={values.fullName}
                    />
                  </label>

                  <label className="auth-field">
                    <span>Phone number</span>
                    <input
                      autoComplete="tel"
                      maxLength={32}
                      name="phone"
                      onChange={updateValue}
                      required
                      type="tel"
                      value={values.phone}
                    />
                  </label>
                </>
              ) : null}

              {view === 'reset-password' ? (
                <input autoComplete="username" className="visually-hidden" readOnly value="account" />
              ) : null}

              {['login', 'register', 'forgot', 'resend'].includes(view) ? (
                <label className="auth-field">
                  <span>Email address</span>
                  <input
                    autoComplete="email"
                    maxLength={254}
                    name="email"
                    onChange={updateValue}
                    required
                    type="email"
                    value={values.email}
                  />
                </label>
              ) : null}

              {view === 'register' && role === 'TENANT' ? (
                <label className="auth-field">
                  <span>Property invitation code <span className="field-optional">Optional</span></span>
                  <input
                    autoComplete="off"
                    maxLength={128}
                    name="invitationCode"
                    onChange={updateValue}
                    value={values.invitationCode}
                  />
                  <span className="field-hint">You can also join a property later.</span>
                </label>
              ) : null}

              {['login', 'register', 'reset-password'].includes(view) ? (
                <label className="auth-field">
                  <span>{view === 'login' ? 'Password' : 'Create password'}</span>
                  <span className="password-input-wrap">
                    <input
                      autoComplete={view === 'login' ? 'current-password' : 'new-password'}
                      maxLength={72}
                      minLength={view === 'login' ? undefined : 12}
                      name="password"
                      onChange={updateValue}
                      required
                      type={showPassword ? 'text' : 'password'}
                      value={values.password}
                    />
                    <button
                      aria-label={showPassword ? 'Hide password' : 'Show password'}
                      className="password-toggle"
                      onClick={() => setShowPassword((current) => !current)}
                      type="button"
                    >
                      {showPassword ? 'Hide' : 'Show'}
                    </button>
                  </span>
                  {view !== 'login' ? (
                    <span className="password-strength" aria-live="polite">
                      <span className="strength-track">
                        <span className={`strength-fill strength-${strength}`} />
                      </span>
                        <span>{strength === 0 ? 'Use at least 12 characters' : ['', 'Weak', 'Fair', 'Strong'][strength]}</span>
                    </span>
                  ) : null}
                </label>
              ) : null}

              {['register', 'reset-password'].includes(view) ? (
                <label className="auth-field">
                  <span>Confirm password</span>
                  <span className="password-input-wrap">
                    <input
                      autoComplete="new-password"
                      maxLength={72}
                      name="confirmPassword"
                      onChange={updateValue}
                      required
                      type={showConfirmation ? 'text' : 'password'}
                      value={values.confirmPassword}
                    />
                    <button
                      aria-label={showConfirmation ? 'Hide confirmation password' : 'Show confirmation password'}
                      className="password-toggle"
                      onClick={() => setShowConfirmation((current) => !current)}
                      type="button"
                    >
                      {showConfirmation ? 'Hide' : 'Show'}
                    </button>
                  </span>
                </label>
              ) : null}

              {view === 'register' || view === 'reset-password' ? (
                <ul className="password-rules" aria-label="Password strength checklist">
                  {passwordRules.map((rule) => (
                    <li className={rule.test(values.password) ? 'rule-met' : ''} key={rule.label}>
                      {rule.label}
                    </li>
                  ))}
                </ul>
              ) : null}

              {view === 'login' ? (
                <button className="auth-text-button forgot-link" onClick={() => setView('forgot')} type="button">
                  Forgot password?
                </button>
              ) : null}

              {error ? <p className="auth-error" role="alert">{error}</p> : null}
              {notice ? <p className="auth-success" role="status">{notice}</p> : null}

              <button className="auth-submit" disabled={loading} type="submit">
                {loading ? 'Please wait…' : {
                  login: 'Sign in',
                  register: 'Create account',
                  forgot: 'Send reset instructions',
                  resend: 'Send verification link',
                  'reset-password': 'Save new password',
                }[view]}
              </button>

              {view === 'login' ? (
                <button className="auth-text-button" onClick={() => setView('resend')} type="button">
                  Need a new verification link?
                </button>
              ) : null}
              {['forgot', 'resend', 'reset-password'].includes(view) ? (
                <button className="auth-text-button" onClick={() => setView('login')} type="button">
                  Back to sign in
                </button>
              ) : null}
            </form>
          )}

          {view === 'login' ? (
            <p className="auth-switch">
              New to RentSync? <a href="/register">Create an account</a>
            </p>
          ) : view === 'register' ? (
            <p className="auth-switch">
              Already have an account? <a href="/login">Sign in</a>
            </p>
          ) : null}

          {view === 'login' && demoEnabled ? (
            <section className="demo-access" aria-labelledby="demo-access-title">
              <div className="demo-access-header">
                <h2 id="demo-access-title">Explore Rent-Sync</h2>
                <p>Experience the platform using a live demo account. No registration required.</p>
              </div>
              <div className="demo-cards">
                <div className="demo-card">
                  <div className="demo-card-top">
                    <span className="demo-card-icon"><BuildingIcon size={16} /></span>
                    <div>
                      <strong>Property Owner</strong>
                      <span>Manage properties, tenants, rent and maintenance.</span>
                    </div>
                  </div>
                  <button
                    className="demo-card-button"
                    disabled={loading || Boolean(demoLoadingRole)}
                    onClick={() => loginDemo('OWNER')}
                    type="button"
                  >
                    {demoLoadingRole === 'OWNER' ? 'Signing in…' : 'Explore as Owner'}
                  </button>
                </div>

                <div className="demo-card">
                  <div className="demo-card-top">
                    <span className="demo-card-icon"><HomeIcon size={16} /></span>
                    <div>
                      <strong>Tenant</strong>
                      <span>Explore your home, rental payments and maintenance requests.</span>
                    </div>
                  </div>
                  <button
                    className="demo-card-button"
                    disabled={loading || Boolean(demoLoadingRole)}
                    onClick={() => loginDemo('TENANT')}
                    type="button"
                  >
                    {demoLoadingRole === 'TENANT' ? 'Signing in…' : 'Explore as Tenant'}
                  </button>
                </div>

                <div className="demo-card">
                  <div className="demo-card-top">
                    <span className="demo-card-icon"><WrenchIcon size={16} /></span>
                    <div>
                      <strong>Contractor</strong>
                      <span>Quote on repairs, upload before/after photos, and track jobs.</span>
                    </div>
                  </div>
                  <button
                    className="demo-card-button"
                    disabled={loading || Boolean(demoLoadingRole)}
                    onClick={() => loginDemo('CONTRACTOR')}
                    type="button"
                  >
                    {demoLoadingRole === 'CONTRACTOR' ? 'Signing in…' : 'Explore as Contractor'}
                  </button>
                </div>
              </div>
            </section>
          ) : null}
        </div>

        <footer className="auth-footer">
          <span>© {new Date().getFullYear()} RentSync</span>
          <span>Secure property management</span>
        </footer>
      </section>

      <aside className="auth-story" aria-label="About RentSync">
        <div className="story-orbit story-orbit-one" />
        <div className="story-orbit story-orbit-two" />
        <div className="story-content">
          <span className="story-kicker">A better way to manage home</span>
          <h2>More clarity for every place you call home.</h2>
          <p>Bring owners, tenants, and the details of property management into one calm, connected workspace.</p>
          <div className="story-card" aria-hidden="true">
            <span className="story-card-mark">r</span>
            <span className="story-card-copy">
              <strong>Everything in sync.</strong>
              <span>Designed for the people behind every property.</span>
            </span>
            <span className="story-card-spark">↗</span>
          </div>
        </div>
        <span className="story-caption">Property management, thoughtfully connected.</span>
      </aside>
    </main>
  )
}

export default AuthPage
