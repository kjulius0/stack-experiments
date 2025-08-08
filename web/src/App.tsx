import { useState, useEffect } from 'react'
import { BrowserRouter as Router, Routes, Route, Navigate } from 'react-router-dom'
import { setAuthToken } from './api/config'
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

  // Check for token in localStorage on mount
  useEffect(() => {
    const savedToken = localStorage.getItem('auth_token')
    const savedUser = localStorage.getItem('user_data')
    
    if (savedToken && savedUser) {
      setUser(JSON.parse(savedUser))
      // Configure API clients with the saved token
      setAuthToken(savedToken)
    }
  }, [])

  // Login success handler
  const handleLoginSuccess = (authData: AuthData) => {
    setUser(authData.user)
    
    // Configure API clients with the new token
    setAuthToken(authData.access_token)
    
    // Save to localStorage
    localStorage.setItem('auth_token', authData.access_token)
    localStorage.setItem('user_data', JSON.stringify(authData.user))
  }

  // Logout handler
  const handleLogout = () => {
    setUser(null)
    
    // Clear API client authentication
    setAuthToken(null)
    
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
                  <Chat />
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
