<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { t } from '../i18n'
import { devicesService } from '../services/devices'
import type { OperatorCandidate, OperatorSelection, OperatorSelectionRAT } from '../types/api'
import { useDevicesStore } from '../stores/devices'
import { Button } from './ui/button'
import { Dialog, DialogContent, DialogHeader, DialogTitle } from './ui/dialog'
import { message } from './ui/message'

const props = defineProps<{
  modelValue: boolean
  deviceId: string
}>()

const emit = defineEmits<{
  'update:modelValue': [value: boolean]
  'updated': []
}>()

const devicesStore = useDevicesStore()
const loading = ref(false)
const currentSelection = ref<OperatorSelection | null>(null)
const lastNotifiedScanKey = ref('')

const scanState = computed(() => {
  if (!props.deviceId) return null
  return devicesStore.getOperatorScan(props.deviceId)
})
const scanning = computed(() => scanState.value?.status === 'running')
const candidates = computed<OperatorCandidate[]>(() => scanState.value?.candidates || [])
const scanMessage = computed(() => scanState.value?.message || '')
const scanError = computed(() => (scanState.value?.retryable ? '' : (scanState.value?.error || '')))
const scanRetryable = computed(() => !!scanState.value?.retryable)

function handleDialogModelUpdate(value: boolean) {
  emit('update:modelValue', value)
}

function firstCandidateRAT(candidate: OperatorCandidate): OperatorSelectionRAT | undefined {
  return candidate.rats?.find(rat => !!rat)
}

function ratDisplay(candidate: OperatorCandidate) {
  const rats = candidate.rats?.filter(Boolean) || []
  return rats.length > 0 ? rats.map(rat => rat.toUpperCase()).join(' / ') : '--'
}

const loadCurrent = async () => {
  if (!props.deviceId) return
  loading.value = true
  try {
    const res = await devicesService.getOperatorSelection(props.deviceId)
    if (!res.ok) throw new Error(res.error.message)
    currentSelection.value = res.data
  } catch (e: any) {
    message.error(e.message || t('deviceOps.operator.loadFailed'))
  } finally {
    loading.value = false
  }
}

const doScan = async () => {
  if (!props.deviceId || scanning.value) return
  try {
    await devicesStore.startOperatorScan(props.deviceId)
  } catch (e: any) {
    message.error(e.message || t('deviceOps.operator.scanFailed'))
  }
}

const setModeAuto = async () => {
  loading.value = true
  try {
    const res = await devicesService.setOperatorSelection(props.deviceId, { mode: 'automatic' })
    if (!res.ok) throw new Error(res.error.message)
    message.success(t('deviceOps.operator.autoRestored'))
    emit('updated')
    await loadCurrent()
  } catch (e: any) {
    message.error(e.message || t('deviceOps.operator.setFailed'))
  } finally {
    loading.value = false
  }
}

const setModeManual = async (candidate: OperatorCandidate) => {
  loading.value = true
  try {
    const rat = firstCandidateRAT(candidate)
    const res = await devicesService.setOperatorSelection(props.deviceId, {
      mode: 'manual',
      plmn: candidate.plmn,
      includes_pcs_digit: candidate.includes_pcs_digit,
      rat
    })
    if (!res.ok) throw new Error(res.error.message)
    message.success(t('deviceOps.operator.locked', { plmn: candidate.plmn }))
    emit('updated')
    await loadCurrent()
  } catch (e: any) {
    message.error(e.message || t('deviceOps.operator.setFailed'))
  } finally {
    loading.value = false
  }
}

watch(() => props.modelValue, (val) => {
  if (val) {
    loadCurrent()
    if (props.deviceId) {
      void devicesStore.resumeOperatorScan(props.deviceId)
    }
  }
})

watch(scanState, (next) => {
  if (!next || !props.modelValue) return
  const notifyKey = `${next.scan_id}:${next.status}`
  if (notifyKey === lastNotifiedScanKey.value) return
  if (next.status === 'complete') {
    message.success(t('deviceOps.operator.scanDone'))
  } else if (next.status === 'failed' && next.retryable) {
    message.warning(next.message || t('deviceOps.operator.scanTimeout'))
  }
  lastNotifiedScanKey.value = notifyKey
})
</script>

