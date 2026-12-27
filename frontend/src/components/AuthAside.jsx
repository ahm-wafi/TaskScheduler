const DAYS = ['Mon', 'Tue', 'Wed', 'Thu', 'Fri']
// column = day, row/span = position in the day
const BLOCKS = [
  { title: 'Standup', day: 1, row: 1, span: 1, color: '#3d6fee' },
  { title: 'Write brief', day: 1, row: 3, span: 3, color: '#FFD700' },
  { title: 'Design review', day: 2, row: 2, span: 2, color: '#FF6B6B' },
  { title: 'Standup', day: 3, row: 1, span: 1, color: '#3d6fee' },
  { title: 'Focus time', day: 3, row: 3, span: 4, color: '#90EE90' },
  { title: 'Client call', day: 4, row: 2, span: 1, color: '#FF8C00' },
  { title: 'Planning', day: 4, row: 4, span: 2, color: '#87CEEB' },
  { title: 'Demo', day: 5, row: 1, span: 2, color: '#FF6B6B' },
]

// Left half of the sign-in page: what the product is, with a sample week.
export default function AuthAside() {
  return (
    <aside className='auth-aside'>
      <span className='brand'><img src='/logo.svg' alt='' />Task Scheduler</span>
      <div>
        <h1>Your tasks and meetings, side by side</h1>
        <p>Time your tasks, plan the month, and share a workspace with the people you work with.</p>
      </div>
      <div className='week' aria-hidden='true'>
        {DAYS.map((day, i) => <span key={day} style={{ gridColumn: i + 1, gridRow: 1 }}>{day}</span>)}
        {BLOCKS.map(b => (
          <div key={`${b.day}-${b.row}`} style={{ '--event': b.color, gridColumn: b.day, gridRow: `${b.row + 1} / span ${b.span}` }}>{b.title}</div>
        ))}
      </div>
    </aside>
  )
}
