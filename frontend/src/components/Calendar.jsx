import { useState, useEffect } from 'react';
import { format, startOfMonth, endOfMonth, eachDayOfInterval, isSameMonth, isSameDay, addMonths, subMonths, startOfWeek, endOfWeek } from 'date-fns';
import Modal from 'react-modal';
import EventModal from './Modals/EventModal';
import EventsListModal from './Modals/EventsListModal';
import { ChevronLeftIcon, ChevronRightIcon } from './Icons';
import { modalStyle } from './Modals/ModalStyle';
import { EventsApiCall } from '../api/eventsApi';

function Calendar() {
  const [currentDate, setCurrentDate] = useState(new Date());
  const [selectedDate, setSelectedDate] = useState(new Date());
  const [events, setEvents] = useState([]);
  const [showEventModal, setShowEventModal] = useState(false);
  const [showEventDetail, setShowEventDetail] = useState(null);
  const [showEventsListModal, setShowEventsListModal] = useState(false);
  const [selectedDayEvents, setSelectedDayEvents] = useState([]);

  const monthStart = startOfMonth(currentDate);
  const monthEnd = endOfMonth(currentDate);
  const startDate = startOfWeek(monthStart);
  const endDate = endOfWeek(monthEnd);
  const days = eachDayOfInterval({ start: startDate, end: endDate });

  const nextMonth = () => setCurrentDate(addMonths(currentDate, 1));
  const prevMonth = () => setCurrentDate(subMonths(currentDate, 1));
  const goToToday = () => setCurrentDate(new Date());

  useEffect(() => {
    EventsApiCall({event_type: 'meeting'}, 'GET')
      .then(data => {
        if (data && data.events) {
          setEvents(data.events);
        }
      })
      .catch(error => {
        console.error('Error fetching events:', error);
        // Optionally show error to user
      });
  }, []);

  const getEventsForDay = (day) => {
    return events.filter(event => {
      const eventDate = new Date(event.start_time);
      return isSameDay(eventDate, day);
    });
  };

  const editEvent = async (newEvent) => {
    if (showEventDetail) {
      // Update existing event
      const response = await EventsApiCall({ ...newEvent, id: showEventDetail.id }, 'PUT');
      if (response && response.id) {
        setEvents(prev => prev.map(event =>
          event.id === showEventDetail.id ? { ...event, ...response } : event
        ));
        setSelectedDayEvents(prevs => prevs.map(prevEvent =>
          prevEvent.id === showEventDetail.id ? { ...prevEvent, ...response } : prevEvent
        ));
      }
    } else {
      // Create new event
      const response = await EventsApiCall(newEvent, 'POST');
      if (response && response.id) {
        setEvents(prev => [response, ...prev]);
      }
    }
    setShowEventModal(false);
    setShowEventDetail(null);
  };

  const deleteEvent = async (eventId) => {
    const response = await EventsApiCall({ id: eventId }, 'DELETE');
    if (!response || !response.id) {
      console.error('Failed to delete event:', response?.error);
      return;
    }
    setEvents(prev => prev.filter(event => event.id !== eventId));
    setSelectedDayEvents(prevs => prevs.filter(prevEvent => prevEvent.id !== eventId));
    setShowEventModal(false);
    setShowEventDetail(null);
  };

  return (
    <>
      {/* Header */}
      <div className="pane-header">
        <div className="d-flex align-items-center gap-2">
          <h2 className="h5 mb-0 me-2" style={{ minWidth: '9.5rem' }}>{format(currentDate, 'MMMM yyyy')}</h2>
          <button type="button" onClick={prevMonth} className="icon-btn" title="Previous month" aria-label="Previous month"><ChevronLeftIcon /></button>
          <button type="button" onClick={nextMonth} className="icon-btn" title="Next month" aria-label="Next month"><ChevronRightIcon /></button>
          <button type="button" onClick={goToToday} className="btn btn-sm btn-quiet">Today</button>
        </div>
        <button type="button" onClick={() => setShowEventModal(true)} className="btn btn-sm btn-primary">New event</button>
      </div>

      {/* Calendar Grid */}
      <div className="calendar-body custom-scroll">
        <div className="calendar-grid weekdays">
          {['Sun', 'Mon', 'Tue', 'Wed', 'Thu', 'Fri', 'Sat'].map(day => <div key={day}>{day}</div>)}
        </div>
        <div className="calendar-grid calendar-days">
          {days.map(day => {
            const dayEvents = getEventsForDay(day).sort((a, b) => new Date(a.start_time) - new Date(b.start_time));
            const classes = ['calendar-day'];
            if (!isSameMonth(day, currentDate)) classes.push('outside');
            if (isSameDay(day, new Date())) classes.push('today');
            if (isSameDay(day, selectedDate)) classes.push('selected');

            return (
              <div
                key={day.toISOString()}
                className={classes.join(' ')}
                onClick={() => setSelectedDate(day)}
                onDoubleClick={() => {
                  setSelectedDate(day);
                  setShowEventModal(true);
                  setShowEventDetail(null);
                }}
              >
                <span className="day-number">{format(day, 'd')}</span>
                {dayEvents.slice(0, 2).map(event => (
                  <button
                    key={event.id}
                    type="button"
                    className="event-item"
                    style={{ '--event': event.color || 'var(--accent)' }}
                    title={event.title}
                    onClick={(e) => {
                      e.stopPropagation();
                      setShowEventDetail(event);
                      setShowEventModal(true);
                    }}
                  >
                    <time>{format(new Date(event.start_time), 'h:mm a')}</time> {event.title}
                  </button>
                ))}
                {dayEvents.length > 2 && (
                  <button
                    type="button"
                    className="more-events"
                    onClick={(e) => {
                      e.stopPropagation();
                      setSelectedDayEvents(dayEvents);
                      setShowEventsListModal(true);
                    }}
                  >
                    +{dayEvents.length - 2} more
                  </button>
                )}
              </div>
            );
          })}
        </div>
      </div>

      {/* Events List Modal */}
      <EventsListModal
        isOpen={showEventsListModal}
        onClose={() => setShowEventsListModal(false)}
        events={selectedDayEvents}
        onEventClick={(event) => {
          setShowEventDetail(event);
          setShowEventModal(true);
        }}
      />

      {/* Event Modal */}
      <Modal
        isOpen={showEventModal}
        onRequestClose={async () => {
            setShowEventModal(false);
            setShowEventDetail(null);
        }}
        style={modalStyle}
      >
          <EventModal
           onClose={() => {
             setShowEventModal(false);
             setShowEventDetail(null);
           }}
           onSave={editEvent}
           onDelete={deleteEvent}
           selectedDate={selectedDate}
           eventDetail={showEventDetail}/>
      </Modal>
    </>
  );
}

export default Calendar;
