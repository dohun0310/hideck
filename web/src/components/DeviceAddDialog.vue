<script setup lang="ts">
import { computed, watch } from 'vue'
import { t } from '../i18n'
import type { DeviceConfigDTO, DiscoveredDevice } from '../types/api'
import { isWwanQmiControlPath } from '../utils/deviceBackend'
import { SaveIcon } from '@lucide/vue'
import { Badge } from './ui/badge'
import { Button } from './ui/button'
import { Dialog, DialogContent, DialogFooter, DialogHeader, DialogTitle } from './ui/dialog'
import { Input } from './ui/input'
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from './ui/select'
import { Spinner } from './ui/spinner'

const props = defineProps<{
  modelValue: boolean
  discovering: boolean
  unconfiguredDiscovered: DiscoveredDevice[]
  addSelected: DiscoveredDevice | null
  addConfig: DeviceConfigDTO
  addSaving: boolean
}>()

const emit = defineEmits<{
  'update:modelValue': [value: boolean]
  'select-device': [device: DiscoveredDevice]
  save: []
}>()

function closeDialog() {
  emit('update:modelValue', false)
}

function handleDialogModelUpdate(value: boolean) {
  emit('update:modelValue', value)
}

function discoveryIdentity(d: DiscoveredDevice | null | undefined): string {
  if (!d) return ''
  return String(d.discovery_key || `${d.usb_path || ''}|${d.at_port || ''}`)
}

function isQmiDiscovery(d: DiscoveredDevice | null | undefined): boolean {
  if (!d) return false
  return String(d.mode || '').toLowerCase() === 'qmi'
}

function discoveryModeText(d: DiscoveredDevice | null | undefined): string {
  const mode = String(d?.mode || 'unknown').toLowerCase()
  if (mode === 'qmi') return 'QMI'
  if (mode === 'mbim') return 'MBIM'
  if (mode === 'ecm') return 'ECM'
  if (mode === 'rndis') return 'RNDIS'
  if (mode === 'ncm') return 'NCM'
  if (mode === 'pcsc') return 'PC/SC'
  return 'UNKNOWN'
}

const isQMIBackendOnly = computed(() => {
  const control = props.addSelected?.control_path || props.addConfig?.control_device
  return isWwanQmiControlPath(control) || (isQmiDiscovery(props.addSelected) && Boolean(String(control || '').trim()))
})
const isMBIMBackendOnly = computed(
  () => String(props.addSelected?.mode || '').toLowerCase() === 'mbim'
)
const isPCSCBackendOnly = computed(
  () => String(props.addSelected?.hardware_kind || props.addSelected?.mode || '').toLowerCase() === 'pcsc'
)

watch(
  isQMIBackendOnly,
  (locked) => {
    if (locked && props.addConfig) {
      props.addConfig.device_backend = 'qmi'
    }
  },
  { immediate: true }
)

watch(
  isPCSCBackendOnly,
  (locked) => {
    if (locked && props.addConfig) {
      props.addConfig.device_backend = 'pcsc'
      props.addConfig.esim_transport = 'pcsc'
    }
  },
  { immediate: true }
)

watch(
  isMBIMBackendOnly,
  (locked) => {
    if (locked && props.addConfig) {
      props.addConfig.device_backend = 'mbim'
    }
  },
  { immediate: true }
)
</script>

