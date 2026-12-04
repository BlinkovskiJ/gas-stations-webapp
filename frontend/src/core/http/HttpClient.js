export class ApiError extends Error {
  constructor(message, status, fields = null) {
    super(message);
    this.name = 'ApiError';
    this.status = status;
    this.fields = fields;
  }
}

/**
 * Reusable HTTP client wrapping Fetch API with consistent JSON handling and error normalization.
 */
export class HttpClient {
  constructor({ baseUrl = '/api', fetchImpl = globalThis.fetch.bind(globalThis) } = {}) {
    this.baseUrl = baseUrl.replace(/\/+$/, '');
    this.fetchImpl = fetchImpl;
  }

  async request(path, { method = 'GET', body = null, query = null } = {}) {
    const url = this.buildUrl(path, query);
    const headers = { Accept: 'application/json' };
    const options = { method, headers };

    if (body !== null) {
      headers['Content-Type'] = 'application/json';
      options.body = JSON.stringify(body);
    }

    const response = await this.fetchImpl(url, options);
    if (response.status === 204) {
      return null;
    }

    const text = await response.text();
    let parsed = null;
    if (text) {
      try {
        parsed = JSON.parse(text);
      } catch {
        parsed = null;
      }
    }

    if (!response.ok) {
      const msg = parsed?.error || `Ошибка HTTP ${response.status}`;
      throw new ApiError(msg, response.status, parsed?.fields || null);
    }
    return parsed;
  }

  buildUrl(path, query) {
    const normalizedPath = path.startsWith('/') ? path : `/${path}`;
    const base = `${this.baseUrl}${normalizedPath}`;
    if (!query) return base;

    const params = new URLSearchParams();
    for (const [key, value] of Object.entries(query)) {
      if (value !== undefined && value !== null && String(value).trim() !== '') {
        params.set(key, String(value).trim());
      }
    }
    const qs = params.toString();
    return qs ? `${base}?${qs}` : base;
  }

  get(path, query) {
    return this.request(path, { method: 'GET', query });
  }

  post(path, body) {
    return this.request(path, { method: 'POST', body });
  }

  put(path, body) {
    return this.request(path, { method: 'PUT', body });
  }

  delete(path) {
    return this.request(path, { method: 'DELETE' });
  }
}
