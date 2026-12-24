<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { Button } from '../ui/button'
import { Input } from '../ui/input'
import { PasswordInput } from '../ui/input-group'
import { message } from '../ui/message'
import QrcodeVue from 'qrcode.vue'
import { ShieldCheckIcon } from '@lucide/vue'
import { systemService, type TwoFactorChange, type TwoFactorSetup } from '../../services/system'
import { useAuthStore } from '../../stores/auth'
import { t } from '../../i18n'

const auth = useAuthStore()
const enabled = ref<boolean | null>(null)
const setup = ref<TwoFactorSetup | null>(null)
const code = ref('')
const password = ref('')
const busy = ref(false)

const validCode = () => /^\d{6}$/.test(code.value)

async function load() {
  const result = await systemService.getTwoFactor()
  if (!result.ok) {
    message.error(result.error.message || t('settingsMain.twoFactor.loadFailed'))
    return
  }
  enabled.value = result.data.enabled
}

async function startSetup() {
  busy.value = true
  const result = await systemService.setupTwoFactor()
  busy.value = false
  if (!result.ok) {
    message.error(result.error.message || t('settingsMain.twoFactor.setupFailed'))
    return
  }
  setup.value = result.data
  code.value = ''
}

function cancelSetup() {
  setup.value = null
  code.value = ''
}

function applyChange(change: TwoFactorChange, successMessage: string) {
  auth.applyToken(change.token)
  enabled.value = change.enabled
  setup.value = null
  code.value = ''
  password.value = ''
  message.success(successMessage)
}

async function enable() {
  if (!validCode()) {
    message.warning(t('settingsMain.twoFactor.needCode'))
    return
  }
  busy.value = true
  const result = await systemService.enableTwoFactor(code.value)
  busy.value = false
  if (!result.ok) {
    message.error(result.error.message || t('settingsMain.twoFactor.invalidCode'))
    return
  }
  applyChange(result.data, t('settingsMain.twoFactor.enabledMessage'))
}

async function disable() {
  if (!password.value || !validCode()) {
    message.warning(t('settingsMain.twoFactor.needPasswordAndCode'))
    return
  }
  busy.value = true
  const result = await systemService.disableTwoFactor(password.value, code.value)
  busy.value = false
  if (!result.ok) {
    message.error(result.error.message || t('settingsMain.twoFactor.disableFailed'))
    return
  }
  applyChange(result.data, t('settingsMain.twoFactor.disabledMessage'))
}

onMounted(load)
</script>

<template>
  <section class="two-factor" aria-labelledby="two-factor-title">
    <div class="two-factor-heading">
      <h3 id="two-factor-title">{{ t('settingsMain.twoFactor.title') }}</h3>
      <span v-if="enabled !== null" class="two-factor-state" :class="{ 'is-on': enabled }">
        <ShieldCheckIcon v-if="enabled" aria-hidden="true" />
        {{ enabled ? t('settingsMain.twoFactor.on') : t('settingsMain.twoFactor.off') }}
      </span>
    </div>
    <p class="two-factor-hint">{{ t('settingsMain.twoFactor.hint') }}</p>

    <template v-if="enabled === false && !setup">
      <Button variant="outline" :loading="busy" @click="startSetup">{{ t('settingsMain.twoFactor.setUp') }}</Button>
    </template>

    <form v-else-if="enabled === false && setup" class="two-factor-setup" @submit.prevent="enable">
      <ol>
        <li>{{ t('settingsMain.twoFactor.stepScan') }}</li>
        <li>{{ t('settingsMain.twoFactor.stepCode') }}</li>
      </ol>
      <div class="two-factor-qr">
        <QrcodeVue :value="setup.provisioning_uri" :size="168" level="M" render-as="svg" />
      </div>
      <div class="two-factor-field">
        <span class="two-factor-label">{{ t('settingsMain.twoFactor.secret') }}</span>
        <code class="two-factor-secret">{{ setup.secret }}</code>
      </div>
      <div class="two-factor-field">
        <label for="two-factor-code">{{ t('settingsMain.twoFactor.code') }}</label>
        <Input id="two-factor-code" v-model.trim="code" inputmode="numeric" autocomplete="one-time-code" maxlength="6" :placeholder="t('settingsMain.twoFactor.codePlaceholder')" />
      </div>
      <div class="two-factor-actions">
        <Button variant="outline" @click="cancelSetup">{{ t('common.cancel') }}</Button>
        <Button type="submit" :loading="busy">{{ t('settingsMain.twoFactor.confirm') }}</Button>
      </div>
    </form>

    <form v-else-if="enabled" class="two-factor-setup" @submit.prevent="disable">
      <div class="two-factor-field">
        <label for="two-factor-password">{{ t('settingsMain.security.currentPassword') }}</label>
        <PasswordInput id="two-factor-password" v-model="password" autocomplete="current-password" />
      </div>
      <div class="two-factor-field">
        <label for="two-factor-disable-code">{{ t('settingsMain.twoFactor.code') }}</label>
        <Input id="two-factor-disable-code" v-model.trim="code" inputmode="numeric" autocomplete="one-time-code" maxlength="6" :placeholder="t('settingsMain.twoFactor.codePlaceholder')" />
      </div>
      <p class="two-factor-hint">{{ t('settingsMain.twoFactor.recovery') }}</p>
      <div class="two-factor-actions">
        <Button type="submit" variant="outline" class="text-destructive" :loading="busy">{{ t('settingsMain.twoFactor.turnOff') }}</Button>
      </div>
    </form>
  </section>
</template>

<style scoped>
.two-factor {
  display: grid;
  gap: 10px;
  margin-top: 20px;
  padding-top: 20px;
  border-top: 1px solid var(--ui-border);
}

.two-factor-heading {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
}

.two-factor-heading h3 {
  margin: 0;
  color: var(--ui-text);
  font-size: var(--ui-font-body);
  font-weight: 650;
}

.two-factor-state {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  color: var(--ui-text-muted);
  font-size: var(--ui-font-caption);
  font-weight: 600;
}

.two-factor-state.is-on { color: var(--ui-success); }
.two-factor-state svg { width: 14px; height: 14px; }

.two-factor-hint {
  margin: 0;
  color: var(--ui-text-muted);
  font-size: var(--ui-font-body-sm);
  line-height: 1.5;
}

.two-factor-setup { display: grid; gap: 12px; }
.two-factor-setup ol { margin: 0; padding-inline-start: 18px; color: var(--ui-text); font-size: var(--ui-font-body-sm); line-height: 1.6; }

.two-factor-qr {
  justify-self: start;
  padding: 8px;
  border: 1px solid var(--ui-border);
  border-radius: var(--ui-radius-md);
  background: #fff;
  line-height: 0;
}

.two-factor-secret {
  overflow-wrap: anywhere;
  font-family: var(--ui-font-mono, ui-monospace, monospace);
  font-size: var(--ui-font-body-sm);
  user-select: all;
}

.two-factor-field { display: grid; gap: 6px; }
.two-factor-field label, .two-factor-label { color: var(--ui-text-muted); font-size: var(--ui-font-body-sm); font-weight: 600; }

.two-factor-actions { display: flex; justify-content: flex-end; gap: 8px; }
</style>
