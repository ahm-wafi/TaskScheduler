import { useState } from 'react'
import Modal from 'react-modal'
import { modalStyle } from './ModalStyle'
import ModalHeader from './ModalHeader'
import { acceptInvitation, declineInvitation } from '../../api/workspaceApi'

export default function InvitationsModal({ isOpen, onClose, invitations, onAccepted, onChanged }) {
  const [busyId, setBusyId] = useState(null)
  const [error, setError] = useState('')

  const respond = async (invitation, accept) => {
    setBusyId(invitation.id)
    setError('')
    try {
      if (accept) {
        await acceptInvitation(invitation.id)
        onAccepted(invitation.workspace_id)
      } else {
        await declineInvitation(invitation.id)
        onChanged()
      }
    } catch (err) {
      setError(err.message)
    } finally {
      setBusyId(null)
    }
  }

  return (
    <Modal isOpen={isOpen} onRequestClose={onClose} style={modalStyle}>
      <ModalHeader title='Workspace invitations' onClose={onClose} />
      <div className='dialog-body'>
        {error && <div className='alert alert-danger py-2'>{error}</div>}
        {invitations.length === 0 ? (
          <p className='secondary-color text-center m-0'>You have no pending invitations.</p>
        ) : invitations.map(inv => (
          <div key={inv.id} className='row-item'>
            <div>
              <div className='fw-medium text-break'>{inv.workspace?.name ?? 'Workspace'}</div>
              <div className='secondary-color small'>
                Invited by {inv.invited_by ? `${inv.invited_by.first_name} ${inv.invited_by.last_name}` : 'the owner'}
              </div>
            </div>
            <div className='d-flex gap-2'>
              <button className='btn btn-sm btn-primary' disabled={busyId === inv.id} onClick={() => respond(inv, true)}>
                Accept
              </button>
              <button className='btn btn-sm btn-quiet' disabled={busyId === inv.id} onClick={() => respond(inv, false)}>
                Decline
              </button>
            </div>
          </div>
        ))}
      </div>
    </Modal>
  )
}
