<script setup lang="ts">
import { computed, onMounted, onUnmounted, reactive, ref, watch } from 'vue'
import CommandChat from '../components/commands/CommandChat.vue'
import { Button } from '../components/ui/button'
import { Dialog, DialogContent, DialogFooter, DialogHeader, DialogTitle } from '../components/ui/dialog'
import { Field, FieldGroup, FieldLabel } from '../components/ui/field'
import { Input } from '../components/ui/input'
import { message } from '../components/ui/message'
import { MessageBox } from '../components/ui/message-box'
import { NumberField } from '../components/ui/number-field'
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '../components/ui/select'
import BalanceDrawer from '../components/commands/BalanceDrawer.vue'
import RuleEditorDrawer from '../components/commands/RuleEditorDrawer.vue'
import ManualBalanceDialog from '../components/commands/ManualBalanceDialog.vue'
import { useEventStream } from '../composables/useEventStream'
import { useCommandRuntimeStatus } from '../composables/useCommandRuntimeStatus'
import { commandService } from '../services/commands'
import { devicesService } from '../services/devices'
import type { BalanceQuery, CarrierQueryRule, CommandDefinition, CommandEvent, ManualBalanceInput } from '../types/commands'
import { isCarrierRuleOperationBlocked } from '../utils/carrierRuleRuntime'
import {
  COMMAND_EVENT_PAGE_SIZE,
  mergeCommandEvents,
  PASSIVE_COMMAND_EVENT_LIMIT,
  retainLatestCommandEvents
} from '../utils/commandEventWindow'
import { buildDangerousCommand } from '../utils/commandInput'
import { createDeviceRequestScope } from '../utils/deviceRequestScope'
import { t } from '../i18n'

const definitions = ref<CommandDefinition[]>([])
const events = ref<CommandEvent[]>([])
const builtInRules = ref<CarrierQueryRule[]>([])
const customRules = ref<CarrierQueryRule[]>([])
const selectedDevice = ref('')
const loading = ref(true)
const loadingOlder = ref(false)
const hasOlder = ref(false)
const historyVersion = ref(0)
const refreshVersion = ref(0)
const manualRefreshing = ref(false)
const executing = ref(false)
const querying = ref(false)
const rulesOpen = ref(false)
const rulesInitialTab = ref<'custom' | 'builtin'>('custom')
const selectedRule = ref<CarrierQueryRule | null>(null)
const balanceOpen = ref(false)
const manualBalanceOpen = ref(false)
const manualBalanceOpening = ref(false)
const manualBalanceDeviceID = ref('')
const manualBalanceDialogExisting = ref<BalanceQuery | null>(null)
const manualBalanceSaving = ref(false)
const manualBalanceClearing = ref(false)
const savingRule = ref(false)
const deletingRuleID = ref('')
const rulesLoading = ref(false)
const rulesLoaded = ref(false)
const rulesError = ref('')
const manualBalance = ref<BalanceQuery | null>(null)
const manualBalanceError = ref('')
const historyError = ref('')
const ruleOperationBlocked = computed(() => isCarrierRuleOperationBlocked({
  loading: rulesLoading.value,
  saving: savingRule.value,
  deletingId: deletingRuleID.value
}))
const dangerousDefinition = ref<CommandDefinition | null>(null)
const dangerForm = reactive({ device: '', target: '', phone: '', duration: 15 })
let disposed = false
const streamStarted = ref(false)
let retainedEventLimit = PASSIVE_COMMAND_EVENT_LIMIT
let rulesRequestID = 0
const manualBalanceRequestScope = createDeviceRequestScope('')

const runtimeStatus = useCommandRuntimeStatus({
  fetchDevices: () => devicesService.listManaged(),
  fetchBalances: () => commandService.balances({ limit: 50 }),
  onForegroundError: (errorMessage) => message.error(errorMessage)
})
const devices = runtimeStatus.devices
const balances = runtimeStatus.balances
const manualBalanceDevice = computed(() => devices.value.find((device) => device.id === manualBalanceDeviceID.value))
const selectedManualBalance = computed(() => manualBalance.value?.device_id === selectedDevice.value
  ? manualBalance.value
  : undefined)
