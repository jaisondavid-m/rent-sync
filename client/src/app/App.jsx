import { useEffect, useState } from 'react'
import './App.css'
import AuthPage from '../features/auth/AuthPage.jsx'
import DashboardPage from '../features/dashboard/DashboardPage.jsx'
import Sidebar from '../components/layout/Sidebar.jsx'
import Topbar from '../components/layout/Topbar.jsx'
import { getCurrentUser, postAuth } from '../shared/api/auth.js'

function App() {
  const page = {
    '/login': 'login',
    '/register': 'register',
    '/verify-email': 'verify-email',
    '/reset-password': 'reset-password',
  }[window.location.pathname]

  if (page) return <AuthPage key={page} page={page} />
  return <AuthenticatedDashboard />
}

function AuthenticatedDashboard() {
  const [user, setUser] = useState(null)
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState('')

  useEffect(() => {
    let active = true
    getCurrentUser()
      .then((currentUser) => {
        if (active) setUser(currentUser)
      })
      .catch((requestError) => {
        if (!active) return
        if (requestError.status === 401) {
          window.location.replace('/login')
          return
        }
        setError(requestError.message)
      })
      .finally(() => {
        if (active) setLoading(false)
      })

    return () => {
      active = false
    }
  }, [])

  async function logout() {
    setError('')
    setLoading(true)
    try {
      await postAuth('logout', {})
      window.location.replace('/login')
    } catch (requestError) {
      setError(requestError.message)
      setLoading(false)
    }
  }

  if (loading) {
    return (
      <main className="dashboard-auth-state" aria-live="polite">
        <span className="auth-spinner" aria-hidden="true" />
        <p>Checking your session…</p>
      </main>
    )
  }

  if (!user) {
    return (
      <main className="dashboard-auth-state">
        <p className="auth-error" role="alert">{error || 'Unable to load your account.'}</p>
        <button className="auth-submit" onClick={() => window.location.reload()} type="button">
          Try again
        </button>
      </main>
    )
  }

  return (
    <div className="app-shell">
      <Sidebar />
      <div className="app-content">
        <Topbar onLogout={logout} user={user} />
        {error ? <p className="dashboard-error" role="alert">{error}</p> : null}
        <main className="main-content" id="overview">
          <DashboardPage />
        </main>
      </div>
    </div>
  )
}

export default App
