import { WORK, SHORT_BREAK, LONG_BREAK, LONG_BREAK_AFTER } from '../../constants/time_sessions'
import { useState, useEffect } from 'react'

const NumberField = ({ id, label, unit, value, error, onChange, className = '' }) => (
  <div className={`settings-field ${error ? 'has-error' : ''} ${className}`}>
    <label htmlFor={id}>{label}</label>
    <div className='settings-input'>
      <input
        id={id}
        className='no-spinner'
        inputMode='numeric'
        type='text'
        pattern='[0-9]*'
        value={value}
        aria-invalid={error}
        aria-describedby={`${id}-unit`}
        onChange={(e) => onChange(e.target.value)}
      />
      <span id={`${id}-unit`} className='settings-unit'>{unit}</span>
    </div>
  </div>
)

const TimerSettingsModal = ({ state, dispatch, onClose }) => {

    const [confirmResetWork, setConfirmResetWork] = useState(false)
    const [confirmResetSessions, setConfirmResetSessions] = useState(false)
    const showError = (session) => {
      if (session === LONG_BREAK_AFTER) {
        return (state.settings[session] === '' || state.settings[session] === 0 || state.settings[session] === '0')

      }
      return (state.settings[session] === '' || state.settings[session] === 0 || state.settings[session] === '0' || state.settings[session] > 60)
    }

    const update = (key, value) => {
      let stringValue = String(value)

      // Prevent non-numeric input
      stringValue = stringValue.replace(/\D/g, '');

      // Keep the field empty while typing a new number
      const numValue = stringValue === '' ? '' : Math.round(Number(stringValue));

      dispatch({type: 'UPDATE_SETTINGS', payload: {[key]: numValue}});
    };

    const resetCountWorkSessions = () => {
      if (!confirmResetWork){
        setConfirmResetWork(true);
        return;
      }

      dispatch({type: 'RESET_COUNT_WORK_SESSIONS'});
      localStorage.removeItem('countWorkSessions');
      setConfirmResetWork(false);
    };

    const resetCountSessions = () => {
      if (!confirmResetSessions){
        setConfirmResetSessions(true);
        return;
      }

      dispatch({type: 'RESET_COUNT_WORK_SESSIONS'});
      localStorage.removeItem('countWorkSessions');
      dispatch({type: 'RESET_ALL_COUNT_SESSIONS'});
      localStorage.removeItem('countSessions');
      setConfirmResetSessions(false);
    };

    useEffect(() => {
      if (!confirmResetSessions) return;

      const t = setTimeout(() => setConfirmResetSessions(false), 3000);
      return () => clearTimeout(t);
    }, [confirmResetSessions])

    useEffect(() => {
      if (!confirmResetWork) return;

      const t = setTimeout(() => setConfirmResetWork(false), 3000);
      return () => clearTimeout(t);
    }, [confirmResetWork])

    const lengthError = showError(WORK) || showError(SHORT_BREAK) || showError(LONG_BREAK)
    const cycleError = showError(LONG_BREAK_AFTER)

    return (
      <div className='settings'>
        <div className='settings-header'>
          <h2 className='settings-title'>Timer settings</h2>
          <button type='button' className='settings-close' aria-label='Close settings' onClick={onClose}>
            <svg width='18' height='18' viewBox='0 0 24 24' fill='none' stroke='currentColor' strokeWidth='2' strokeLinecap='round' aria-hidden='true'>
              <path d='M18 6 6 18' />
              <path d='m6 6 12 12' />
            </svg>
          </button>
        </div>

        <section className='settings-section'>
          <h3 className='settings-heading'>Session length</h3>
          <div className='settings-grid'>
            <NumberField id='work-length' label='Work' unit='min' value={state.settings[WORK]} error={showError(WORK)} onChange={(value) => update(WORK, value)} />
            <NumberField id='short-break-length' label='Short break' unit='min' value={state.settings[SHORT_BREAK]} error={showError(SHORT_BREAK)} onChange={(value) => update(SHORT_BREAK, value)} />
            <NumberField id='long-break-length' label='Long break' unit='min' value={state.settings[LONG_BREAK]} error={showError(LONG_BREAK)} onChange={(value) => update(LONG_BREAK, value)} />
          </div>
          {lengthError && <p className='settings-hint is-error'>Use whole minutes from 1 to 60.</p>}
        </section>

        <section className='settings-section'>
          <h3 className='settings-heading'>Cycle</h3>
          <NumberField
            id='long-break-after'
            className='settings-field-narrow'
            label='Long break every'
            unit='work sessions'
            value={state.settings[LONG_BREAK_AFTER]}
            error={cycleError}
            onChange={(value) => {
              if (value === '') {
                update(LONG_BREAK_AFTER, '');
                return;
              }
              if (/^\d{1,5}$/.test(value)) {
                update(LONG_BREAK_AFTER, value);
              }
            }}
          />
          {cycleError && <p className='settings-hint is-error'>Enter a number of 1 or more.</p>}

          <div className='settings-switch form-check form-switch'>
            <div>
              <label className='settings-switch-label' htmlFor='continuous'>Continuous cycle</label>
              <p id='continuous-hint' className='settings-hint'>Start the next session automatically. Stops after a long break.</p>
            </div>
            <input
              id='continuous'
              className='form-check-input'
              type='checkbox'
              role='switch'
              aria-describedby='continuous-hint'
              checked={state.settings.isContinuousCycle}
              onChange={(e) => {
                dispatch({ type: 'UPDATE_SETTINGS', payload: { isContinuousCycle: e.target.checked } });
              }}
            />
          </div>
        </section>

        <section className='settings-section'>
          <h3 className='settings-heading'>Progress</h3>
          <div className='settings-stat'>
            <span>Total sessions <strong>{state.countSessions}</strong></span>
            <button
              type='button'
              className={`settings-reset ${confirmResetSessions ? 'is-confirming' : ''}`}
              onClick={resetCountSessions}
              title='Reset total session count to 0'
            >
              {confirmResetSessions ? 'Confirm reset' : 'Reset'}
            </button>
          </div>
          <div className='settings-stat'>
            <span>Work sessions <strong>{state.countWorkSessions}</strong></span>
            <button
              type='button'
              className={`settings-reset ${confirmResetWork ? 'is-confirming' : ''}`}
              onClick={resetCountWorkSessions}
              title='Reset work session count to 0'
            >
              {confirmResetWork ? 'Confirm reset' : 'Reset'}
            </button>
          </div>
        </section>

        <button type='button' className='btn primary-button primary-button-hover settings-done' onClick={onClose}>
          Done
        </button>
      </div>
    );

}

export default TimerSettingsModal
