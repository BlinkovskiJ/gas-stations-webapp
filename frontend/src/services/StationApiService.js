/**
 * Application service encapsulating gas station REST API interactions (DIP via injected HttpClient).
 */
export class StationApiService {
  constructor(httpClient) {
    if (!httpClient) {
      throw new Error('StationApiService requires an httpClient dependency');
    }
    this.http = httpClient;
  }

  async getStations(filters = {}) {
    const data = await this.http.get('/stations', {
      q: filters.query,
      fuel_type: filters.fuelType,
      max_price: filters.maxPrice,
    });
    return Array.isArray(data?.items) ? data.items : [];
  }

  getStation(id) {
    return this.http.get(`/stations/${id}`);
  }

  createStation(payload) {
    return this.http.post('/stations', payload);
  }

  updateStation(id, payload) {
    return this.http.put(`/stations/${id}`, payload);
  }

  deleteStation(id) {
    return this.http.delete(`/stations/${id}`);
  }

  async getActivity(limit = 20) {
    const data = await this.http.get('/events', { limit });
    return {
      events: Array.isArray(data?.events) ? data.events : [],
      metrics: data?.metrics || {
        created_count: 0,
        updated_count: 0,
        deleted_count: 0,
        total_events: 0,
      },
    };
  }

  getHealth() {
    return this.http.get('/health');
  }
}