const displayedBalances = computed(() => {
  const withoutSelectedManual = balances.value.filter((query) => (
    query.device_id !== selectedDevice.value || query.transport !== 'manual'
  ))
  return selectedManualBalance.value
    ? [selectedManualBalance.value, ...withoutSelectedManual]
    : withoutSelectedManual
})

const stream = useEventStream<CommandEvent>({
  path: '/command-center/stream',
  eventName: 'command',
  parse: (payload) => JSON.parse(payload) as CommandEvent,
  onEvent: (event) => mergeLiveEvents([event]),
  reconnectDelayMs: 2500
})
const streamConnected = stream.connected
const syncWarning = computed(() => [
  stream.lastError.value ? t('commandCenter.view.syncRealtime', { error: stream.lastError.value }) : '',
  historyError.value,
  runtimeStatus.syncWarning.value,
  manualBalanceError.value ? t('commandCenter.view.syncManualBalance', { error: manualBalanceError.value }) : ''
].filter(Boolean).join(t('commandCenter.listSeparator')))

watch(devices, (nextDevices) => {
  if (nextDevices.some((device) => device.id === selectedDevice.value)) return
  selectedDevice.value = nextDevices[0]?.id || ''
}, { flush: 'sync' })

watch(selectedDevice, () => {
  manualBalanceRequestScope.invalidate(selectedDevice.value)
  manualBalance.value = null
  void loadManualBalance()
}, { flush: 'sync' })

watch(runtimeStatus.lastSyncedAt, () => {
  if (manualBalanceOpening.value) return
  void loadManualBalance()
})

const dangerousTitle = computed(() => {
  if (dangerousDefinition.value?.name === 'switch') return t('commandCenter.view.dangerSwitchTitle')
  if (dangerousDefinition.value?.name === 'vocall') return t('commandCenter.view.dangerVocallTitle')
  return t('commandCenter.view.dangerRotateTitle')
})

onMounted(async () => {
  const pageData = Promise.all([loadCatalog(), runtimeStatus.refresh(), loadRules()])
  const eventsLoaded = await loadEvents()
  if (disposed) return
  if (eventsLoaded) startEventStream()
  await pageData
  if (disposed) return
  runtimeStatus.startPolling()
  loading.value = false
})

onUnmounted(() => {
  disposed = true
  stream.disconnect()
  runtimeStatus.dispose()
})

async function loadCatalog() {
  const result = await commandService.catalog()
  if (result.ok) definitions.value = result.data
  else message.error(result.error.message || t('commandCenter.view.catalogLoadFailed'))
}

async function loadEvents() {
  const latestBeforeRequest = events.value.at(-1)?.id || 0
  const result = await commandService.events({ beforeId: 0, limit: COMMAND_EVENT_PAGE_SIZE })
  if (!result.ok) {
    const detail = t('commandCenter.view.historyDetail', { error: result.error.message || t('commandCenter.view.loadFailed') })
    historyError.value = streamStarted.value ? detail : t('commandCenter.view.streamPaused', { detail })
    message.error(result.error.message || t('commandCenter.view.historyLoadFailed'))
    return false
  }
  const liveEvents = events.value.filter((event) => event.id > latestBeforeRequest)
  retainedEventLimit = PASSIVE_COMMAND_EVENT_LIMIT
  events.value = mergeCommandEvents(result.data, liveEvents)
  hasOlder.value = result.data.length === COMMAND_EVENT_PAGE_SIZE
  historyError.value = ''
  return true
}

function startEventStream() {
  if (streamStarted.value || disposed) return
  stream.setLastEventId(events.value.at(-1)?.id ?? 0)
  streamStarted.value = true
  void stream.connect()
}

