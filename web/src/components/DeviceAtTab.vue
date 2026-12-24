<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { t } from '../i18n'
import { CodeIcon, DownloadIcon, SendIcon, TriangleAlertIcon } from '@lucide/vue'
import { AT_TEMPLATES } from '../constants/atTemplates'
import { devicesService } from '../services/devices'
import { formatDeviceTime } from '../utils/deviceTime'
import { createDeviceRequestScope } from '../utils/deviceRequestScope'
import StatusLight from './StatusLight.vue'
import { Button } from './ui/button'
import type { ComboboxOptionGroup } from './ui/combobox'
import { ComboboxSelect } from './ui/combobox'
import { Input } from './ui/input'

const props = defineProps<{
  deviceId: string
  backendMode?: string
  atPort?: string
  running?: boolean
}>()

const atCmd = ref('')
const atTemplate = ref('')
const atTimeoutMs = ref(10000)
const atSending = ref(false)
const atHistory = ref<Array<{ ts: number; cmd: string; ok: boolean; response: string }>>([])
const requestScope = createDeviceRequestScope(props.deviceId)

const atTemplates = AT_TEMPLATES
const atTemplateOptions = computed<ComboboxOptionGroup[]>(() => atTemplates.map(group => ({
  label: group.label,
  options: group.items.map(item => ({ label: item.label, value: item.value }))
})))
const quickCommands = computed(() => AT_TEMPLATES[0]?.items.slice(0, 4) || [])
const hasATPort = computed(() => String(props.atPort || '').trim().length > 0)
const canUseATTerminal = computed(() => Boolean(props.running) && hasATPort.value)
const unavailableTitle = computed(() => {
  if (!props.running) return t('deviceOps.at.notRunning')
  if (!hasATPort.value) return t('deviceOps.at.noPort')
  return t('deviceOps.at.unavailable')
})
const unavailableDescription = computed(() => {
  if (!props.running) {
    return t('deviceOps.at.notRunningDesc')
  }
  if (!hasATPort.value && props.backendMode === 'qmi') {
    return t('deviceOps.at.qmiNoPortDesc')
  }
  if (!hasATPort.value) {
    return t('deviceOps.at.noPortDesc')
  }
  return t('deviceOps.at.tryLaterDesc')
})

watch(
  () => atTemplate.value,
  (v) => {
    const cmd = String(v || '').trim()
    if (cmd) atCmd.value = cmd
  }
)

watch(() => props.deviceId, (deviceId) => {
  requestScope.invalidate(deviceId)
  atCmd.value = ''
  atTemplate.value = ''
  atSending.value = false
  atHistory.value = []
})

async function sendAT() {
  const cmd = String(atCmd.value || '').trim()
  if (!cmd) return
  const deviceId = props.deviceId
  const requestToken = requestScope.begin(deviceId)
  atSending.value = true
  atCmd.value = '' // 清空输入框
  try {
    const result = await devicesService.sendAT(deviceId, {
      cmd: cmd,
      timeout_ms: atTimeoutMs.value || 10000
    })
    if (!requestScope.isCurrent(requestToken, props.deviceId)) return
    if (!result.ok) throw new Error(result.error.message || t('deviceOps.requestError'))
    atHistory.value.push({
      ts: Date.now(),
      cmd,
      ok: result.data.ok,
      response: result.data.response
    })
  } catch (e: unknown) {
    if (!requestScope.isCurrent(requestToken, props.deviceId)) return
    atHistory.value.push({
      ts: Date.now(),
      cmd,
      ok: false,
      response: e instanceof Error ? e.message : t('deviceOps.requestError')
    })
  } finally {
    if (requestScope.isCurrent(requestToken, props.deviceId)) {
      atSending.value = false
    }
  }
}

function clearATHistory() {
  atHistory.value = []
}

function selectQuickCommand(command: string) {
  atCmd.value = command
}

function exportATHistory() {
  if (atHistory.value.length === 0) return
  const content = atHistory.value.map((entry) => [
    `[${formatDeviceTime(entry.ts, { clientClock: true })}] > ${entry.cmd}`,
    `${entry.ok ? 'RESPONSE' : 'ERROR'}\n${entry.response}`
  ].join('\n')).join('\n\n')
  const url = URL.createObjectURL(new Blob([content], { type: 'text/plain;charset=utf-8' }))
  const anchor = document.createElement('a')
  anchor.href = url
  anchor.download = `${props.deviceId}-at-session.txt`
  anchor.click()
  URL.revokeObjectURL(url)
}
</script>

