import { useState } from 'react'
import { BrowserRouter as Router, Routes, Route, Navigate } from 'react-router-dom'
import { Login } from '@/components/Login'
import { Register } from '@/components/Register'
import { Logo } from '@/components/Logo'
import { PublicHealth } from '@/components/PublicHealth'
import { PrivateEndpoints } from '@/components/PrivateEndpoints'
import { apiService } from '@/services/api'

function App() {
  const [user, setUser] = useState(apiService.getStoredUser())
  const [token, setToken] = useState(apiService.getStoredToken())

  const handleAuth = (newToken: string, userData: any) => {
    setToken(newToken)
    setUser(userData)
  }

  const handleLogout = () => {
    apiService.logout()
    setToken(null)
    setUser(null)
  }

  // Dashboard component for authenticated users
  const Dashboard = () => (
    <div className="min-h-screen bg-gradient-to-br from-gray-50 to-gray-100">
      <header className="bg-white/80 backdrop-blur-sm shadow-lg border-b border-gray-200">
        <div className="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8">
          <div className="flex justify-between items-center h-16">
            <div className="flex items-center space-x-3">
              <Logo className="w-8 h-8" />
              <h1 className="text-xl font-bold text-gray-900">Health Monitor</h1>
            </div>
            <div className="flex items-center space-x-4">
              <span className="text-sm text-gray-600">Bienvenido, <span className="font-medium text-gray-900">{user?.username}</span></span>
              <button
                onClick={handleLogout}
                className="text-sm bg-black text-white px-4 py-2 rounded-lg hover:bg-gray-800 transition-colors font-medium"
              >
                Cerrar Sesión
              </button>
            </div>
          </div>
        </div>
      </header>
      <main className="max-w-7xl mx-auto py-8 px-4 sm:px-6 lg:px-8">
        <div className="grid grid-cols-1 lg:grid-cols-2 gap-8">
          <PublicHealth />
          <PrivateEndpoints />
        </div>
      </main>
    </div>
  )

  return (
    <Router>
      <Routes>
        {token ? (
          // Authenticated routes
          <>
            <Route path="/dashboard" element={<Dashboard />} />
            <Route path="*" element={<Navigate to="/dashboard" replace />} />
          </>
        ) : (
          // Public routes
          <>
            <Route path="/login" element={<Login onLogin={handleAuth} />} />
            <Route path="/register" element={<Register onRegister={handleAuth} />} />
            <Route path="*" element={<Navigate to="/login" replace />} />
          </>
        )}
      </Routes>
    </Router>
  )
}

export default App
