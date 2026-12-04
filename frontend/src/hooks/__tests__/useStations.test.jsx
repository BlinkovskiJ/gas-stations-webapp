import React from 'react';
import { describe, it, expect, vi } from 'vitest';
import { renderHook, act, waitFor } from '@testing-library/react';
import { AppProvider } from '../../core/di/AppProvider';
import { createAppContainer } from '../../core/di/container';
import { EVENTS } from '../../core/events/eventTypes';
import { useStations } from '../useStations';

function createMockContainer() {
  const sampleStations = [
    { id: 1, name: 'АГЗС-1', fuel_type: 'Пропан-бутан (СУГ)', price: 29.5 },
    { id: 2, name: 'АГНКС-2', fuel_type: 'Метан (КПГ)', price: 24.8 },
  ];
  const stationService = {
    getStations: vi.fn().mockResolvedValue(sampleStations),
    getActivity: vi.fn().mockResolvedValue({
      events: [],
      metrics: { created_count: 0, updated_count: 0, deleted_count: 0, total_events: 0 },
    }),
  };
  return createAppContainer({ stationService });
}

describe('useStations', () => {
  it('publishes STATION_SELECTED exactly once when selectStation is called', async () => {
    const container = createMockContainer();
    const publishSpy = vi.spyOn(container.eventBus, 'publish');
    const wrapper = ({ children }) => <AppProvider container={container}>{children}</AppProvider>;

    const { result } = renderHook(() => useStations(), { wrapper });
    await waitFor(() => expect(result.current.loading).toBe(false));

    act(() => {
      result.current.selectStation({ id: 2, name: 'АГНКС-2' });
    });

    expect(result.current.selectedStationId).toBe(2);
    expect(publishSpy).toHaveBeenCalledTimes(1);
    expect(publishSpy).toHaveBeenCalledWith(EVENTS.STATION_SELECTED, { id: 2, name: 'АГНКС-2' });
  });

  it('syncs selectedStationId from external STATION_SELECTED events without feedback loop', async () => {
    const container = createMockContainer();
    const publishSpy = vi.spyOn(container.eventBus, 'publish');
    const wrapper = ({ children }) => <AppProvider container={container}>{children}</AppProvider>;

    const { result } = renderHook(() => useStations(), { wrapper });
    await waitFor(() => expect(result.current.loading).toBe(false));

    act(() => {
      container.eventBus.publish(EVENTS.STATION_SELECTED, { id: 1, name: 'АГЗС-1' });
    });

    expect(result.current.selectedStationId).toBe(1);
    expect(publishSpy).toHaveBeenCalledTimes(1);
  });
});
