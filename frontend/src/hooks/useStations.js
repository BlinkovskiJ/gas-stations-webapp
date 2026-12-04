import { useCallback, useEffect, useState } from 'react';
import { useDependencies } from '../core/di/AppProvider';
import { EVENTS } from '../core/events/eventTypes';

/**
 * Isolated hook managing station catalog, filtering, CRUD mutations, and activity feed.
 */
export function useStations() {
  const { stationService, eventBus } = useDependencies();
  const [stations, setStations] = useState([]);
  const [activity, setActivity] = useState({
    events: [],
    metrics: { created_count: 0, updated_count: 0, deleted_count: 0, total_events: 0 },
  });
  const [filters, setFilters] = useState({ query: '', fuelType: '', maxPrice: '' });
  const [selectedStationId, setSelectedStationId] = useState(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState(null);

  const loadStations = useCallback(async (activeFilters) => {
    setLoading(true);
    setError(null);
    try {
      const items = await stationService.getStations(activeFilters);
      setStations(items);
    } catch (err) {
      setError(err.message || 'Не удалось загрузить список газозаправочных станций');
    } finally {
      setLoading(false);
    }
  }, [stationService]);

  const loadActivity = useCallback(async () => {
    try {
      const overview = await stationService.getActivity(20);
      setActivity(overview);
    } catch {
      // Activity feed is non-critical for primary map workflow.
    }
  }, [stationService]);

  useEffect(() => {
    loadStations(filters);
  }, [filters, loadStations]);

  useEffect(() => {
    loadActivity();
  }, [loadActivity]);

  useEffect(() => {
    return eventBus.subscribe(EVENTS.STATION_SELECTED, (station) => {
      const nextId = station?.id ?? null;
      setSelectedStationId((prevId) => (prevId === nextId ? prevId : nextId));
    });
  }, [eventBus]);

  const selectStation = useCallback((station) => {
    const nextId = station?.id ?? null;
    setSelectedStationId((prevId) => (prevId === nextId ? prevId : nextId));
    if (station) {
      eventBus.publish(EVENTS.STATION_SELECTED, station);
    }
  }, [eventBus]);

  const createStation = useCallback(async (payload) => {
    const created = await stationService.createStation(payload);
    await Promise.all([loadStations(filters), loadActivity()]);
    setSelectedStationId(created.id);
    eventBus.publish(EVENTS.STATION_CREATED, created);
    eventBus.publish(EVENTS.STATION_SELECTED, created);
    eventBus.publish(EVENTS.TOAST_EMITTED, {
      kind: 'success',
      text: `Станция «${created.name}» добавлена в базу данных`,
    });
    return created;
  }, [stationService, loadStations, loadActivity, filters, eventBus]);

  const updateStation = useCallback(async (id, payload) => {
    const updated = await stationService.updateStation(id, payload);
    await Promise.all([loadStations(filters), loadActivity()]);
    setSelectedStationId(updated.id);
    eventBus.publish(EVENTS.STATION_UPDATED, updated);
    eventBus.publish(EVENTS.STATION_SELECTED, updated);
    eventBus.publish(EVENTS.TOAST_EMITTED, {
      kind: 'success',
      text: `Данные станции «${updated.name}» обновлены`,
    });
    return updated;
  }, [stationService, loadStations, loadActivity, filters, eventBus]);

  const deleteStation = useCallback(async (station) => {
    await stationService.deleteStation(station.id);
    if (selectedStationId === station.id) {
      setSelectedStationId(null);
    }
    await Promise.all([loadStations(filters), loadActivity()]);
    eventBus.publish(EVENTS.STATION_DELETED, station);
    eventBus.publish(EVENTS.TOAST_EMITTED, {
      kind: 'info',
      text: `Станция «${station.name}» удалена`,
    });
  }, [stationService, loadStations, loadActivity, filters, selectedStationId, eventBus]);

  return {
    stations,
    activity,
    filters,
    setFilters,
    selectedStationId,
    selectStation,
    loading,
    error,
    refresh: () => Promise.all([loadStations(filters), loadActivity()]),
    createStation,
    updateStation,
    deleteStation,
  };
}
