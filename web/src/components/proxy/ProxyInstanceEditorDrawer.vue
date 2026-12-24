<script setup lang="ts">
import { t } from '../../i18n'
import type { ProxyDevice, ProxyInstance, ProxyMode } from '../../types/api'
import { Button } from '../ui/button'
import { Input } from '../ui/input'
import { PasswordInput } from '../ui/input-group'
import { NumberField } from '../ui/number-field'
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '../ui/select'
import type { SelectModelValue } from '../ui/select'
import { Sheet, SheetContent, SheetFooter, SheetHeader, SheetTitle } from '../ui/sheet'
import { Switch } from '../ui/switch'

defineProps<{
  devices: readonly ProxyDevice[]
  editing: boolean
  modeOptions: readonly { label: string; value: ProxyMode }[]
  saving: boolean
}>()

defineEmits<{ save: [] }>()

const open = defineModel<boolean>({ required: true })
const form = defineModel<ProxyInstance>('form', { required: true })

function selectDevice(value: SelectModelValue) {
  form.value.device_id = typeof value === 'string' ? value : ''
}

function selectMode(value: SelectModelValue) {
  if (value === 'socks5' || value === 'http') form.value.mode = value
}

function setListenPort(value: number | undefined) {
  if (value !== undefined) form.value.listen_port = value
}
</script>

<template>
  <Sheet v-model:open="open">
    <SheetContent class="w-[min(92vw,560px)] gap-0 sm:max-w-none" :aria-describedby="undefined">
      <SheetHeader class="border-b pr-12">
        <SheetTitle>{{ editing ? t('proxyTraffic.instanceEditor.editTitle') : t('proxyTraffic.instanceEditor.addTitle') }}</SheetTitle>
      </SheetHeader>

      <div class="proxy-editor min-h-0 flex-1 overflow-y-auto px-4 pt-4">
        <section>
          <header><span></span><h3>{{ t('proxyTraffic.instanceEditor.basicSettings') }}</h3></header>

          <div class="proxy-editor-grid">
            <label>
              <span>{{ t('proxyTraffic.instanceEditor.instanceId') }}</span>
              <Input v-model="form.id" :disabled="editing" :placeholder="t('proxyTraffic.instanceEditor.uniqueId')" />
            </label>
            <label>
              <span>{{ t('proxyTraffic.instanceEditor.name') }}</span>
              <Input v-model="form.name" :placeholder="t('proxyTraffic.instanceEditor.displayName')" />
            </label>
          </div>

          <div class="proxy-editor-field">
            <label for="proxy-instance-device"><span>{{ t('proxyTraffic.instanceEditor.boundDevice') }}</span></label>
            <Select :model-value="form.device_id" @update:model-value="selectDevice">
              <SelectTrigger id="proxy-instance-device" class="w-full">
                <SelectValue :placeholder="t('proxyTraffic.instanceEditor.selectDevice')" />
              </SelectTrigger>
              <SelectContent>
                <SelectItem v-for="device in devices" :key="device.id" :value="device.id">{{ `${device.name} (${device.interface})` }}</SelectItem>
              </SelectContent>
            </Select>
          </div>

          <div class="proxy-editor-field">
            <label for="proxy-instance-mode"><span>{{ t('proxyTraffic.instanceEditor.proxyMode') }}</span></label>
            <Select :model-value="form.mode" @update:model-value="selectMode">
              <SelectTrigger id="proxy-instance-mode" class="w-full">
                <SelectValue :placeholder="t('proxyTraffic.instanceEditor.selectProxyMode')" />
              </SelectTrigger>
              <SelectContent>
                <SelectItem v-for="option in modeOptions" :key="option.value" :value="option.value">{{ option.label }}</SelectItem>
              </SelectContent>
            </Select>
          </div>

          <div class="proxy-editor-grid">
            <label>
              <span>{{ t('proxyTraffic.instanceEditor.listenAddress') }}</span>
              <Input v-model="form.listen_addr" placeholder="0.0.0.0" />
            </label>
            <div class="proxy-editor-field">
              <label for="proxy-instance-port"><span>{{ t('proxyTraffic.instanceEditor.listenPort') }}</span></label>
              <NumberField id="proxy-instance-port" :model-value="form.listen_port" :min="1" :max="65535" class="w-full" @update:model-value="setListenPort" />
            </div>
          </div>

          <div class="proxy-editor-toggle">
            <div><strong>{{ t('proxyTraffic.instanceEditor.enableInstance') }}</strong><small>{{ t('proxyTraffic.instanceEditor.enableInstanceHint') }}</small></div>
            <Switch v-model="form.enabled" :aria-label="t('proxyTraffic.instanceEditor.enableInstance')" />
          </div>
        </section>

        <section>
          <header class="is-auth"><span></span><h3>{{ t('proxyTraffic.instanceEditor.authSettings') }}</h3></header>
          <div class="proxy-editor-toggle">
            <div><strong>{{ t('proxyTraffic.instanceEditor.enableAuth') }}</strong><small>{{ t('proxyTraffic.instanceEditor.enableAuthHint') }}</small></div>
            <Switch v-model="form.auth_enabled" :aria-label="t('proxyTraffic.instanceEditor.enableAuth')" />
          </div>

          <div v-if="form.auth_enabled" class="proxy-editor-grid">
            <label>
              <span>{{ t('proxyTraffic.instanceEditor.username') }}</span>
              <Input v-model="form.username" :placeholder="t('proxyTraffic.instanceEditor.usernamePlaceholder')" />
            </label>
            <label>
              <span>{{ t('proxyTraffic.instanceEditor.password') }}</span>
              <PasswordInput v-model="form.password" :placeholder="t('proxyTraffic.instanceEditor.passwordPlaceholder')" />
            </label>
          </div>
        </section>
      </div>

      <SheetFooter class="proxy-editor-footer border-t">
        <Button variant="outline" @click="open = false">{{ t('common.cancel') }}</Button>
        <Button :loading="saving" @click="$emit('save')">{{ t('common.save') }}</Button>
      </SheetFooter>
    </SheetContent>
  </Sheet>
