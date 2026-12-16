<script setup lang="ts">
import type { ProxyPresentationTone } from '../../utils/proxyPresentation'

defineProps<{
  detail?: string
  label: string
  tone: ProxyPresentationTone
}>()
</script>

<template>
  <span
    class="proxy-status-badge"
    :class="`is-${tone}`"
    :aria-label="detail ? `${label}：${detail}` : undefined"
    :title="detail"
  >
    <i aria-hidden="true" />
    {{ label }}
  </span>
</template>

<style scoped>
.proxy-status-badge { display: inline-flex; max-width: 100%; align-items: baseline; gap: 4px; color: var(--ui-muted); font-size: var(--ui-font-caption); overflow-wrap: anywhere; }
.proxy-status-badge i { width: 5px; height: 5px; flex: 0 0 5px; border-radius: 50%; background: currentColor; align-self: center; }
.proxy-status-badge.is-success { color: var(--ui-success); }
.proxy-status-badge.is-warning { color: var(--ui-warning); }
.proxy-status-badge.is-danger { color: var(--ui-danger); }
</style>
