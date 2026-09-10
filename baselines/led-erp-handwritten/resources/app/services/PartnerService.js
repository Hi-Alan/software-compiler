import ModelService from './ModelService';

/**
 * Track A PartnerService service (realsee practice: 3-line concrete subclass).
 * Inherits index/find/store/update/delete + transition from ModelService.
 */
export default class PartnerService extends ModelService {
    url = '/api/partners';
}
