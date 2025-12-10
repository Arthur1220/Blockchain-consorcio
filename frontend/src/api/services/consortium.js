import api from '../index';

export default {
  create(payload) {
    // payload: { user_id, title, description, value }
    return api.post('/consortium', payload);
  },
  
  // Fluxo de Transferência
  initiateTransfer(consortiumId, buyerId) {
    return api.post(`/consortium/${consortiumId}/start-transfer`, { buyer_id: buyerId });
  },
  
  confirmPayment(consortiumId) {
    return api.post(`/consortium/${consortiumId}/confirm-payment`);
  },
  
  finalizeTransfer(consortiumId) {
    // O backend pega o owner_id pelo header, mas podemos mandar no body se a rota pedir
    return api.post(`/consortium/${consortiumId}/finalize`);
  },
  
  cancelTransfer(consortiumId) {
    return api.post(`/consortium/${consortiumId}/cancel`);
  }
};