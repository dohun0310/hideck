<script setup lang="ts">
import { computed } from 'vue'
import { EyeIcon, EyeOffIcon } from '@lucide/vue'
import type { DeviceOverviewItem } from '../types/api'
import { useSensitiveVisibility } from '../composables/useSensitiveVisibility'
import { copyToClipboard } from '../utils/clipboard'
import { activeEsimProfileDisplayName } from './deviceOverviewActiveEsim'
import { t } from '../i18n'
import { Button } from './ui/button'

type IdentityFact = Readonly<{
  key: string
  label: string
  value: string
  copyable?: boolean
  sensitive?: boolean
  tone?: 'default' | 'status'
}>

type IdentityFactInput = Omit<IdentityFact, 'value'> & Readonly<{
  value: unknown
}>

const props = defineProps<{
  device: DeviceOverviewItem | null
  simOperatorDisplay: string
  simOperatorCountryCode: string
  e911Starting: boolean
}>()

const emit = defineEmits<{
  'setup-e911': []
}>()

const showSensitive = useSensitiveVisibility()

const backendLabel = computed(() => {
  const backend = props.device?.backend_mode
  if (backend === 'qmi') return 'QMI'
  if (backend === 'mbim') return 'MBIM'
  if (backend === 'pcsc') return 'PC/SC'
  if (backend === 'at') return 'AT'
  return 'Auto'
})

const flightModeEnabled = computed(() => {
  if (props.device?.vowifi_active) return true
  const mode = props.device?.modem?.operating_mode
  return mode === 0 || mode === 4
})

const identityFacts = computed<readonly IdentityFact[]>(() => {
  const facts: IdentityFact[] = [
    createFact({ key: 'imei', label: 'IMEI', value: props.device?.modem?.imei, sensitive: true, copyable: true }),
    createFact({ key: 'iccid', label: 'ICCID', value: props.device?.modem?.iccid, sensitive: true, copyable: true }),
    createFact({ key: 'imsi', label: 'IMSI', value: props.device?.modem?.imsi, sensitive: true, copyable: true }),
    createFact({ key: 'phone', label: t('devices.localNumber'), value: props.device?.local_phone, sensitive: true, copyable: true }),
    createFact({ key: 'operator', label: t('devices.homeOperator'), value: props.simOperatorDisplay, copyable: true }),
    createFact({ key: 'firmware', label: t('devices.firmware'), value: props.device?.modem?.firmware, copyable: true })
  ]
  const esimName = activeEsimProfileDisplayName(props.device)
  if (esimName) facts.push(createFact({ key: 'esim', label: t('devices.currentEsim'), value: esimName, copyable: true }))
  facts.push(
    createFact({ key: 'flight', label: t('devices.flightMode'), value: flightModeEnabled.value ? t('devices.on') : t('devices.off'), tone: 'status' }),
    createFact({ key: 'backend', label: t('devices.backend'), value: backendLabel.value, tone: 'status' })
  )
  return Object.freeze(facts)
})

function createFact({ key, label, value, ...options }: IdentityFactInput): IdentityFact {
  return Object.freeze({
    key,
    label,
    value: String(value ?? '').trim() || t('common.unavailable'),
    ...options
  })
}

function copyFact(fact: IdentityFact) {
  if (!fact.copyable || fact.value === t('common.unavailable')) return
  void copyToClipboard(fact.value, t('deviceOps.identity.copied', { label: fact.label }))
}
</script>

