import axios from 'axios';

const api = axios.create({
  baseURL: 'http://localhost:8080/api/v1', // URL do seu Go
  headers: {
    'Content-Type': 'application/json',
  },
});

// Interceptor: Injeta o ID do usuário em TODA requisição se ele estiver logado
api.interceptors.request.use((config) => {
  const userId = localStorage.getItem('user_id');
  if (userId) {
    config.headers['X-User-ID'] = userId; // Vital para as rotas de transferência
  }
  return config;
});

export default api;