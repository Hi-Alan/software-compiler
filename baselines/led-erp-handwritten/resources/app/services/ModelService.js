import BaseService from './BaseService';
import { getResponseError } from '../helpers/api';
import { useAlertStore } from '../stores/alert';

/**
 * Track A model service (realsee ModelService.ts port, M1-trimmed).
 * Subclasses set `url = '/api/partners'` and inherit CRUD + the list call;
 * store/update convert nested payloads to FormData, alert on outcome.
 * M1 drops exportFile (M3) and element-loading helpers (global store UI).
 */
export default class ModelService extends BaseService {
    url = '';

    constructor(baseURL = '/api') {
        super(baseURL);
    }

    find(object_id) {
        return this.get(this.url + `/${object_id}`).catch((error) => {
            useAlertStore().error(getResponseError(error));
        });
    }

    store(payload) {
        const data = this.transformPayloadForSubmission(payload);
        return this.post(this.url, data, {
            headers: { 'Content-Type': 'multipart/form-data' },
        });
    }

    update(object_id, payload) {
        const data = this.transformPayloadForSubmission(payload);
        return this.patch(this.url + `/${object_id}`, data, {
            headers: { 'Content-Type': 'multipart/form-data' },
        });
    }

    delete(object_id) {
        return super.delete(this.url + `/${object_id}`);
    }

    /**
     * List call: POST + @-prefixed body (see prepareParam in helpers/api).
     */
    index(data = {}, params = {}) {
        const query = new URLSearchParams(params).toString();
        const path = query ? this.url + '?' + query : this.url;
        return this.getWithBody(path, data);
    }

    /**
     * Lifecycle transition（单据类使用）：POST /api/{url}/{id}/transitions/{action}
     * transition 走普通 JSON body（无 FormData），响应即更新后的记录。
     */
    transition(object_id, action) {
        return this.post(this.url + `/${object_id}/transitions/${action}`);
    }

    handleRequest(fn, data = {}) {
        const alertStore = useAlertStore();
        return fn.call(this, data)
            .then((response) => {
                alertStore.success(response?.data?.message);
                return response;
            })
            .catch((error) => {
                alertStore.error(getResponseError(error));
                throw error;
            });
    }

    handleStore(payload) {
        return this.handleRequest(this.store, payload);
    }

    handleUpdate(object_id, payload) {
        return this.handleRequest((data) => this.update(object_id, data), payload);
    }

    /**
     * Recursively convert a nested object into FormData (realsee protocol:
     * arrays use [] keys, nested objects use parent[child] keys).
     */
    transformPayloadForSubmission(model, form = null, namespace = '') {
        const formData = form || new FormData();
        for (const propertyName in model) {
            if (!Object.prototype.hasOwnProperty.call(model, propertyName)) {
                continue;
            }
            const formKey = namespace
                ? `${namespace}[${propertyName}]`
                : propertyName;
            const value = model[propertyName];

            if (value === undefined) {
                formData.append(formKey, '');
                continue;
            }
            if (value instanceof Date) {
                formData.append(formKey, value.toISOString());
            } else if (value instanceof Array) {
                if (value.length === 0) {
                    formData.append(`${formKey}[]`, '');
                } else {
                    value.forEach((element) => {
                        const tempFormKey = `${formKey}[]`;
                        if (element instanceof File) {
                            formData.append(tempFormKey, element);
                        } else if (element instanceof Array) {
                            this.transformPayloadForSubmission(element, formData, tempFormKey);
                        } else if (typeof element === 'object' && element !== null) {
                            this.transformPayloadForSubmission(element, formData, tempFormKey);
                        } else {
                            formData.append(tempFormKey, String(element));
                        }
                    });
                }
            } else if (typeof value === 'object' && value !== null) {
                if (value instanceof File) {
                    formData.append(formKey, value);
                } else {
                    this.transformPayloadForSubmission(value, formData, formKey);
                }
            } else {
                formData.append(formKey, String(value));
            }
        }
        return formData;
    }
}
