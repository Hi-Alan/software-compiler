import ModelService from './ModelService';

/**
 * Track A ProductCategoryService service (realsee practice: 3-line concrete subclass).
 * Inherits index/find/store/update/delete + transition from ModelService.
 */
export default class ProductCategoryService extends ModelService {
    url = '/api/product-categories';
}