<template>
  <Dialog :open="modelValue" @update:open="handleDialogModelUpdate">
    <DialogContent class="w-[min(500px,92vw)] max-w-none sm:max-w-none max-h-[calc(100dvh-2rem)] overflow-y-auto">
      <DialogHeader>
        <DialogTitle>{{ t('deviceOps.operator.title') }}</DialogTitle>
      </DialogHeader>
      <div class="mt-2 text-sm text-[var(--ui-muted)]">
        <!-- 当前状态 -->
        <div class="bg-[var(--ui-surface-muted)] rounded-[var(--ui-radius-lg)] p-4 mb-4 border border-[var(--ui-border)]">
          <div class="flex justify-between items-center mb-2">
            <span class="font-medium text-[var(--ui-text)]">{{ t('deviceOps.operator.currentMode') }}</span>
            <span class="px-2 py-0.5 rounded-[var(--ui-radius-sm)] text-xs font-medium" 
              :class="currentSelection?.mode === 'automatic' ? 'bg-blue-100 text-blue-700 dark:bg-blue-500/20 dark:text-blue-300' : 'bg-amber-100 text-amber-700 dark:bg-amber-500/20 dark:text-amber-300'">
              {{ currentSelection?.mode === 'automatic' ? t('deviceOps.operator.automatic') : t('deviceOps.operator.manualLock') }}
            </span>
          </div>
          <div v-if="currentSelection?.mode === 'manual'" class="flex justify-between items-center">
            <span class="text-[var(--ui-muted)]">{{ t('deviceOps.operator.lockedPlmn') }}</span>
            <span class="font-mono text-[var(--ui-text)]">{{ currentSelection.plmn || '--' }}</span>
          </div>
        </div>

        <div class="flex gap-3 mb-4">
          <Button variant="outline" @click="doScan" :loading="scanning" class="flex-1">
            {{ scanning ? t('deviceOps.operator.scanning') : t('deviceOps.operator.scan') }}
          </Button>
          <Button variant="outline" @click="setModeAuto" :disabled="loading || currentSelection?.mode === 'automatic'" class="flex-1">
            {{ t('deviceOps.operator.restoreAuto') }}
          </Button>
        </div>

        <div v-if="scanning || scanMessage || scanError" class="mb-4 rounded-[var(--ui-radius-lg)] border px-3 py-2 text-xs"
          :class="scanError ? (scanRetryable ? 'border-amber-200 bg-amber-50 text-amber-700 dark:border-amber-500/20 dark:bg-amber-500/10 dark:text-amber-300' : 'border-red-200 bg-red-50 text-red-700 dark:border-red-500/20 dark:bg-red-500/10 dark:text-red-300') : 'border-blue-200 bg-blue-50 text-blue-700 dark:border-blue-500/20 dark:bg-blue-500/10 dark:text-blue-300'">
          {{ scanError || scanMessage }}
        </div>

        <!-- 扫描结果列表 -->
        <div v-if="candidates.length > 0" class="border border-[var(--ui-border)] rounded-[var(--ui-radius-lg)] overflow-hidden divide-y divide-[var(--ui-border)] max-h-[300px] overflow-y-auto">
          <div v-for="c in candidates" :key="`${c.plmn}-${ratDisplay(c)}`" 
            class="p-3 flex items-center justify-between hover:bg-[var(--ui-selected)] transition-colors cursor-pointer group"
            @click="setModeManual(c)"
          >
            <div>
              <div class="font-medium text-[var(--ui-text)] flex items-center gap-2">
                {{ c.operator_name || c.short_name || t('deviceOps.operator.unknownNetwork') }}
                <span v-if="c.status === 'current'" class="text-xs px-1.5 py-0.5 rounded-full bg-[var(--ui-success-surface)] text-[var(--ui-success)] font-bold border border-[color-mix(in_srgb,var(--ui-success)_28%,var(--ui-border))]">{{ t('deviceOps.operator.current') }}</span>
                <span v-else-if="c.status === 'forbidden'" class="text-xs px-1.5 py-0.5 rounded-full bg-red-100 text-red-700 dark:bg-red-500/20 dark:text-red-300 font-bold border border-red-200 dark:border-red-500/30">{{ t('deviceOps.operator.forbidden') }}</span>
              </div>
              <div class="text-xs text-[var(--ui-muted)] font-mono mt-0.5">
                {{ c.plmn }} • {{ ratDisplay(c) }}
              </div>
            </div>
            <div>
              <Button variant="link" size="sm" class="opacity-0 group-hover:opacity-100 transition-opacity">
                {{ t('deviceOps.operator.lock') }}
              </Button>
            </div>
          </div>
        </div>
        <div v-else-if="scanning" class="py-8 text-center text-[var(--ui-muted)] flex flex-col items-center justify-center space-y-3">
          <span>{{ t('deviceOps.operator.searching') }}</span>
        </div>
        <div v-else-if="scanRetryable" class="py-8 text-center text-amber-600 dark:text-amber-300 flex flex-col items-center justify-center space-y-3">
          <span>{{ scanMessage || t('deviceOps.operator.scanTimeout') }}</span>
        </div>
      </div>
    </DialogContent>
  </Dialog>
</template>