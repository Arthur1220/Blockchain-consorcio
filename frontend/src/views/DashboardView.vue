<template>
  <div class="app-background">
    <div class="container">
      
      <header class="header flex-between app-header">
        <div>
          <h1 class="title-lg text-inverse">Painel de Controle</h1>
          <p class="text-inverse-muted">Bem-vindo, {{ userName }}</p>
        </div>
        <div class="actions">
          <BaseButton variant="secondary" @click="$router.push('/extract')">📜 Extrato</BaseButton>
          <BaseButton variant="secondary" @click="copyMyID">Meu ID</BaseButton>
          <BaseButton @click="showCreateModal = true">+ Ativo</BaseButton> 
          <BaseButton variant="danger" @click="logout">Sair</BaseButton>
        </div>
      </header>

      <section v-if="offers.length > 0" class="mb-4">
        <h2 class="section-title text-inverse-muted">🔔 Propostas Recebidas</h2>
        <div class="assets-grid">
          <ConsortiumCard 
            v-for="item in offers" 
            :key="item.id" 
            :item="item" 
            is-offer
          >
            <template #actions>
              <BaseButton v-if="item.status === 'WAITING_PAYMENT'" class="btn-sm w-full" @click="confirmPayment(item.id)">
                Confirmar Pagamento Realizado
              </BaseButton>
              <span v-else-if="item.status === 'WAITING_CONFIRMATION'" class="text-xs font-bold text-blue-600 w-full text-center">
                Aguardando Vendedor...
              </span>
            </template>
          </ConsortiumCard>
        </div>
      </section>

      <hr v-if="offers.length > 0" class="divider-dark" />

      <section>
        <h2 class="section-title text-inverse-muted">💼 Meus Ativos</h2>
        
        <div v-if="loading" class="text-center mt-4 text-inverse-muted">
          <div class="spinner-lg mb-2"></div>
          <p>Sincronizando com Blockchain...</p>
        </div>
        
        <div v-else-if="consortiums.length === 0" class="empty-state">
          <p>Você ainda não possui ativos digitais.</p>
          <BaseButton class="mt-4" @click="showCreateModal = true">Criar meu primeiro Ativo</BaseButton>
        </div>
        
        <div v-else class="assets-grid">
          <ConsortiumCard v-for="item in consortiums" :key="item.id" :item="item">
            <template #actions>
              <BaseButton v-if="item.status === 'ACTIVE'" variant="secondary" class="btn-sm w-full" @click="openTransferModal(item)">
                Vender
              </BaseButton>
              
              <div v-if="['WAITING_PAYMENT', 'WAITING_CONFIRMATION'].includes(item.status)" class="grid grid-cols-2 gap-2 w-full">
                <BaseButton variant="danger" class="btn-sm" @click="cancelTransfer(item.id)">Cancelar</BaseButton>
                
                <BaseButton v-if="item.status === 'WAITING_CONFIRMATION'" class="btn-sm" @click="finalizeTransfer(item.id)">
                  Liberar
                </BaseButton>
                
                <BaseButton v-if="item.status === 'WAITING_PAYMENT'" variant="primary" class="btn-sm" disabled>
                  Aguardando...
                </BaseButton>
              </div>
            </template>
          </ConsortiumCard>
        </div>
      </section>

      <BaseModal :is-open="showCreateModal" title="Novo Consórcio" @close="showCreateModal = false">
        <form @submit.prevent="createConsortium">
          <BaseInput v-model="newItem.title" label="Título" placeholder="Ex: Carta de Crédito" />
          <BaseInput v-model="newItem.description" label="Descrição" placeholder="Detalhes do bem" />
          <BaseInput v-model="newItem.value" label="Valor (R$)" type="number" placeholder="0,00" />
          <div class="flex-row mt-6">
            <BaseButton type="submit" class="w-full" :is-loading="creating">Registrar na Blockchain</BaseButton>
          </div>
        </form>
      </BaseModal>

      <BaseModal :is-open="showTransferModal" title="Vender Ativo" @close="closeTransferModal">
        <div class="p-3 bg-slate-50 rounded-lg border border-slate-200 mb-4">
          <p class="text-xs text-muted uppercase font-bold">Item Selecionado</p>
          <p class="text-primary font-bold">{{ selectedItem?.title }}</p>
        </div>
        
        <div class="form-group">
          <label class="form-label">ID do Comprador</label>
          <div class="flex-row gap-2">
            <input v-model="buyerIdInput" class="form-input" placeholder="Cole o UUID do comprador aqui" @blur="fetchBuyerDetails" />
            <BaseButton variant="secondary" @click="fetchBuyerDetails" :is-loading="searchingUser">🔍</BaseButton>
          </div>
        </div>

        <div v-if="buyerDetails" class="user-preview fade-in">
          <div class="text-xs text-muted uppercase">Comprador Identificado:</div>
          <div class="font-bold text-lg text-green-800">{{ buyerDetails.name }}</div>
          <div class="text-sm text-muted">{{ buyerDetails.email }}</div>
        </div>
        <p v-else-if="buyerError" class="error-msg">{{ buyerError }}</p>

        <div class="flex-row mt-6">
          <BaseButton type="button" class="w-full" :disabled="!buyerDetails" @click="confirmStartTransfer">
            Confirmar Venda
          </BaseButton>
        </div>
      </BaseModal>

    </div>
  </div>
