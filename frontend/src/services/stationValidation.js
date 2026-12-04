const PHONE_PATTERN = /^[+0-9()\-\s]{6,32}$/;

export const FUEL_TYPE_OPTIONS = Object.freeze([
  'Пропан-бутан (СУГ)',
  'Метан (КПГ)',
  'Сжиженный природный газ (СПГ)',
]);

/**
 * Validates and normalizes station form data before submission.
 */
export function validateStationInput(raw) {
  const errors = {};
  const name = String(raw.name || '').trim();
  const fuelType = String(raw.fuel_type || '').trim();
  const address = String(raw.address || '').trim();
  const workingHours = String(raw.working_hours || '').trim();
  const phone = String(raw.phone || '').trim();
  const latitude = Number(raw.latitude);
  const longitude = Number(raw.longitude);
  const price = Number(raw.price);

  if (name.length < 2 || name.length > 120) {
    errors.name = 'Название должно содержать от 2 до 120 символов';
  }
  if (fuelType.length < 2 || fuelType.length > 64) {
    errors.fuel_type = 'Выберите или укажите тип топлива';
  }
  if (!Number.isFinite(latitude) || latitude < -90 || latitude > 90) {
    errors.latitude = 'Широта должна быть числом от -90 до 90';
  }
  if (!Number.isFinite(longitude) || longitude < -180 || longitude > 180) {
    errors.longitude = 'Долгота должна быть числом от -180 до 180';
  }
  if (address.length < 4 || address.length > 255) {
    errors.address = 'Адрес должен содержать от 4 до 255 символов';
  }
  if (workingHours.length < 3 || workingHours.length > 120) {
    errors.working_hours = 'Укажите график работы станции';
  }
  if (!PHONE_PATTERN.test(phone)) {
    errors.phone = 'Введите корректный телефон (например, +7 (4212) 41-20-15)';
  }
  if (!Number.isFinite(price) || price <= 0 || price > 10000) {
    errors.price = 'Цена должна быть положительным числом до 10000';
  }

  return {
    valid: Object.keys(errors).length === 0,
    errors,
    normalized: {
      name,
      fuel_type: fuelType,
      latitude: Number(latitude.toFixed(7)),
      longitude: Number(longitude.toFixed(7)),
      address,
      working_hours: workingHours,
      phone,
      price: Math.round(price * 100) / 100,
    },
  };
}
