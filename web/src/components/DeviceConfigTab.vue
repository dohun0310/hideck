<script setup lang="ts">
import { computed, onBeforeUnmount, ref } from 'vue'
import { t } from '../i18n'
import { RefreshCwIcon, RouterIcon, SaveIcon, Trash2Icon } from '@lucide/vue'
import type { DeviceConfigDTO, DeviceOverviewItem, DiscoveredDevice } from '../types/api'
import { devicesService } from '../services/devices'
import { normalizeManagedDeviceBackend } from '../utils/deviceBackend'
import { bindingLabel, pcscBinding, readerLabel, rebindableReaders } from '../utils/pcscBinding'
import MBNPanel from './MBNPanel.vue'
import { Accordion, AccordionContent, AccordionItem, AccordionTrigger } from './ui/accordion'
import { Button } from './ui/button'
import { Input } from './ui/input'
import { message } from './ui/message'
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from './ui/select'
import { ToggleGroup, ToggleGroupItem } from './ui/toggle-group'

const props = defineProps<{
  editConfig: DeviceConfigDTO | null
  deviceStatus?: DeviceOverviewItem | null
  saving: boolean
  deleting: boolean
  retryingPin: boolean
}>()

const emit = defineEmits<{
  save: []
  delete: []
  retryPin: []
}>()

const activeControlDevice = computed(() => props.deviceStatus?.control_device || props.editConfig?.control_device)
const activeInterface = computed(() => props.deviceStatus?.interface || props.editConfig?.interface)
const activeATPort = computed(() => props.deviceStatus?.at_port || props.editConfig?.at_port)
const activeUsbPath = computed(() => props.deviceStatus?.usb_path || props.editConfig?.usb_path)

const configuredBackend = computed(() => String(props.editConfig?.device_backend || '').toLowerCase())
const isManagedBackend = computed(
  () => normalizeManagedDeviceBackend(configuredBackend.value) !== null
)
const isPCSCBackend = computed(() => configuredBackend.value === 'pcsc')
const expandedSettings = ref<string[]>([])
const discovered = ref<DiscoveredDevice[]>([])
const discovering = ref(false)
const readers = computed(() => rebindableReaders(discovered.value, props.editConfig?.id || ''))
let discoverRequest = 0
onBeforeUnmount(() => { discoverRequest++ })

async function discoverReaders() {
  const request = ++discoverRequest
  discovered.value = []
  discovering.value = true
  const result = await devicesService.listDiscovered(true)
  if (request !== discoverRequest) return
  discovering.value = false
  if (!result.ok) {
    message.error(result.error.message)
    return
  }
  discovered.value = result.data.devices
  if (result.data.pcscError) {
    message.warning(t('deviceSmsScreens.devices.readerDiscoveryFailed', { error: result.data.pcscError }))
  }
}

function rebindReader(key: string) {
  const reader = readers.value.find((item) => item.discovery_key === key)
  if (reader && props.editConfig) Object.assign(props.editConfig, pcscBinding(reader))
}
</script>