<template>
  <Dialog :open="modelValue" @update:open="handleDialogModelUpdate">
    <DialogContent class="add-device-dialog w-[min(720px,92vw)] max-w-none sm:max-w-none max-h-[calc(100dvh-2rem)] overflow-y-auto">
      <DialogHeader>
        <DialogTitle>{{ t('deviceOps.add.title') }}</DialogTitle>
      </DialogHeader>
      <div>
        <p class="add-device-hint">{{ t('deviceOps.add.hint') }}</p>
        <div class="add-device-list">
          <div v-if="discovering" class="add-device-empty">
            <Spinner class="mx-auto size-7" />
            <span>{{ t('deviceOps.add.probing') }}</span>
          </div>
          <template v-else>
            <button
              v-for="d in unconfiguredDiscovered"
              :key="discoveryIdentity(d)"
              type="button"
              class="add-device-option"
              :class="{
                'is-selected': discoveryIdentity(addSelected) === discoveryIdentity(d),
                'is-degraded': d.degraded
              }"
              :aria-disabled="!!d.degraded"
              @click="emit('select-device', d)"
            >
              <div class="add-device-option-title">
                <strong>{{ d.reader_name || d.net_interface || '--' }} · {{ d.driver_name || '--' }}</strong>
                <Badge :variant="isQmiDiscovery(d) ? 'success' : 'warning'">{{ discoveryModeText(d) }}</Badge>
              </div>
              <div class="add-device-option-meta">
                <template v-if="d.hardware_kind === 'pcsc'">
                  {{ t('deviceOps.add.card') }}: {{ d.card_present ? t('deviceOps.add.cardInserted') : t('deviceOps.add.cardMissing') }} · ATR: {{ d.atr || '--' }} · USB: {{ d.usb_path || '--' }}
                </template>
                <template v-else>
                  {{ d.control_path }} · AT: {{ d.at_port || '--' }} · IMEI: {{ d.imei || '--' }} · USB: {{ d.usb_path || '--' }}
                </template>
              </div>
              <div v-if="d.degraded" class="add-device-option-warn">
                {{ d.hardware_kind === 'pcsc' ? t('deviceOps.add.noCard') : t('deviceOps.add.noImei') }}
              </div>
            </button>
            <div v-if="unconfiguredDiscovered.length === 0" class="add-device-empty">
              {{ t('deviceOps.add.empty') }}
            </div>
          </template>
        </div>

        <div class="add-device-grid">
          <label class="add-device-field">
            <span>ID</span>
            <Input v-model="addConfig.id" :placeholder="t('deviceOps.add.idPlaceholder')" />
          </label>
          <label v-if="isPCSCBackendOnly" class="add-device-field">
            <span>{{ t('deviceOps.fields.simPinEnv') }}</span>
            <Input v-model="addConfig.sim_pin_env" :placeholder="t('deviceOps.fields.simPinEnvPlaceholder')" />
          </label>
          <label class="add-device-field">
            <span>{{ t('deviceOps.add.name') }}</span>
            <Input v-model="addConfig.name" :placeholder="t('deviceOps.add.namePlaceholder')" />
          </label>
          <label v-if="!isPCSCBackendOnly" class="add-device-field">
            <span>{{ t('deviceOps.fields.imeiBinding') }}</span>
            <Input v-model="addConfig.modem_imei" disabled :placeholder="t('deviceOps.add.imeiPlaceholder')" />
          </label>
          <label class="add-device-field">
            <span>{{ t('deviceOps.fields.usbPath') }}</span>
            <Input v-model="addConfig.usb_path" disabled />
          </label>
          <label v-if="!isPCSCBackendOnly" class="add-device-field">
            <span>{{ t('deviceOps.fields.netIface') }}</span>
            <Input v-model="addConfig.interface" disabled />
          </label>
          <label v-if="!isPCSCBackendOnly" class="add-device-field">
            <span>{{ t('deviceOps.fields.atPort') }}</span>
            <Input v-model="addConfig.at_port" disabled />
          </label>
          <label class="add-device-field">
            <span>{{ t('deviceOps.fields.controlDevice') }}</span>
            <Input v-model="addConfig.control_device" disabled />
          </label>
          <div class="add-device-field add-device-backend">
            <span>{{ t('deviceOps.add.backendMode') }}</span>
            <div class="add-device-backend-row">
              <small>
                {{ isPCSCBackendOnly ? t('deviceOps.add.fixedPcsc')
                   : (isQMIBackendOnly ? t('deviceOps.add.fixedQmi')
                   : (isMBIMBackendOnly ? t('deviceOps.add.fixedMbim')
                   : t('deviceOps.add.backendHint'))) }}
              </small>
              <Select
                v-model="addConfig.device_backend"
                :disabled="isQMIBackendOnly || isMBIMBackendOnly || isPCSCBackendOnly"
              >
                <SelectTrigger class="w-[110px] shrink-0" :aria-label="t('deviceOps.add.backendMode')">
                  <SelectValue placeholder="AT" />
                </SelectTrigger>
                <SelectContent>
                  <SelectItem v-if="!isMBIMBackendOnly && !isPCSCBackendOnly" value="at" :disabled="isQMIBackendOnly">AT</SelectItem>
                  <SelectItem v-if="!isMBIMBackendOnly && !isPCSCBackendOnly" value="qmi" :disabled="!addConfig.control_device">QMI</SelectItem>
                  <SelectItem v-if="isMBIMBackendOnly" value="mbim">MBIM</SelectItem>
                  <SelectItem v-if="isPCSCBackendOnly" value="pcsc">PC/SC</SelectItem>
                </SelectContent>
              </Select>
            </div>
          </div>
        </div>
      </div>
      <DialogFooter>
        <Button variant="outline" @click="closeDialog">{{ t('common.cancel') }}</Button>
        <Button :loading="addSaving" @click="emit('save')">
          <SaveIcon v-if="!addSaving" class="size-4" aria-hidden="true" />
          {{ t('common.save') }}
        </Button>
      </DialogFooter>
    </DialogContent>
  </Dialog>
