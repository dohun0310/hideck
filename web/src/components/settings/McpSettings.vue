<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { t } from '../../i18n'
import { Button } from '../ui/button'
import { Dialog, DialogContent, DialogDescription, DialogFooter, DialogHeader, DialogTitle } from '../ui/dialog'
import { Input } from '../ui/input'
import { MessageBox } from '../ui/message-box'
import { Switch } from '../ui/switch'
import { mcpService, type McpToken } from '../../services/mcp'
import type { McpClientId } from '../../services/mcp-clients'
import { errorMessage } from '../../services/http'
import { formatDeviceDateTime } from '../../utils/deviceTime'
import { copyToClipboard } from '../../utils/clipboard'
import McpClientSetup from './McpClientSetup.vue'
import McpDiagnostics from './McpDiagnostics.vue'

const enabled = ref(false)
const loading = ref(true)
const saving = ref(false)
const creating = ref(false)
const revoking = ref('')
const deleting = ref('')
const error = ref('')
const name = ref('')
const nameInput = ref<InstanceType<typeof Input>>()
const nameError = ref('')
const tokens = ref<McpToken[]>([])
const secret = ref('')
const showSecret = ref(false)
const selectedClient = ref<McpClientId>('codex')
const endpoint = computed(() => `${window.location.origin}/mcp`)
const diagnosticsKey = computed(() => JSON.stringify([enabled.value, tokens.value.map(token => [token.id, token.revoked_at])]))

async function load() {
  loading.value = true
  error.value = ''
  try {
    const [settings, list] = await Promise.all([mcpService.settings(), mcpService.tokens()])
    enabled.value = settings.enabled
    tokens.value = list
  } catch (cause) { error.value = errorMessage(cause, t('settingsIntegrations.mcp.loadFailed')) }
  finally { loading.value = false }
}
async function toggle(value: string | number | boolean) {
  saving.value = true
  error.value = ''
  try { enabled.value = (await mcpService.configure(Boolean(value))).enabled }
  catch (cause) { error.value = errorMessage(cause, t('settingsIntegrations.mcp.saveFailed')) }
  finally { saving.value = false }
}
async function create() {
  if (creating.value) return
  const tokenName = name.value.trim()
  if (!tokenName) {
    nameError.value = t('settingsIntegrations.mcp.nameRequired')
    nameInput.value?.focus()
    return
  }
  nameError.value = ''
  creating.value = true
  error.value = ''
  try {
    const created = await mcpService.createToken(tokenName)
    tokens.value = [created.token, ...tokens.value]
    secret.value = created.secret
    showSecret.value = true
    name.value = ''
  } catch (cause) { error.value = errorMessage(cause, t('settingsIntegrations.mcp.createFailed')) }
  finally { creating.value = false }
}
async function revoke(id: string) {
  revoking.value = id
  error.value = ''
  try {
    await mcpService.revokeToken(id)
    tokens.value = tokens.value.map(token => token.id === id ? { ...token, revoked_at: new Date().toISOString() } : token)
  } catch (cause) { error.value = errorMessage(cause, t('settingsIntegrations.mcp.revokeFailed')) }
  finally { revoking.value = '' }
}
async function deleteToken(token: McpToken) {
  const message = token.revoked_at
    ? t('settingsIntegrations.mcp.deleteRevokedConfirm', { name: token.name })
    : t('settingsIntegrations.mcp.deleteActiveConfirm', { name: token.name })
  try {
    await MessageBox.confirm(message, t('settingsIntegrations.mcp.deleteTitle'), {
      confirmButtonText: t('common.delete'), cancelButtonText: t('common.cancel'), type: 'warning'
    })
  } catch (cause) {
    if (cause !== 'cancel' && cause !== 'close') error.value = errorMessage(cause, t('settingsIntegrations.mcp.deleteConfirmFailed'))
    return
  }
  deleting.value = token.id
  error.value = ''
  try {
    await mcpService.deleteToken(token.id)
    tokens.value = tokens.value.filter(item => item.id !== token.id)
  } catch (cause) { error.value = errorMessage(cause, t('settingsIntegrations.mcp.deleteFailed')) }
  finally { deleting.value = '' }
}
async function copy(value: string) {
  error.value = ''
  if (!await copyToClipboard(value)) error.value = t('settingsIntegrations.mcp.copyFailed')
}
onMounted(load)
</script>