async function loadOlder() {
  const firstID = events.value[0]?.id
  if (!firstID || loadingOlder.value) return
  loadingOlder.value = true
  const result = await commandService.events({ beforeId: firstID, limit: COMMAND_EVENT_PAGE_SIZE })
  loadingOlder.value = false
  if (!result.ok) {
    message.error(result.error.message || t('commandCenter.view.olderLoadFailed'))
    return
  }
  const merged = mergeCommandEvents(events.value, result.data)
  retainedEventLimit = Math.max(retainedEventLimit, merged.length)
  events.value = merged
  historyVersion.value += 1
  hasOlder.value = result.data.length === COMMAND_EVENT_PAGE_SIZE
}

async function loadRules() {
  if (ruleOperationBlocked.value) return false
  const requestID = ++rulesRequestID
  rulesLoading.value = true
  rulesError.value = ''
  const result = await commandService.rules()
  if (requestID !== rulesRequestID) return false
  rulesLoading.value = false
  if (!result.ok) {
    rulesError.value = result.error.message || t('commandCenter.view.rulesLoadFailed')
    message.error(rulesError.value)
    return false
  }
  rulesLoaded.value = true
  builtInRules.value = result.data.builtIn
  customRules.value = result.data.custom
  return true
}

async function execute(input: string) {
  if (executing.value) return
  executing.value = true
  const result = await commandService.execute(input)
  executing.value = false
  if (!result.ok) {
    message.error(result.error.message || t('commandCenter.view.executeFailed'))
    return
  }
  const latest = events.value.at(-1)?.id || 0
  const catchup = await commandService.events({ afterId: latest, limit: 20 })
  if (catchup.ok) mergeLiveEvents(catchup.data)
  if (input.trim().split(/\s+/, 1)[0]?.toLowerCase() === '/balance') {
    await runtimeStatus.refresh({ background: true })
  }
}

function mergeLiveEvents(incoming: CommandEvent[]) {
  const merged = mergeCommandEvents(events.value, incoming)
  const retained = retainLatestCommandEvents(merged, retainedEventLimit)
  events.value = retained.events
  if (retained.dropped) hasOlder.value = true
}

async function refreshAll() {
  if (manualRefreshing.value) return
  manualRefreshing.value = true
  try {
    const [eventsLoaded] = await Promise.all([
      loadEvents(),
      runtimeStatus.refresh(),
      loadCatalog(),
      loadRules()
    ])
    if (eventsLoaded) {
      refreshVersion.value += 1
      startEventStream()
    }
    if (!manualBalanceOpening.value) await loadManualBalance(true)
  } finally {
    manualRefreshing.value = false
  }
}

async function loadManualBalance(showError = false, deviceID = selectedDevice.value) {
  const request = manualBalanceRequestScope.begin(deviceID)
  if (!deviceID) {
    manualBalance.value = null
    manualBalanceError.value = ''
    return true
  }
  const result = await commandService.manualBalance(deviceID)
  if (!manualBalanceRequestScope.isCurrent(request, selectedDevice.value)) return false
  if (!result.ok) {
    manualBalanceError.value = result.error.message || t('commandCenter.view.manualBalanceLoadFailed')
    if (showError) message.error(manualBalanceError.value)
    return false
  }
  manualBalance.value = result.data
  manualBalanceError.value = ''
  return true
}

async function clearHistory() {
  const confirmed = await MessageBox.confirm(t('commandCenter.view.clearHistoryMessage'), t('commandCenter.view.clearHistoryTitle'), {
    confirmButtonText: t('commandCenter.view.clear'), cancelButtonText: t('common.cancel'), type: 'warning'
  }).then(() => true).catch(() => false)
  if (!confirmed) return
  const result = await commandService.clearHistory()
  if (!result.ok) {
    message.error(result.error.message || t('commandCenter.view.clearFailed'))
    return
  }
  events.value = events.value.filter((event) => event.execution?.state === 'running')
  message.success(t('commandCenter.view.historyCleared', { count: result.data }))
}

