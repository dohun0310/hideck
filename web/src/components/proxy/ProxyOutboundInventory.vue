<script setup lang="ts">
import {
  ArrowSync24Regular,
  Delete24Regular,
  Edit24Regular,
  Play24Regular,
  Stop24Regular
} from '@vicons/fluent'
import { t } from '../../i18n'
import type { OutboundProxyPresentation } from '../../utils/proxyPresentation'
import ProxyInventoryShell from './ProxyInventoryShell.vue'
import ProxyStatusBadge from './ProxyStatusBadge.vue'

defineProps<{
  loading: boolean
  refreshing: boolean
  rows: readonly OutboundProxyPresentation[]
}>()

defineEmits<{
  add: []
  delete: [id: string]
  edit: [id: string]
  refresh: []
  restart: [id: string]
  start: [id: string]
  stop: [id: string]
}>()
</script>

<template>
  <ProxyInventoryShell
    :add-label="t('proxyTraffic.outbound.addLabel')"
    :empty="rows.length === 0"
    :empty-subtitle="t('proxyTraffic.outbound.emptySubtitle')"
    :empty-title="t('proxyTraffic.outbound.emptyTitle')"
    :loading="loading"
    :refreshing="refreshing"
    :subtitle="t('proxyTraffic.outbound.subtitle')"
    :title="t('proxyTraffic.outbound.title')"
    title-id="outbound-inventory-title"
    @add="$emit('add')"
    @refresh="$emit('refresh')"
  >

    <div class="proxy-table-wrap">
      <table class="proxy-inventory-table" aria-labelledby="outbound-inventory-title">
        <thead>
          <tr>
            <th scope="col">{{ t('proxyTraffic.outbound.instanceName') }}</th>
            <th scope="col">{{ t('proxyTraffic.outbound.listenAddress') }}</th>
            <th scope="col">{{ t('proxyTraffic.outbound.runState') }}</th>
            <th scope="col">{{ t('proxyTraffic.outbound.enabledState') }}</th>
            <th scope="col">{{ t('proxyTraffic.outbound.modeAuth') }}</th>
            <th scope="col">{{ t('proxyTraffic.outbound.deviceBinding') }}</th>
            <th scope="col"><span class="sr-only">{{ t('proxyTraffic.outbound.actions') }}</span></th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="row in rows" :key="row.id">
            <td :data-label="t('proxyTraffic.outbound.instanceName')">
              <strong>{{ row.name }}</strong>
              <small class="proxy-row-id">{{ row.id || t('proxyTraffic.status.noId') }}</small>
            </td>
            <td :data-label="t('proxyTraffic.outbound.listenAddress')"><code>{{ row.endpoint }}</code></td>
            <td :data-label="t('proxyTraffic.outbound.runState')">
              <ProxyStatusBadge :label="row.runningLabel" :tone="row.runningTone" />
              <small v-if="row.lastError" class="proxy-runtime-error">{{ row.lastError }}</small>
            </td>
            <td :data-label="t('proxyTraffic.outbound.enabledState')">
              <ProxyStatusBadge :label="row.enabledLabel" :tone="row.enabledTone" />
            </td>
            <td :data-label="t('proxyTraffic.outbound.modeAuth')">
              <strong>{{ row.modeLabel }}</strong>
              <small>{{ row.authenticationLabel }}</small>
            </td>
            <td :data-label="t('proxyTraffic.outbound.deviceBinding')">{{ row.deviceLabel }}</td>
            <td :data-label="t('proxyTraffic.outbound.actions')">
              <span class="proxy-row-actions">
                <button
                  v-if="!row.running"
                  type="button"
                  :disabled="!row.enabled"
                  :aria-label="t('proxyTraffic.outbound.start', { name: row.name })"
                  :title="t('proxyTraffic.outbound.start', { name: row.name })"
                  @click="$emit('start', row.id)"
                ><Play24Regular aria-hidden="true" /></button>
                <button
                  v-else
                  type="button"
                  :aria-label="t('proxyTraffic.outbound.stop', { name: row.name })"
                  :title="t('proxyTraffic.outbound.stop', { name: row.name })"
                  @click="$emit('stop', row.id)"
                ><Stop24Regular aria-hidden="true" /></button>
                <button
                  type="button"
                  :disabled="!row.enabled"
                  :aria-label="t('proxyTraffic.outbound.restart', { name: row.name })"
                  :title="t('proxyTraffic.outbound.restart', { name: row.name })"
                  @click="$emit('restart', row.id)"
                ><ArrowSync24Regular aria-hidden="true" /></button>
                <button
                  type="button"
                  :aria-label="t('proxyTraffic.outbound.edit', { name: row.name })"
                  :title="t('proxyTraffic.outbound.edit', { name: row.name })"
                  @click="$emit('edit', row.id)"
                >
                  <Edit24Regular aria-hidden="true" />
                </button>
                <button
                  type="button"
                  class="is-danger"
                  :aria-label="t('proxyTraffic.outbound.delete', { name: row.name })"
                  :title="t('proxyTraffic.outbound.delete', { name: row.name })"
                  @click="$emit('delete', row.id)"
                >
                  <Delete24Regular aria-hidden="true" />
                </button>
              </span>
            </td>
          </tr>
        </tbody>
      </table>
    </div>
  </ProxyInventoryShell>