<template>
  <section class="device-overview-identity">
    <header class="identity-header">
      <div>
        <h3>{{ t('devices.identity') }}</h3>
        <p>{{ t('devices.identityHint') }}</p>
      </div>
      <button
        type="button"
        class="identity-visibility"
        :aria-label="showSensitive ? t('devices.hideSensitive') : t('devices.showSensitive')"
        :aria-pressed="showSensitive"
        :title="showSensitive ? t('devices.hideSensitive') : t('devices.showSensitive')"
        @click="showSensitive = !showSensitive"
      >
        <EyeIcon v-if="showSensitive" aria-hidden="true" />
        <EyeOffIcon v-else aria-hidden="true" />
      </button>
    </header>

    <dl class="identity-grid">
      <div v-for="fact in identityFacts" :key="fact.key" class="identity-fact">
        <dt>{{ fact.label }}</dt>
        <dd>
          <span
            v-if="fact.key === 'operator'"
            class="identity-operator"
            :title="fact.value"
          >
            <span
              v-if="simOperatorCountryCode"
              class="fi identity-flag"
              :class="`fi-${simOperatorCountryCode}`"
              aria-hidden="true"
            />
            <button type="button" @click="copyFact(fact)">{{ fact.value }}</button>
          </span>
          <button
            v-else-if="fact.copyable"
            type="button"
            class="identity-value is-copyable"
            :class="{ 'is-sensitive': fact.sensitive && !showSensitive }"
            :title="fact.sensitive && !showSensitive ? '' : fact.value"
            :aria-label="t('deviceOps.identity.copyAria', { label: fact.label })"
            @click="copyFact(fact)"
          >
            {{ fact.value }}
          </button>
          <span v-else class="identity-value" :class="{ 'is-status': fact.tone === 'status' }">
            {{ fact.value }}
          </span>
        </dd>
      </div>

      <div v-if="device?.red_pocket_network" class="identity-fact identity-e911">
        <dt>Red Pocket · {{ device.red_pocket_network }}</dt>
        <dd>
          <a
            class="text-primary hover:underline"
            href="https://help.redpocket.com/what-is-wifi-calling-and-can-i-use-it-with-my-red-pocket-service"
            target="_blank"
            rel="noopener noreferrer"
          >{{ t('deviceOps.identity.redPocketSetup') }}</a>
        </dd>
      </div>
      <div v-else-if="device?.e911_setup_available" class="identity-fact identity-e911">
        <dt>{{ t('deviceOps.identity.e911') }}</dt>
        <dd>
          <Button
            size="sm"
            variant="outline"
            :loading="e911Starting"
            @click="emit('setup-e911')"
          >
            {{ t('deviceOps.identity.setAddress') }}
          </Button>
        </dd>
      </div>
    </dl>
  </section>
</template>

<style scoped>
.device-overview-identity { min-width: 0; padding-top: 8px; border-top: 1px solid var(--ui-border); }
.device-overview-identity.is-wide { grid-column: 1 / -1; }
.identity-header { display: flex; align-items: center; justify-content: space-between; gap: 8px; padding-bottom: 6px; }
.identity-header h3 { margin: 0; font-size: var(--ui-font-title); font-weight: 650; }
.identity-header p { margin: 2px 0 0; color: var(--ui-text-muted); font-size: var(--ui-font-body-sm); }
.identity-visibility { width: 44px; height: 44px; flex: 0 0 44px; display: grid; place-items: center; color: var(--ui-text-muted); cursor: pointer; }
.identity-visibility svg { width: 18px; height: 18px; }
.identity-grid { display: grid; grid-template-columns: repeat(auto-fit, minmax(min(100%, 240px), 1fr)); gap: 0 16px; margin: 0; }
.identity-fact { display: grid; grid-template-columns: minmax(76px, .8fr) minmax(0, 1.2fr); align-items: baseline; gap: 4px 8px; min-width: 0; padding: 5px 0; border-bottom: 1px solid var(--ui-border-muted); }
.identity-fact dt { color: var(--ui-text-muted); font-size: var(--ui-font-caption); }
.identity-fact dd { min-width: 0; margin: 0; }
.identity-value, .identity-operator { color: var(--ui-text); font: var(--ui-font-body-sm) ui-monospace, SFMono-Regular, Menlo, monospace; font-variant-numeric: tabular-nums; overflow-wrap: anywhere; }
.identity-value.is-copyable, .identity-operator button { min-width: 0; max-width: 100%; text-align: start; cursor: copy; }
.identity-value.is-copyable:hover, .identity-operator button:hover, .identity-visibility:hover { color: var(--ui-primary); text-decoration: underline; text-underline-offset: 3px; }
.identity-value.is-sensitive { filter: blur(5px); user-select: none; }
.identity-operator { display: inline-flex; align-items: center; gap: 6px; }
.identity-flag { flex: 0 0 18px; height: 12px; }
@media (max-width: 600px) {
  .identity-value.is-copyable, .identity-operator button { min-height: 44px; }
}
</style>
