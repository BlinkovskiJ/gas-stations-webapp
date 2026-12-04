import React from 'react';
import { FUEL_TYPE_OPTIONS } from '../../services/stationValidation';

export function StationFilterBar({ filters, onChange }) {
  const handleField = (field) => (event) => {
    onChange({ ...filters, [field]: event.target.value });
  };

  const hasFilters = Boolean(filters.query || filters.fuelType || filters.maxPrice);

  return (
    <section className="filter-bar" aria-label="Фильтрация станций">
      <div className="filter-bar__row">
        <input
          type="search"
          className="filter-bar__input"
          placeholder="Поиск по названию или адресу..."
          value={filters.query}
          onChange={handleField('query')}
          aria-label="Поиск станции"
        />
      </div>
      <div className="filter-bar__row filter-bar__row--split">
        <select
          className="filter-bar__select"
          value={filters.fuelType}
          onChange={handleField('fuelType')}
          aria-label="Тип газа"
        >
          <option value="">Все виды газа</option>
          {FUEL_TYPE_OPTIONS.map((opt) => (
            <option key={opt} value={opt}>{opt}</option>
          ))}
        </select>

        <input
          type="number"
          min="1"
          step="0.5"
          className="filter-bar__price"
          placeholder="Макс. цена, ₽"
          value={filters.maxPrice}
          onChange={handleField('maxPrice')}
          aria-label="Максимальная цена"
        />

        {hasFilters && (
          <button
            type="button"
            className="btn btn--ghost btn--sm"
            onClick={() => onChange({ query: '', fuelType: '', maxPrice: '' })}
          >
            Сброс
          </button>
        )}
      </div>
    </section>
  );
}
