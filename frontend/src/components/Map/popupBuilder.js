import { EVENTS } from '../../core/events/eventTypes';

/**
 * Builds an isolated DOM element for the interactive Google Maps marker popup
 * without mixing CSS styling into markup.
 */
export function buildStationPopupNode(station, { eventBus, mapConfig }) {
  const root = document.createElement('div');
  root.className = 'map-popup';

  const header = document.createElement('div');
  header.className = 'map-popup__header';

  const fuelBadge = document.createElement('span');
  const isMethane = String(station.fuel_type || '').toLowerCase().includes('метан');
  fuelBadge.className = `fuel-badge ${isMethane ? 'fuel-badge--methane' : 'fuel-badge--propane'}`;
  fuelBadge.textContent = station.fuel_type;

  const priceBadge = document.createElement('span');
  priceBadge.className = 'price-badge';
  priceBadge.textContent = `${Number(station.price).toFixed(2)} ₽`;

  header.append(fuelBadge, priceBadge);

  const title = document.createElement('h4');
  title.className = 'map-popup__title';
  title.textContent = station.name;

  const details = document.createElement('dl');
  details.className = 'map-popup__details';

  const rows = [
    ['Адрес', station.address],
    ['Время работы', station.working_hours],
    ['Телефон', station.phone],
    ['Координаты', `${Number(station.latitude).toFixed(6)}, ${Number(station.longitude).toFixed(6)}`],
  ];

  for (const [label, value] of rows) {
    const row = document.createElement('div');
    row.className = 'map-popup__row';
    const dt = document.createElement('dt');
    dt.textContent = label;
    const dd = document.createElement('dd');
    dd.textContent = value;
    row.append(dt, dd);
    details.appendChild(row);
  }

  const actions = document.createElement('div');
  actions.className = 'map-popup__actions';

  const editBtn = document.createElement('button');
  editBtn.type = 'button';
  editBtn.className = 'btn btn--secondary btn--sm';
  editBtn.textContent = 'Изменить';
  editBtn.addEventListener('click', () => {
    eventBus.publish(EVENTS.STATION_EDIT_REQUESTED, station);
  });

  const deleteBtn = document.createElement('button');
  deleteBtn.type = 'button';
  deleteBtn.className = 'btn btn--danger btn--sm';
  deleteBtn.textContent = 'Удалить';
  deleteBtn.addEventListener('click', () => {
    eventBus.publish(EVENTS.STATION_DELETE_REQUESTED, station);
  });

  const gmapsLink = document.createElement('a');
  gmapsLink.className = 'btn btn--ghost btn--sm';
  gmapsLink.href = mapConfig.buildExternalGoogleMapsUrl(station.latitude, station.longitude);
  gmapsLink.target = '_blank';
  gmapsLink.rel = 'noopener noreferrer';
  gmapsLink.textContent = 'Google Maps';

  actions.append(editBtn, deleteBtn, gmapsLink);
  root.append(header, title, details, actions);
  return root;
}
