export const GOOGLE_MAP_LAYERS = Object.freeze({
  roadmap: {
    id: 'roadmap',
    label: 'Схема',
    url: 'https://mt{s}.google.com/vt/lyrs=m&hl=ru&x={x}&y={y}&z={z}',
    subdomains: ['0', '1', '2', '3'],
    attribution: 'Картографические данные © Google Maps',
  },
  hybrid: {
    id: 'hybrid',
    label: 'Гибрид',
    url: 'https://mt{s}.google.com/vt/lyrs=y&hl=ru&x={x}&y={y}&z={z}',
    subdomains: ['0', '1', '2', '3'],
    attribution: 'Картографические данные © Google Maps',
  },
  satellite: {
    id: 'satellite',
    label: 'Спутник',
    url: 'https://mt{s}.google.com/vt/lyrs=s&hl=ru&x={x}&y={y}&z={z}',
    subdomains: ['0', '1', '2', '3'],
    attribution: 'Картографические данные © Google Maps',
  },
});

export class MapConfigService {
  constructor({
    defaultCenter = [48.4802, 135.0719],
    defaultZoom = 12,
    defaultLayer = 'roadmap',
  } = {}) {
    this.defaultCenter = defaultCenter;
    this.defaultZoom = defaultZoom;
    this.defaultLayer = defaultLayer;
  }

  getLayerConfig(layerId) {
    return GOOGLE_MAP_LAYERS[layerId] || GOOGLE_MAP_LAYERS[this.defaultLayer];
  }

  listLayers() {
    return Object.values(GOOGLE_MAP_LAYERS);
  }

  buildExternalGoogleMapsUrl(latitude, longitude) {
    return `https://www.google.com/maps?q=${Number(latitude).toFixed(6)},${Number(longitude).toFixed(6)}`;
  }
}
