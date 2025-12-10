<template>
  <div class="card asset-card" :class="{'border-accent': isOffer}">
    <div class="flex-between mb-2">
      <h3 class="text-bold">{{ item.title }}</h3>
      <StatusBadge :status="item.status" />
    </div>
    
    <p class="text-muted text-sm mb-4">{{ item.description }}</p>
    
    <p v-if="isOffer" class="text-xs text-muted mb-2">
      Vendedor: <strong>{{ item.User?.name || '...' }}</strong>
    </p>

    <div class="asset-value">
      R$ {{ item.value.toLocaleString('pt-BR', { minimumFractionDigits: 2 }) }}
    </div>

    <div class="asset-footer flex-between">
      <span class="text-muted" style="font-size: 0.75rem">ID: {{ item.id.slice(0,8) }}</span>
      
      <div class="flex-row gap-2">
        <slot name="actions" />
      </div>
    </div>
  </div>
</template>

<script setup>
import StatusBadge from '../ui/StatusBadge.vue';

defineProps({
  item: Object,
  isOffer: Boolean // Muda a cor da borda se for oferta
});
</script>

<style scoped>
.asset-value {
  font-size: 1.5rem;
  font-weight: 700;
  color: var(--color-primary);
  margin-bottom: 1rem;
}
.asset-footer {
  border-top: 1px solid var(--color-border);
  padding-top: 1rem;
  align-items: center;
}
.border-accent {
  border-left: 4px solid #f59e0b;
}
</style>