import React from 'react';

export function StationCard({ station, isSelected, onSelect, onEdit, onDelete }) {
  const isMethane = station.fuel_type.toLowerCase().includes('метан');

  return (
    <article
      className={`station-card ${isSelected ? 'station-card--selected' : ''}`}
      onClick={() => onSelect(station)}
    >
      <div className="station-card__header">
        <span className={`fuel-badge ${isMethane ? 'fuel-badge--methane' : 'fuel-badge--propane'}`}>
          {station.fuel_type}
        </span>
        <span className="price-badge">{Number(station.price).toFixed(2)} ₽</span>
      </div>

      <h3 className="station-card__title">{station.name}</h3>
      <p className="station-card__address">{station.address}</p>

      <dl className="station-card__meta">
        <div className="station-card__meta-row">
          <dt>Режим работы</dt>
          <dd>{station.working_hours}</dd>
        </div>
        <div className="station-card__meta-row">
          <dt>Телефон</dt>
          <dd>{station.phone}</dd>
        </div>
        <div className="station-card__meta-row">
          <dt>Координаты</dt>
          <dd className="station-card__coords">
            {Number(station.latitude).toFixed(5)}, {Number(station.longitude).toFixed(5)}
          </dd>
        </div>
      </dl>

      <div className="station-card__actions" onClick={(e) => e.stopPropagation()}>
        <button type="button" className="btn btn--secondary btn--sm" onClick={() => onEdit(station)}>
          Изменить
        </button>
        <button type="button" className="btn btn--danger btn--sm" onClick={() => onDelete(station)}>
          Удалить
        </button>
      </div>
    </article>
  );
}
