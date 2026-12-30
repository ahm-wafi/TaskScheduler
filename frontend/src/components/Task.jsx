import { useState, useEffect } from 'react'
import TaskView from './TaskView'
import { RefreshIcon } from './Icons'
import { EventsApiCall } from '../api/eventsApi';

function Task() {
  const [events, setEvents] = useState([]);
  const [isLoadingTasks, setIsLoadingTasks] = useState(true);
  const fetchEvents = async () => {
      try {
        const data = await EventsApiCall({event_type: 'task'}, 'GET');
        setEvents(data?.events ?? []);
      } catch (error) {
        console.error('Failed to fetch events:', error);
      } finally {
        setIsLoadingTasks(false);
      }
    };

  useEffect(() => {
    const initialFetch = () =>{
        fetchEvents();
    }
    initialFetch();
  }, []);

  const [newTitle, setNewTitle] = useState('')
  const [addError, setAddError] = useState('')
  const [showCompletedTask, setShowCompletedTask] = useState(false)
  const [durations, setDurations] = useState({ hours: 0, minutes: 0, seconds: 0 })

  function updateDuration(value, key) {
    let stringValue = String(value)

    // Prevent non-numeric input
    stringValue = stringValue.replace(/\D/, '');

    // Parse and validate
    const numValue = Math.round(Number(stringValue));

    setDurations(prev => ({
      ...prev,
      [key]: numValue
    }));
  }

  const visibleTasks = events.filter(task => (task.status === 'completed') === showCompletedTask)

  const handleAdd = async (e) => {
    e.preventDefault();
    const title = newTitle.trim()
    if (!title) return
    const total_duration = durations.hours * 3600 + durations.minutes * 60 + durations.seconds
    const data = { title, status: 'ongoing', event_type: 'task' }
    if (total_duration > 0) {
      data.duration_seconds = total_duration;
      data.end_time = new Date(Date.now() + total_duration * 1000).toISOString();
    }
    setAddError('')
    const response = await EventsApiCall(data, 'POST');
    if (response?.id) {
      setEvents(prev => [response, ...prev]);
      setNewTitle('')
      setDurations({ hours: 0, minutes: 0, seconds: 0 });
    } else {
      setAddError(response?.error || 'Failed to add task')
    }
  }

  const durationInput = (key, label, pattern, max) => (
    <>
      <input
        className='form-control form-control-sm'
        aria-label={label}
        inputMode='numeric'
        type='text'
        value={durations[key]}
        onFocus={(e) => e.target.select()}
        onChange={(e) => {
          const value = e.target.value
          if (value === '' || pattern.test(value)) updateDuration(Number(value) > max ? '' : value, key)
        }}
      />
      <span>{label[0]}</span>
    </>
  )

  return (
    <>
      <div className='pane-header'>
        <div className='segmented'>
          <button type='button' aria-pressed={!showCompletedTask} onClick={() => setShowCompletedTask(false)}>Ongoing</button>
          <button type='button' aria-pressed={showCompletedTask} onClick={() => setShowCompletedTask(true)}>Completed</button>
        </div>
        <button type='button' className='icon-btn' onClick={fetchEvents} title='Refresh tasks' aria-label='Refresh tasks'><RefreshIcon /></button>
      </div>

      { isLoadingTasks ? (
        <div className='d-grid vh-100' style={{ placeContent: 'center' }}>
          <div className='spinner-border' role='status'>
            <span className='visually-hidden'>Loading...</span>
          </div>
        </div>
      ) : visibleTasks.length === 0 ? (
        <div className='empty-state'>
          {showCompletedTask ? 'Tasks you finish will show up here.' : 'No open tasks. Add one below.'}
        </div>
      ) : (
        <div className='task-list custom-scroll'>
          {visibleTasks.map(task => (
            <TaskView key={task.id} task={task} apiCall={EventsApiCall} onEventsChange={setEvents} />
          ))}
        </div>
      )}

      {!showCompletedTask && (
        <form className='composer' onSubmit={handleAdd}>
          {addError && <div className='alert alert-danger py-2 m-0' role='alert'>{addError}</div>}
          <input
            className='form-control'
            type='text'
            aria-label='New task'
            placeholder='What needs doing?'
            value={newTitle}
            onChange={(e) => setNewTitle(e.target.value)}
          />
          <div className='d-flex align-items-center justify-content-between flex-wrap gap-2'>
            <div className='duration' role='group' aria-label='Timer (optional)'>
              {durationInput('hours', 'hours', /^\d{1,3}$/, 999)}
              {durationInput('minutes', 'minutes', /^\d{1,2}$/, 59)}
              {durationInput('seconds', 'seconds', /^\d{1,2}$/, 59)}
            </div>
            <button type='submit' className='btn btn-sm btn-primary' disabled={!newTitle.trim()}>Add task</button>
          </div>
        </form>
      )}
    </>
  )
}

export default Task