</template>

<style scoped>
.proxy-editor { display: grid; gap: 24px; padding-bottom: 24px; }
.proxy-editor section { display: grid; gap: 16px; }
.proxy-editor header { min-height: 29px; display: flex; align-items: center; gap: 8px; border-bottom: 1px solid var(--ui-border); }
.proxy-editor header > span { width: 3px; height: 16px; border-radius: 2px; background: var(--ui-primary); }
.proxy-editor header.is-auth > span { background: var(--ui-warning); }
.proxy-editor h3 { margin: 0; color: var(--ui-text); font-size: 13px; font-weight: 700; }
.proxy-editor-grid { display: grid; grid-template-columns: repeat(2, minmax(0, 1fr)); gap: 16px; }
.proxy-editor label,
.proxy-editor-field { min-width: 0; display: grid; gap: 6px; }
.proxy-editor label > span { color: var(--ui-text-muted); font: 700 var(--ui-font-caption) ui-monospace, SFMono-Regular, Menlo, monospace; letter-spacing: .06em; text-transform: uppercase; }
.proxy-editor-toggle { min-height: 66px; padding: 12px; display: flex; align-items: center; justify-content: space-between; gap: 16px; border: 1px solid var(--ui-border); border-radius: var(--ui-radius-lg); background: var(--ui-surface-muted); }
.proxy-editor-toggle div { min-width: 0; display: grid; gap: 3px; }
.proxy-editor-toggle strong { color: var(--ui-text); font-size: 13px; }
.proxy-editor-toggle small { color: var(--ui-text-muted); font-size: var(--ui-font-body-sm); }
.proxy-editor-footer { flex-direction: row; justify-content: flex-end; gap: 8px; }

@media (max-width: 560px) {
  .proxy-editor-grid { grid-template-columns: minmax(0, 1fr); }
  .proxy-editor-footer > [data-slot="button"] { min-height: 44px; flex: 1; }
}
</style>
