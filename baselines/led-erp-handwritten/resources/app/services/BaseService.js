import axios from '../plugins/axios';

/**
 * Track A base service (realsee BaseService.ts port, M1-trimmed).
 *
 * Realsee protocol: every write/read goes through POST with `_method`
 * overrides (GET/PUT/PATCH/DELETE), FormData for payloads; 401/419 handled
 * by the shared axios instance interceptor. M1 drops media helpers (deferred
 * to M2 with medialibrary).
 */
export default class BaseService {
    api;
    url;

    constructor(baseURL = '/') {
        this.setupAPI(baseURL);
    }

    setupAPI(baseURL) {
        this.api = axios.create({
            baseURL,
            withCredentials: true,
        });
    }

    get(url, config = {}) {
        return this.api.get(url, config);
    }

    post(url, data, config = {}) {
        if (data instanceof FormData) {
            config = this.setHeaders(config);
        }
        return this.api.post(url, data, config);
    }

    put(url, data, config = {}) {
        data = this.withMethod(data, 'PUT');
        if (data instanceof FormData) {
            config = this.setHeaders(config);
        }
        return this.api.post(url, data, config);
    }

    patch(url, data, config = {}) {
        data = this.withMethod(data, 'PATCH');
        if (data instanceof FormData) {
            config = this.setHeaders(config);
        }
        return this.api.post(url, data, config);
    }

    delete(url, config = {}) {
        return this.api.delete(url, config);
    }

    /**
     * List protocol: POST + `@`-prefixed body, overridden to GET server-side
     * (realsee ModelList pipeline contract).
     */
    getWithBody(url, data, config = {}) {
        data = this.withMethod(data, 'GET');
        if (data instanceof FormData) {
            config = this.setHeaders(config);
        }
        return this.api.post(url, data, config);
    }

    withMethod(data, method) {
        if (data instanceof FormData) {
            data.append('_method', method);
            return data;
        }
        data._method = method;
        return data;
    }

    setHeaders(config) {
        if (!config?.headers) {
            config.headers = {};
        }
        config.headers['Content-Type'] = 'multipart/form-data';
        return config;
    }
}