async function startBalance() {
  if (!selectedDevice.value || querying.value) return
  querying.value = true
  const result = await commandService.startBalance(selectedDevice.value)
  querying.value = false
  if (!result.ok) {
    message.error(result.error.message || t('commandCenter.view.balanceQueryFailed'))
    return
  }
  balances.value = [result.data, ...balances.value.filter((item) => item.id !== result.data.id)]
  balanceOpen.value = false
  message.success(t(result.data.state === 'completed' ? 'commandCenter.view.balanceReturned' : 'commandCenter.view.balanceSent'))
}

async function saveManualBalance(input: ManualBalanceInput) {
  const operationDeviceID = manualBalanceDeviceID.value
  if (!operationDeviceID || manualBalanceSaving.value) return
  manualBalanceSaving.value = true
  const result = await commandService.setManualBalance(operationDeviceID, input)
  manualBalanceSaving.value = false
  if (!result.ok) {
    message.error(result.error.message || t('commandCenter.view.manualBalanceSaveFailed'))
    return
  }
  balances.value = [result.data, ...balances.value.filter((item) => item.id !== result.data.id)]
  if (selectedDevice.value === operationDeviceID) {
    manualBalanceRequestScope.invalidate(operationDeviceID)
    manualBalance.value = result.data
    manualBalanceError.value = ''
  }
  if (manualBalanceDeviceID.value === operationDeviceID) {
    manualBalanceDialogExisting.value = result.data
    manualBalanceOpen.value = false
  }
  message.success(t('commandCenter.view.manualBalanceSaved'))
}

async function clearManualBalance() {
  const operationDeviceID = manualBalanceDeviceID.value
  if (!operationDeviceID || manualBalanceClearing.value) return
  const confirmed = await MessageBox.confirm(t('commandCenter.view.clearManualBalanceMessage', { device: operationDeviceID }), t('commandCenter.view.clearManualBalanceTitle'), {
    confirmButtonText: t('commandCenter.view.clear'), cancelButtonText: t('common.cancel'), type: 'warning'
  }).then(() => true).catch(() => false)
  if (!confirmed || manualBalanceDeviceID.value !== operationDeviceID) return
  manualBalanceClearing.value = true
  const result = await commandService.clearManualBalance(operationDeviceID)
  manualBalanceClearing.value = false
  if (!result.ok) {
    message.error(result.error.message || t('commandCenter.view.manualBalanceClearFailed'))
    return
  }
  balances.value = balances.value.filter((item) => (
    item.device_id !== operationDeviceID || item.transport !== 'manual'
  ))
  if (selectedDevice.value === operationDeviceID) {
    manualBalanceRequestScope.invalidate(operationDeviceID)
    manualBalance.value = null
    manualBalanceError.value = ''
  }
  if (manualBalanceDeviceID.value === operationDeviceID) {
    manualBalanceDialogExisting.value = null
    manualBalanceOpen.value = false
  }
  message.success(t('commandCenter.view.manualBalanceCleared'))
}

async function openManualBalance() {
  const operationDeviceID = selectedDevice.value
  if (!operationDeviceID || manualBalanceOpening.value) return
  manualBalanceOpening.value = true
  const loaded = await loadManualBalance(true, operationDeviceID)
  manualBalanceOpening.value = false
  if (!loaded || selectedDevice.value !== operationDeviceID) return
  manualBalanceDeviceID.value = operationDeviceID
  manualBalanceDialogExisting.value = manualBalance.value
  manualBalanceOpen.value = true
}

function openDangerous(definition: CommandDefinition) {
  dangerousDefinition.value = definition
  dangerForm.device = selectedDevice.value || devices.value[0]?.id || ''
  dangerForm.target = ''
  dangerForm.phone = ''
  dangerForm.duration = 15
}

async function confirmDangerous() {
  const definition = dangerousDefinition.value
  if (!definition) return
  let command = ''
  try {
    command = buildDangerousCommand({ name: definition.name, ...dangerForm })
  } catch (error) {
    message.warning(error instanceof Error ? error.message : t('commandCenter.view.invalidQuickAction'))
    return
  }
  const confirmed = await MessageBox.confirm(command, t('commandCenter.view.confirmDangerTitle', { title: dangerousTitle.value }), {
    confirmButtonText: t('commandCenter.view.execute'), cancelButtonText: t('common.cancel'), type: 'warning'
  }).then(() => true).catch(() => false)
  if (!confirmed) return
  dangerousDefinition.value = null
  await execute(command)
}

