import { Link } from 'react-router-dom'
import Avatar from './Avatar'
import { SignOutIcon } from './Icons'
import { signOut } from '../api/client'

// Top bar of every signed-in page. children go between the logo and the account link.
export default function AppHeader({ user, children }) {
  return (
    <header className='app-header'>
      <Link className='brand' to='/'><img src='/logo.svg' alt='' />Task Scheduler</Link>
      {children}
      <div className='d-flex align-items-center gap-1 ms-auto'>
        {user && (
          <Link className='account-link' to='/account' aria-label='Your account'>
            <Avatar user={user} />
            <span className='text-truncate'>{user.first_name}</span>
          </Link>
        )}
        <button type='button' className='icon-btn' onClick={signOut} title='Sign out' aria-label='Sign out'><SignOutIcon /></button>
      </div>
    </header>
  )
}
