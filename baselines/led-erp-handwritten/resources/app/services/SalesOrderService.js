import ModelService from './ModelService';

/**
 * Track A SalesOrderService service (realsee practice: 3-line concrete subclass).
 * Inherits index/find/store/update/delete + transition from ModelService.
 */
export default class SalesOrderService extends ModelService {
    url = '/api/sales-orders';
}