<template>
  <section class="at-workspace">
    <header class="at-workspace-header">
      <div class="at-terminal-status">
        <div class="at-terminal-icon" aria-hidden="true">
          <CodeIcon class="size-[21px]" />
        </div>
        <div>
          <h2>{{ atPort || t('deviceOps.at.portUnavailable') }}</h2>
          <p>
            <StatusLight :tone="canUseATTerminal ? 'success' : 'danger'" size="sm" :animated="canUseATTerminal" />
            {{ canUseATTerminal ? t('common.connected') : unavailableTitle }}
          </p>
        </div>
      </div>
      <div class="at-header-actions">
        <Button variant="outline" :disabled="atHistory.length === 0" @click="exportATHistory">
          <DownloadIcon class="size-4" aria-hidden="true" />
          {{ t('deviceOps.at.export') }}
        </Button>
        <Button variant="outline" :disabled="atHistory.length === 0" @click="clearATHistory">{{ t('deviceOps.at.clear') }}</Button>
      </div>
    </header>

    <template v-if="!canUseATTerminal">
      <div class="at-unavailable-state">
        <TriangleAlertIcon class="size-12 text-orange-400 mb-4" aria-hidden="true" />
        <div class="text-lg font-bold text-orange-700 dark:text-orange-400">{{ unavailableTitle }}</div>
        <div class="text-sm text-orange-600 dark:text-orange-300 mt-2 text-center max-w-md">
          {{ unavailableDescription }}
        </div>
      </div>
    </template>
    
    <template v-else>
      <p class="at-session-notice">{{ t('deviceOps.at.sessionNotice') }}</p>

      <div class="at-terminal-output" aria-live="polite" :aria-label="t('deviceOps.at.outputAria')">
      <div v-if="atHistory.length === 0 && !atSending" class="at-terminal-empty">
        <span>HiDeck AT Console</span>
        <small>{{ t('deviceOps.at.emptyHint') }}</small>
      </div>
      <div v-for="(h, i) in atHistory" :key="h.ts + h.cmd + i" class="at-terminal-entry">
        <div class="at-terminal-command"><span>&gt;</span>{{ h.cmd }}</div>
        <pre :class="{ 'is-error': !h.ok }">{{ h.response }}</pre>
        <small>{{ h.ok ? t('deviceOps.at.response') : t('deviceOps.at.error') }} · {{ formatDeviceTime(h.ts, { clientClock: true }) }}</small>
      </div>

      <div v-if="atSending" class="at-terminal-pending">
        <span /><span /><span />
        <small>{{ t('deviceOps.at.waiting') }}</small>
      </div>
      </div>

    <div class="at-command-composer">
      <div class="space-y-1">
        <div class="text-xs font-bold text-[var(--ui-muted)] uppercase tracking-wider">{{ t('deviceOps.at.templates') }}</div>
        <ComboboxSelect
          :model-value="atTemplate"
          :options="atTemplateOptions"
          clearable
          :placeholder="t('deviceOps.at.templatePlaceholder')"
          :aria-label="t('deviceOps.at.templates')"
          @update:model-value="atTemplate = String($event ?? '')"
        />
      </div>

      <div class="space-y-1">
        <div class="text-xs font-bold text-[var(--ui-muted)] uppercase tracking-wider">{{ t('deviceOps.at.command') }}</div>
        <Input
          v-model="atCmd"
          :placeholder="t('deviceOps.at.commandPlaceholder')"
          :aria-label="t('deviceOps.at.command')"
          @keyup.enter="sendAT"
          :disabled="atSending"
        />
      </div>

      <div class="space-y-1">
        <div class="text-xs font-bold text-[var(--ui-muted)] uppercase tracking-wider">{{ t('deviceOps.timeoutMs') }}</div>
        <Input v-model.number="atTimeoutMs" type="number" inputmode="numeric" placeholder="10000" :aria-label="t('deviceOps.timeoutMs')" />
      </div>

      <div class="space-y-1 self-end at-send-action">
        <div class="text-xs font-bold text-[var(--ui-muted)] uppercase tracking-wider opacity-0 select-none">{{ t('deviceOps.at.action') }}</div>
        <div class="flex items-center justify-end gap-2">
          <Button :loading="atSending" :disabled="!atCmd" @click="sendAT">
            <SendIcon v-if="!atSending" class="size-4" aria-hidden="true" />
            {{ t('deviceOps.send') }}
          </Button>
        </div>
      </div>
      <div class="at-quick-command-row">
        <span>{{ t('deviceOps.at.quick') }}</span>
        <button v-for="item in quickCommands" :key="item.value" type="button" @click="selectQuickCommand(item.value)">
          {{ item.value }}
        </button>
      </div>
      </div>
    </template>
  </section>
</template>

<style scoped>
.at-workspace { min-width: 0; container-type: inline-size; }

.at-workspace-header,
.at-terminal-status,
.at-terminal-status p,
.at-header-actions,
.at-quick-command-row {
  display: flex;
  align-items: center;
}

.at-workspace-header {
  padding: 0 0 8px;
  flex-wrap: wrap;
  justify-content: space-between;
  gap: 18px;
  border-bottom: 1px solid var(--ui-border);
}

