import React from 'react';
import { describe, it, expect, vi } from 'vitest';
import { render, screen, fireEvent, waitFor, act } from '@testing-library/react';
import { AppProvider } from '../../core/di/AppProvider';
import { createAppContainer } from '../../core/di/container';
import { EVENTS } from '../../core/events/eventTypes';
import { StationFormModal } from '../StationForm/StationFormModal';

describe('StationFormModal', () => {
  it('updates coordinate inputs when MAP_COORDS_PICKED event fires and submits valid payload', async () => {
    const container = createAppContainer();
    const onSubmit = vi.fn().mockResolvedValue({});
    const onClose = vi.fn();

    render(
      <AppProvider container={container}>
        <StationFormModal
          isOpen={true}
          editingStation={null}
          pickMode={true}
          onTogglePickMode={vi.fn()}
          onSubmit={onSubmit}
          onClose={onClose}
        />
      </AppProvider>
    );

    act(() => {
      container.eventBus.publish(EVENTS.MAP_COORDS_PICKED, {
        latitude: 48.501234,
        longitude: 135.098765,
      });
    });

    expect(screen.getByLabelText('Широта')).toHaveValue(48.501234);
    expect(screen.getByLabelText('Долгота')).toHaveValue(135.098765);

    fireEvent.change(screen.getByLabelText('Название станции'), {
      target: { value: 'АГЗС «Новая Точка»' },
    });
    fireEvent.change(screen.getByLabelText('Адрес'), {
      target: { value: 'г. Хабаровск, ул. Шеронова, 10' },
    });
    fireEvent.change(screen.getByLabelText('Телефон'), {
      target: { value: '+7 (4212) 55-11-22' },
    });

    fireEvent.click(screen.getByRole('button', { name: 'Добавить станцию' }));

    await waitFor(() => {
      expect(onSubmit).toHaveBeenCalledWith(
        expect.objectContaining({
          name: 'АГЗС «Новая Точка»',
          latitude: 48.501234,
          longitude: 135.098765,
          price: 29.5,
        })
      );
    });
    expect(onClose).toHaveBeenCalled();
  });
});
