import { useState, useEffect } from 'react'
import { BrowserRouter as Router, Routes, Route, Navigate } from 'react-router-dom'
import Login from './components/Login'
import Chat from './components/Chat'
import VerifyToken from './components/VerifyToken'
import './App.css'

interface User {
  id: string
  email: string
  isCustomer: boolean
}

interface AuthData {
  access_token: string
  user: User
}

function App() {
  const [user, setUser] = useState<User | null>(null)
  const [token, setToken] = useState<string | null>(null)

  // Check for token in localStorage on mount
  useEffect(() => {
    const savedToken = localStorage.getItem('auth_token')
    const savedUser = localStorage.getItem('user_data')
    
    if (savedToken && savedUser) {
      setToken(savedToken)
      setUser(JSON.parse(savedUser))
    }
  }, [])

  // Login success handler
  const handleLoginSuccess = (authData: AuthData) => {
    setToken(authData.access_token)
    setUser(authData.user)
    
    // Save to localStorage
    localStorage.setItem('auth_token', authData.access_token)
    localStorage.setItem('user_data', JSON.stringify(authData.user))
  }

  // Logout handler
  const handleLogout = () => {
    setToken(null)
    setUser(null)
    localStorage.removeItem('auth_token')
    localStorage.removeItem('user_data')
  }

  return (
    <Router>
      <div className="app">
        <header className="app-header">
          <h1>Chat Demo</h1>
          {user && (
            <div className="user-info">
              <span>Welcome, {user.email}</span>
              <button onClick={handleLogout} className="logout-btn">
                Logout
              </button>
            </div>
          )}
        </header>

        <main className="app-main">
          <Routes>
            <Route 
              path="/auth/verify" 
              element={<VerifyToken onLoginSuccess={handleLoginSuccess} />} 
            />
            <Route 
              path="/" 
              element={
                user ? (
                  <Chat token={token} />
                ) : (
                  <Login onLoginSuccess={handleLoginSuccess} />
                )
              } 
            />
            <Route path="*" element={<Navigate to="/" replace />} />
          </Routes>
        </main>
      </div>
    </Router>
  )
}

export default App