async function saveRule(rule: CarrierQueryRule, updating: boolean) {
  if (ruleOperationBlocked.value) return
  savingRule.value = true
  const result = updating
    ? await commandService.updateRule(rule.id, rule)
    : await commandService.createRule(rule)
  if (!result.ok) {
    savingRule.value = false
    message.error(result.error.message || t('commandCenter.view.ruleSaveFailed'))
    return
  }
  savingRule.value = false
  const refreshed = await loadRules()
  if (refreshed) message.success(t(updating ? 'commandCenter.view.ruleUpdated' : 'commandCenter.view.ruleCreated'))
}

async function deleteRule(id: string) {
  if (ruleOperationBlocked.value) return
  const confirmed = await MessageBox.confirm(t('commandCenter.view.deleteRuleMessage', { id }), t('commandCenter.view.deleteRuleTitle'), {
    confirmButtonText: t('common.delete'), cancelButtonText: t('common.cancel'), type: 'warning'
  }).then(() => true).catch(() => false)
  if (!confirmed) return
  await removeRule(id, 'commandCenter.view.ruleDeleted')
}

async function restoreBuiltInRule(id: string) {
  await removeRule(id, 'commandCenter.view.builtInRestored')
}

async function removeRule(id: string, successKey: 'commandCenter.view.ruleDeleted' | 'commandCenter.view.builtInRestored') {
  if (ruleOperationBlocked.value) return
  deletingRuleID.value = id
  const result = await commandService.deleteRule(id)
  if (!result.ok) {
    deletingRuleID.value = ''
    message.error(result.error.message || t('commandCenter.view.ruleDeleteFailed'))
    return
  }
  deletingRuleID.value = ''
  const refreshed = await loadRules()
  if (refreshed) message.success(t(successKey))
}

function openRuleEditor(rule: CarrierQueryRule | null = null, initialTab: 'custom' | 'builtin' = 'custom') {
  selectedRule.value = rule
  rulesInitialTab.value = initialTab
  rulesOpen.value = true
}

function openBuiltInRuleEditor() {
  openRuleEditor(null, 'builtin')
}

function updateRulesOpen(open: boolean) {
  rulesOpen.value = open
  if (!open) selectedRule.value = null
}
</script>

