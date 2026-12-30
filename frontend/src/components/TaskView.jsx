import { useEffect, useState } from 'react'
import TaskUpdateModal from './Modals/TaskUpdateModal'
import useTimer from '../hooks/useTimer'
import { EditIcon, TrashIcon } from './Icons'

// 3725 -> "1:02:05", 125 -> "2:05"
function formatTime(seconds) {
    const pad = n => String(n).padStart(2, '0')
    const h = Math.floor(seconds / 3600), m = Math.floor(seconds % 3600 / 60), s = Math.floor(seconds % 60)
    return h ? `${h}:${pad(m)}:${pad(s)}` : `${m}:${pad(s)}`
}

export default function TaskView({ task, apiCall, onEventsChange }) {
    const [openUpdateTask, setOpenUpdateTask] = useState(false)
    const [errorMessage, setErrorMessage] = useState('')

    const [calculatedDuration] = useState(() => {
        const endTime = new Date(task.end_time).getTime();
        const now = Date.now();
        return Math.max(0, Math.floor((endTime - now) / 1000));
    });

    const {timerState, timerDispatch} = useTimer(calculatedDuration, new Date(task.end_time).getTime())

    useEffect(() => {
        if (parseInt(calculatedDuration) <= 0) return
        timerDispatch({ type: 'START' })

    },[calculatedDuration, timerDispatch])

    const handleCheckboxChange = async () => {
        const newStatus = task.status === 'completed' ? 'ongoing' : 'completed';
        onEventsChange(prev => prev.map(event => event.id === task.id ? { ...event, status: newStatus } : event));
        const response = await apiCall({ id: task.id, status: newStatus }, 'PUT');
        if (response && response.id) {
            return
        } else {
            setErrorMessage(response?.error || 'Failed to update task')
            onEventsChange(prev => prev.map(event => event.id === task.id ? { ...event, status: task.status } : event));
        }
    };

    const handleDelete = async () => {
        const response = await apiCall({ id: task.id }, 'DELETE');
        if (response && response.id) {
            onEventsChange(prev => prev.filter(event => event.id !== task.id));
        } else {
            setErrorMessage(response?.error || 'Failed to delete task')
        }
    };

    const handleRename = async (newTitle) => {
        setOpenUpdateTask(false)
        if (!newTitle || newTitle === task.title) return
        const response = await apiCall({ id: task.id, title: newTitle }, 'PUT');
        if (response && response.id) {
            onEventsChange(prev => prev.map(event => event.id === task.id ? { ...event, title: newTitle } : event));
        } else {
            setErrorMessage(response?.error || 'Failed to update task')
        }
    };

    const done = task.status === 'completed'

    return (
        <div className='task'>
            {errorMessage && (
                <div className="alert alert-danger alert-dismissible py-2" role="alert">
                    {errorMessage}
                    <button type="button" className="btn-close py-2" onClick={() => setErrorMessage('')} aria-label="Close"></button>
                </div>
            )}
            <div className='task-main'>
                <input id={`task-${task.id}`} className='form-check-input' type="checkbox" checked={done} onChange={handleCheckboxChange} />
                <div htmlFor={`task-${task.id}`} className={`task-title ${done ? 'done' : ''}`}>
                    {task.title}
                    {!done && task.duration_seconds > 0 && (
                        <span className={`task-time ${timerState.time <= 0 ? 'over' : ''}`}>
                            {timerState.time > 0 ? `${formatTime(timerState.time)} left` : "Time's up"}
                        </span>
                    )}
                </div>
                <div className='d-flex'>
                    <button type='button' className='icon-btn' onClick={() => setOpenUpdateTask(true)} title='Edit task' aria-label={`Edit ${task.title}`}><EditIcon /></button>
                    {done && <button type='button' className='icon-btn danger' onClick={handleDelete} title='Delete task' aria-label={`Delete ${task.title}`}><TrashIcon /></button>}
                </div>
            </div>
            {openUpdateTask && <TaskUpdateModal title={task.title} onSave={handleRename} onClose={() => setOpenUpdateTask(false)} />}
        </div>
    )
}
