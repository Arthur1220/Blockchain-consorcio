<template>
  <span :class="['badge', statusClass]">
    {{ labels[status] || status }}
  </span>
</template>

<script setup>
import { computed } from 'vue';

const props = defineProps(['status']);

const labels = {
  ACTIVE: 'Ativo',
  PROCESSING: 'Processando',
  WAITING_PAYMENT: 'Aguardando Pagto',
  WAITING_CONFIRMATION: 'Confirmar Recebimento',
  TRANSFERRED: 'Transferido'
};

const statusClass = computed(() => {
  const map = {
    ACTIVE: 'badge-success',
    PROCESSING: 'badge-warning',
    WAITING_PAYMENT: 'badge-warning',
    WAITING_CONFIRMATION: 'badge-info',
    TRANSFERRED: 'badge-purple'
  };
  return map[props.status] || 'badge-default';
});
</script>

<style scoped>
.badge {
  padding: 0.25rem 0.6rem;
  border-radius: 20px;
  font-size: 0.75rem;
  font-weight: 700;
  text-transform: uppercase;
}
.badge-success { background-color: #dcfce7; color: #166534; }
.badge-warning { background-color: #fef9c3; color: #854d0e; }
.badge-info    { background-color: #dbeafe; color: #1e40af; }
.badge-purple  { background-color: #f3e8ff; color: #6b21a8; }
.badge-default { background-color: #f3f4f6; color: #4b5563; }
</style>