<script setup lang="ts">
defineProps<{
  title: string
  subtitle?: string
}>()
</script>

<template>
  <header class="page-header ui-heading-row">
    <div>
      <h1 class="ui-page-title">{{ title }}</h1>
      <p v-if="subtitle" class="ui-page-description">{{ subtitle }}</p>
    </div>
    <div v-if="$slots.actions" class="page-actions ui-heading-actions">
      <slot name="actions" />
    </div>
  </header>
</template>

<style scoped>
.page-header { margin-bottom: var(--ui-section-gap); }
</style>
