import api from '../index';

export default {
  login(email, password) {
    return api.post('/users/login', { email, password });
  },
  register(form) {
    return api.post('/users', form);
  }
};