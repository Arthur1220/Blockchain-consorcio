<template>
  <div class="dashboard-bg">
    <div class="container">
      
      <header class="header-grid">
        <div class="header-title">
          <h1 class="title-lg text-inverse">Extrato Blockchain</h1>
          <p class="text-muted-inverse">Auditoria de gás e custos</p>
        </div>
        
        <div class="quote-box">
          <span class="label-xs">Cotação ETH Hoje</span>
          <div class="value-lg" v-if="ethRate">
            R$ {{ ethRate.toLocaleString('pt-BR') }}
          </div>
          <div v-else class="spinner-dark"></div>
        </div>

        <div class="header-actions">
          <BaseButton variant="secondary" @click="$router.push('/dashboard')">
            Voltar
          </BaseButton>
        </div>
      </header>

      <div class="card table-card">
        
        <div v-if="loading" class="state-container">
          <div class="spinner-dark mb-2"></div>
          <p>Carregando dados da rede...</p>
        </div>
        
        <div v-else-if="transactions.length === 0" class="state-container">
          <span class="icon-placeholder">📄</span>
          <p>Nenhuma transação registrada na blockchain ainda.</p>
          <small>Realize uma operação de venda para gerar histórico.</small>
        </div>
        
        <table v-else class="extract-table">
          <thead>
            <tr>
              <th>Data</th>
              <th>Operação</th>
              <th>Hash (Recibo)</th>
              <th class="text-right">Gás (ETH)</th>
              <th class="text-right">Custo (R$)</th> 
            </tr>
          </thead>
          <tbody>
            <tr v-for="tx in transactions" :key="tx.id">
              <td class="text-sm text-slate-600">{{ formatDate(tx.created_at) }}</td>
              <td>
                <span :class="['badge', tx.operation_type === 'REGISTRO' ? 'badge-blue' : 'badge-purple']">
                  {{ tx.operation_type }}
                </span>
              </td>
              <td>
                <a :href="`https://etherscan.io/tx/${tx.tx_hash}`" target="_blank" class="hash-link" title="Ver no Explorer">
                  {{ tx.tx_hash.slice(0, 12) }}...{{ tx.tx_hash.slice(-4) }} ↗
                </a>
              </td>
              
              <td class="text-right font-mono text-xs text-slate-500">
                {{ tx.cost_in_eth.toFixed(6) }}
              </td>

              <td class="text-right font-bold text-slate-800">
                {{ calculateBrl(tx.cost_in_eth) }}
              </td>
            </tr>
          </tbody>
        </table>
      </div>

    </div>
  </div>
</template>

<script setup>
import { ref, onMounted } from 'vue';
import userService from '../api/services/user';
import BaseButton from '../components/ui/BaseButton.vue';
import { getEthToBrlRate, formatBRL } from '../utils/currency';

const transactions = ref([]);
const loading = ref(true);
const ethRate = ref(0);
const userId = localStorage.getItem('user_id');

onMounted(async () => {
  try {
    const [transRes, rate] = await Promise.all([
      userService.getTransactions(userId),
      getEthToBrlRate()
    ]);
    transactions.value = transRes.data;
    ethRate.value = rate;
  } catch (error) { console.error(error); } 
  finally { loading.value = false; }
});

function calculateBrl(ethValue) {
  if (!ethRate.value) return '...';
  const total = ethValue * ethRate.value;
  if (total < 0.01) return '< R$ 0,01';
  return formatBRL(total);
}

function formatDate(dateString) {
  return new Date(dateString).toLocaleDateString('pt-BR', {
    day: '2-digit', month: '2-digit', hour: '2-digit', minute: '2-digit'
  });
}
</script>

<style scoped>
/* Layout Principal */
.dashboard-bg { background-color: #0f172a; min-height: 100vh; padding-bottom: 2rem; color: white; }
.container { max-width: 1000px; margin: 0 auto; padding: 2rem 1rem; }

/* Grid do Header para alinhar corretamente */
.header-grid {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 2rem;
  gap: 1rem;
  flex-wrap: wrap;
}

.text-inverse { color: white; }
.text-muted-inverse { color: #94a3b8; font-size: 0.9rem; }

/* Quote Box (Cotação) - CORRIGIDO */
.quote-box {
  background: white; /* Fundo Branco */
  color: #1e293b;    /* Texto Escuro (Vital!) */
  padding: 0.75rem 1.5rem;
  border-radius: 12px;
  box-shadow: 0 4px 6px rgba(0,0,0,0.1);
  text-align: center;
  min-width: 160px;
}

.label-xs {
  display: block;
  font-size: 0.7rem;
  text-transform: uppercase;
  font-weight: 700;
  color: #64748b;
  margin-bottom: 0.25rem;
}

.value-lg {
  font-size: 1.1rem;
  font-weight: 800;
  color: #0f172a;
}

/* Card Principal - CORRIGIDO */
.card {
  background-color: white; /* Fundo Branco */
  color: #1e293b;          /* Texto Escuro (Vital!) */
  border-radius: 12px;
  box-shadow: 0 10px 15px -3px rgba(0, 0, 0, 0.1);
  overflow: hidden;
}

/* Estados (Empty / Loading) */
.state-container {
  padding: 4rem 2rem;
  text-align: center;
  color: #64748b;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
}

.icon-placeholder { font-size: 2rem; margin-bottom: 1rem; opacity: 0.5; }

/* Tabela */
.extract-table { width: 100%; border-collapse: collapse; }
.extract-table th { 
  background-color: #f8fafc;
  padding: 1rem; 
  text-align: left; 
  border-bottom: 1px solid #e2e8f0;
  font-size: 0.75rem; 
  text-transform: uppercase; 
  color: #64748b; 
  font-weight: 700; 
}
.extract-table td { padding: 1rem; border-bottom: 1px solid #f1f5f9; color: #334155; }
.extract-table tr:last-child td { border-bottom: none; }
.extract-table tr:hover { background-color: #f8fafc; }

.text-right { text-align: right; }
.font-mono { font-family: monospace; }

/* Links e Badges */
.hash-link { 
  color: #2563eb; text-decoration: none; font-family: monospace; font-size: 0.85rem; 
  background: #eff6ff; padding: 2px 6px; border-radius: 4px;
}
.hash-link:hover { background: #dbeafe; }

.badge { padding: 4px 10px; border-radius: 12px; font-size: 0.7rem; font-weight: bold; }
.badge-blue { background-color: #dbeafe; color: #1e40af; }
.badge-purple { background-color: #f3e8ff; color: #6b21a8; }

/* Spinner Escuro (para fundo branco) */
.spinner-dark {
  width: 20px; height: 20px;
  border: 3px solid #e2e8f0; border-top-color: #0f172a;
  border-radius: 50%; animation: spin 1s linear infinite;
  display: inline-block;
}
@keyframes spin { to { transform: rotate(360deg); } }
</style>