<template>
  <section class="config-workspace">
    <header class="config-workspace-header">
      <div class="config-heading-icon" aria-hidden="true">
        <RouterIcon class="size-[22px]" />
      </div>
      <div>
        <span>DEVICE CONFIGURATION</span>
        <h2>{{ t('deviceOps.config.title') }}</h2>
        <p>{{ t('deviceOps.config.subtitle') }}</p>
      </div>
    </header>

    <div v-if="editConfig" class="config-form-surface">
      <div class="config-columns">
        <section>
          <h3>{{ t('deviceOps.config.basic') }}</h3>
          <div class="config-field">
            <label>{{ t('deviceOps.config.deviceName') }}</label>
            <Input v-model="editConfig.name" :placeholder="t('deviceOps.config.displayName')" />
          </div>
          <div class="config-field">
            <label>{{ t('deviceOps.config.deviceId') }}</label>
            <Input v-model="editConfig.id" disabled />
          </div>
          <div class="config-field">
            <label>{{ isPCSCBackend ? t('deviceOps.config.readerName') : t('deviceOps.fields.imeiBinding') }}</label>
            <Input :model-value="isPCSCBackend ? editConfig.pcsc_reader_name : editConfig.modem_imei" disabled :placeholder="t('deviceOps.config.autoBound')" />
          </div>
          <div v-if="isPCSCBackend" class="config-field" :title="editConfig.pcsc_usb_path">
            <label>{{ t('deviceOps.config.readerBinding') }}</label>
            <!-- Nothing is ever selected here, so the box always shows the binding that Save will write. -->
            <Select
              model-value=""
              :disabled="saving"
              @update:open="(open: boolean) => open && discoverReaders()"
              @update:model-value="(key: unknown) => rebindReader(String(key))"
            >
              <SelectTrigger class="w-full" :aria-label="t('deviceOps.config.readerBinding')">
                <SelectValue :placeholder="bindingLabel(editConfig.pcsc_reader_name, editConfig.pcsc_usb_path)" />
              </SelectTrigger>
              <SelectContent>
                <SelectItem
                  v-for="reader in readers"
                  :key="reader.discovery_key"
                  :value="reader.discovery_key"
                  :title="pcscBinding(reader).pcsc_usb_path"
                >{{ readerLabel(reader) }}</SelectItem>
                <p v-if="!readers.length" class="px-2 py-1.5 text-sm text-muted-foreground" role="status">
                  {{ discovering ? t('deviceOps.add.probing') : t('deviceOps.config.noReaderAvailable') }}
                </p>
              </SelectContent>
            </Select>
          </div>

          <h3>{{ t('deviceOps.config.autoPorts') }}</h3>
          <div class="config-field">
            <label>{{ t('deviceOps.fields.controlDevice') }}</label>
            <Input :model-value="activeControlDevice || ''" disabled :placeholder="t('deviceOps.config.autoDetected')" />
          </div>
          <div v-if="!isPCSCBackend" class="config-field">
            <label>{{ t('deviceOps.fields.atPort') }}</label>
            <Input :model-value="activeATPort || ''" disabled :placeholder="t('deviceOps.config.autoDetected')" />
          </div>
        </section>

        <section>
          <h3>{{ t('deviceOps.config.protocol') }}</h3>
          <div class="config-protocol-field">
          <div>
              <strong>{{ t('deviceOps.config.runMode') }}</strong>
              <small>{{ t('deviceOps.config.runModeHint') }}</small>
          </div>
          <ToggleGroup
            v-if="isManagedBackend"
            v-model="editConfig.device_backend"
            type="single"
            required
            variant="outline"
            size="sm"
            :disabled="saving"
            :aria-label="t('deviceOps.config.runMode')"
          >
            <ToggleGroupItem value="qmi">QMI</ToggleGroupItem>
            <ToggleGroupItem value="mbim">MBIM</ToggleGroupItem>
          </ToggleGroup>
          <Select v-else v-model="editConfig.device_backend" disabled>
            <SelectTrigger class="w-[120px]" :aria-label="t('deviceOps.config.runMode')">
              <SelectValue />
            </SelectTrigger>
            <SelectContent>
              <SelectItem v-if="isPCSCBackend" value="pcsc">PC/SC</SelectItem>
              <SelectItem value="at">AT</SelectItem>
            </SelectContent>
          </Select>
        </div>

          <div v-if="!isPCSCBackend" class="config-field">
            <label>{{ t('deviceOps.fields.netIface') }}</label>
            <Input :model-value="activeInterface || ''" disabled :placeholder="t('deviceOps.config.autoDetected')" />
          </div>
          <div class="config-field">
            <label>{{ t('deviceOps.fields.usbPath') }}</label>
            <Input :model-value="activeUsbPath || ''" disabled :placeholder="t('deviceOps.config.autoDetected')" />
          </div>
          <div v-if="isPCSCBackend" class="config-field">
            <label>{{ t('deviceOps.fields.simPinEnv') }}</label>
            <Input v-model="editConfig.sim_pin_env" :placeholder="t('deviceOps.fields.simPinEnvPlaceholder')" />
          </div>
        </section>
      </div>

      <p class="config-notice">{{ t('deviceOps.config.notice') }}</p>
      <footer class="config-actions">
        <Button variant="outline" class="text-destructive hover:text-destructive" :loading="deleting" @click="emit('delete')">
          <Trash2Icon v-if="!deleting" class="size-4" aria-hidden="true" />
          {{ t('deviceOps.config.delete') }}
        </Button>
        <div class="config-primary-actions">
          <Button v-if="isPCSCBackend" variant="outline" class="text-[var(--ui-warning)] hover:text-[var(--ui-warning)]" :loading="retryingPin" :disabled="saving" @click="emit('retryPin')">
            <RefreshCwIcon v-if="!retryingPin" class="size-4" aria-hidden="true" />
            {{ t('deviceOps.config.retryPin') }}
          </Button>
          <Button :loading="saving" :disabled="retryingPin" @click="emit('save')">
            <SaveIcon v-if="!saving" class="size-4" aria-hidden="true" />
            {{ t('deviceOps.config.save') }}
          </Button>
        </div>
      </footer>
    </div>
    <Accordion v-if="editConfig && !isPCSCBackend" v-model="expandedSettings" type="multiple" :unmount-on-hide="false" class="mbn-settings">
      <AccordionItem value="mbn" class="border-b-0">
        <AccordionTrigger class="mbn-settings-trigger">
          <span class="mbn-entry">
            <span class="mbn-entry-copy">
              <strong>{{ t('deviceOps.config.mbnTitle') }}</strong>
              <small>{{ t('deviceOps.config.mbnHint') }}</small>
            </span>
            <span class="mbn-entry-action">{{ expandedSettings.includes('mbn') ? t('deviceOps.config.collapse') : t('deviceOps.config.expand') }}</span>
          </span>
        </AccordionTrigger>
        <AccordionContent class="mbn-settings-content">
          <MBNPanel :device-id="editConfig.id" />
        </AccordionContent>
      </AccordionItem>
    </Accordion>
  </section>
