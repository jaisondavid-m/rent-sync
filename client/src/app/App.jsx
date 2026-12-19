import { Suspense, lazy, useEffect, useState } from 'react'
import './App.css'
import AuthPage from '../features/auth/AuthPage.jsx'
import DashboardPage from '../features/dashboard/DashboardPage.jsx'
import PropertiesPage from '../features/properties/PropertiesPage.jsx'
import TenantsPage from '../features/tenants/TenantsPage.jsx'
import MaintenancePage from '../features/maintenance/MaintenancePage.jsx'
import PaymentsPage from '../features/payments/PaymentsPage.jsx'
import InspectionsPage from '../features/inspections/InspectionsPage.jsx'
import VendorsPage from '../features/vendors/VendorsPage.jsx'
import Sidebar from '../components/layout/Sidebar.jsx'
import Topbar from '../components/layout/Topbar.jsx'
import InteractiveCityBackground from '../components/city/InteractiveCityBackground.jsx'
import { ToastProvider } from '../components/ui/ToastContext.jsx'
import { getCurrentUser, postAuth } from '../shared/api/auth.js'

const PropertyTwinPage = lazy(() => import('../features/property3d/PropertyTwinPage.jsx'))
const AIInspectorPage = lazy(() => import('../features/ai-inspector/AIInspectorPage.jsx'))

function App() {
  const page = {
    '/login': 'login',
    '/register': 'register',
    '/verify-email': 'verify-email',
    '/reset-password': 'reset-password',
  }[window.location.pathname]

  if (page) {
    return (
      <>
        <InteractiveCityBackground variant="auth" />
        <AuthPage key={page} page={page} />
      </>
    )
  }
  return (
    <>
      <InteractiveCityBackground variant="workspace" />
      <AuthenticatedDashboard />
    </>
  )
}

function AuthenticatedDashboard() {
  const [user, setUser] = useState(null)
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState('')
  const [currentView, setCurrentView] = useState('overview')
  const [selectedPropertyId, setSelectedPropertyId] = useState(null)
  const [mobileNavOpen, setMobileNavOpen] = useState(false)

  useEffect(() => {
    if (!mobileNavOpen) return
    function onKeyDown(e) {
      if (e.key === 'Escape') setMobileNavOpen(false)
    }
    window.addEventListener('keydown', onKeyDown)
    return () => window.removeEventListener('keydown', onKeyDown)
  }, [mobileNavOpen])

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
    <ToastProvider>
    <div className="app-shell">
      <Sidebar
        role={user.role}
        currentView={currentView}
        isOpen={mobileNavOpen}
        onClose={() => setMobileNavOpen(false)}
        onNavigate={(view) => {
          setSelectedPropertyId(null)
          setCurrentView(view)
          setMobileNavOpen(false)
          window.scrollTo({ top: 0, behavior: 'smooth' })
        }}
      />
      <div className="app-content">
        <Topbar
          currentView={currentView}
          menuOpen={mobileNavOpen}
          onLogout={logout}
          onToggleMenu={() => setMobileNavOpen((v) => !v)}
          user={user}
        />
        {error ? <p className="dashboard-error" role="alert">{error}</p> : null}
        <main className="main-content" id="overview">
          {currentView === 'properties' ? (
            <PropertiesPage
              user={user}
              initialPropertyId={selectedPropertyId}
              onOpenProperty3D={(propId) => {
                setSelectedPropertyId(propId)
                setCurrentView('twin3d')
              }}
            />
          ) : currentView === 'tenants' ? (
            <TenantsPage user={user} />
          ) : currentView === 'maintenance' ? (
            <MaintenancePage
              user={user}
              onOpenAIInspector={() => setCurrentView('ai-inspector')}
            />
          ) : currentView === 'vendors' || (user.role === 'CONTRACTOR' && currentView === 'overview') ? (
            <VendorsPage user={user} onNavigate={setCurrentView} />
          ) : currentView === 'payments' ? (
            <PaymentsPage user={user} />
          ) : currentView === 'inspections' ? (
            <InspectionsPage user={user} />
          ) : currentView === 'ai-inspector' ? (
            <Suspense fallback={<section className="panel"><p className="muted-copy">Loading AI Property Inspector…</p></section>}>
              <AIInspectorPage
                user={user}
                onOpenProperty3D={(propId) => {
                  setSelectedPropertyId(propId)
                  setCurrentView('twin3d')
                }}
                onOpenMaintenance={() => setCurrentView('maintenance')}
              />
            </Suspense>
          ) : currentView === 'twin3d' ? (
            <Suspense fallback={<section className="panel"><p className="muted-copy">Loading 3D Property Twin…</p></section>}>
              <PropertyTwinPage initialPropertyId={selectedPropertyId} />
            </Suspense>
          ) : (
            <DashboardPage
              user={user}
              onNavigate={setCurrentView}
              onOpenProperty3D={(propId) => {
                setSelectedPropertyId(propId)
                setCurrentView('twin3d')
              }}
            />
          )}
        </main>
      </div>
    </div>
    </ToastProvider>
  )
}

export default App
