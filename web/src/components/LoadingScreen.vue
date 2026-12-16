<script setup lang="ts">
import { computed } from 'vue'
import { t } from '../i18n'

const props = defineProps({
  title: { type: String, default: '' },
  subtitle: { type: String, default: '' }
})
const titleText = computed(() => props.title || t('common.loading'))
const subtitleText = computed(() => props.subtitle || t('common.loadingHint'))
</script>

<template>
  <div class="loading-screen" role="status" aria-live="polite">
    <div class="loading-state">
      <span class="loading-indicator" aria-hidden="true" />
      <div>
        <strong>{{ titleText }}</strong>
        <p>{{ subtitleText }}</p>
      </div>
    </div>
  </div>
</template>

<style scoped>
.loading-screen {
  display: grid;
  min-height: min(260px, 60dvh);
  width: 100%;
  place-items: center;
  padding: var(--ui-shell-gutter);
}

.loading-state { display: flex; align-items: flex-start; gap: 12px; max-width: 100%; }
.loading-state strong { font-size: var(--ui-font-title); }
.loading-state p { margin: 2px 0 0; color: var(--ui-text-muted); font-size: var(--ui-font-body-sm); }

.loading-indicator {
  width: 18px;
  height: 18px;
  flex: 0 0 18px;
  margin-top: 3px;
  border: 2px solid var(--ui-border);
  border-top-color: var(--ui-accent);
  border-radius: 50%;
  animation: loading-turn .85s linear 3;
}

@keyframes loading-turn { to { transform: rotate(360deg); } }

@media (prefers-reduced-motion: reduce) {
  .loading-indicator { animation: none; }
}
</style>