</template>

<style scoped>
.config-workspace { container-type: inline-size; }
.config-workspace-header { padding-bottom: 8px; display: flex; align-items: center; gap: 12px; }
.config-heading-icon { width: 44px; height: 44px; display: grid; place-items: center; border: 1px solid var(--ui-border); border-radius: var(--ui-radius-md); color: var(--ui-primary); font-size: 22px; }
.config-workspace-header span { color: var(--ui-primary); font: 700 var(--ui-font-caption) ui-monospace, SFMono-Regular, Menlo, monospace; letter-spacing: .15em; }
.config-workspace-header h2 { margin: 3px 0 0; color: var(--ui-text); font-size: 20px; font-weight: 650; }
.config-workspace-header p { margin: 3px 0 0; color: var(--ui-text-muted); font-size: var(--ui-font-body-sm); }

.config-form-surface { min-width: 0; border-top: 1px solid var(--ui-border); }
.config-columns { display: grid; grid-template-columns: repeat(2, minmax(0, 1fr)); gap: 0 14px; }
.config-columns > section { min-width: 0; padding: 10px 0; }
.config-columns h3 { margin: 0 0 14px; color: var(--ui-text); font-size: var(--ui-font-body); font-weight: 650; }
.config-columns h3:not(:first-child) { margin-top: 14px; padding-top: 8px; border-top: 1px solid var(--ui-border-muted); }
.config-field { margin-top: 13px; }
.config-field label { display: block; margin-bottom: 5px; color: var(--ui-text-muted); font: 700 var(--ui-font-caption) ui-monospace, SFMono-Regular, Menlo, monospace; letter-spacing: .08em; }
.config-protocol-field { min-height: 62px; padding: 11px 12px; display: flex; align-items: center; justify-content: space-between; gap: 12px; border: 1px solid var(--ui-border); border-radius: var(--ui-radius-md); background: var(--ui-surface-muted); }
.config-protocol-field strong { display: block; color: var(--ui-text); font-size: var(--ui-font-body-sm); }
.config-protocol-field small { display: block; margin-top: 2px; color: var(--ui-text-muted); font-size: var(--ui-font-caption); }
.config-notice { margin: 0; padding: 8px; border-top: 1px solid var(--ui-border); border-bottom: 1px solid var(--ui-border); background: color-mix(in srgb, var(--ui-warning) 6%, var(--ui-surface)); color: var(--ui-text-muted); font-size: var(--ui-font-body-sm); }
.mbn-settings { margin-top: 10px; border-block: 1px solid var(--ui-border); }
.mbn-settings :deep(.mbn-settings-trigger) { min-height: 48px; padding: 8px 0; align-items: center; line-height: 1.5; border-radius: 0; color: var(--ui-text); }
.mbn-settings :deep(.mbn-settings-trigger:hover) { background: var(--ui-surface-muted); text-decoration: none; }
.mbn-settings :deep(.mbn-settings-trigger:focus-visible) { outline: 2px solid var(--ui-accent); outline-offset: -3px; }
.mbn-settings :deep(.mbn-settings-content) { padding: 10px 0; border-top: 1px solid var(--ui-border); }
.mbn-entry { display: flex; flex: 1; align-items: center; gap: 12px; min-width: 0; text-align: left; }
.mbn-entry-copy { display: grid; flex: 1; gap: 4px; min-width: 0; }
.mbn-entry-copy strong { color: var(--ui-text); font-size: var(--ui-font-body); font-weight: 650; }
.mbn-entry-copy small { color: var(--ui-text-muted); font-size: var(--ui-font-body-sm); font-weight: 400; }
.mbn-entry-action { margin: 0 12px; color: var(--ui-text-muted); font-size: var(--ui-font-body-sm); font-weight: 400; }
.config-actions { padding: 8px 0; display: flex; align-items: center; justify-content: space-between; gap: 12px; border-top: 1px solid var(--ui-border); }
.config-actions button { min-height: 44px; }
.config-primary-actions { display: flex; align-items: center; gap: 10px; }

@container (max-width: 660px) {
  .config-columns { grid-template-columns: minmax(0, 1fr); }
  .config-columns > section { padding: 8px 0; }
  .config-columns > section + section { border-top: 1px solid var(--ui-border); border-left: 0; }
  .mbn-settings :deep(.mbn-settings-trigger), .mbn-settings :deep(.mbn-settings-content) { padding: 8px 0; }
}

@container (max-width: 520px) {
  .config-workspace-header { align-items: flex-start; }
  .config-protocol-field { align-items: stretch; flex-direction: column; }
  .config-actions { align-items: stretch; flex-direction: column-reverse; }
  .config-actions button { width: 100%; min-height: 44px; }
  .config-primary-actions { width: 100%; flex-direction: column-reverse; }
  .mbn-entry-action { display: none; }
}
</style>