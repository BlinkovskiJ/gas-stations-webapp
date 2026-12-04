import { describe, it, expect, vi } from 'vitest';
import { ApiError, HttpClient } from '../HttpClient';

describe('HttpClient', () => {
  it('builds query strings and parses JSON response', async () => {
    const fetchMock = vi.fn().mockResolvedValue({
      ok: true,
      status: 200,
      text: async () => JSON.stringify({ items: [{ id: 1 }] }),
    });
    const client = new HttpClient({ baseUrl: '/api', fetchImpl: fetchMock });

    const data = await client.get('/stations', { q: 'Восток', fuel_type: '' });

    expect(fetchMock).toHaveBeenCalledWith('/api/stations?q=%D0%92%D0%BE%D1%81%D1%82%D0%BE%D0%BA', {
      method: 'GET',
      headers: { Accept: 'application/json' },
    });
    expect(data.items).toHaveLength(1);
  });

  it('throws ApiError with field errors on 422 response', async () => {
    const fetchMock = vi.fn().mockResolvedValue({
      ok: false,
      status: 422,
      text: async () => JSON.stringify({ error: 'Ошибка валидации', fields: { price: 'Некорректная цена' } }),
    });
    const client = new HttpClient({ baseUrl: '/api', fetchImpl: fetchMock });

    await expect(client.post('/stations', { price: -1 })).rejects.toMatchObject({
      name: 'ApiError',
      status: 422,
      fields: { price: 'Некорректная цена' },
    });
    expect(ApiError).toBeDefined();
  });
});
