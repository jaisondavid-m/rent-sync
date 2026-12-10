import './App.css'
import DashboardPage from '../features/dashboard/DashboardPage.jsx'
import Sidebar from '../components/layout/Sidebar.jsx'
import Topbar from '../components/layout/Topbar.jsx'

function App() {
  return (
    <div className="app-shell">
      <Sidebar />
      <div className="app-content">
        <Topbar />
        <main className="main-content" id="overview">
          <DashboardPage />
        </main>
      </div>
    </div>
  )
}

export default App
