import { describe, it, expect, vi } from 'vitest';
import { StationApiService } from '../StationApiService';

describe('StationApiService', () => {
  it('delegates CRUD calls to injected HttpClient', async () => {
    const mockHttp = {
      get: vi.fn().mockResolvedValue({ items: [{ id: 1, name: 'АГЗС-1' }] }),
      post: vi.fn().mockResolvedValue({ id: 2, name: 'АГЗС-2' }),
      put: vi.fn().mockResolvedValue({ id: 2, name: 'АГЗС-2 обновл.' }),
      delete: vi.fn().mockResolvedValue(null),
    };

    const service = new StationApiService(mockHttp);

    const list = await service.getStations({ query: 'АГЗС', fuelType: 'Метан (КПГ)', maxPrice: '30' });
    expect(list).toHaveLength(1);
    expect(mockHttp.get).toHaveBeenCalledWith('/stations', {
      q: 'АГЗС',
      fuel_type: 'Метан (КПГ)',
      max_price: '30',
    });

    const created = await service.createStation({ name: 'АГЗС-2' });
    expect(created.id).toBe(2);
    expect(mockHttp.post).toHaveBeenCalledWith('/stations', { name: 'АГЗС-2' });

    await service.updateStation(2, { name: 'АГЗС-2 обновл.' });
    expect(mockHttp.put).toHaveBeenCalledWith('/stations/2', { name: 'АГЗС-2 обновл.' });

    await service.deleteStation(2);
    expect(mockHttp.delete).toHaveBeenCalledWith('/stations/2');
  });
});
