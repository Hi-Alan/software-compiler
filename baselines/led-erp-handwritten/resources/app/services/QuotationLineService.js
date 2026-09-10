import ModelService from './ModelService';

/**
 * Track A QuotationLineService service (realsee practice: 3-line concrete subclass).
 * Inherits index/find/store/update/delete + transition from ModelService.
 */
export default class QuotationLineService extends ModelService {
    url = '/api/quotation-lines';
}
