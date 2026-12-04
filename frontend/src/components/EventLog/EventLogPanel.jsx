import React from 'react';

const EVENT_LABELS = {
  'station.created': 'Создание',
  'station.updated': 'Обновление',
  'station.deleted': 'Удаление',
  'system.seeded': 'Инициализация',
};

export function EventLogPanel({ activity, isOpen, onClose }) {
  if (!isOpen) return null;

  const { events, metrics } = activity;

  return (
    <aside className="event-panel" aria-label="Журнал доменных событий">
      <div className="event-panel__header">
        <div>
          <h2 className="event-panel__title">Журнал событий (Event Bus → MySQL)</h2>
          <p className="event-panel__subtitle">
            Создано: {metrics.created_count} | Изменено: {metrics.updated_count} | Удалено: {metrics.deleted_count}
          </p>
        </div>
        <button type="button" className="btn btn--ghost btn--sm" onClick={onClose}>
          ✕
        </button>
      </div>

      <div className="event-panel__list">
        {events.length === 0 ? (
          <p className="event-panel__empty">Зарегистрированные события отсутствуют.</p>
        ) : (
          events.map((ev) => (
            <div key={ev.id} className="event-item">
              <div className="event-item__top">
                <span className={`event-badge event-badge--${ev.event_type.replace('.', '-')}`}>
                  {EVENT_LABELS[ev.event_type] || ev.event_type}
                </span>
                <time className="event-item__time">
                  {new Date(ev.occurred_at).toLocaleString('ru-RU')}
                </time>
              </div>
              <p className="event-item__summary">{ev.summary}</p>
            </div>
          ))
        )}
      </div>
    </aside>
  );
}