<template>
  <div class="app-page commands-page">
    <div class="commands-layout">
      <CommandChat
        v-model:selected-device="selectedDevice"
        :events="events"
        :balance-queries="displayedBalances"
        :definitions="definitions"
        :devices="devices"
        :loading="loading"
        :loading-older="loadingOlder"
        :has-older="hasOlder"
        :history-version="historyVersion"
        :refresh-version="refreshVersion"
        :busy="executing"
        :stream-connected="streamConnected"
        :stream-started="streamStarted"
        :refreshing="manualRefreshing || runtimeStatus.refreshing.value"
        :sync-warning="syncWarning"
        :last-synced-at="runtimeStatus.lastSyncedAt.value"
        @refresh="refreshAll"
        @load-older="loadOlder"
        @clear-history="clearHistory"
        @open-balance="balanceOpen = true"
        @submit="execute"
        @dangerous="openDangerous"
      />
      <BalanceDrawer
        v-model="balanceOpen"
        v-model:selected-device="selectedDevice"
        :devices="devices"
        :queries="displayedBalances"
        :built-in-rules="builtInRules"
        :custom-rules="customRules"
        :loading="loading"
        :querying="querying"
        :manual-balance-opening="manualBalanceOpening"
        :rules-loading="rulesLoading"
        :rules-loaded="rulesLoaded"
        :rules-error="rulesError"
        @query="startBalance"
        @edit-manual-balance="openManualBalance"
        @edit-rules="openRuleEditor()"
        @edit-built-in-rules="openBuiltInRuleEditor"
        @edit-rule="openRuleEditor"
        @refresh-rules="loadRules"
      />
    </div>

    <Dialog
      :open="!!dangerousDefinition"
      @update:open="(open) => { if (!open) dangerousDefinition = null }"
    >
      <DialogContent class="sm:max-w-[460px]">
        <DialogHeader>
          <DialogTitle>{{ dangerousTitle }}</DialogTitle>
        </DialogHeader>
        <form @submit.prevent="confirmDangerous">
          <FieldGroup class="gap-4">
            <Field>
              <FieldLabel for="danger-device" required>{{ t('commandCenter.view.device') }}</FieldLabel>
              <Select v-model="dangerForm.device">
                <SelectTrigger id="danger-device" class="w-full">
                  <SelectValue />
                </SelectTrigger>
                <SelectContent>
                  <SelectItem v-for="device in devices" :key="device.id" :value="device.id">{{ device.name || device.id }}</SelectItem>
                </SelectContent>
              </Select>
            </Field>
            <Field v-if="dangerousDefinition?.name === 'switch'">
              <FieldLabel for="danger-target" required>{{ t('commandCenter.view.profileOrIccid') }}</FieldLabel>
              <Input id="danger-target" v-model="dangerForm.target" />
            </Field>
            <template v-if="dangerousDefinition?.name === 'vocall'">
              <Field>
                <FieldLabel for="danger-phone" required>{{ t('commandCenter.view.phoneNumber') }}</FieldLabel>
                <Input id="danger-phone" v-model="dangerForm.phone" />
              </Field>
              <Field>
                <FieldLabel for="danger-duration">{{ t('commandCenter.view.callSeconds') }}</FieldLabel>
                <NumberField id="danger-duration" v-model="dangerForm.duration" class="w-40" :min="1" :max="300" />
              </Field>
            </template>
          </FieldGroup>
        </form>
        <DialogFooter>
          <Button variant="outline" @click="dangerousDefinition = null">{{ t('common.cancel') }}</Button>
          <Button class="danger-execute" @click="confirmDangerous">{{ t('commandCenter.view.reviewAndExecute') }}</Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>

    <RuleEditorDrawer
      :model-value="rulesOpen"
      :built-in="builtInRules"
      :custom="customRules"
      :initial-rule="selectedRule"
      :initial-tab="rulesInitialTab"
      :saving="savingRule"
      :loading="rulesLoading"
      :loaded="rulesLoaded"
      :error="rulesError"
      :deleting-id="deletingRuleID"
      @update:model-value="updateRulesOpen"
      @save="saveRule"
      @delete="deleteRule"
      @restore="restoreBuiltInRule"
      @refresh="loadRules"
    />

    <ManualBalanceDialog
      v-model="manualBalanceOpen"
      :device="manualBalanceDevice"
      :existing="manualBalanceDialogExisting || undefined"
      :saving="manualBalanceSaving"
      :clearing="manualBalanceClearing"
      @save="saveManualBalance"
      @clear="clearManualBalance"
    />
  </div>
</template>

<style scoped>
.commands-page { min-width: 0; min-height: 0; }
.commands-layout {
  min-width: 0;
  height: calc(100dvh - 112px);
  min-height: 540px;
  border-block: 1px solid var(--ui-border);
  display: grid;
  grid-template-columns: minmax(0, 1fr) clamp(300px, 25vw, 360px);
}
.danger-execute { background: var(--ui-warning); color: #fff; }
.danger-execute:hover { background: color-mix(in srgb, var(--ui-warning) 88%, #000); }
@media (max-width: 1023px) {
  .commands-layout { height: auto; min-height: 0; grid-template-columns: minmax(0, 1fr); overflow: visible; }
  .commands-layout :deep(.chat-shell) { height: max(34rem, 76dvh); }
}
@media (max-width: 640px) {
  .commands-layout :deep(.chat-shell) { height: max(38rem, 78dvh); }
}
</style>
