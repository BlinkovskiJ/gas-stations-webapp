import { EventBus } from '../events/EventBus';
import { HttpClient } from '../http/HttpClient';
import { StationApiService } from '../../services/StationApiService';
import { MapConfigService } from '../../services/MapConfigService';

/**
 * Dependency Injection container assembling application services with optional test overrides.
 */
export function createAppContainer(overrides = {}) {
  const eventBus = overrides.eventBus || new EventBus();
  const httpClient = overrides.httpClient || new HttpClient({ baseUrl: '/api' });
  const stationService = overrides.stationService || new StationApiService(httpClient);
  const mapConfig = overrides.mapConfig || new MapConfigService();

  return Object.freeze({
    eventBus,
    httpClient,
    stationService,
    mapConfig,
  });
}
