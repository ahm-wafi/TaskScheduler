import { useEffect, useState } from 'react'
import Modal from 'react-modal'
import TaskUpdateModal from './Modals/TaskUpdateModal'
import useTimer from '../hooks/useTimer'

export default function TaskView({ task, dispatch }) {
    const [openUpdateTask, setOpenUpdateTask] = useState(false)
    const [updateTaskValue, setUpdateTaskValue] = useState(task.text)
    const [hoverItem, setHoverItem] = useState(false)
    const [error, setError] = useState(false) 
    // Tasks saved with an end time keep counting down across page refreshes.
    // Older tasks without one start from their full duration.
    const fullSeconds = Number(task.duration?.hours || 0) * 3600 + Number(task.duration?.minutes || 0) * 60 + Number(task.duration?.seconds || 0)
    const secondsLeft = task.endsAt ? Math.max(0, Math.ceil((task.endsAt - Date.now()) / 1000)) : fullSeconds
    const {timerState, timerDispatch} = useTimer({ hours: 0, minutes: 0, seconds: secondsLeft })
    
    useEffect(() => {
        // No countdown or alarm for completed tasks, or for timers that already ran out.
        if (!task.duration || !task.addDuration || task.status === 'completed' || secondsLeft === 0) return
        timerDispatch({ type: 'START' })
        
        // eslint-disable-next-line react-hooks/exhaustive-deps
    },[task.duration])

    const handleCheckboxChange = () => {
        const newStatus = task.status === 'completed' ? 'pending' : 'completed';
        dispatch({ 
            type: newStatus === 'completed' ? 'COMPLETE_TASK' : 'PENDING_TASK', 
            payload: { id: task.id } 
        });
    };

    const handleDelete = () => {
        dispatch({ type: 'REMOVE_TASK', payload: task.id });
    };
    


    return (
        <div className={`w-100 d-flex flex-column py-2 ${hoverItem ? 'hover-bg-light' : ''}`} onMouseEnter={() => setHoverItem(true)} onMouseLeave={() => setHoverItem(false)}>
            <div className="d-flex ps-3 pe-2 align-items-center justify-content-between">
                <div className='d-flex flex-column'>
                    <div className="d-flex align-items-center pe-3">
                        <div className='d-flex gap-2'>
                            <input className='form-check-input card-background my-1' type="checkbox" checked={task.status === 'completed'} onChange={handleCheckboxChange} />
                            <label className={`${task.status === 'completed' ? 'secondary-color text-decoration-line-through' : 'text-white'} text-break`}>
                                {task.text}
                            </label>
                        </div>
                    </div>
                    { task.status === 'completed' ? '' : (
                        <div className="d-flex ps-4 pt-1">
                            <div className="text-white">
                                {task.duration && (
                                    
                                    <span className=''>
                                        {Math.floor(timerState.time / 3600) > 0 ? `${String(Math.floor(timerState.time / 3600)).padStart(2, '0')}:` : ''}
                                        {Math.floor((timerState.time % 3600) / 60) >= 0 && Math.floor(timerState.time) > 59 ? `${String(Math.floor((timerState.time % 3600) / 60)).padStart(2, '0')}:` : ''}
                                        {String(Math.floor(timerState.time % 60)).padStart(2, '0')}
                                    </span>
                                    
                                    // <span>
                                    //     {task.duration.hours}:{task.duration.minutes}:{task.duration.seconds}
                                    // </span>
                                )}
                            </div>
                        </div>
                    )}
                </div>
                <div className="d-flex gap-1">                
                    <button type="button" aria-label="Edit task" title="Edit task" className="btn p-0 focus:shadow-none focus:outline-none border-0" onClick={() => {setOpenUpdateTask(true)}}>
                        <svg xmlns="http://www.w3.org/2000/svg" width="20" height="20" viewBox="0 0 24 24" fill="none" stroke="#9CA3AF" strokeWidth="2" stroke-linecap="round" stroke-linejoin="round" className="hover-stroke-light">
                            <path d="M11 4H4a2 2 0 0 0-2 2v14a2 2 0 0 0 2 2h14a2 2 0 0 0 2-2v-7"/>
                            <path d="M18.5 2.5a2.121 2.121 0 0 1 3 3L12 15l-4 1 1-4 9.5-9.5z"/>
                        </svg>
                    </button >
                    <Modal
                        isOpen={openUpdateTask}
                        onRequestClose={() => {
                            if (!error) {
                                setOpenUpdateTask(false)
                            }
                            dispatch({ type: 'UPDATE_TASK', payload: { ...task, text: updateTaskValue } })
                        }}
                        style={ error ? modalStyleError : modalStyle}
                    >
                        <TaskUpdateModal updateTaskValue={updateTaskValue} setUpdateTaskValue={setUpdateTaskValue} setError={setError} error={error}/>
                    </Modal>
                    <button type="button" aria-label="Delete task" title="Delete task" className="btn p-0 focus:shadow-none focus:outline-none border-0" onClick={handleDelete}>
                        <svg xmlns="http://www.w3.org/2000/svg" width="20" height="20" viewBox="0 0 24 24" fill="none" stroke="#9CA3AF" stroke-width="2" stroke-linecap="round" className="hover-stroke-light">
                            <polyline points="3,6 5,6 21,6"></polyline>
                            <path d="M19,6V20A2,2 0 0,1 17,22H7A2,2 0 0,1 5,20V6M8,6V4A2,2 0 0,1 10,2H14A2,2 0 0,1 16,4V6"></path>
                            <line x1="10" y1="11" x2="10" y2="17"></line>
                            <line x1="14" y1="11" x2="14" y2="17"></line>
                        </svg>
                    </button>
                </div>
            </div>
        </div>
    )
}



const modalStyle = {
  overlay: {
    backgroundColor: 'rgba(51, 74, 109, 0.9)',
  },
  content: {
    backgroundColor: "#0f172a",
    border: '1px solid #0f172a',
    borderRadius: '12px',
    position: 'absolute',
    height: 'fit-content',
    width: 'min(365px, calc(100vw - 24px))',
    top: '10.9vh',
    left: '50%',
    transform: 'translateX(-50%)',
    outline: 'none'
  },
}

const modalStyleError = {
  ...modalStyle,
  content: {
    ...modalStyle.content,
    border: '1px solid #ef4444'
  }
}