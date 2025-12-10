<template>
  <button
    :disabled="isLoading || disabled"
    :class="['btn', `btn-${variant}`, className]"
    @click="$emit('click')"
  >
    <div v-if="isLoading" class="spinner"></div>
    <slot />
  </button>
</template>

<script setup>
defineProps({
  variant: { type: String, default: 'primary' }, // primary, secondary, danger
  isLoading: Boolean,
  disabled: Boolean,
  className: String
});
defineEmits(['click']);
</script>