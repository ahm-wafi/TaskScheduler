import { useState } from 'react'
import AuthAside from './AuthAside'
import { API_BASE_URL } from '../config.js'

export default function Authentication({ setIsAuthenticated }) {
  const [isLogin, setIsLogin] = useState(true)
  const [isSignupSuccess, setIsSignupSuccess] = useState(false)
  const [formData, setFormData] = useState({
    email: '',
    password: '',
    first_name: '',
    last_name: ''
  })
  const [loading, setLoading] = useState(false)
  const [error, setError] = useState('')
  const [resendState, setResendState] = useState({ loading: false, message: '', isError: false })

  const resendVerification = async () => {
    setResendState({ loading: true, message: '', isError: false })
    try {
      const response = await fetch(`${API_BASE_URL}/users/resend-verification`, {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ email: formData.email })
      })
      const data = await response.json().catch(() => ({}))
      setResendState({
        loading: false,
        message: response.ok ? data.message : (data.error || 'Could not resend the email.'),
        isError: !response.ok
      })
    } catch {
      setResendState({ loading: false, message: 'Network error. Please try again.', isError: true })
    }
  }

  const resendBlock = (
    <div className='mb-3'>
      <button
        type='button'
        className='btn btn-quiet w-100'
        onClick={resendVerification}
        disabled={resendState.loading || !formData.email}
      >
        {resendState.loading ? (
          <span className='spinner-border spinner-border-sm' role='status'>
            <span className='visually-hidden'>Sending...</span>
          </span>
        ) : 'Resend verification email'}
      </button>
      {resendState.message && (
        <div className={`small mt-2 ${resendState.isError ? 'text-danger-emphasis' : 'text-success-emphasis'}`}>
          {resendState.message}
        </div>
      )}
    </div>
  )

  const handleInputChange = (e) => {
    setFormData({
      ...formData,
      [e.target.name]: e.target.value
    })
  }

  const handleSubmit = async (e) => {
    e.preventDefault()
    setLoading(true)
    setError('')
    setResendState({ loading: false, message: '', isError: false })

    try {
      const endpoint = isLogin ? '/users/login' : '/users/signup'
      const response = await fetch(`${API_BASE_URL}${endpoint}`, {
        method: 'POST',
        headers: {
          'Content-Type': 'application/json'
        },
        body: JSON.stringify(formData)
      })

      const data = await response.json()

      if (response.ok) {
        if (isLogin){
            localStorage.setItem('token', data.token)
            // a workspace picked by a previous user on this browser is not ours
            localStorage.removeItem('workspaceId')
            setIsAuthenticated(true)
        }else{
            setIsSignupSuccess(true)
        }
      } else {
        setError(data.error || 'Authentication failed')
      }
    } catch {
      setError('Network error. Please try again.')
    } finally {
      setLoading(false)
    }
  }

  return (
    <>
        <div className='auth'>
            <AuthAside />
            <div className='auth-card'>
                {
                    isSignupSuccess ? (
                        // sign up success message
                        <div>
                            <h2 className='mb-3'>
                                Check your email
                            </h2>
                            <p className='secondary-color mb-4'>
                                We sent you a link. Open it to verify your account, then log in.
                            </p>
                            <p className='secondary-color small mb-2'>
                                Didn't get it?
                            </p>
                            {resendBlock}
                            <button
                                className='btn btn-primary w-100'
                                onClick={() => {
                                    setIsSignupSuccess(false)
                                    setIsLogin(true)
                                }}
                            >
                                Go to Login
                            </button>
                        </div>
                    ) : (
                        <>
                            <h2 className='mb-4'>
                                {isLogin ? 'Log in' : 'Create your account'}
                            </h2>

                            {error && (
                            <div className='alert alert-danger' role='alert'>
                                {error}
                            </div>
                            )}

                            {isLogin && error === 'Email not verified' && resendBlock}

                            <form onSubmit={handleSubmit}>
                            {!isLogin && (
                                <>
                                <div className='mb-3'>
                                    <label className='form-label' htmlFor='first_name'>First name</label>
                                    <input
                                    type='text'
                                    className='form-control'
                                    name='first_name'
                                    id='first_name'
                                    value={formData.first_name}
                                    onChange={handleInputChange}
                                    required={!isLogin}
                                    />
                                </div>
                                <div className='mb-3'>
                                    <label className='form-label' htmlFor='last_name'>Last name</label>
                                    <input
                                    type='text'
                                    className='form-control'
                                    name='last_name'
                                    id='last_name'
                                    value={formData.last_name}
                                    onChange={handleInputChange}
                                    required={!isLogin}
                                    />
                                </div>
                                </>
                            )}

                            <div className='mb-3'>
                                <label className='form-label' htmlFor='email'>Email</label>
                                <input
                                type='email'
                                className='form-control'
                                name='email'
                                id='email'
                                value={formData.email}
                                onChange={handleInputChange}
                                required
                                />
                            </div>

                            <div className='mb-4'>
                                <label className='form-label' htmlFor='password'>Password</label>
                                <input
                                type='password'
                                className='form-control'
                                name='password'
                                id='password'
                                value={formData.password}
                                onChange={handleInputChange}
                                minLength={isLogin ? undefined : 8}
                                aria-describedby={isLogin ? undefined : 'password-help'}
                                required
                                />
                                {!isLogin && <div className='form-text' id='password-help'>Use at least 8 characters.</div>}
                            </div>

                            <button
                                type='submit'
                                className='btn btn-primary w-100 mb-3'
                                disabled={loading}
                            >
                                {loading ? (
                                <span className='spinner-border spinner-border-sm' role='status'>
                                    <span className='visually-hidden'>Loading...</span>
                                </span>
                                ) : (
                                isLogin ? 'Log in' : 'Sign up'
                                )}
                            </button>
                            </form>

                            <div className='d-flex gap-2'>
                            <span className='secondary-color'>
                                {isLogin ? "Don't have an account? " : "Already have an account? "}
                            </span>
                            <button
                                className='btn btn-link p-0'
                                onClick={() => { setIsLogin(!isLogin); setError('') }}
                            >
                                {isLogin ? 'Sign up' : 'Log in'}
                            </button>
                            </div>
                        </>
                    )
                }
                
            </div>
        </div>
    </>
  )
}
