<script setup lang="ts">
import { computed } from 'vue'
import { t } from '../i18n'
import { CheckIcon, MinusIcon, SignalHighIcon, SignalIcon, WifiIcon, XIcon } from '@lucide/vue'
import type { DeviceOverviewItem } from '../types/api'
import { createOverviewConnectionPresentation } from '../utils/overviewConnectionPresentation'

const props = defineProps<{
  device: DeviceOverviewItem | null
}>()

const presentation = computed(() => createOverviewConnectionPresentation(props.device))
const stages = computed(() => presentation.value.stages)
const metrics = computed(() => presentation.value.metrics)

function stageLabel(ready: boolean | undefined): string {
  if (ready === true) return t('common.ready')
  if (ready === false) return t('common.failed')
  return t('dashboard.waitState')
}
</script>

<template>
  <section
    class="overview-connection-stage"
    :class="presentation.tone"
    :aria-label="t('deviceOps.stage.connectionState')"
  >
    <div class="overview-connection-main">
      <p class="overview-connection-kind">{{ presentation.eyebrow }}</p>
      <h3>
        <WifiIcon v-if="presentation.kind === 'wifi'" class="overview-connection-icon size-5" aria-hidden="true" />
        <SignalHighIcon v-else-if="presentation.kind === 'volte'" class="overview-connection-icon size-5" aria-hidden="true" />
        <SignalIcon v-else class="overview-connection-icon size-5" aria-hidden="true" />
        {{ presentation.title }}
      </h3>
      <p>{{ presentation.detail }}</p>

      <ol
        class="overview-service-path" role="list"
        :aria-label="t('deviceOps.stage.servicePath')"
      >
        <li
          v-for="stage in stages"
          :key="stage.key"
          class="overview-service-step"
          :class="{ 'is-ready': stage.ready === true, 'is-failed': stage.ready === false }"
        >
          <i aria-hidden="true">
            <CheckIcon v-if="stage.ready === true" />
            <XIcon v-else-if="stage.ready === false" />
            <MinusIcon v-else />
          </i>
          <small>{{ stage.key }}: {{ stage.pending ? t('deviceOps.stage.pendingVerify') : stageLabel(stage.ready) }}</small>
        </li>
      </ol>
    </div>

    <dl class="overview-connection-metrics">
      <div v-for="metric in metrics" :key="metric.label">
        <dt>{{ metric.label }}</dt>
        <dd :title="metric.value">{{ metric.value }}</dd>
        <small v-if="metric.hint">{{ metric.hint }}</small>
      </div>
    </dl>
  </section>
</template>

<style scoped>
.overview-connection-stage { display: grid; grid-template-columns: repeat(auto-fit, minmax(min(100%, 300px), 1fr)); gap: 10px 20px; padding-bottom: 12px; border-bottom: 1px solid var(--ui-border); }
.overview-connection-main { min-width: 0; }
.overview-connection-main h3 { display: flex; align-items: center; gap: 6px; margin: 4px 0; color: var(--ui-text); font-size: var(--ui-font-section); font-weight: 650; }
.overview-connection-main p { margin: 0; color: var(--ui-text-muted); font-size: var(--ui-font-body-sm); overflow-wrap: anywhere; }
.overview-connection-stage.is-ready h3 .overview-connection-icon, .overview-service-step.is-ready { color: var(--ui-success); }
.overview-connection-stage.is-pending h3 .overview-connection-icon { color: var(--ui-warning); }
.overview-connection-stage.is-failed h3 .overview-connection-icon, .overview-service-step.is-failed { color: var(--ui-danger); }
.overview-service-path { display: flex; flex-wrap: wrap; gap: 6px 14px; margin: 10px 0 0; padding: 0; list-style: none; }
.overview-service-step { display: flex; align-items: center; gap: 5px; color: var(--ui-text-muted); }
.overview-service-step i { display: flex; }
.overview-service-step svg { width: 14px; height: 14px; }
.overview-service-step small { font-size: var(--ui-font-caption); }
.overview-connection-metrics { margin: 0; min-width: 0; font-size: var(--ui-font-body-sm); }
.overview-connection-metrics > div { display: grid; grid-template-columns: minmax(90px, 1fr) minmax(0, 1.5fr); gap: 2px 10px; padding: 5px 0; border-bottom: 1px solid var(--ui-border-muted); }
.overview-connection-metrics dt, .overview-connection-metrics small { color: var(--ui-text-muted); }
.overview-connection-metrics dd { margin: 0; color: var(--ui-text); font-variant-numeric: tabular-nums; overflow-wrap: anywhere; }
.overview-connection-metrics small { grid-column: 2; font-size: var(--ui-font-caption); }
</style>
