import React, { useEffect, useRef } from 'react';
import L from 'leaflet';
import 'leaflet/dist/leaflet.css';
import { useDependencies } from '../../core/di/AppProvider';
import { EVENTS } from '../../core/events/eventTypes';
import { useEventSubscription } from '../../hooks/useEventSubscription';
import { buildStationPopupNode } from './popupBuilder';

export function GoogleMapView({
  stations,
  selectedStationId,
  activeLayer,
  pickMode,
  pickedCoords,
}) {
  const { eventBus, mapConfig } = useDependencies();
  const containerRef = useRef(null);
  const mapRef = useRef(null);
  const tileLayerRef = useRef(null);
  const markersRef = useRef(new Map());
  const draftMarkerRef = useRef(null);
  const pickModeRef = useRef(pickMode);
  const selectedStationIdRef = useRef(selectedStationId);
  pickModeRef.current = pickMode;
  selectedStationIdRef.current = selectedStationId;

  useEffect(() => {
    if (!containerRef.current || mapRef.current) return;

    const map = L.map(containerRef.current, {
      center: mapConfig.defaultCenter,
      zoom: mapConfig.defaultZoom,
      zoomControl: true,
    });

    const layerConf = mapConfig.getLayerConfig(activeLayer);
    const tileLayer = L.tileLayer(layerConf.url, {
      subdomains: layerConf.subdomains,
      attribution: layerConf.attribution,
      maxZoom: 20,
    }).addTo(map);

    map.on('click', (e) => {
      if (!pickModeRef.current) return;
      eventBus.publish(EVENTS.MAP_COORDS_PICKED, {
        latitude: Number(e.latlng.lat.toFixed(6)),
        longitude: Number(e.latlng.lng.toFixed(6)),
      });
    });

    mapRef.current = map;
    tileLayerRef.current = tileLayer;

    return () => {
      map.remove();
      mapRef.current = null;
      tileLayerRef.current = null;
      markersRef.current.clear();
      draftMarkerRef.current = null;
    };
  }, [eventBus, mapConfig]);

  useEffect(() => {
    const map = mapRef.current;
    if (!map) return;

    if (tileLayerRef.current) {
      map.removeLayer(tileLayerRef.current);
    }
    const layerConf = mapConfig.getLayerConfig(activeLayer);
    tileLayerRef.current = L.tileLayer(layerConf.url, {
      subdomains: layerConf.subdomains,
      attribution: layerConf.attribution,
      maxZoom: 20,
    }).addTo(map);
  }, [activeLayer, mapConfig]);

  useEffect(() => {
    const map = mapRef.current;
    if (!map) return;

    for (const marker of markersRef.current.values()) {
      map.removeLayer(marker);
    }
    markersRef.current.clear();

    for (const station of stations) {
      const isSelected = station.id === selectedStationIdRef.current;
      const isMethane = String(station.fuel_type || '').toLowerCase().includes('метан');

      const icon = L.divIcon({
        className: 'gas-marker-wrapper',
        html: `<div class="gas-marker ${isMethane ? 'gas-marker--methane' : 'gas-marker--propane'} ${isSelected ? 'gas-marker--selected' : ''}">
          <span class="gas-marker__price">${Number(station.price).toFixed(2)} ₽</span>
        </div>`,
        iconSize: [72, 32],
        iconAnchor: [36, 16],
        popupAnchor: [0, -18],
      });

      const marker = L.marker([station.latitude, station.longitude], { icon }).addTo(map);
      const popupNode = buildStationPopupNode(station, { eventBus, mapConfig });
      marker.bindPopup(popupNode, { maxWidth: 320, minWidth: 260, className: 'gas-leaflet-popup' });

      marker.on('click', () => {
        eventBus.publish(EVENTS.STATION_SELECTED, station);
      });

      markersRef.current.set(station.id, marker);
      if (isSelected) {
        marker.openPopup();
      }
    }
  }, [stations, eventBus, mapConfig]);

  useEffect(() => {
    for (const [stationId, marker] of markersRef.current.entries()) {
      const el = marker.getElement()?.querySelector('.gas-marker');
      if (el) {
        el.classList.toggle('gas-marker--selected', stationId === selectedStationId);
      }
    }
  }, [selectedStationId]);

  useEffect(() => {
    const map = mapRef.current;
    if (!map) return;

    if (draftMarkerRef.current) {
      map.removeLayer(draftMarkerRef.current);
      draftMarkerRef.current = null;
    }

    if (pickMode && pickedCoords) {
      const draftIcon = L.divIcon({
        className: 'gas-marker-wrapper',
        html: '<div class="gas-marker gas-marker--draft"><span class="gas-marker__price">Новая точка</span></div>',
        iconSize: [96, 32],
        iconAnchor: [48, 16],
      });
      draftMarkerRef.current = L.marker([pickedCoords.latitude, pickedCoords.longitude], {
        icon: draftIcon,
      }).addTo(map);
    }
  }, [pickMode, pickedCoords]);

  useEventSubscription(EVENTS.STATION_SELECTED, (station) => {
    const map = mapRef.current;
    if (!map || !station) return;

    map.stop();
    map.setView([station.latitude, station.longitude], Math.max(map.getZoom(), 14), {
      animate: false,
    });
    const marker = markersRef.current.get(station.id);
    if (marker && !marker.isPopupOpen()) {
      marker.openPopup();
    }
  });

  return (
    <div className={`map-viewport ${pickMode ? 'map-viewport--picking' : ''}`}>
      <div ref={containerRef} className="map-canvas" />

      {pickMode && (
        <div className="map-banner map-banner--picking" role="status">
          Режим выбора координат: нажмите на любую точку Google Карты, чтобы задать расположение станции
        </div>
      )}

      <div className="map-legend" aria-label="Условные обозначения карты">
        <div className="map-legend__item">
          <span className="map-legend__dot map-legend__dot--propane" />
          <span>Пропан-бутан (СУГ)</span>
        </div>
        <div className="map-legend__item">
          <span className="map-legend__dot map-legend__dot--methane" />
          <span>Метан (КПГ)</span>
        </div>
      </div>
    </div>
  );
}
