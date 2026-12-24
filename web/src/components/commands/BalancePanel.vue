<script setup lang="ts">
import { t } from '../../i18n'
import { computed } from 'vue'
import type { DeviceMgmtListItem } from '../../types/api'
import type { BalanceQuery, CarrierQueryRule } from '../../types/commands'
import { isControlOnline } from '../../utils/deviceLifecycle'
import { formatDeviceDateTime } from '../../utils/deviceTime'
import { effectiveCarrierRules } from '../../utils/carrierRuleRuntime'
import {
  balanceResultText,
  balanceTransportLabel,
  presentBalanceState
} from '../../utils/commandPresentation'
import { Button } from '../ui/button'
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '../ui/select'
import { Tooltip, TooltipContent, TooltipTrigger } from '../ui/tooltip'
import { CircleAlertIcon, CircleCheckIcon, ClockIcon, DatabaseIcon, MessageSquareIcon, PencilIcon, RefreshCwIcon, SmartphoneIcon } from '@lucide/vue'

const props = defineProps<{
  devices: DeviceMgmtListItem[]
  selectedDevice: string
  queries: BalanceQuery[]
  builtInRules: CarrierQueryRule[]
  customRules: CarrierQueryRule[]
  loading: boolean
  querying: boolean
  manualBalanceOpening: boolean
  rulesLoading: boolean
  rulesLoaded: boolean
  rulesError: string
}>()

const emit = defineEmits<{
  'update:selectedDevice': [value: string]
  query: []
  editManualBalance: []
  editRules: []
  editBuiltInRules: []
  editRule: [rule: CarrierQueryRule]
  refreshRules: []
}>()

const selectedQueries = computed(() => [...props.queries
  .filter((query) => !props.selectedDevice || query.device_id === props.selectedDevice)]
  .sort((left, right) => Date.parse(right.updated_at) - Date.parse(left.updated_at)))
const manualQuery = computed(() => selectedQueries.value.find((query) => query.transport === 'manual'))
const latestQuery = computed(() => manualQuery.value || selectedQueries.value[0])
const effectiveRules = computed(() => effectiveCarrierRules(props.builtInRules, props.customRules))
const builtInRuleIDs = computed(() => new Set(props.builtInRules.map((rule) => rule.id)))

function deviceLabel(device: DeviceMgmtListItem): string {
  return `${device.name || device.id} · ${isControlOnline(device) ? t('common.online') : t('common.offline')}`
}

function ruleRoute(rule: CarrierQueryRule): string {
  if (rule.transport === 'unsupported') return rule.alternative || t('commandCenter.rules.unsupported')
  const payload = rule.payload || t('commandCenter.balancePanel.noPayload')
  const destination = rule.destination || (rule.response_mode === 'direct' ? t('commandCenter.balancePanel.directReturn') : t('commandCenter.balancePanel.noDestination'))
  return `${payload} → ${destination}`
}

function ruleSourceLabel(rule: CarrierQueryRule): string {
  if (!rule.built_in && builtInRuleIDs.value.has(rule.id)) return t('commandCenter.balancePanel.overrideSource')
  return rule.built_in ? t('commandCenter.rules.builtInSource') : t('commandCenter.rules.customSource')
}
</script>

