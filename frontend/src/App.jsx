import './App.css'
import Task  from './components/Task'
import Timer  from './components/Timer'
import Modal from 'react-modal'

function App() {
  return (
    <div className='app-shell'>
      <div id="task" className='app-panel app-panel-task'>
        <div className='w-100 h-100 rounded-3 d-flex card-background'>
          <Task />
        </div>
      </div>
      <div id="timer" className='app-panel app-panel-timer'>
        <div className='w-100 h-100 rounded-3 d-flex justify-content-center align-items-center card-background'>
          <Timer />
        </div>
      </div>
    </div>
  )
}

export default App

Modal.setAppElement('#root')
