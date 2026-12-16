<script setup lang="ts">
import { t } from '../../i18n'

type ProxyWorkspaceMode = 'outbound' | 'upstream'

defineProps<{
  outboundCount: number
  runningOutboundCount: number
  ruleCount: number
  upstreamCount: number
  enabledUpstreamCount: number
}>()

const mode = defineModel<ProxyWorkspaceMode>({ required: true })
</script>

<template>
  <nav class="proxy-mode-switch" :aria-label="t('proxyTraffic.modeSwitch.aria')">
    <div class="proxy-mode-tabs">
      <button
        type="button"
        :aria-current="mode === 'upstream' ? 'true' : undefined"
        :class="{ 'is-active': mode === 'upstream' }"
        @click="mode = 'upstream'"
      >
        {{ t('proxyTraffic.modeSwitch.upstream') }}
      </button>
      <button
        type="button"
        :aria-current="mode === 'outbound' ? 'true' : undefined"
        :class="{ 'is-active': mode === 'outbound' }"
        @click="mode = 'outbound'"
      >
        {{ t('proxyTraffic.modeSwitch.outbound') }}
      </button>
    </div>

    <dl class="proxy-mode-stats" :aria-label="t('proxyTraffic.modeSwitch.statsAria')">
      <div><dt>{{ t('proxyTraffic.modeSwitch.upstreamEnabled') }}</dt><dd>{{ enabledUpstreamCount }} / {{ upstreamCount }}</dd></div>
      <div><dt>{{ t('proxyTraffic.modeSwitch.countryRules') }}</dt><dd>{{ ruleCount }}</dd></div>
      <div><dt>{{ t('proxyTraffic.modeSwitch.localRunning') }}</dt><dd>{{ runningOutboundCount }} / {{ outboundCount }}</dd></div>
    </dl>
  </nav>
</template>

<style scoped>
.proxy-mode-switch { display: flex; align-items: center; justify-content: space-between; flex-wrap: wrap; gap: 4px 12px; border-bottom: 1px solid var(--ui-border); }
.proxy-mode-tabs { display: flex; flex-wrap: wrap; gap: 4px; }
.proxy-mode-tabs button { min-height: 44px; padding: 4px 10px; border-bottom: 2px solid transparent; color: var(--ui-muted); font-size: var(--ui-font-body); font-weight: 600; cursor: pointer; }
.proxy-mode-tabs button:hover { color: var(--ui-text); }
.proxy-mode-tabs button.is-active { border-bottom-color: var(--ui-primary); color: var(--ui-primary); }
.proxy-mode-tabs button:focus-visible { outline: 2px solid var(--ui-primary); outline-offset: -2px; }
.proxy-mode-stats { margin: 0; display: flex; align-items: center; flex-wrap: wrap; gap: 4px 14px; color: var(--ui-muted); font-size: var(--ui-font-caption); }
.proxy-mode-stats div { display: flex; align-items: baseline; gap: 5px; }
.proxy-mode-stats dd { margin: 0; color: var(--ui-text); font-variant-numeric: tabular-nums; }
@media (max-width: 640px) { .proxy-mode-stats { padding: 6px 0 9px; } }
</style>
