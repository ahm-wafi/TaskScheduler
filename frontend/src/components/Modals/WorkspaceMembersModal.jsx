import { useState, useEffect, useCallback } from 'react'
import Modal from 'react-modal'
import { modalStyle } from './ModalStyle'
import ModalHeader from './ModalHeader'
import {
  listMembers, removeMember, inviteMember, listWorkspaceInvitations, cancelInvitation,
  renameWorkspace, deleteWorkspace, leaveWorkspace,
} from '../../api/workspaceApi'

// Lists a workspace's members. The owner can also invite, remove members, rename and delete;
// other members can leave.
export default function WorkspaceMembersModal({ isOpen, onClose, workspace, onWorkspacesChanged }) {
  const isOwner = workspace?.is_owner
  const [members, setMembers] = useState([])
  const [invitations, setInvitations] = useState([])
  const [email, setEmail] = useState('')
  const [name, setName] = useState(workspace?.name ?? '')
  const [error, setError] = useState('')
  const [notice, setNotice] = useState('')
  const [busy, setBusy] = useState(false)

  const load = useCallback(async () => {
    if (!workspace) return
    try {
      const [m, inv] = await Promise.all([
        listMembers(workspace.id),
        isOwner ? listWorkspaceInvitations(workspace.id) : Promise.resolve({ invitations: [] }),
      ])
      setMembers(m?.members ?? [])
      setInvitations(inv?.invitations ?? [])
    } catch (err) {
      setError(err.message)
    }
  }, [workspace, isOwner])

  useEffect(() => {
    if (isOpen) load()
  }, [isOpen, load])

  // run wraps an action with busy/error handling
  const run = async (action, successNotice) => {
    setBusy(true)
    setError('')
    setNotice('')
    try {
      await action()
      if (successNotice) setNotice(successNotice)
      return true
    } catch (err) {
      setError(err.message)
      return false
    } finally {
      setBusy(false)
    }
  }

  const handleInvite = async (e) => {
    e.preventDefault()
    const target = email.trim()
    let invitation
    const ok = await run(async () => { invitation = await inviteMember(workspace.id, target) })
    if (ok) {
      setNotice(invitation?.email_sent
        ? `Invitation sent to ${target}`
        : `${target} is invited, but the email couldn't be sent. Ask them to log in with this address to accept.`)
      setEmail('')
      load()
    }
  }

  const handleRemove = async (member) => {
    if (!window.confirm(`Remove ${member.first_name} ${member.last_name} from this workspace?`)) return
    if (await run(() => removeMember(workspace.id, member.id))) load()
  }

  const handleCancelInvite = async (inv) => {
    if (await run(() => cancelInvitation(workspace.id, inv.id))) load()
  }

  const handleRename = async (e) => {
    e.preventDefault()
    if (await run(() => renameWorkspace(workspace.id, name.trim()), 'Workspace renamed')) {
      onWorkspacesChanged(workspace.id)
    }
  }

  const handleDelete = async () => {
    if (!window.confirm(`Delete "${workspace.name}"? All of its tasks and meetings will be deleted for every member.`)) return
    if (await run(() => deleteWorkspace(workspace.id))) {
      onClose()
      onWorkspacesChanged(null)
    }
  }

  const handleLeave = async () => {
    if (!window.confirm(`Leave "${workspace.name}"? You will lose access until you are invited again.`)) return
    if (await run(() => leaveWorkspace(workspace.id))) {
      onClose()
      onWorkspacesChanged(null)
    }
  }

  if (!workspace) return null

  return (
    <Modal isOpen={isOpen} onRequestClose={onClose} style={modalStyle}>
      <ModalHeader title={isOwner ? `Manage ${workspace.name}` : `${workspace.name} members`} onClose={onClose} />
      <div className='dialog-body'>
        {error && <div className='alert alert-danger py-2'>{error}</div>}
        {notice && <div className='alert alert-success py-2'>{notice}</div>}

        {isOwner && (
          <form onSubmit={handleInvite} className='mb-4'>
            <div className='section-title mb-2'>Invite by email</div>
            <div className='d-flex gap-2'>
              <input
                type='email'
                className='form-control'
                placeholder='teammate@example.com'
                aria-label='Email to invite'
                value={email}
                onChange={(e) => setEmail(e.target.value)}
                required
              />
              <button type='submit' className='btn btn-primary' disabled={busy || !email.trim()}>Invite</button>
            </div>
            <div className='secondary-color small mt-1'>They'll see the invite after logging in with this email.</div>
          </form>
        )}

        <div className='section-title mb-2'>Members ({members.length})</div>
        {members.map(m => (
          <div key={m.id} className='row-item'>
            <div style={{ minWidth: 0 }}>
              <div className='text-truncate'>{m.first_name} {m.last_name}</div>
              <div className='secondary-color small text-truncate'>{m.email}</div>
            </div>
            {m.role === 'owner' ? (
              <span className='pill accent'>Owner</span>
            ) : isOwner ? (
              <button className='btn btn-sm btn-outline-danger' disabled={busy} onClick={() => handleRemove(m)}>Remove</button>
            ) : (
              <span className='pill'>Member</span>
            )}
          </div>
        ))}

        {isOwner && invitations.length > 0 && (
          <>
            <div className='section-title mb-2 mt-4'>Pending invitations</div>
            {invitations.map(inv => (
              <div key={inv.id} className='row-item'>
                <div className='text-truncate secondary-color'>{inv.email}</div>
                <button className='btn btn-sm btn-outline-danger' disabled={busy} onClick={() => handleCancelInvite(inv)}>Cancel</button>
              </div>
            ))}
          </>
        )}

        <div className='mt-4 pt-3' style={{ borderTop: '1px solid var(--line)' }}>
          {isOwner ? (
            <>
              <form onSubmit={handleRename} className='d-flex gap-2 mb-3'>
                <input
                  className='form-control'
                  value={name}
                  aria-label='Workspace name'
                  onChange={(e) => setName(e.target.value)}
                  maxLength={255}
                  required
                />
                <button type='submit' className='btn btn-quiet' disabled={busy || !name.trim() || name.trim() === workspace.name}>
                  Rename
                </button>
              </form>
              <button className='btn btn-outline-danger w-100' disabled={busy} onClick={handleDelete}>Delete workspace</button>
            </>
          ) : (
            <button className='btn btn-outline-danger w-100' disabled={busy} onClick={handleLeave}>Leave workspace</button>
          )}
        </div>
      </div>
    </Modal>
  )
}
