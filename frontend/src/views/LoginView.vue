<template>
  <div class="center-screen">
    <div class="card" style="width: 100%; max-width: 400px;">
      
      <div class="text-center mb-4">
        <h1 class="title-lg">Consórcio Blockchain</h1>
        <p class="text-muted">Acesse sua carteira digital</p>
      </div>

      <div class="toggle-container">
        <button 
          @click="mode = 'login'"
          :class="['toggle-btn', mode === 'login' ? 'active' : '']"
        >
          Entrar
        </button>
        <button 
          @click="mode = 'register'"
          :class="['toggle-btn', mode === 'register' ? 'active' : '']"
        >
          Criar Conta
        </button>
      </div>

      <form @submit.prevent="handleSubmit">
        
        <BaseInput 
          v-if="mode === 'register'"
          v-model="form.name"
          label="Nome Completo" 
          placeholder="Ex: João Silva" 
        />

        <BaseInput 
          v-model="form.email"
          label="E-mail" 
          type="email" 
          placeholder="seu@email.com" 
        />

        <BaseInput 
          v-model="form.password"
          label="Senha" 
          type="password" 
          placeholder="••••••••" 
        />

        <BaseButton 
          type="submit" 
          class="w-full mt-4" 
          :is-loading="isLoading"
        >
          {{ mode === 'login' ? 'Acessar Painel' : 'Registrar Identidade' }}
        </BaseButton>

        <p v-if="error" class="error-msg">{{ error }}</p>
      </form>
    </div>
  </div>
</template>

<script setup>
import { ref, reactive } from 'vue';
import { useRouter } from 'vue-router';
import api from '../api';
import BaseInput from '../components/ui/BaseInput.vue';
import BaseButton from '../components/ui/BaseButton.vue';

const router = useRouter();
const mode = ref('login');
const isLoading = ref(false);
const error = ref('');
const form = reactive({ name: '', email: '', password: '' });

async function handleSubmit() {
  isLoading.value = true;
  error.value = '';
  try {
    let response;
    if (mode.value === 'register') {
      response = await api.post('/users', form);
    } else {
      response = await api.post('/users/login', { email: form.email, password: form.password });
    }
    const user = response.data;
    localStorage.setItem('user_id', user.id);
    localStorage.setItem('user_name', user.name);
    router.push('/dashboard');
  } catch (err) {
    error.value = err.response?.data?.error || 'Erro de conexão.';
  } finally {
    isLoading.value = false;
  }
}
</script>

<style scoped>
.toggle-container {
  display: flex;
  background-color: #f1f5f9;
  padding: 4px;
  border-radius: 8px;
  margin-bottom: 1.5rem;
}
.toggle-btn {
  flex: 1;
  padding: 8px;
  font-size: 0.875rem;
  font-weight: 500;
  color: var(--color-secondary);
  border-radius: 6px;
  transition: all 0.2s;
}
.toggle-btn.active {
  background-color: white;
  color: var(--color-primary);
  box-shadow: 0 1px 2px rgba(0,0,0,0.1);
}
</style>