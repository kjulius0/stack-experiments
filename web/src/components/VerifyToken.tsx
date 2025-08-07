import { useState, useEffect } from 'react'
import { useSearchParams, useNavigate } from 'react-router-dom'
import { authApi } from '../api/config'

interface User {
  id: string
  email: string
  isCustomer: boolean
}

interface AuthData {
  access_token: string
  user: User
}

interface VerifyTokenProps {
  onLoginSuccess: (authData: AuthData) => void
}

const VerifyToken = ({ onLoginSuccess }: VerifyTokenProps) => {
  const [searchParams] = useSearchParams()
  const navigate = useNavigate()
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState<string | null>(null)

  useEffect(() => {
    const token = searchParams.get('token')
    
    if (!token) {
      setError('No token provided')
      setLoading(false)
      return
    }

    const verifyToken = async () => {
      try {
        const response = await authApi.authVerifyTokenPost({
          token
        })

        const { data } = response
        
        // Validate required fields exist
        if (!data.access_token || !data.user?.id || !data.user?.email) {
          throw new Error('Invalid response from server')
        }

        const authData: AuthData = {
          access_token: data.access_token,
          user: {
            id: data.user.id,
            email: data.user.email,
            isCustomer: data.user.isCustomer || false
          }
        }

        onLoginSuccess(authData)
        navigate('/')
      } catch (err: any) {
        console.error('Token verification failed:', err)
        setError('Invalid or expired token')
      } finally {
        setLoading(false)
      }
    }

    verifyToken()
  }, [searchParams, onLoginSuccess, navigate])

  if (loading) {
    return (
      <div className="verify-container">
        <div className="card">
          <h2>Verifying Token...</h2>
          <p>Please wait while we verify your magic link.</p>
        </div>
      </div>
    )
  }

  if (error) {
    return (
      <div className="verify-container">
        <div className="card">
          <h2>Verification Failed</h2>
          <p>{error}</p>
          <button onClick={() => navigate('/')} className="btn-primary">
            Go to Login
          </button>
        </div>
      </div>
    )
  }

  return (
    <div className="verify-container">
      <div className="card">
        <h2>Success!</h2>
        <p>You have been successfully logged in.</p>
      </div>
    </div>
  )
}

export default VerifyToken