.at-terminal-status { gap: 8px; }
.at-header-actions { flex-wrap: wrap; gap: 6px; }
.at-terminal-icon { width: 42px; height: 42px; display: grid; place-items: center; border: 1px solid var(--ui-border); border-radius: var(--ui-radius-md); color: var(--ui-primary); font-size: 21px; }
.at-terminal-status span { color: var(--ui-primary); font: 700 var(--ui-font-caption) ui-monospace, SFMono-Regular, Menlo, monospace; letter-spacing: .14em; }
.at-terminal-status h2 { margin: 3px 0 0; color: var(--ui-text); font: 600 15px ui-monospace, SFMono-Regular, Menlo, monospace; }
.at-terminal-status p { margin: 4px 0 0; gap: 6px; color: var(--ui-text-muted); font-size: var(--ui-font-caption); }

.at-session-notice {
  margin: 8px 0 0;
  padding: 9px 11px;
  border: 1px solid color-mix(in srgb, var(--ui-primary) 22%, var(--ui-border));
  border-radius: var(--ui-radius-md);
  background: color-mix(in srgb, var(--ui-primary) 5%, transparent);
  color: var(--ui-text-muted);
  font-size: var(--ui-font-body-sm);
}

.at-unavailable-state { margin: 8px 0; padding: 14px 8px; display: flex; align-items: center; justify-content: center; flex-direction: column; border: 1px solid color-mix(in srgb, var(--ui-warning) 30%, var(--ui-border)); border-radius: var(--ui-radius-lg); background: color-mix(in srgb, var(--ui-warning) 6%, var(--ui-surface)); }

.at-terminal-output {
  position: relative;
  height: 360px;
  margin: 8px 0 0;
  padding: 16px;
  overflow: auto;
  border: 1px solid var(--ui-border);
  border-radius: var(--ui-radius-md);
  background: var(--ui-console);
  color: var(--ui-console-text);
  font: var(--ui-font-body-sm)/1.6 ui-monospace, SFMono-Regular, Menlo, monospace;
}

.at-terminal-empty { position: absolute; inset: 0; display: grid; place-content: center; gap: 5px; color: var(--ui-console-muted); text-align: center; }
.at-terminal-empty span { color: var(--ui-accent); font-size: 13px; }
.at-terminal-entry { padding-bottom: 16px; }
.at-terminal-command { display: flex; gap: 8px; color: var(--ui-console-text); overflow-wrap: anywhere; }
.at-terminal-command span { color: var(--ui-accent); }
.at-terminal-entry pre { margin: 5px 0 0; color: color-mix(in srgb, var(--ui-console-text) 72%, var(--ui-console-muted)); font: inherit; white-space: pre-wrap; overflow-wrap: anywhere; }
.at-terminal-entry pre.is-error { color: var(--ui-danger); }
.at-terminal-entry small { color: var(--ui-console-muted); }
.at-terminal-pending { display: flex; align-items: center; gap: 5px; color: var(--ui-accent); }
.at-terminal-pending > span { width: 5px; height: 5px; border-radius: 50%; background: currentColor; animation: at-pending 1.1s ease-in-out infinite; }
.at-terminal-pending > span:nth-child(2) { animation-delay: 120ms; }
.at-terminal-pending > span:nth-child(3) { animation-delay: 240ms; }
.at-terminal-pending small { margin-left: 5px; color: var(--ui-console-muted); }

.at-command-composer { padding: 8px 0; display: grid; grid-template-columns: 200px minmax(180px, 1fr) 110px auto; gap: 12px; }
.at-quick-command-row { grid-column: 1 / -1; flex-wrap: wrap; gap: 7px; color: var(--ui-text-muted); font-size: var(--ui-font-caption); }
.at-quick-command-row button { min-height: 28px; padding: 0 9px; border: 1px solid var(--ui-border); border-radius: var(--ui-radius-md); background: var(--ui-surface); color: var(--ui-text-muted); font: var(--ui-font-caption) ui-monospace, SFMono-Regular, Menlo, monospace; cursor: pointer; }

@keyframes at-pending { 0%, 100% { opacity: .35; transform: translateY(0); } 50% { opacity: 1; transform: translateY(-2px); } }

@container (max-width: 660px) {
  .at-command-composer { grid-template-columns: minmax(0, 1fr) 110px; }
  .at-command-composer > div:first-child { grid-column: 1 / -1; }
}

@container (max-width: 520px) {
  .at-workspace-header { align-items: flex-start; flex-direction: column; }
  .at-terminal-output { height: 300px; margin: 8px 0 0; padding: 12px; }
  .at-session-notice { margin: 8px 0 0; }
  .at-command-composer { padding: 8px 0; grid-template-columns: minmax(0, 1fr); }
  .at-command-composer > div:first-child,
  .at-quick-command-row { grid-column: auto; }
  .at-send-action button { width: 100%; min-height: 44px; }
}

@media (prefers-reduced-motion: reduce) {
  .at-terminal-pending > span { animation: none; opacity: .7; }
}
</style>