import React, { useEffect, useState } from 'react';
import { useDependencies } from '../../core/di/AppProvider';
import { EVENTS } from '../../core/events/eventTypes';
import { useEventSubscription } from '../../hooks/useEventSubscription';
import { FUEL_TYPE_OPTIONS, validateStationInput } from '../../services/stationValidation';

const EMPTY_FORM = {
  name: '',
  fuel_type: FUEL_TYPE_OPTIONS[0],
  latitude: '48.480200',
  longitude: '135.071900',
  address: '',
  working_hours: 'Круглосуточно',
  phone: '',
  price: '29.50',
};

export function StationFormModal({
  isOpen,
  editingStation,
  pickMode,
  onTogglePickMode,
  onSubmit,
  onClose,
}) {
  const { eventBus } = useDependencies();
  const [form, setForm] = useState(EMPTY_FORM);
  const [errors, setErrors] = useState({});
  const [submitting, setSubmitting] = useState(false);
  const [serverError, setServerError] = useState('');

  useEffect(() => {
    if (!isOpen) return;
    setErrors({});
    setServerError('');

    if (editingStation) {
      setForm({
        name: editingStation.name || '',
        fuel_type: editingStation.fuel_type || FUEL_TYPE_OPTIONS[0],
        latitude: String(editingStation.latitude ?? ''),
        longitude: String(editingStation.longitude ?? ''),
        address: editingStation.address || '',
        working_hours: editingStation.working_hours || '',
        phone: editingStation.phone || '',
        price: String(editingStation.price ?? ''),
      });
    } else {
      setForm(EMPTY_FORM);
    }
  }, [isOpen, editingStation]);

  useEventSubscription(EVENTS.MAP_COORDS_PICKED, (coords) => {
    if (!isOpen || !coords) return;
    setForm((prev) => ({
      ...prev,
      latitude: String(coords.latitude),
      longitude: String(coords.longitude),
    }));
    setErrors((prev) => ({ ...prev, latitude: undefined, longitude: undefined }));
  });

  if (!isOpen) return null;

  const handleChange = (field) => (event) => {
    setForm((prev) => ({ ...prev, [field]: event.target.value }));
    setErrors((prev) => ({ ...prev, [field]: undefined }));
    setServerError('');
  };

  const handleSubmit = async (event) => {
    event.preventDefault();
    const result = validateStationInput(form);
    if (!result.valid) {
      setErrors(result.errors);
      return;
    }

    setSubmitting(true);
    setServerError('');
    try {
      await onSubmit(result.normalized);
      eventBus.publish(EVENTS.MAP_PICK_MODE_TOGGLED, false);
      onClose();
    } catch (err) {
      if (err.fields) {
        setErrors(err.fields);
      }
      setServerError(err.message || 'Не удалось сохранить данные станции');
    } finally {
      setSubmitting(false);
    }
  };

  return (
    <aside className="form-drawer" aria-label={editingStation ? 'Редактирование станции' : 'Добавление станции'}>
      <div className="form-drawer__header">
        <h2 className="form-drawer__title">
          {editingStation ? 'Редактирование станции' : 'Новая газозаправочная станция'}
        </h2>
        <button type="button" className="btn btn--ghost btn--sm" onClick={onClose} aria-label="Закрыть форму">
          ✕
        </button>
      </div>

      <form className="station-form" onSubmit={handleSubmit} noValidate>
        {serverError && <div className="form-alert">{serverError}</div>}

        <div className="form-field">
          <label htmlFor="station-name" className="form-field__label">Название станции</label>
          <input
            id="station-name"
            type="text"
            className={`form-field__input ${errors.name ? 'form-field__input--invalid' : ''}`}
            value={form.name}
            onChange={handleChange('name')}
            placeholder="Например, АГЗС «Восток-Газ»"
          />
          {errors.name && <span className="form-field__error">{errors.name}</span>}
        </div>

        <div className="form-row">
          <div className="form-field">
            <label htmlFor="station-fuel" className="form-field__label">Тип газа</label>
            <select
              id="station-fuel"
              className="form-field__input"
              value={form.fuel_type}
              onChange={handleChange('fuel_type')}
            >
              {FUEL_TYPE_OPTIONS.map((opt) => (
                <option key={opt} value={opt}>{opt}</option>
              ))}
            </select>
          </div>

          <div className="form-field">
            <label htmlFor="station-price" className="form-field__label">Цена, ₽</label>
            <input
              id="station-price"
              type="number"
              step="0.01"
              className={`form-field__input ${errors.price ? 'form-field__input--invalid' : ''}`}
              value={form.price}
              onChange={handleChange('price')}
            />
            {errors.price && <span className="form-field__error">{errors.price}</span>}
          </div>
        </div>

        <div className="form-field">
          <label htmlFor="station-address" className="form-field__label">Адрес</label>
          <input
            id="station-address"
            type="text"
            className={`form-field__input ${errors.address ? 'form-field__input--invalid' : ''}`}
            value={form.address}
            onChange={handleChange('address')}
            placeholder="г. Хабаровск, ул. ..."
          />
          {errors.address && <span className="form-field__error">{errors.address}</span>}
        </div>

        <div className="form-row">
          <div className="form-field">
            <label htmlFor="station-hours" className="form-field__label">Время работы</label>
            <input
              id="station-hours"
              type="text"
              className={`form-field__input ${errors.working_hours ? 'form-field__input--invalid' : ''}`}
              value={form.working_hours}
              onChange={handleChange('working_hours')}
              placeholder="07:00 – 23:00"
            />
            {errors.working_hours && <span className="form-field__error">{errors.working_hours}</span>}
          </div>

          <div className="form-field">
            <label htmlFor="station-phone" className="form-field__label">Телефон</label>
            <input
              id="station-phone"
              type="text"
              className={`form-field__input ${errors.phone ? 'form-field__input--invalid' : ''}`}
              value={form.phone}
              onChange={handleChange('phone')}
              placeholder="+7 (4212) 41-20-15"
            />
            {errors.phone && <span className="form-field__error">{errors.phone}</span>}
          </div>
        </div>

        <div className="coords-box">
          <div className="coords-box__head">
            <span className="form-field__label">Координаты на Google Карте</span>
            <button
              type="button"
              className={`btn btn--sm ${pickMode ? 'btn--primary' : 'btn--secondary'}`}
              onClick={onTogglePickMode}
            >
              {pickMode ? 'Кликните по карте...' : 'Указать на карте'}
            </button>
          </div>

          <div className="form-row">
            <div className="form-field">
              <label htmlFor="station-lat" className="form-field__sublabel">Широта</label>
              <input
                id="station-lat"
                type="number"
                step="0.000001"
                className={`form-field__input ${errors.latitude ? 'form-field__input--invalid' : ''}`}
                value={form.latitude}
                onChange={handleChange('latitude')}
              />
              {errors.latitude && <span className="form-field__error">{errors.latitude}</span>}
            </div>

            <div className="form-field">
              <label htmlFor="station-lng" className="form-field__sublabel">Долгота</label>
              <input
                id="station-lng"
                type="number"
                step="0.000001"
                className={`form-field__input ${errors.longitude ? 'form-field__input--invalid' : ''}`}
                value={form.longitude}
                onChange={handleChange('longitude')}
              />
              {errors.longitude && <span className="form-field__error">{errors.longitude}</span>}
            </div>
          </div>
        </div>

        <div className="form-actions">
          <button type="button" className="btn btn--ghost" onClick={onClose} disabled={submitting}>
            Отмена
          </button>
          <button type="submit" className="btn btn--primary" disabled={submitting}>
            {submitting ? 'Сохранение...' : editingStation ? 'Сохранить изменения' : 'Добавить станцию'}
          </button>
        </div>
      </form>
    </aside>
  );
}
