import Modal from 'react-modal';
import { format } from 'date-fns';
import { modalStyle } from './ModalStyle';
import ModalHeader from './ModalHeader';

export default function EventsListModal({ isOpen, onClose, events, onEventClick }) {
  const title = events.length ? format(new Date(events[0].start_time), 'EEEE, d MMMM') : 'Events';
  return (
    <Modal isOpen={isOpen} onRequestClose={onClose} style={modalStyle}>
      <ModalHeader title={title} onClose={onClose} />
      <div className='dialog-body'>
        {events.length === 0 && <p className='secondary-color text-center m-0'>No events for this day</p>}
        {events.map(event => (
          <button
            key={event.id}
            type='button'
            className='event-item mb-2 px-3 py-2'
            style={{ '--event': event.color || 'var(--accent)' }}
            onClick={() => onEventClick(event)}
          >
            <time>{format(new Date(event.start_time), 'h:mm a')}</time> {event.title}
            {event.description && <div className='secondary-color text-truncate'>{event.description}</div>}
          </button>
        ))}
      </div>
    </Modal>
  );
}
