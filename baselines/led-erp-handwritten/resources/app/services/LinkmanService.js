import ModelService from './ModelService';

/**
 * Track A LinkmanService service (realsee practice: 3-line concrete subclass).
 * Inherits index/find/store/update/delete + transition from ModelService.
 */
export default class LinkmanService extends ModelService {
    url = '/api/linkmen';
}