<template>
  <section class="balance-panel" :aria-label="t('commandCenter.balancePanel.aria')">
    <header class="panel-heading">
      <div>
        <h2>{{ t('commandCenter.balancePanel.title') }}</h2>
        <span>{{ t('commandCenter.balancePanel.subtitle') }}</span>
      </div>
      <Button variant="ghost" class="manage-rules-button" @click="emit('editRules')">
        <PencilIcon class="size-4" /><span>{{ t('commandCenter.balancePanel.manageRules') }}</span>
      </Button>
    </header>

    <div class="query-controls">
      <label for="balance-device">{{ t('commandCenter.balancePanel.selectDevice') }}</label>
      <div class="query-row">
        <Select
          :model-value="selectedDevice"
          @update:model-value="emit('update:selectedDevice', String($event || ''))"
        >
          <SelectTrigger id="balance-device" class="device-select" :aria-label="t('commandCenter.balancePanel.deviceAria')">
            <SmartphoneIcon class="size-4" aria-hidden="true" />
            <SelectValue class="flex-1 text-left" :placeholder="t('commandCenter.balancePanel.selectDevice')" />
          </SelectTrigger>
          <SelectContent>
            <SelectItem v-for="device in devices" :key="device.id" :value="device.id">{{ deviceLabel(device) }}</SelectItem>
          </SelectContent>
        </Select>
      </div>
      <div class="query-actions">
        <Button :loading="querying" :disabled="!selectedDevice" @click="emit('query')">{{ t('commandCenter.balancePanel.autoQuery') }}</Button>
        <Button
          variant="outline"
          :loading="manualBalanceOpening"
          :disabled="!selectedDevice || querying || manualBalanceOpening"
          @click="emit('editManualBalance')"
        >
          <PencilIcon v-if="!manualBalanceOpening" class="size-4" />{{ manualQuery ? t('commandCenter.balancePanel.editManual') : t('commandCenter.balancePanel.setManual') }}
        </Button>
      </div>
    </div>

    <section class="latest-result" :aria-label="t('commandCenter.balancePanel.latestAria')">
      <span class="section-label">{{ t('commandCenter.balancePanel.latest') }}</span>
      <template v-if="latestQuery">
        <strong>{{ balanceResultText(latestQuery) }}</strong>
        <span class="latest-meta">
          <ClockIcon class="size-4" />
          {{ formatDeviceDateTime(latestQuery.updated_at) }} · {{ t('commandCenter.balancePanel.source', { transport: balanceTransportLabel(latestQuery) }) }}
        </span>
      </template>
      <span v-else class="latest-empty">{{ t('commandCenter.balancePanel.noRecordForDevice') }}</span>
    </section>

    <section class="history-section" :aria-label="t('commandCenter.balancePanel.historyAria')">
      <h3>{{ t('commandCenter.balancePanel.history') }} <span>{{ selectedQueries.length }}</span></h3>
      <div class="balance-history" aria-live="polite">
        <div v-if="loading" class="balance-empty">{{ t('commandCenter.balancePanel.loadingRecords') }}</div>
        <div v-else-if="!selectedQueries.length" class="balance-empty">{{ t('commandCenter.balancePanel.noQueries') }}</div>
        <article v-for="query in selectedQueries" :key="query.id" class="balance-item">
          <span class="history-icon" :class="presentBalanceState(query).tone" aria-hidden="true">
            <CircleAlertIcon v-if="presentBalanceState(query).tone === 'danger'" class="size-4" />
            <ClockIcon v-else-if="['running', 'waiting'].includes(presentBalanceState(query).tone)" class="size-4" />
            <MessageSquareIcon v-else-if="presentBalanceState(query).tone === 'parsed'" class="size-4" />
            <CircleCheckIcon v-else class="size-4" />
          </span>
          <div>
            <b :class="`tone-${presentBalanceState(query).tone}`">{{ presentBalanceState(query).label }}</b>
            <small>{{ query.device_id }} · {{ balanceTransportLabel(query) }}</small>
          </div>
          <span class="history-result">
            {{ balanceResultText(query) }}
            <small>{{ formatDeviceDateTime(query.updated_at) }}</small>
          </span>
          <pre v-if="query.raw_response">{{ query.raw_response }}</pre>
          <p v-if="query.error" class="query-error">{{ query.error }}</p>
        </article>
      </div>
    </section>

    <section class="rules-section" :aria-label="t('commandCenter.balancePanel.rulesAria')">
      <div class="rules-heading">
        <h3>{{ t('commandCenter.balancePanel.rules') }} <span>{{ rulesLoaded ? effectiveRules.length : '—' }}</span></h3>
        <div class="rules-heading-actions">
          <Button variant="ghost" class="rules-edit-button" :aria-label="t('commandCenter.balancePanel.editBuiltInAria')" @click="emit('editBuiltInRules')">
            <PencilIcon class="size-4" /><span>{{ t('common.edit') }}</span>
          </Button>
          <Button variant="ghost" :loading="rulesLoading" :aria-label="t('commandCenter.balancePanel.refreshRulesAria')" @click="emit('refreshRules')">
            <RefreshCwIcon v-if="!rulesLoading" class="size-4" /><span>{{ t('common.refresh') }}</span>
          </Button>
        </div>
      </div>
      <div class="rule-source">
        <DatabaseIcon class="source-icon" aria-hidden="true" />
        <div>
          <strong>{{ t('commandCenter.balancePanel.ruleLibrary') }}</strong>
          <span>{{ t('commandCenter.balancePanel.ruleLibraryHint') }}</span>
        </div>
        <div class="source-counts">
          <small>{{ t('commandCenter.rules.builtInCount', { count: rulesLoaded ? builtInRules.length : '—' }) }}</small>
          <small>{{ t('commandCenter.rules.customCount', { count: rulesLoaded ? customRules.length : '—' }) }}</small>
        </div>
      </div>
      <div v-if="rulesLoading && !rulesLoaded" class="rules-state">{{ t('commandCenter.balancePanel.rulesLoading') }}</div>
      <div v-else-if="rulesError" class="rules-state rules-error" role="alert">
        <span>{{ rulesError }}</span>
        <Button variant="ghost" @click="emit('refreshRules')">{{ t('common.retry') }}</Button>
      </div>
      <div v-else-if="effectiveRules.length" class="rule-inventory">
        <p v-if="effectiveRules.length > 4" class="rules-scroll-hint">{{ t('commandCenter.balancePanel.scrollHint', { count: effectiveRules.length }) }}</p>
        <div class="rule-list" tabindex="0" :aria-label="t('commandCenter.balancePanel.ruleListAria')">
          <button v-for="rule in effectiveRules" :key="rule.id" type="button" @click="emit('editRule', rule)">
          <div>
            <strong>{{ rule.operator || rule.id }}</strong>
            <small>{{ ruleSourceLabel(rule) }}</small>
          </div>
          <span>{{ ruleRoute(rule) }}</span>
          <Tooltip>
            <TooltipTrigger as-child>
              <PencilIcon class="rule-edit-icon size-4" :aria-label="t('commandCenter.balancePanel.editRuleAria')" />
            </TooltipTrigger>
            <TooltipContent side="left">{{ `${rule.mcc}/${rule.mnc} · ${rule.id} · ${t('commandCenter.balancePanel.clickToEdit')}` }}</TooltipContent>
          </Tooltip>
          </button>
        </div>
      </div>
      <button v-else-if="rulesLoaded" type="button" class="rules-empty" @click="emit('editRules')">
        {{ t('commandCenter.balancePanel.empty') }}
      </button>
    </section>
  </section>
