import React from 'react';
import { describe, it, expect, vi } from 'vitest';
import { render, screen, fireEvent } from '@testing-library/react';
import { StationCard } from '../StationList/StationCard';

const sampleStation = {
  id: 1,
  name: 'АГЗС «Восток-Газ»',
  fuel_type: 'Пропан-бутан (СУГ)',
  latitude: 48.48382,
  longitude: 135.07645,
  address: 'г. Хабаровск, ул. Карла Маркса, 96А',
  working_hours: 'Круглосуточно',
  phone: '+7 (4212) 41-20-15',
  price: 29.5,
};

describe('StationCard', () => {
  it('renders station attributes and triggers callbacks without propagating edit/delete', () => {
    const onSelect = vi.fn();
    const onEdit = vi.fn();
    const onDelete = vi.fn();

    render(
      <StationCard
        station={sampleStation}
        isSelected={true}
        onSelect={onSelect}
        onEdit={onEdit}
        onDelete={onDelete}
      />
    );

    expect(screen.getByText('АГЗС «Восток-Газ»')).toBeInTheDocument();
    expect(screen.getByText('29.50 ₽')).toBeInTheDocument();
    expect(screen.getByText('+7 (4212) 41-20-15')).toBeInTheDocument();

    fireEvent.click(screen.getByRole('button', { name: 'Изменить' }));
    expect(onEdit).toHaveBeenCalledWith(sampleStation);
    expect(onSelect).not.toHaveBeenCalled();

    fireEvent.click(screen.getByRole('button', { name: 'Удалить' }));
    expect(onDelete).toHaveBeenCalledWith(sampleStation);
  });
});
