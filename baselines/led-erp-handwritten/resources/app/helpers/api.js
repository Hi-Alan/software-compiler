import axios from '../plugins/axios';
import { useAlertStore } from '../stores/alert';

export function getResponseError(error) {
    const fallback = 'API Error, please try again.';

    if (typeof error !== 'object' || error === null) {
        return fallback;
    }

    const data = error.response?.data;
    if (data?.errors) {
        return data.errors;
    }
    if (data?.message) {
        return data.message;
    }
    if (error.message) {
        return error.message;
    }

    return fallback;
}

/**
 * Build the `@`-prefixed list body consumed by the ModelList pipeline
 * (POST /model + body, realsee Track A protocol):
 *   @pageNum / @keywords / @sort "col dir" / @filter [[col, op, val], ...]
 * Filters object shape: { key: { value, comparison } } — value may be a
 * scalar, an array, or an object carrying .id (select bound model).
 */
export function prepareParam(args) {
    const page = args.page ?? null;
    const search = args.search ?? null;
    const sort = args.sort ?? null;
    const filters = args.filters ?? null;
    const tenant_id = args.tenant_id?.id ?? null;

    const params = {
        '@pageNum': page,
        '@keywords': search,
        '@filter': [],
        '@debug': 0,
        '@tenant_id': tenant_id,
    };

    if (sort?.column && sort?.direction) {
        params['@sort'] = sort.column + ' ' + sort.direction;
    }

    if (filters) {
        for (const key in filters) {
            const item = filters[key];
            if (!item || (item.hasOwnProperty('value') && !item.value)) {
                continue;
            }
            const comparison = item.comparison ?? '=';
            const values = Array.isArray(item.value) ? item.value : [item.value];
            const cleanValues = values
                .map((v) => (typeof v === 'object' && v?.id !== undefined ? v.id : v))
                .filter((v) => v !== undefined && v !== null);

            if (cleanValues.length > 1) {
                params['@filter'].push([key, comparison, cleanValues]);
            } else if (cleanValues.length === 1) {
                params['@filter'].push([key, comparison, cleanValues[0]]);
            }
        }
    }

    return params;
}
