<template>
  <div v-if="isOpen" class="modal-overlay" @click.self="$emit('close')">
    <div class="card modal-content fade-in">
      <header class="flex-between mb-4">
        <h2 class="title-lg">{{ title }}</h2>
        <button class="text-muted hover:text-primary" @click="$emit('close')">✕</button>
      </header>
      
      <div class="modal-body">
        <slot />
      </div>
    </div>
  </div>
</template>

<script setup>
defineProps({
  isOpen: Boolean,
  title: String
});
defineEmits(['close']);
</script>

<style scoped>
.modal-overlay {
  position: fixed;
  top: 0; left: 0; right: 0; bottom: 0;
  background: rgba(0,0,0,0.5);
  display: flex;
  align-items: center;
  justify-content: center;
  padding: 1rem;
  z-index: 50;
  backdrop-filter: blur(2px);
}
.modal-content {
  width: 100%;
  max-width: 480px;
  background: white;
}
.fade-in { animation: fadeIn 0.2s ease-out; }
@keyframes fadeIn { from { opacity: 0; transform: scale(0.95); } to { opacity: 1; transform: scale(1); } }
</style>