import { Link } from 'react-router-dom'
import AuthAside from '../components/AuthAside'

function EmailVerified() {
  return (
    <div className='auth'>
      <AuthAside />
      <main className='auth-card'>
        <h2 className='mb-2'>Email verified</h2>
        <p className='secondary-color mb-4'>Your account is ready. Log in to open your first workspace.</p>
        <Link className='btn btn-primary w-100' to='/'>Go to login</Link>
      </main>
    </div>
  )
}

export default EmailVerified
