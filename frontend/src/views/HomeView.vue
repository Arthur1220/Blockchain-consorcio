<template>
  <div class="landing-bg">
    <div class="container landing-container">
      
      <section class="hero-section">
        <div class="brand">
          <span class="brand-icon">⛓️</span>
          <span class="brand-name">Consórcio Blockchain</span>
        </div>
        
        <h1 class="hero-title">O futuro da gestão de ativos reais.</h1>
        <p class="hero-desc">
          Plataforma híbrida que une a velocidade do Banco de Dados com a segurança imutável da Blockchain Ethereum.
        </p>

        <div class="steps">
          <div class="step">
            <div class="step-number">1</div>
            <div>
              <h3>Crie sua Identidade</h3>
              <p>Geramos uma carteira virtual criptografada para você.</p>
            </div>
          </div>
          <div class="step">
            <div class="step-number">2</div>
            <div>
              <h3>Negocie com Segurança</h3>
              <p>Inicie vendas e confirme pagamentos em tempo real.</p>
            </div>
          </div>
          <div class="step">
            <div class="step-number">3</div>
            <div>
              <h3>Auditoria Transparente</h3>
              <p>Cada transferência é gravada para sempre na Blockchain.</p>
            </div>
          </div>
        </div>
      </section>

      <section class="auth-section">
        <BaseCard class="auth-card">
          <div class="toggle-container">
            <button @click="mode = 'login'" :class="['toggle-btn', mode === 'login' ? 'active' : '']">
              Acessar
            </button>
            <button @click="mode = 'register'" :class="['toggle-btn', mode === 'register' ? 'active' : '']">
              Criar Conta
            </button>
          </div>

          <form @submit.prevent="handleSubmit">
            <BaseInput 
              v-if="mode === 'register'"
              v-model="form.name"
              label="Nome Completo" 
              placeholder="Ex: Ana Souza" 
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
              placeholder="••••••" 
            />

            <BaseButton 
              type="submit" 
              class="w-full mt-6" 
              :is-loading="isLoading"
            >
              {{ mode === 'login' ? 'Entrar no Sistema' : 'Gerar Carteira' }}
            </BaseButton>

            <div v-if="error" class="error-msg fade-in">
              {{ error }}
            </div>
          </form>
        </BaseCard>
      </section>

    </div>
  </div>
</template>

<script setup>
import { ref, reactive } from 'vue';
import { useRouter } from 'vue-router';
import authService from '../api/services/auth'; // <--- Service
import BaseCard from '../components/ui/BaseCard.vue';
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
      response = await authService.register(form);
    } else {
      response = await authService.login(form.email, form.password);
    }

    const user = response.data;
    
    // Salvar sessão
    localStorage.setItem('user_id', user.id);
    localStorage.setItem('user_name', user.name);
    
    router.push('/dashboard');

  } catch (err) {
    console.error(err);
    if (err.response && err.response.data && err.response.data.error) {
      const msg = err.response.data.error;
      if (msg.includes("'Password' failed on the 'min' tag")) error.value = "Senha mínima de 6 caracteres.";
      else if (msg.includes("duplicate key")) error.value = "E-mail já cadastrado.";
      else if (msg.includes("record not found") || msg.includes("senha incorreta")) error.value = "E-mail ou senha inválidos.";
      else error.value = msg;
    } else {
      error.value = 'Servidor indisponível.';
    }
  } finally {
    isLoading.value = false;
  }
}
</script>

<style scoped>
.landing-bg {
  min-height: 100vh;
  background: linear-gradient(135deg, #1e293b 0%, #0f172a 100%); /* Fundo escuro profissional */
  display: flex;
  align-items: center;
}

.landing-container {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 4rem;
  align-items: center;
  padding: 2rem;
}

/* Responsividade: Mobile vira coluna única */
@media (max-width: 768px) {
  .landing-container { grid-template-columns: 1fr; gap: 2rem; }
  .hero-section { text-align: center; }
  .steps { align-items: center; }
}

/* Lado Esquerdo */
.brand { display: flex; align-items: center; gap: 0.5rem; margin-bottom: 2rem; }
.brand-icon { font-size: 2rem; }
.brand-name { color: white; font-weight: 700; font-size: 1.25rem; letter-spacing: -0.02em; }

.hero-title {
  font-size: 3rem;
  line-height: 1.1;
  font-weight: 800;
  color: white;
  margin-bottom: 1.5rem;
}

.hero-desc {
  font-size: 1.125rem;
  color: #94a3b8; /* Slate 400 */
  line-height: 1.6;
  margin-bottom: 3rem;
  max-width: 500px;
}

.steps { display: flex; flex-direction: column; gap: 2rem; }
.step { display: flex; gap: 1rem; }
.step-number {
  width: 2rem; height: 2rem;
  background-color: rgba(255,255,255,0.1);
  color: white;
  border-radius: 50%;
  display: flex; align-items: center; justify-content: center;
  font-weight: bold;
  flex-shrink: 0;
}
.step h3 { color: white; font-weight: 600; margin-bottom: 0.25rem; }
.step p { color: #64748b; font-size: 0.9rem; }

/* Lado Direito (Card) */
.auth-section { display: flex; justify-content: center; }
.auth-card { width: 100%; max-width: 400px; background-color: white; }

.toggle-container {
  display: flex;
  background-color: #f1f5f9;
  padding: 4px;
  border-radius: var(--radius-md);
  margin-bottom: 2rem;
}

.toggle-btn {
  flex: 1;
  padding: 10px;
  font-size: 0.9rem;
  font-weight: 600;
  color: var(--color-secondary);
  border-radius: 6px;
  transition: all 0.2s;
}

.toggle-btn.active {
  background-color: var(--color-surface);
  color: var(--color-primary);
  box-shadow: var(--shadow-sm);
}

.fade-in { animation: fadeIn 0.3s ease-in; }
@keyframes fadeIn { from { opacity: 0; transform: translateY(-5px); } to { opacity: 1; transform: translateY(0); } }
</style>