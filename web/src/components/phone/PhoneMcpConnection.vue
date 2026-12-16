<script setup lang="ts">
import { computed, onBeforeUnmount, ref, watch } from 'vue'
import { usePhoneStore } from '../../stores/phone'
import { mcpService, type McpToken } from '../../services/mcp'
import { errorMessage } from '../../services/http'
import { useMcpAudioBinding } from './useMcpAudioBinding'
import { t } from '../../i18n'

const phone = usePhoneStore()
const open = ref(false)
const tokens = ref<McpToken[]>([])
const tokenId = ref('')
const name = ref(t('calls.mcp.defaultName'))
const binding = useMcpAudioBinding({ service: mcpService, enableMedia: () => phone.enableMedia(), media: () => phone })
const { connection } = binding
const busy = ref(false)
const error = ref('')
const status = computed(() => connection.value && phone.mediaReady ? t('calls.mcp.connected') : t('calls.mcp.connect'))
let synchronization = Promise.resolve()

async function show() {
  open.value = true
  error.value = ''
  busy.value = true
  try {
    tokens.value = (await mcpService.tokens()).filter(token => !token.revoked_at)
    if (connection.value && !tokens.value.some(token => token.id === connection.value?.token_id)) {
      binding.forget()
      error.value = t('calls.mcp.tokenRevoked')
    }
    if (!tokens.value.some(token => token.id === tokenId.value)) tokenId.value = tokens.value[0]?.id || ''
  } catch (cause) { error.value = errorMessage(cause, t('calls.mcp.tokensLoadFailed')) }
  finally { busy.value = false }
}
async function connect() {
  busy.value = true
  error.value = ''
  try {
    await binding.connect({ token_id: tokenId.value, name: name.value.trim() })
  } catch (cause) { error.value = errorMessage(cause, t('calls.mcp.connectFailed')) }
  finally { busy.value = false }
}
async function disconnect() {
  if (!connection.value) return
  busy.value = true
  error.value = ''
  try { await binding.disconnect() }
  catch (cause) { error.value = errorMessage(cause, t('calls.mcp.unbindFailed')) }
  finally { busy.value = false }
}
watch(() => [phone.mediaId, phone.lease, phone.mediaState], () => {
  synchronization = synchronization.then(binding.synchronize).catch(cause => { error.value = errorMessage(cause, t('calls.mcp.updateFailed')) })
})
function pageHide() {
  void binding.pageHide().catch(cause => { console.error('Failed to release the MCP audio binding', errorMessage(cause, 'Request failed')) })
}
window.addEventListener('pagehide', pageHide)
window.addEventListener('pageshow', binding.pageShow)
onBeforeUnmount(() => {
  window.removeEventListener('pagehide', pageHide)
  window.removeEventListener('pageshow', binding.pageShow)
  pageHide()
})
</script>

<template>
  <el-button :type="connection && phone.mediaReady ? 'primary' : 'default'" plain @click="show">{{ status }}</el-button>
  <el-dialog v-model="open" :title="t('calls.mcp.dialogTitle')" width="min(520px, 92vw)">
    <p class="mcp-audio-help">{{ t('calls.mcp.help') }}</p>
    <p v-if="error" class="mcp-audio-error" role="alert">{{ error }}</p>
    <template v-if="connection">
      <p role="status">{{ phone.mediaReady ? t('calls.mcp.audioAuthorized') : t('calls.mcp.audioInterrupted') }} · {{ connection.name }}</p>
      <p class="mcp-audio-id">{{ t('calls.mcp.connectionId') }}<code>{{ connection.id }}</code></p>
      <p class="mcp-audio-help">{{ t('calls.mcp.unbindHint') }}</p>
      <el-button :loading="busy" type="danger" plain @click="disconnect">{{ t('calls.mcp.unbind') }}</el-button>
    </template>
    <el-form v-else label-position="top" @submit.prevent="connect">
      <el-form-item :label="t('calls.mcp.token')"><el-select v-model="tokenId" :disabled="busy" :aria-label="t('calls.mcp.tokenAria')"><el-option v-for="token in tokens" :key="token.id" :value="token.id" :label="`${token.name} · ${token.prefix}…`" /></el-select></el-form-item>
      <el-form-item :label="t('calls.mcp.name')"><el-input v-model="name" :disabled="busy" :aria-label="t('calls.mcp.nameAria')" /></el-form-item>
      <p v-if="!busy && !tokens.length" class="mcp-audio-help">{{ t('calls.mcp.noTokens') }}</p>
      <el-button type="primary" native-type="submit" :loading="busy" :disabled="!tokenId || !name.trim()">{{ t('calls.mcp.submit') }}</el-button>
    </el-form>
  </el-dialog>
</template>

<style scoped>
.mcp-audio-help { color: var(--ui-text-muted); line-height: 1.6; margin-bottom: 16px; }
.mcp-audio-error { color: var(--el-color-danger); margin-bottom: 12px; }
.mcp-audio-id { overflow-wrap: anywhere; margin: 12px 0; }
.el-select { width: 100%; }
@media (max-width: 640px) { :deep(.el-button) { min-height: 44px; } }
</style>