</template>

<style scoped>
.balance-panel { min-width: 0; min-height: 0; height: 100%; padding: 12px; overflow: auto; }
.panel-heading { display: grid; grid-template-columns: minmax(0, 1fr) auto; align-items: center; gap: 10px; }
.panel-heading h2 { margin: 0; color: var(--ui-text); font-size: 18px; }
.panel-heading div > span { color: var(--ui-muted); font-size: var(--ui-font-caption); }
.manage-rules-button { min-height: 36px; padding-inline: 8px; color: var(--ui-primary); }
.manage-rules-button span { font-size: var(--ui-font-caption); }
.query-controls { display: grid; gap: 7px; margin: 18px 0 16px; }
.query-controls > label, .section-label { color: var(--ui-text-muted); font-size: var(--ui-font-caption); }
.query-row { display: grid; grid-template-columns: minmax(0, 1fr); }
.query-actions { display: grid; grid-template-columns: 1fr 1fr; gap: 7px; }
.device-select { min-width: 0; }
.device-select { width: 100%; min-height: 40px; border-radius: var(--ui-radius-md); }
.query-actions > button { min-height: 40px; }
.latest-result { display: flex; flex-direction: column; gap: 6px; padding: 15px 0; border-block: 1px solid var(--ui-border); }
.latest-result > strong { color: var(--ui-primary); font-size: var(--ui-font-section); font-weight: 550; overflow-wrap: anywhere; }
.latest-meta { color: var(--ui-muted); display: flex; align-items: center; gap: 5px; font-size: var(--ui-font-caption); }
.latest-empty { min-height: 42px; color: var(--ui-muted); display: flex; align-items: center; font-size: var(--ui-font-body-sm); }
.balance-panel h3 { margin: 17px 0 7px; color: var(--ui-text); font-size: 13px; }
.balance-panel h3 span { margin-left: 4px; color: var(--ui-muted); font-weight: 400; }
.balance-history, .rule-list { border-top: 1px solid var(--ui-border); }
.balance-item { display: grid; grid-template-columns: auto minmax(0, 1fr) minmax(90px, auto); gap: 8px; align-items: center; padding: 9px 0; border-bottom: 1px solid var(--ui-border); }
.history-icon { width: 28px; height: 28px; border-radius: 50%; display: grid; place-items: center; color: var(--ui-success); background: color-mix(in srgb, currentColor 10%, transparent); }
.history-icon.waiting, .history-icon.running, .tone-waiting, .tone-running { color: var(--ui-warning); }
.history-icon.parsed, .tone-parsed { color: var(--ui-info); }
.history-icon.manual, .tone-manual { color: var(--ui-primary); }
.history-icon.success, .tone-success { color: var(--ui-success); }
.history-icon.danger, .tone-danger, .query-error { color: var(--ui-danger); }
.balance-item b { font-size: var(--ui-font-body-sm); }
.balance-item small { display: block; margin-top: 2px; color: var(--ui-muted); font-size: var(--ui-font-caption); }
.history-result { min-width: 0; color: var(--ui-text); font-size: var(--ui-font-body-sm); text-align: right; overflow-wrap: anywhere; }
.balance-item pre, .balance-item .query-error { grid-column: 2 / -1; margin: 0; overflow-wrap: anywhere; }
.balance-item pre { max-height: 90px; overflow: auto; color: var(--ui-text-muted); font: var(--ui-font-body-sm)/1.5 ui-monospace, SFMono-Regular, Menlo, monospace; white-space: pre-wrap; }
.query-error { font-size: var(--ui-font-body-sm); }
.balance-empty { min-height: 90px; color: var(--ui-muted); display: grid; place-items: center; font-size: var(--ui-font-caption); }
.rules-heading { display: flex; align-items: end; justify-content: space-between; gap: 8px; }
.rules-heading-actions { display: flex; align-items: center; gap: 2px; }
.rules-heading-actions > button { min-height: 36px; margin: 0 0 1px; padding-inline: 7px; gap: 4px; color: var(--ui-text-muted); }
.rules-heading-actions > .rules-edit-button { color: var(--ui-primary); }
.rules-heading-actions > button span { font-size: var(--ui-font-caption); }
.rule-source { min-width: 0; padding: 10px 8px; border-block: 1px solid var(--ui-border); display: grid; grid-template-columns: auto minmax(0, 1fr) auto; align-items: center; gap: 8px; }
.rule-source > .source-icon { width: 18px; height: 18px; color: var(--ui-primary); }
.rule-source strong, .rule-source span { display: block; }
.rule-source strong { color: var(--ui-text); font-size: var(--ui-font-body-sm); }
.rule-source span { margin-top: 2px; color: var(--ui-muted); font-size: var(--ui-font-caption); }
.source-counts { display: flex; gap: 5px; }
.source-counts small { padding: 3px 8px; border: 1px solid var(--ui-border); border-radius: var(--ui-radius-sm); color: var(--ui-text-muted); font-size: var(--ui-font-caption); white-space: nowrap; }
.rules-state { min-height: 72px; padding: 12px; border-bottom: 1px solid var(--ui-border); color: var(--ui-muted); display: flex; align-items: center; justify-content: center; gap: 8px; font-size: var(--ui-font-caption); text-align: center; }
.rules-error { color: var(--ui-danger); flex-direction: column; }
.rules-error > button { color: var(--ui-danger); }
.rule-inventory { min-width: 0; }
.rules-scroll-hint { margin: 0; padding: 8px; border-bottom: 1px solid var(--ui-border); color: var(--ui-text-muted); font-size: var(--ui-font-body-sm); line-height: 1.45; }
.rule-list { max-height: clamp(208px, 31vh, 336px); overflow-y: auto; overscroll-behavior: contain; scrollbar-gutter: stable; }
.rule-list:focus-visible { outline: none; box-shadow: inset 0 0 0 2px color-mix(in srgb, var(--ui-primary) 42%, transparent); }
.rule-list button { width: 100%; min-height: 52px; padding: 9px 8px; border: 1px solid var(--ui-border); border-top: 0; background: transparent; color: inherit; display: grid; grid-template-columns: minmax(90px, 1fr) minmax(0, auto) auto; align-items: center; gap: 8px; text-align: left; cursor: pointer; }
.rule-list button:hover, .rule-list button:focus-visible { background: color-mix(in srgb, var(--ui-primary) 7%, transparent); outline: none; box-shadow: inset 2px 0 var(--ui-primary); }
.rule-list button > div { min-width: 0; display: flex; align-items: center; gap: 5px; }
.rule-list strong { min-width: 0; color: var(--ui-text); font-size: var(--ui-font-body-sm); overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
.rule-list small { color: var(--ui-primary); font-size: var(--ui-font-caption); white-space: nowrap; }
.rule-list button > span { color: var(--ui-text-muted); font: var(--ui-font-body-sm) ui-monospace, SFMono-Regular, Menlo, monospace; text-align: right; overflow-wrap: anywhere; }
.rule-list button > .rule-edit-icon { color: var(--ui-primary); }
.rules-empty { width: 100%; min-height: 48px; border: 1px solid var(--ui-border); border-radius: var(--ui-radius-md); background: transparent; color: var(--ui-text-muted); font-size: var(--ui-font-body-sm); }
@media (max-width: 1023px) {
  .balance-panel { min-height: 560px; }
  .latest-result > strong { font-size: 34px; }
}
@media (max-width: 640px) {
  .balance-panel { padding: 16px 12px 88px; }
  .device-select, .query-actions > button { min-height: 44px; }
  .manage-rules-button, .rules-heading-actions > button, .rules-state > button { min-height: 44px; }
  .rule-source { grid-template-columns: auto minmax(0, 1fr); }
  .source-counts { grid-column: 2; flex-wrap: wrap; }
}
</style>