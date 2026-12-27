const modalStyle = {
  overlay: {
    backgroundColor: 'rgba(5, 6, 8, 0.72)',
    zIndex: 10,
  },
  content: {
    backgroundColor: 'var(--surface)',
    border: '1px solid var(--line-strong)',
    borderRadius: 'var(--radius)',
    boxShadow: '0 24px 64px rgba(0, 0, 0, 0.5)',
    padding: 0,
    inset: '50% auto auto 50%',
    transform: 'translate(-50%, -50%)',
    width: 'min(480px, calc(100vw - 32px))',
    maxHeight: 'calc(100dvh - 32px)',
    overflow: 'auto',
    outline: 'none'
  },
}

export { modalStyle }
