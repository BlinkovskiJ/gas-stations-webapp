import React from 'react';
import { useDependencies } from '../../core/di/AppProvider';

export function AppHeader({
  stationsCount,
  averagePrice,
  eventsCount,
  activeLayer,
  onLayerChange,
  onOpenCreate,
  onToggleEvents,
  showEvents,
}) {
  const { mapConfig } = useDependencies();
  const layers = mapConfig.listLayers();

  return (
    <header className="app-header">
      <div className="app-header__brand">
        <div className="app-header__logo" aria-hidden="true">G</div>
        <div>
          <h1 className="app-header__title">Мониторинг газозаправочных станций</h1>
          <p className="app-header__subtitle">
            Интерактивная геоинформационная система на базе Google Maps и MySQL
          </p>
        </div>
      </div>

      <div className="app-header__metrics">
        <div className="metric-pill">
          <span className="metric-pill__label">Станций</span>
          <span className="metric-pill__value">{stationsCount}</span>
        </div>
        <div className="metric-pill">
          <span className="metric-pill__label">Средняя цена</span>
          <span className="metric-pill__value">
            {averagePrice > 0 ? `${averagePrice.toFixed(2)} ₽` : '—'}
          </span>
        </div>
        <div className="metric-pill">
          <span className="metric-pill__label">Событий БД</span>
          <span className="metric-pill__value">{eventsCount}</span>
        </div>
      </div>

      <div className="app-header__controls">
        <div className="layer-switcher" role="group" aria-label="Вид карты Google Maps">
          {layers.map((layer) => (
            <button
              key={layer.id}
              type="button"
              className={`layer-switcher__btn ${activeLayer === layer.id ? 'layer-switcher__btn--active' : ''}`}
              onClick={() => onLayerChange(layer.id)}
            >
              {layer.label}
            </button>
          ))}
        </div>

        <button
          type="button"
          className={`btn btn--secondary ${showEvents ? 'btn--active' : ''}`}
          onClick={onToggleEvents}
        >
          Журнал событий
        </button>

        <button type="button" className="btn btn--primary" onClick={onOpenCreate}>
          + Добавить станцию
        </button>
      </div>
    </header>
  );
}