</template>

<style scoped>
.proxy-table-wrap { min-width: 0; container-type: inline-size; }
.proxy-inventory-table { width: 100%; border-collapse: collapse; table-layout: fixed; }
.proxy-inventory-table th { height: 34px; padding: 0 10px; border-bottom: 1px solid var(--ui-border); color: var(--ui-text-muted); font-size: var(--ui-font-caption); font-weight: 600; text-align: left; }
.proxy-inventory-table td { min-width: 0; min-height: 48px; padding: 8px 10px; border-bottom: 1px solid var(--ui-border-muted); color: var(--ui-text); font-size: var(--ui-font-body-sm); vertical-align: middle; overflow-wrap: anywhere; }
.proxy-inventory-table tr:last-child td { border-bottom: 0; }
.proxy-inventory-table th:nth-child(1) { width: 14%; }
.proxy-inventory-table th:nth-child(2) { width: 17%; }
.proxy-inventory-table th:nth-child(3) { width: 14%; }
.proxy-inventory-table th:nth-child(4) { width: 11%; }
.proxy-inventory-table th:nth-child(5) { width: 13%; }
.proxy-inventory-table th:nth-child(6) { width: 14%; }
.proxy-inventory-table th:nth-child(7) { width: 172px; }
.proxy-inventory-table strong { display: block; font-weight: 650; }
.proxy-inventory-table small { display: block; margin-top: 3px; color: var(--ui-text-muted); font-size: var(--ui-font-caption); }
.proxy-row-id,
.proxy-inventory-table code { color: var(--ui-text-muted); font: var(--ui-font-body-sm)/1.5 ui-monospace, SFMono-Regular, Menlo, monospace; }
.proxy-inventory-table code { color: var(--ui-text); font-size: var(--ui-font-body-sm); }
.proxy-runtime-error { color: var(--ui-danger) !important; overflow-wrap: anywhere; }
.proxy-row-actions { display: flex; justify-content: flex-end; gap: 3px; }
.proxy-row-actions button { width: 36px; height: 36px; display: grid; place-items: center; border: 1px solid transparent; border-radius: var(--ui-radius-sm); background: transparent; color: var(--ui-text-muted); cursor: pointer; }
.proxy-row-actions button:hover,
.proxy-row-actions button:focus-visible { border-color: var(--ui-border); background: var(--ui-surface-muted); color: var(--ui-text); }
.proxy-row-actions button:disabled { opacity: .35; cursor: not-allowed; }
.proxy-row-actions button.is-danger:hover,
.proxy-row-actions button.is-danger:focus-visible { color: var(--ui-danger); }
.proxy-row-actions svg { width: 16px; height: 16px; }

@container (max-width: 850px) {
  .proxy-inventory-table thead { position: absolute; width: 1px; height: 1px; overflow: hidden; clip-path: inset(50%); }
  .proxy-inventory-table,
  .proxy-inventory-table tbody { display: grid; }
  .proxy-inventory-table tr { display: grid; grid-template-columns: repeat(2, minmax(0, 1fr)); padding-block: 6px; border-bottom: 1px solid var(--ui-border); }
  .proxy-inventory-table td { min-height: 42px; padding: 4px 6px; display: grid; align-content: center; gap: 3px; border: 0; }
  .proxy-inventory-table td::before { content: attr(data-label); color: var(--ui-muted); font-size: var(--ui-font-caption); }
  .proxy-inventory-table td:last-child { grid-column: 1 / -1; }
  .proxy-row-actions { justify-content: flex-start; flex-wrap: wrap; }
  .proxy-row-actions button { width: 44px; height: 44px; }
}
</style>
