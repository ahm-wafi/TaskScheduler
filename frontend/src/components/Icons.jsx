// Line icons on a 24px grid; decorative, so the button around them needs its own label.
function Icon({ size = 18, children }) {
  return (
    <svg width={size} height={size} viewBox='0 0 24 24' fill='none' stroke='currentColor' strokeWidth='2'
      strokeLinecap='round' strokeLinejoin='round' aria-hidden='true'>
      {children}
    </svg>
  )
}

export const RefreshIcon = () => <Icon><path d='M3 12a9 9 0 1 0 9-9 9.75 9.75 0 0 0-6.74 2.74L3 8' /><path d='M3 3v5h5' /></Icon>
export const EditIcon = () => <Icon size={16}><path d='M12 20h9' /><path d='M16.5 3.5a2.1 2.1 0 0 1 3 3L7 19l-4 1 1-4z' /></Icon>
export const TrashIcon = () => <Icon size={16}><path d='M3 6h18M8 6V4a2 2 0 0 1 2-2h4a2 2 0 0 1 2 2v2M19 6l-1 14a2 2 0 0 1-2 2H8a2 2 0 0 1-2-2L5 6M10 11v6M14 11v6' /></Icon>
export const ChevronLeftIcon = () => <Icon><path d='M15 18l-6-6 6-6' /></Icon>
export const ChevronRightIcon = () => <Icon><path d='M9 18l6-6-6-6' /></Icon>
export const SignOutIcon = () => <Icon><path d='M9 21H5a2 2 0 0 1-2-2V5a2 2 0 0 1 2-2h4M16 17l5-5-5-5M21 12H9' /></Icon>