</template>

<style scoped>
.add-device-hint {
  margin: 0 0 12px;
  color: var(--ui-text-muted);
  font-size: var(--ui-font-body-sm);
}

.add-device-list {
  max-height: 220px;
  padding-right: 2px;
  display: grid;
  gap: 8px;
  overflow: auto;
}

.add-device-empty {
  min-height: 88px;
  display: grid;
  place-content: center;
  gap: 8px;
  color: var(--ui-text-muted);
  font-size: var(--ui-font-body-sm);
  text-align: center;
}

.add-device-option {
  width: 100%;
  padding: 12px 14px;
  border: 1px solid var(--ui-border);
  border-radius: var(--ui-radius-md);
  background: var(--ui-surface-muted);
  color: var(--ui-text);
  text-align: left;
  cursor: pointer;
}

.add-device-option:hover {
  border-color: color-mix(in srgb, var(--ui-primary) 38%, var(--ui-border));
}

.add-device-option.is-selected {
  border-color: color-mix(in srgb, var(--ui-primary) 58%, var(--ui-border));
  background: color-mix(in srgb, var(--ui-primary) 12%, var(--ui-surface));
}

.add-device-option.is-degraded {
  opacity: .78;
  cursor: not-allowed;
}

.add-device-option-title {
  display: flex;
  align-items: center;
  gap: 8px;
}

.add-device-option-title strong {
  min-width: 0;
  font-size: var(--ui-font-body);
  font-weight: 650;
}

.add-device-option-meta,
.add-device-option-warn {
  margin-top: 4px;
  color: var(--ui-text-muted);
  font-size: var(--ui-font-caption);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.add-device-option-warn {
  color: var(--ui-warning);
  white-space: normal;
}

.add-device-grid {
  margin-top: 16px;
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 12px 16px;
}

.add-device-field {
  display: grid;
  gap: 6px;
}

.add-device-field > span {
  color: var(--ui-text-muted);
  font-size: var(--ui-font-caption);
  font-weight: 700;
  letter-spacing: .04em;
}

.add-device-backend-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
}

.add-device-backend-row small {
  color: var(--ui-text-muted);
  font-size: var(--ui-font-caption);
  line-height: 1.4;
}

@media (max-width: 639px) {
  .add-device-grid,
  .add-device-backend-row {
    grid-template-columns: 1fr;
    display: grid;
  }
}
</style>