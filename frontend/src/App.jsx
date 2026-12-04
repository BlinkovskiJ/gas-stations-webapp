import React, { useMemo, useState } from 'react';
import { useDependencies } from './core/di/AppProvider';
import { EVENTS } from './core/events/eventTypes';
import { useEventSubscription } from './hooks/useEventSubscription';
import { useStations } from './hooks/useStations';
import { useToasts } from './hooks/useToasts';
import { AppHeader } from './components/Header/AppHeader';
import { StationFilterBar } from './components/StationList/StationFilterBar';
import { StationList } from './components/StationList/StationList';
import { GoogleMapView } from './components/Map/GoogleMapView';
import { StationFormModal } from './components/StationForm/StationFormModal';
import { ConfirmDeleteModal } from './components/StationForm/ConfirmDeleteModal';
import { EventLogPanel } from './components/EventLog/EventLogPanel';
import { ToastContainer } from './components/Toast/ToastContainer';

export function App() {
  const { eventBus, mapConfig } = useDependencies();
  const {
    stations,
    activity,
    filters,
    setFilters,
    selectedStationId,
    selectStation,
    loading,
    error,
    createStation,
    updateStation,
    deleteStation,
  } = useStations();

  const { toasts, dismiss } = useToasts();
  const [activeLayer, setActiveLayer] = useState(mapConfig.defaultLayer);
  const [formOpen, setFormOpen] = useState(false);
  const [editingStation, setEditingStation] = useState(null);
  const [deleteTarget, setDeleteTarget] = useState(null);
  const [pickMode, setPickMode] = useState(false);
  const [pickedCoords, setPickedCoords] = useState(null);
  const [showEvents, setShowEvents] = useState(false);

  const averagePrice = useMemo(() => {
    if (stations.length === 0) return 0;
    const sum = stations.reduce((acc, item) => acc + Number(item.price || 0), 0);
    return sum / stations.length;
  }, [stations]);

  useEventSubscription(EVENTS.STATION_EDIT_REQUESTED, (station) => {
    if (!station) return;
    setEditingStation(station);
    setFormOpen(true);
    setShowEvents(false);
    setPickMode(false);
    setPickedCoords({ latitude: station.latitude, longitude: station.longitude });
  });

  useEventSubscription(EVENTS.STATION_DELETE_REQUESTED, (station) => {
    if (station) setDeleteTarget(station);
  });

  useEventSubscription(EVENTS.MAP_COORDS_PICKED, (coords) => {
    setPickedCoords(coords);
    setPickMode(false);
  });

  useEventSubscription(EVENTS.MAP_PICK_MODE_TOGGLED, (nextMode) => {
    setPickMode(Boolean(nextMode));
  });

  const handleOpenCreate = () => {
    setEditingStation(null);
    setFormOpen(true);
    setShowEvents(false);
    setPickMode(true);
    setPickedCoords(null);
  };

  const handleCloseForm = () => {
    setFormOpen(false);
    setEditingStation(null);
    setPickMode(false);
    setPickedCoords(null);
  };

  const handleFormSubmit = async (normalized) => {
    if (editingStation) {
      await updateStation(editingStation.id, normalized);
    } else {
      await createStation(normalized);
    }
  };

  const handleLayerChange = (layerId) => {
    setActiveLayer(layerId);
    eventBus.publish(EVENTS.MAP_LAYER_CHANGED, layerId);
  };

  return (
    <div className="app-shell">
      <AppHeader
        stationsCount={stations.length}
        averagePrice={averagePrice}
        eventsCount={activity.events.length}
        activeLayer={activeLayer}
        onLayerChange={handleLayerChange}
        onOpenCreate={handleOpenCreate}
        onToggleEvents={() => {
          setShowEvents((prev) => !prev);
          setFormOpen(false);
          setPickMode(false);
        }}
        showEvents={showEvents}
      />

      <main className="workspace">
        <section className="sidebar" aria-label="Каталог станций">
          <StationFilterBar filters={filters} onChange={setFilters} />
          <StationList
            stations={stations}
            loading={loading}
            error={error}
            selectedStationId={selectedStationId}
            onSelect={selectStation}
            onEdit={(st) => eventBus.publish(EVENTS.STATION_EDIT_REQUESTED, st)}
            onDelete={(st) => setDeleteTarget(st)}
          />
        </section>

        <section className="map-stage" aria-label="Интерактивная карта Google Maps">
          <GoogleMapView
            stations={stations}
            selectedStationId={selectedStationId}
            activeLayer={activeLayer}
            pickMode={pickMode}
            pickedCoords={pickedCoords}
          />

          <StationFormModal
            isOpen={formOpen}
            editingStation={editingStation}
            pickMode={pickMode}
            onTogglePickMode={() => setPickMode((prev) => !prev)}
            onSubmit={handleFormSubmit}
            onClose={handleCloseForm}
          />

          <EventLogPanel
            activity={activity}
            isOpen={showEvents}
            onClose={() => setShowEvents(false)}
          />
        </section>
      </main>

      <ConfirmDeleteModal
        station={deleteTarget}
        onConfirm={async (st) => {
          await deleteStation(st);
          setDeleteTarget(null);
        }}
        onCancel={() => setDeleteTarget(null)}
      />

      <ToastContainer toasts={toasts} onDismiss={dismiss} />
    </div>
  );
}
