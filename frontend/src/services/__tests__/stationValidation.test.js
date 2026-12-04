import { describe, it, expect } from 'vitest';
import { validateStationInput } from '../stationValidation';

describe('validateStationInput', () => {
  it('accepts and normalizes valid station input', () => {
    const res = validateStationInput({
      name: '  АГЗС Восток  ',
      fuel_type: 'Пропан-бутан (СУГ)',
      latitude: '48.48382',
      longitude: '135.07645',
      address: 'г. Хабаровск, ул. Карла Маркса, 96А',
      working_hours: 'Круглосуточно',
      phone: '+7 (4212) 41-20-15',
      price: '29.506',
    });

    expect(res.valid).toBe(true);
    expect(res.normalized.name).toBe('АГЗС Восток');
    expect(res.normalized.price).toBe(29.51);
  });

  it('rejects out-of-range coordinates and non-positive price', () => {
    const res = validateStationInput({
      name: 'А',
      fuel_type: 'СУГ',
      latitude: '95.0',
      longitude: '-181.0',
      address: 'ул',
      working_hours: '24',
      phone: 'bad',
      price: '0',
    });

    expect(res.valid).toBe(false);
    expect(res.errors).toHaveProperty('name');
    expect(res.errors).toHaveProperty('latitude');
    expect(res.errors).toHaveProperty('longitude');
    expect(res.errors).toHaveProperty('address');
    expect(res.errors).toHaveProperty('phone');
    expect(res.errors).toHaveProperty('price');
  });
});
