import { useState } from 'react'
import { authApi } from '../api/config'
import type { MainMagicLinkRequest, MainVerifyTokenRequest } from '../api/models'

interface User {
  id: string
  email: string
  isCustomer: boolean
}

interface AuthData {
  access_token: string
  user: User
}

interface LoginProps {
  onLoginSuccess: (authData: AuthData) => void
}

function Login({ onLoginSuccess }: LoginProps) {
  const [email, setEmail] = useState('')
  const [token, setToken] = useState('')
  const [step, setStep] = useState<'email' | 'token'>('email')
  const [loading, setLoading] = useState(false)
  const [error, setError] = useState('')

  // Step 1: Request magic link
  const handleRequestMagicLink = async (e: React.FormEvent) => {
    e.preventDefault()
    if (!email) return

    setLoading(true)
    setError('')

    try {
      const request: MainMagicLinkRequest = { email }
      await authApi.authMagicLinkPost(request)
      
      setStep('token')
      setError('')
    } catch (err: any) {
      console.error('Magic link error:', err)
      if (err.response?.data?.error) {
        setError(err.response.data.error)
      } else {
        setError('Network error. Make sure the API server is running.')
      }
    } finally {
      setLoading(false)
    }
  }

  // Step 2: Verify token
  const handleVerifyToken = async (e: React.FormEvent) => {
    e.preventDefault()
    if (!token) return

    setLoading(true)
    setError('')

    try {
      const request: MainVerifyTokenRequest = { token }
      const response = await authApi.authVerifyTokenPost(request)
      
      // Transform the API response to match our AuthData interface
      const authData: AuthData = {
        access_token: response.data.access_token || '',
        user: {
          id: response.data.user?.id || '',
          email: response.data.user?.email || '',
          isCustomer: response.data.user?.isCustomer || false
        }
      }
      
      onLoginSuccess(authData)
    } catch (err: any) {
      console.error('Token verification error:', err)
      if (err.response?.data?.error) {
        setError(err.response.data.error)
      } else {
        setError('Network error. Make sure the API server is running.')
      }
    } finally {
      setLoading(false)
    }
  }

  // Back to email step
  const handleBackToEmail = () => {
    setStep('email')
    setToken('')
    setError('')
  }

  return (
    <div className="login-container">
      <div className="login-form">
        <h2>Login</h2>
        
        {error && <div className="error-message">{error}</div>}
        
        {step === 'email' ? (
          <form onSubmit={handleRequestMagicLink}>
            <div className="form-group">
              <label htmlFor="email">Email Address</label>
              <input
                type="email"
                id="email"
                value={email}
                onChange={(e) => setEmail(e.target.value)}
                placeholder="Enter your email"
                required
                disabled={loading}
              />
            </div>
            <button type="submit" disabled={loading}>
              {loading ? 'Sending...' : 'Send Magic Link'}
            </button>
            <p className="help-text">
              We'll send a magic link to your email for secure login.
            </p>
          </form>
        ) : (
          <form onSubmit={handleVerifyToken}>
            <p>A magic link has been sent to the server logs.</p>
            <p><strong>Check the API server console for your token!</strong></p>
            
            <div className="form-group">
              <label htmlFor="token">Magic Link Token</label>
              <input
                type="text"
                id="token"
                value={token}
                onChange={(e) => setToken(e.target.value)}
                placeholder="Paste your token here"
                required
                disabled={loading}
              />
            </div>
            <button type="submit" disabled={loading}>
              {loading ? 'Verifying...' : 'Login'}
            </button>
            <button type="button" onClick={handleBackToEmail} className="secondary">
              Back to Email
            </button>
          </form>
        )}
        
        <div className="demo-note">
          <h3>Demo User</h3>
          <p>Use email: <strong>test@example.com</strong></p>
          <p>The magic link will appear in the API server logs.</p>
        </div>
      </div>
    </div>
  )
}

export default Login