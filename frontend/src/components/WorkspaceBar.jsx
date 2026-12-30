import { useState, useEffect, useCallback } from 'react'
import CreateWorkspaceModal from './Modals/CreateWorkspaceModal'
import InvitationsModal from './Modals/InvitationsModal'
import WorkspaceMembersModal from './Modals/WorkspaceMembersModal'
import { listMyInvitations } from '../api/workspaceApi'

// WorkspaceBar switches the active workspace and opens the create / members / invitations dialogs.
// onWorkspacesChanged(preferredId) asks the parent to reload the list and select preferredId if given.
export default function WorkspaceBar({ workspaces, activeId, onSwitch, onWorkspacesChanged, isLoadingWorkspaces }) {
  const [showCreate, setShowCreate] = useState(false)
  const [showMembers, setShowMembers] = useState(false)
  const [showInvites, setShowInvites] = useState(false)
  const [invitations, setInvitations] = useState([])

  const loadInvitations = useCallback(async () => {
    try {
      const data = await listMyInvitations()
      setInvitations(data?.invitations ?? [])
    } catch (error) {
      console.error('Failed to fetch invitations:', error)
    }
  }, [])

  useEffect(() => {
    const initialFetch = () => {
      loadInvitations()
    }
    initialFetch()
  }, [loadInvitations])

  if (isLoadingWorkspaces) {
    return (
      <div className='workspace-bar'>
        <div className='spinner-border spinner-border-sm' role='status'>
          <span className='visually-hidden'>Loading...</span>
        </div>
      </div>
    )
  }

  const active = workspaces.find(w => w.id === activeId)

  return (
    <div className='workspace-bar'>
      {workspaces.length > 0 && (
        <select
          className='form-select form-select-sm'
          value={activeId ?? ''}
          onChange={(e) => onSwitch(e.target.value)}
          aria-label='Active workspace'
        >
          {workspaces.map(w => (
            <option key={w.id} value={w.id}>
              {w.name}{w.is_owner ? '' : ` (shared by ${w.owner?.first_name ?? 'owner'})`}
            </option>
          ))}
        </select>
      )}
      <button className='btn btn-sm btn-quiet' onClick={() => setShowCreate(true)}>New workspace</button>
      {active && (
        <button className='btn btn-sm btn-quiet' onClick={() => setShowMembers(true)}>
          {active.is_owner ? 'Manage workspace' : 'Members'}
        </button>
      )}

      <button
        className={`btn btn-sm ${invitations.length ? 'btn-primary' : 'btn-quiet'}`}
        onClick={() => { loadInvitations(); setShowInvites(true) }}
      >
        Invitations{invitations.length > 0 && <span className='badge text-bg-light ms-2'>{invitations.length}</span>}
      </button>

      <CreateWorkspaceModal
        isOpen={showCreate}
        onClose={() => setShowCreate(false)}
        onCreated={(id) => { setShowCreate(false); onWorkspacesChanged(id) }}
      />
      <InvitationsModal
        isOpen={showInvites}
        onClose={() => setShowInvites(false)}
        invitations={invitations}
        onChanged={loadInvitations}
        onAccepted={(id) => { setShowInvites(false); loadInvitations(); onWorkspacesChanged(id) }}
      />
      {active && (
        <WorkspaceMembersModal
          key={active.id}
          isOpen={showMembers}
          onClose={() => setShowMembers(false)}
          workspace={active}
          onWorkspacesChanged={onWorkspacesChanged}
        />
      )}
    </div>
  )
}