<template>
  <section class="mcp-settings" aria-labelledby="mcp-settings-title" :aria-busy="loading">
    <div class="mcp-heading">
      <div><h2 id="mcp-settings-title">{{ t('settingsIntegrations.mcp.title') }}</h2><p>{{ t('settingsIntegrations.mcp.description') }}</p></div>
      <Switch :model-value="enabled" :loading="saving" :disabled="loading || saving" :aria-label="t('settingsIntegrations.mcp.enableAria')" class="shrink-0" @update:model-value="toggle" />
    </div>
    <p v-if="error" class="mcp-error" role="alert">{{ error }} <Button v-if="!loading" variant="ghost" size="sm" @click="load">{{ t('settingsIntegrations.mcp.reload') }}</Button></p>
    <p v-if="loading" role="status">{{ t('settingsIntegrations.mcp.loading') }}</p>
    <template v-else>
      <label class="mcp-label" for="mcp-endpoint">{{ t('settingsIntegrations.mcp.endpointStatus', { status: enabled ? t('settingsIntegrations.mcp.enabled') : t('settingsIntegrations.mcp.disabled') }) }}</label>
      <div class="mcp-row"><Input id="mcp-endpoint" :model-value="endpoint" readonly /><Button variant="outline" @click="copy(endpoint)">{{ t('settingsIntegrations.mcp.copyEndpoint') }}</Button></div>
      <p class="mcp-help">{{ t('settingsIntegrations.mcp.permissionsHelp') }}</p>
      <form @submit.prevent="create">
        <label class="mcp-label" for="mcp-token-name">{{ t('settingsIntegrations.mcp.tokenName') }} <span class="mcp-required">{{ t('settingsIntegrations.mcp.required') }}</span></label>
        <div class="mcp-row">
          <Input id="mcp-token-name" ref="nameInput" v-model="name" :aria-label="t('settingsIntegrations.mcp.newTokenName')" aria-required="true" :aria-invalid="!!nameError" :aria-describedby="nameError ? 'mcp-token-name-error' : undefined" :placeholder="t('settingsIntegrations.mcp.namePlaceholder')" :disabled="creating" @input="nameError = ''" />
          <Button type="submit" :loading="creating" :disabled="loading || creating">{{ t('settingsIntegrations.mcp.createToken') }}</Button>
        </div>
        <p v-if="nameError" id="mcp-token-name-error" class="mcp-name-error" role="alert">{{ nameError }}</p>
      </form>
      <ul class="mcp-token-list" :aria-label="t('settingsIntegrations.mcp.tokenList')">
        <li v-for="token in tokens" :key="token.id">
          <div><strong>{{ token.name }}</strong><code>{{ token.prefix }}…</code><small>{{ formatDeviceDateTime(token.created_at) }} · {{ token.revoked_at ? t('settingsIntegrations.mcp.revoked') : t('settingsIntegrations.mcp.active') }}</small></div>
          <div class="mcp-token-actions">
            <Button v-if="!token.revoked_at" variant="outline" :loading="revoking === token.id" :disabled="!!revoking || !!deleting" :aria-label="t('settingsIntegrations.mcp.revokeNamed', { name: token.name })" @click="revoke(token.id)">{{ t('settingsIntegrations.mcp.revoke') }}</Button>
            <Button variant="outline" class="text-destructive" :loading="deleting === token.id" :disabled="!!revoking || !!deleting" :aria-label="t('settingsIntegrations.mcp.deleteNamed', { name: token.name })" @click="deleteToken(token)">{{ t('common.delete') }}</Button>
          </div>
        </li>
      </ul>
      <p v-if="!tokens.length" class="mcp-help">{{ t('settingsIntegrations.mcp.noTokens') }}</p>
      <McpClientSetup v-model="selectedClient" :endpoint="endpoint" />
      <McpDiagnostics :key="diagnosticsKey" />
    </template>
    <Dialog v-model:open="showSecret">
      <DialogContent :close-on-click-outside="false" class="max-h-[calc(100dvh-2rem)] overflow-y-auto sm:max-w-[620px]" @closed="secret = ''">
        <DialogHeader>
          <DialogTitle>{{ t('settingsIntegrations.mcp.saveToken') }}</DialogTitle>
          <DialogDescription>{{ t('settingsIntegrations.mcp.secretHelp') }}</DialogDescription>
        </DialogHeader>
        <div class="min-w-0">
          <Input :model-value="secret" readonly :aria-label="t('settingsIntegrations.mcp.newToken')" />
          <div class="mcp-row mcp-secret-actions"><Button variant="outline" @click="copy(secret)">{{ t('settingsIntegrations.mcp.copyToken') }}</Button></div>
          <p v-if="error" class="mcp-error" role="alert">{{ error }}</p>
          <McpClientSetup v-model="selectedClient" :endpoint="endpoint" :token="secret || undefined" />
        </div>
        <DialogFooter><Button @click="showSecret = false">{{ t('settingsIntegrations.mcp.savedClose') }}</Button></DialogFooter>
      </DialogContent>
    </Dialog>
  </section>
</template>

<style scoped>
.mcp-settings { min-width: 0; }
.mcp-heading, .mcp-row, .mcp-token-list li { display: flex; align-items: center; gap: 12px; }
.mcp-heading { justify-content: space-between; margin-bottom: 16px; }
.mcp-heading h2 { color: var(--ui-text); font-size: var(--ui-font-title); font-weight: var(--ui-font-weight-title); }
.mcp-heading > div { min-width: 0; }
h3 { color: var(--ui-text); font-size: 18px; font-weight: 700; }
p, small { color: var(--ui-text-muted); }
.mcp-label { display: block; margin-bottom: 8px; font-weight: 600; }
.mcp-help { margin: 12px 0 16px; font-size: 13px; line-height: 1.6; }
.mcp-required { color: var(--ui-text-muted); font-size: 13px; font-weight: 400; }
.mcp-name-error { margin-top: 8px; color: var(--destructive); font-size: 13px; line-height: 1.6; }
.mcp-error { color: var(--destructive); margin-bottom: 12px; }
.mcp-token-list { margin: 16px 0; }
.mcp-token-list li { justify-content: space-between; padding: 12px 0; border-bottom: 1px solid var(--ui-border); }
.mcp-token-list li > div:first-child { display: grid; min-width: 0; gap: 4px; overflow-wrap: anywhere; }
.mcp-token-list .mcp-token-actions { display: flex; flex-shrink: 0; flex-wrap: wrap; gap: 8px; }
code { font-family: var(--font-mono, monospace); }
.mcp-secret-actions { margin-top: 12px; flex-wrap: wrap; }
@media (max-width: 640px) { .mcp-row { flex-wrap: wrap; } .mcp-row > input { flex-basis: 100%; } .mcp-settings :deep([data-slot=button]) { min-height: 44px; } }
</style>
