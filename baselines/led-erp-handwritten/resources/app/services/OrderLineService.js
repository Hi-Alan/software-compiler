import ModelService from './ModelService';

/**
 * Track A OrderLineService service (realsee practice: 3-line concrete subclass).
 * Inherits index/find/store/update/delete + transition from ModelService.
 */
export default class OrderLineService extends ModelService {
    url = '/api/order-lines';
}
