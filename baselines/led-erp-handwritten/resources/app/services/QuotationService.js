import ModelService from './ModelService';

/**
 * Track A QuotationService service (realsee practice: 3-line concrete subclass).
 * Inherits index/find/store/update/delete + transition from ModelService.
 */
export default class QuotationService extends ModelService {
    url = '/api/quotations';
}
