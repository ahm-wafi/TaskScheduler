// children are extra actions shown before the close button
export default function ModalHeader({ title, onClose, children }) {
  return (
    <div className='dialog-header'>
      <h2>{title}</h2>
      <div className='d-flex align-items-center gap-2'>
        {children}
        <button type='button' onClick={onClose} className='btn-close' aria-label='Close' />
      </div>
    </div>
  )
}
