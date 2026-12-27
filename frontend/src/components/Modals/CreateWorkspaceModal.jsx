import { useState } from 'react'
import Modal from 'react-modal'
import { modalStyle } from './ModalStyle'
import ModalHeader from './ModalHeader'
import { createWorkspace } from '../../api/workspaceApi'

export default function CreateWorkspaceModal({ isOpen, onClose, onCreated }) {
  const [name, setName] = useState('')
  const [error, setError] = useState('')
  const [saving, setSaving] = useState(false)

  const close = () => {
    setName('')
    setError('')
    onClose()
  }

  const handleSubmit = async (e) => {
    e.preventDefault()
    setSaving(true)
    setError('')
    try {
      const workspace = await createWorkspace(name.trim())
      setName('')
      onCreated(workspace.id)
    } catch (err) {
      setError(err.message)
    } finally {
      setSaving(false)
    }
  }

  return (
    <Modal isOpen={isOpen} onRequestClose={close} style={modalStyle}>
      <ModalHeader title='New workspace' onClose={close} />
      <form onSubmit={handleSubmit} className='dialog-body'>
        {error && <div className='alert alert-danger py-2'>{error}</div>}
        <label className='form-label' htmlFor='workspace-name'>Name</label>
        <input
          id='workspace-name'
          className='form-control mb-3'
          value={name}
          onChange={(e) => setName(e.target.value)}
          maxLength={255}
          placeholder='e.g. Marketing team'
          autoFocus
          required
        />
        <button type='submit' className='btn btn-primary w-100' disabled={saving || !name.trim()}>
          {saving ? 'Creating…' : 'Create workspace'}
        </button>
      </form>
    </Modal>
  )
}
