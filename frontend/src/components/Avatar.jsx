// Circle with the user's initials.
export default function Avatar({ user, large }) {
  const initials = [user.first_name, user.last_name].map(n => [...(n ?? '')][0] ?? '').join('').toUpperCase()
  return <span className={`avatar ${large ? 'large' : ''}`} aria-hidden='true'>{initials}</span>
}
