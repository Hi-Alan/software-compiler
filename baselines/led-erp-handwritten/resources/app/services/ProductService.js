import ModelService from './ModelService';

/**
 * Track A ProductService service (realsee practice: 3-line concrete subclass).
 * Inherits index/find/store/update/delete + transition from ModelService.
 */
export default class ProductService extends ModelService {
    url = '/api/products';
}
