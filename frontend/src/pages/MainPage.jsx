import Task  from '../components/Task'
import Calendar  from '../components/Calendar'
import Authentication from '../components/Authentication'
import AppHeader from '../components/AppHeader'
import WorkspaceBar from '../components/WorkspaceBar'
import { useState, useEffect, useCallback } from 'react'
import { API_BASE_URL } from '../config'
import { getMe } from '../api/userApi'
import { listWorkspaces } from '../api/workspaceApi'
import { getActiveWorkspaceId, setActiveWorkspaceId, WORKSPACE_ACCESS_LOST } from '../api/client'

function MainPage() {
  const [isAuthenticated, setIsAuthenticated] = useState(false)
  const [loadingPage, setLoadingPage] = useState(true)
  const [workspaces, setWorkspaces] = useState([])
  const [activeWorkspaceId, setActiveId] = useState(getActiveWorkspaceId())
  const [workspacesLoaded, setWorkspacesLoaded] = useState(false)
  const [isLoadingWorkspaces, setIsLoadingWorkspaces] = useState(true)

  const [user, setUser] = useState(null)
  const [accessLost, setAccessLost] = useState(false)

  const selectWorkspace = useCallback((id) => {
    setActiveWorkspaceId(id)
    setActiveId(id)
  }, [])

  // Reload the user's workspaces; keep preferredId (or the current one) if still accessible
  const loadWorkspaces = useCallback(async (preferredId) => {
    try {
      const data = await listWorkspaces()
      const list = data?.workspaces ?? []
      setWorkspaces(list)
      const wanted = preferredId ?? getActiveWorkspaceId()
      selectWorkspace(list.some(w => w.id === wanted) ? wanted : (list[0]?.id ?? null))
    } catch (error) {
      console.error('Failed to fetch workspaces:', error)
    } finally {
      setWorkspacesLoaded(true)
      setIsLoadingWorkspaces(false)
    }
  }, [selectWorkspace])

  useEffect(() => {
    if (!isAuthenticated) return
    loadWorkspaces()
    getMe().then(setUser).catch(error => console.error('Failed to fetch user:', error))
  }, [isAuthenticated, loadWorkspaces])

  useEffect(() => {
    const handleAccessLost = () => {
      setAccessLost(true)
      loadWorkspaces()
    }
    window.addEventListener(WORKSPACE_ACCESS_LOST, handleAccessLost)
    return () => window.removeEventListener(WORKSPACE_ACCESS_LOST, handleAccessLost)
  }, [loadWorkspaces])

  useEffect(() => {
    const token = localStorage.getItem('token')
    const checkToken = async () => {
      try {
        if (token) {
          const response = await fetch(`${API_BASE_URL}/check-expiration-token`, {
            method: 'POST',
            headers: {
              'Content-Type': 'application/json',
              'Authorization': `Bearer ${token}`
            }
          })
          if (response.ok) {
            setIsAuthenticated(true)
          } else {
            localStorage.removeItem('token')
            setIsAuthenticated(false)
          }
        }
      } catch (error) {
        console.error('Failed to reach the server:', error)
        setIsAuthenticated(false)
      } finally {
        setLoadingPage(false)
      }
    }
    checkToken()
  }, [isAuthenticated])
  return (
    <>
      {
        loadingPage ? (
          <div className='d-grid vh-100' style={{ placeContent: 'center' }}>
            <div className='spinner-border' role='status'>
              <span className='visually-hidden'>Loading...</span>
            </div>
          </div>
        ) : isAuthenticated ? (
          <div className='app-shell'>
            <AppHeader user={user}>
              <WorkspaceBar
                workspaces={workspaces}
                activeId={activeWorkspaceId}
                onSwitch={selectWorkspace}
                onWorkspacesChanged={loadWorkspaces}
                isLoadingWorkspaces={isLoadingWorkspaces}
              />
            </AppHeader>
            {accessLost && (
              <div className='alert alert-warning alert-dismissible m-3' role='alert'>
                You no longer have access to that workspace.
                <button type='button' className='btn-close' aria-label='Close' onClick={() => setAccessLost(false)} />
              </div>
            )}
            {activeWorkspaceId ? (
              // key remounts Task and Calendar so they refetch for the newly selected workspace
              <div key={activeWorkspaceId} className='board'>
                <section aria-label='Tasks'><Task /></section>
                <section aria-label='Calendar'><Calendar /></section>
              </div>
            ) : workspacesLoaded && (
              <div className='empty-state'>
                You don't belong to any workspace yet. Create one with "New workspace", or accept an invitation.
              </div>
            )}
          </div>
        ) : (
          <Authentication setIsAuthenticated={setIsAuthenticated} />
        )
      }
    </>
  )
}

export default MainPage