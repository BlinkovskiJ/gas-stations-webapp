import React from 'react';
import { StationCard } from './StationCard';

export function StationList({
  stations,
  loading,
  error,
  selectedStationId,
  onSelect,
  onEdit,
  onDelete,
}) {
  if (loading) {
    return <div className="list-state">Загрузка списка газозаправочных станций...</div>;
  }
  if (error) {
    return <div className="list-state list-state--error">{error}</div>;
  }
  if (stations.length === 0) {
    return (
      <div className="list-state">
        Станции по заданным фильтрам не найдены. Измените критерии поиска или добавьте новую точку.
      </div>
    );
  }

  return (
    <div className="station-list">
      {stations.map((station) => (
        <StationCard
          key={station.id}
          station={station}
          isSelected={station.id === selectedStationId}
          onSelect={onSelect}
          onEdit={onEdit}
          onDelete={onDelete}
        />
      ))}
    </div>
  );
}
