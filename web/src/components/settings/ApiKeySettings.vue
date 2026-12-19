<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { ElMessageBox, type InputInstance } from 'element-plus'
import { t } from '../../i18n'
import { apiKeyService, type ApiKey } from '../../services/apiKeys'
import { errorMessage } from '../../services/http'
import { formatDeviceDateTime } from '../../utils/deviceTime'
import { copyToClipboard } from '../../utils/clipboard'

const loading = ref(true)
const creating = ref(false)
const revoking = ref('')
const error = ref('')
const name = ref('')
const nameInput = ref<InputInstance>()
const nameError = ref('')
const keys = ref<ApiKey[]>([])
const secret = ref('')
const showSecret = ref(false)

async function load() {
  loading.value = true
  error.value = ''
  try { keys.value = await apiKeyService.list() }
  catch (cause) { error.value = errorMessage(cause, t('settingsIntegrations.apiKeys.loadFailed')) }
  finally { loading.value = false }
}

async function create() {
  if (creating.value) return
  const keyName = name.value.trim()
  if (!keyName) {
    nameError.value = t('settingsIntegrations.apiKeys.nameRequired')
    nameInput.value?.focus()
    return
  }
  nameError.value = ''
  creating.value = true
  error.value = ''
  try {
    const created = await apiKeyService.create(keyName)
    keys.value = [created.key, ...keys.value]
    secret.value = created.secret
    showSecret.value = true
    name.value = ''
  } catch (cause) { error.value = errorMessage(cause, t('settingsIntegrations.apiKeys.createFailed')) }
  finally { creating.value = false }
}

async function revoke(key: ApiKey) {
  try {
    await ElMessageBox.confirm(t('settingsIntegrations.apiKeys.revokeConfirm', { name: key.name }), t('settingsIntegrations.apiKeys.revokeTitle'), {
      confirmButtonText: t('settingsIntegrations.apiKeys.revoke'), cancelButtonText: t('common.cancel'), type: 'warning'
    })
  } catch { return }
  revoking.value = key.id
  error.value = ''
  try {
    await apiKeyService.revoke(key.id)
    keys.value = keys.value.map(item => item.id === key.id ? { ...item, revoked_at: new Date().toISOString() } : item)
  } catch (cause) { error.value = errorMessage(cause, t('settingsIntegrations.apiKeys.revokeFailed')) }
  finally { revoking.value = '' }
}

async function copy(value: string) {
  error.value = ''
  if (!await copyToClipboard(value)) error.value = t('settingsIntegrations.apiKeys.copyFailed')
}

onMounted(load)
</script>

<template>
  <div class="api-keys" :aria-busy="loading">
    <div class="api-keys-heading">
      <div class="text-sm font-bold text-[var(--ui-text)]">{{ t('settingsIntegrations.apiKeys.title') }}</div>
      <div class="text-xs text-[var(--ui-muted)]">{{ t('settingsIntegrations.apiKeys.description') }}</div>
    </div>
    <p v-if="error" class="api-keys-error" role="alert">{{ error }} <el-button v-if="!loading" text @click="load">{{ t('settingsIntegrations.apiKeys.reload') }}</el-button></p>
    <p v-if="loading" role="status" class="api-keys-help">{{ t('settingsIntegrations.apiKeys.loading') }}</p>
    <template v-else>
      <form @submit.prevent="create">
        <label class="api-keys-label" for="api-key-name">{{ t('settingsIntegrations.apiKeys.name') }}</label>
        <div class="api-keys-row">
          <el-input id="api-key-name" ref="nameInput" v-model="name" maxlength="80" aria-required="true" :aria-invalid="!!nameError" :aria-describedby="nameError ? 'api-key-name-error' : undefined" :placeholder="t('settingsIntegrations.apiKeys.namePlaceholder')" :disabled="creating" @input="nameError = ''" />
          <el-button type="primary" native-type="submit" :loading="creating" :disabled="creating">{{ t('settingsIntegrations.apiKeys.create') }}</el-button>
        </div>
        <p v-if="nameError" id="api-key-name-error" class="api-keys-error" role="alert">{{ nameError }}</p>
      </form>
      <ul v-if="keys.length" class="api-keys-list" :aria-label="t('settingsIntegrations.apiKeys.list')">
        <li v-for="key in keys" :key="key.id">
          <div><strong>{{ key.name }}</strong><code>{{ key.prefix }}…</code><small>{{ formatDeviceDateTime(key.created_at) }} · {{ key.revoked_at ? t('settingsIntegrations.apiKeys.revoked') : t('settingsIntegrations.apiKeys.active') }}</small></div>
          <el-button v-if="!key.revoked_at" type="danger" plain :loading="revoking === key.id" :disabled="!!revoking" :aria-label="t('settingsIntegrations.apiKeys.revokeNamed', { name: key.name })" @click="revoke(key)">{{ t('settingsIntegrations.apiKeys.revoke') }}</el-button>
        </li>
      </ul>
      <p v-else class="api-keys-help">{{ t('settingsIntegrations.apiKeys.empty') }}</p>
    </template>
    <el-dialog v-model="showSecret" :title="t('settingsIntegrations.apiKeys.saveTitle')" width="min(560px, 92vw)" append-to-body :close-on-click-modal="false" @close="secret = ''">
      <p class="api-keys-help">{{ t('settingsIntegrations.apiKeys.secretHelp') }}</p>
      <el-input :model-value="secret" readonly :aria-label="t('settingsIntegrations.apiKeys.newKey')" />
      <p class="api-keys-help">{{ t('settingsIntegrations.apiKeys.usage') }} <code>X-API-Key: …</code></p>
      <template #footer>
        <el-button @click="copy(secret)">{{ t('settingsIntegrations.apiKeys.copy') }}</el-button>
        <el-button type="primary" @click="showSecret = false">{{ t('settingsIntegrations.apiKeys.savedClose') }}</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<style scoped>
.api-keys { min-width: 0; }
.api-keys-heading { margin-bottom: 12px; }
.api-keys-label { display: block; margin-bottom: 8px; font-size: 13px; font-weight: 600; }
.api-keys-row, .api-keys-list li { display: flex; align-items: center; gap: 12px; }
.api-keys-help { margin: 12px 0 0; color: var(--ui-text-muted); font-size: 13px; line-height: 1.6; }
.api-keys-error { margin-top: 8px; color: var(--el-color-danger); font-size: 13px; }
.api-keys-list { margin-top: 12px; }
.api-keys-list li { justify-content: space-between; padding: 10px 0; border-bottom: 1px solid var(--ui-border); }
.api-keys-list li > div { display: grid; min-width: 0; gap: 2px; overflow-wrap: anywhere; }
.api-keys-list small { color: var(--ui-text-muted); }
code { font-family: var(--font-mono, monospace); }
@media (max-width: 640px) { .api-keys-row { flex-wrap: wrap; } .api-keys-row > .el-input { flex-basis: 100%; } .api-keys :deep(.el-button) { min-height: 44px; } }
</style>
