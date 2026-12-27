import { useState } from 'react'
import Modal from 'react-modal'
import { modalStyle } from './ModalStyle'
import ModalHeader from './ModalHeader'

// Renames a task. Mounted only while open, so it always starts from the current title.
export default function TaskUpdateModal({ title, onSave, onClose }) {
  const [value, setValue] = useState(title)

  const handleSubmit = (e) => {
    e.preventDefault()
    onSave(value.trim())
  }

  return (
    <Modal isOpen onRequestClose={onClose} style={modalStyle}>
      <ModalHeader title='Edit task' onClose={onClose} />
      <form className='dialog-body' onSubmit={handleSubmit}>
        <label className='form-label' htmlFor='task-name'>Task name</label>
        <input id='task-name' className='form-control mb-3' value={value} onChange={(e) => setValue(e.target.value)} autoFocus required />
        <button type='submit' className='btn btn-primary w-100' disabled={!value.trim()}>Save task</button>
      </form>
    </Modal>
  )
}
