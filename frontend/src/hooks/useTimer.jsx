import { useEffect, useRef , useReducer} from 'react'
import { WORK, SHORT_BREAK, LONG_BREAK, LONG_BREAK_AFTER } from '../constants/time_sessions'
import { TIMER_ACTIONS } from '../constants/timer_actions'

function timerReducer(state, action) {
  switch (action.type) {
    case TIMER_ACTIONS.IDLE:
      return {
        ...state,
        status: 'idle',
      };

    case TIMER_ACTIONS.START:
      return {
        ...state,
        status: 'running'
      };
    case TIMER_ACTIONS.PAUSE:
      return {
        ...state,
        status: 'paused'
      };
    case TIMER_ACTIONS.RESET:
      return {
        ...state,
        status: 'idle',
        time: state.settings[state.session] * 60
      };
    case TIMER_ACTIONS.RESTART:
      return {
        ...state,
        status: 'running',
        shouldPlayAlarm: false,
        time: state.settings[state.session] * 60
      };
    case TIMER_ACTIONS.TICK:{
      if (state.time <= 0) {
        return {
          ...state,
          status: 'idle',
          shouldPlayAlarm: true
        };
      }
      return {
        ...state,
        time: state.time - 1
      };
    }
    case TIMER_ACTIONS.STOP_ALARM:
      return {
        ...state,
        shouldPlayAlarm:false
      }
    default:
      return state;
  }
}

function useTimer(duration) {
  // Created once, the first time the alarm plays, instead of on every render.
  const audioAlarmRef = useRef(null);

  const initialState = {
    status: 'idle',
    time: Number(duration.hours) * 3600 + Number(duration.minutes) * 60 + Number(duration.seconds) || 0,
    shouldPlayAlarm: false,
  };

  const [state, dispatch] = useReducer(timerReducer, initialState);

  // works on tick of the time
  useEffect(() => {
    if (state.status !== 'running') return;
    const id = setInterval(() => {
      dispatch({ type: 'TICK' });
    }, 1000);
    // clean up
    return () => {
      clearInterval(id);
    };
  }, [state.status]);

  useEffect(() => {
    if (!state.shouldPlayAlarm) return;
    if (!audioAlarmRef.current) {
      audioAlarmRef.current = new Audio('./freesound_community-alarm-clock-short-6402-[AudioTrimmer.com].mp3');
    }
    const audioElement = audioAlarmRef.current;
    audioElement.play().catch(e => console.log('Audio play failed:', e));

    return () => {
      dispatch({type: 'STOP_ALARM'});
      audioElement.pause();
      audioElement.currentTime = 0;
    }
  }, [state.shouldPlayAlarm, state.status]);

  return {
    timerState: { ...state },
    timerDispatch: dispatch
  }

}

export default useTimer;