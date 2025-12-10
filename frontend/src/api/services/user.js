import api from '../index';

export default {
  getProfileById(id) {
    return api.get(`/users/${id}/profile`);
  },
  getAssets(userId) {
    return api.get(`/users/${userId}/consortiums`);
  },
  getOffers(userId) {
    return api.get(`/users/${userId}/offers`);
  },
  getTransactions(userId) {
    return api.get(`/users/${userId}/transactions`);
  }
};