</template>

<script setup>
import { ref, onMounted, reactive } from 'vue';
import { useRouter } from 'vue-router';
import userService from '../api/services/user';
import consortiumService from '../api/services/consortium';
import BaseButton from '../components/ui/BaseButton.vue';
import BaseInput from '../components/ui/BaseInput.vue';
import BaseModal from '../components/ui/BaseModal.vue';
import ConsortiumCard from '../components/business/ConsortiumCard.vue';

const router = useRouter();
const consortiums = ref([]);
const offers = ref([]);
const loading = ref(true);
const userName = localStorage.getItem('user_name');
const userId = localStorage.getItem('user_id');

const showCreateModal = ref(false);
const showTransferModal = ref(false);
const creating = ref(false);
const newItem = reactive({ title: '', description: '', value: '' });

const selectedItem = ref(null);
const buyerIdInput = ref('');
const buyerDetails = ref(null);
const searchingUser = ref(false);
const buyerError = ref('');

onMounted(fetchAllData);

async function fetchAllData() {
  loading.value = true;
  try {
    const [assetsRes, offersRes] = await Promise.all([
      userService.getAssets(userId),
      userService.getOffers(userId)
    ]);
    consortiums.value = assetsRes.data;
    offers.value = offersRes.data;
  } catch (error) { console.error(error); } 
  finally { loading.value = false; }
}

async function createConsortium() {
  creating.value = true;
  try {
    await consortiumService.create({
      user_id: userId,
      title: newItem.title,
      description: newItem.description,
      value: Number(newItem.value)
    });
    showCreateModal.value = false;
    newItem.title = ''; newItem.description = ''; newItem.value = '';
    await fetchAllData();
  } catch (err) { alert('Erro: ' + err.message); } 
  finally { creating.value = false; }
}

function openTransferModal(item) {
  selectedItem.value = item;
  buyerIdInput.value = '';
  buyerDetails.value = null;
  buyerError.value = '';
  showTransferModal.value = true;
}

function closeTransferModal() {
  showTransferModal.value = false;
  selectedItem.value = null;
}

async function fetchBuyerDetails() {
  if (!buyerIdInput.value || buyerIdInput.value.length < 10) return;
  searchingUser.value = true;
  buyerDetails.value = null;
  buyerError.value = '';
  try {
    const res = await userService.getProfileById(buyerIdInput.value);
    buyerDetails.value = res.data;
  } catch (err) { buyerError.value = 'Usuário não encontrado.'; } 
  finally { searchingUser.value = false; }
}

async function confirmStartTransfer() {
  if (!selectedItem.value || !buyerDetails.value) return;
  try {
    await consortiumService.initiateTransfer(selectedItem.value.id, buyerDetails.value.id);
    closeTransferModal();
    await fetchAllData();
  } catch (err) { alert("Erro: " + (err.response?.data?.error)); }
}

async function finalizeTransfer(id) {
  if(!confirm("Liberar na Blockchain?")) return;
  try {
    await consortiumService.finalizeTransfer(id);
    await fetchAllData();
  } catch (err) { alert("Erro: " + err.message); }
}

async function cancelTransfer(id) {
  if(!confirm("Cancelar venda?")) return;
  try {
    await consortiumService.cancelTransfer(id);
    await fetchAllData();
  } catch (err) { alert("Erro: " + err.message); }
}

async function confirmPayment(id) {
  if(!confirm("Já pagou?")) return;
  try {
    await consortiumService.confirmPayment(id);
    await fetchAllData();
  } catch (err) { alert("Erro: " + err.message); }
}

function copyMyID() { navigator.clipboard.writeText(userId); alert("ID copiado!"); }
function logout() { localStorage.clear(); router.push('/'); }
</script>

<style scoped>
.actions { display: flex; gap: 0.5rem; }
.divider-dark { margin: 2rem 0; border: 0; border-top: 1px solid rgba(255,255,255,0.1); }
.section-title { font-size: 0.9rem; font-weight: 700; margin-bottom: 1rem; text-transform: uppercase; letter-spacing: 0.05em; }
.assets-grid { display: grid; grid-template-columns: repeat(auto-fill, minmax(320px, 1fr)); gap: 1.5rem; }
.btn-sm { font-size: 0.75rem; padding: 0.4rem 0.8rem; }
.user-preview { background-color: #f0fdf4; border: 1px solid #bbf7d0; padding: 1rem; border-radius: 8px; margin-top: 1rem; color: #166534; }

/* Empty State */
.empty-state {
  border: 2px dashed rgba(255,255,255,0.1);
  border-radius: 12px;
  padding: 4rem;
  text-align: center;
  color: #94a3b8;
}

/* Spinner Loader */
.spinner-lg {
  width: 32px; height: 32px;
  border: 3px solid rgba(255,255,255,0.1);
  border-top-color: white;
  border-radius: 50%;
  animation: spin 1s linear infinite;
  display: inline-block;
}
@keyframes spin { to { transform: rotate(360deg); } }
</style>