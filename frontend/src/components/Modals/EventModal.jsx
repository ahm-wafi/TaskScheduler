import { useState } from 'react';
import { format, parseISO, isValid } from 'date-fns';
import ModalHeader from './ModalHeader';
import { TrashIcon } from '../Icons';
import { MEETING_COLORS } from '../../constants/meeting_colors';

const TIME_OPTIONS = ['9:00 AM', '9:30 AM', '10:00 AM', '10:30 AM', '11:00 AM', '11:30 AM', '12:00 PM', '12:30 PM', '1:00 PM', '1:30 PM', '2:00 PM', '2:30 PM', '3:00 PM', '3:30 PM', '4:00 PM', '4:30 PM', '5:00 PM', '5:30 PM'];

// duration option value -> seconds
const DURATION_OPTIONS = [
  { value: 15 * 60, label: '15 minutes' },
  { value: 30 * 60, label: '30 minutes' },
  { value: 45 * 60, label: '45 minutes' },
  { value: 60 * 60, label: '1 hour' },
  { value: 2 * 60 * 60, label: '2 hours' },
];

// Build initial form state from a backend event (start_time / duration_seconds)
function initialEvent(eventDetail, selectedDate) {
  const start = eventDetail?.start_time ? new Date(eventDetail.start_time) : null;
  const hasStart = start && isValid(start);
  return {
    title: eventDetail?.title || '',
    date: hasStart ? start : selectedDate,
    time: hasStart ? format(start, 'h:mm a') : '9:00 AM',
    duration: eventDetail?.duration_seconds || 30 * 60,
    color: eventDetail?.color || MEETING_COLORS[0],
    description: eventDetail?.description || ''
  };
}

// Event Modal Component
export default function EventModal({ onClose, onSave, onDelete, selectedDate, eventDetail }) {
  const [event, setEvent] = useState(() => initialEvent(eventDetail, selectedDate));

  const colors = MEETING_COLORS;
  const timeOptions = TIME_OPTIONS.includes(event.time) ? TIME_OPTIONS : [event.time, ...TIME_OPTIONS];
  const durationOptions = DURATION_OPTIONS.some(d => d.value === event.duration)
    ? DURATION_OPTIONS
    : [{ value: event.duration, label: `${Math.round(event.duration / 60)} minutes` }, ...DURATION_OPTIONS];

  const handleSubmit = (e) => {
    e.preventDefault();
    if (event.title.trim()) {
      // Extract hour and minute from time string like "9:30 AM"
      const timeMatch = event.time.match(/(\d+):(\d+)\s*(AM|PM)/);
      let hour24 = parseInt(timeMatch[1]);
      const minute = parseInt(timeMatch[2]);
      const period = timeMatch[3];

      // Convert to 24-hour format
      if (period === 'PM' && hour24 !== 12) {
        hour24 += 12;
      } else if (period === 'AM' && hour24 === 12) {
        hour24 = 0;
      }

      // Build start/end in the user's local timezone, send as UTC ISO strings
      const start = new Date(event.date.getFullYear(), event.date.getMonth(), event.date.getDate(), hour24, minute);
      const duration_seconds = Number(event.duration);
      const end = new Date(start.getTime() + duration_seconds * 1000);

      onSave({
        title: event.title.trim(),
        start_time: start.toISOString(),
        end_time: end.toISOString(),
        duration_seconds: duration_seconds,
        color: event.color,
        description: event.description,
        event_type: 'meeting'
      });
    }
  };

  const handleDelete = async (id) => {
      onDelete(id);
  };

  return (
    <>
      <ModalHeader title={eventDetail ? 'Event details' : 'New event'} onClose={onClose}>
        {eventDetail && (
          <button type="button" className="icon-btn danger" onClick={() => handleDelete(eventDetail.id)} title="Delete event" aria-label="Delete event">
            <TrashIcon />
          </button>
        )}
      </ModalHeader>
      <form className="dialog-body d-grid gap-3" onSubmit={handleSubmit}>
        <div>
          <label className="form-label" htmlFor="event-title">Title</label>
          <input
            id="event-title"
            type="text"
            className="form-control"
            value={event.title}
            onChange={(e) => setEvent({...event, title: e.target.value})}
            placeholder="e.g. Design review"
            autoFocus={!eventDetail}
            required
          />
        </div>

        <div className="field-pair">
          <div>
            <label className="form-label" htmlFor="event-date">Date</label>
            <input
              id="event-date"
              type="date"
              className="form-control"
              value={format(event.date, 'yyyy-MM-dd')}
              onChange={(e) => {
                // parseISO treats a date-only string as local time (new Date() would use UTC)
                const date = parseISO(e.target.value);
                if (isValid(date)) setEvent({...event, date});
              }}
            />
          </div>
          <div>
            <label className="form-label" htmlFor="event-time">Time</label>
            <select id="event-time" className="form-select" value={event.time} onChange={(e) => setEvent({...event, time: e.target.value})}>
              {timeOptions.map(time => (
                <option key={time} value={time}>{time}</option>
              ))}
            </select>
          </div>
        </div>

        <div>
          <label className="form-label" htmlFor="event-duration">Duration</label>
          <select id="event-duration" className="form-select" value={event.duration} onChange={(e) => setEvent({...event, duration: Number(e.target.value)})}>
            {durationOptions.map(d => (
              <option key={d.value} value={d.value}>{d.label}</option>
            ))}
          </select>
        </div>

        <div>
          <div className="form-label">Color</div>
          <div className="d-flex gap-2 flex-wrap">
            {colors.map(color => (
              <button
                key={color}
                type="button"
                className="swatch"
                style={{ backgroundColor: color }}
                aria-pressed={event.color === color}
                aria-label={`Color ${color}`}
                onClick={() => setEvent({...event, color})}
              />
            ))}
          </div>
        </div>

        <div>
          <label className="form-label" htmlFor="event-description">Description</label>
          <textarea
            id="event-description"
            className="form-control"
            rows="3"
            value={event.description}
            onChange={(e) => setEvent({...event, description: e.target.value})}
            placeholder="Optional"
          />
        </div>

        <button type="submit" className="btn btn-primary">{eventDetail ? 'Update event' : 'Save event'}</button>
      </form>
    </>
  );
}
