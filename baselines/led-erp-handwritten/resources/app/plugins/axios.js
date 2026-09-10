import axios from 'axios';

/**
 * Track A axios instance (realsee BaseService practice, M1-trimmed).
 * Same-origin cookie auth: CSRF cookie is read by Laravel automatically for
 * same-origin POSTs when withCredentials is on; 401/419 responses trigger a
 * logout redirect to the login page (C16 unified interception).
 */
const instance = axios.create({
    baseURL: '/',
    withCredentials: true,
});

instance.interceptors.response.use(
    (response) => response,
    (error) => {
        const status = error.response?.status;
        const user = window.localStorage.getItem('currentUser');
        if ((status === 401 || status === 419) && user) {
            window.localStorage.removeItem('currentUser');
            window.location.href = '/login';
        }
        return Promise.reject(error);
    }
);

export default instance;
