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
const deleting = ref('')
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

async function revoke(id: string) {
  revoking.value = id
  error.value = ''
  try {
    await apiKeyService.revoke(id)
    keys.value = keys.value.map(item => item.id === id ? { ...item, revoked_at: new Date().toISOString() } : item)
  } catch (cause) { error.value = errorMessage(cause, t('settingsIntegrations.apiKeys.revokeFailed')) }
  finally { revoking.value = '' }
}

async function remove(key: ApiKey) {
  const message = key.revoked_at
    ? t('settingsIntegrations.apiKeys.deleteRevokedConfirm', { name: key.name })
    : t('settingsIntegrations.apiKeys.deleteActiveConfirm', { name: key.name })
  try {
    await ElMessageBox.confirm(message, t('settingsIntegrations.apiKeys.deleteTitle'), {
      confirmButtonText: t('common.delete'), cancelButtonText: t('common.cancel'), type: 'warning'
    })
  } catch { return }
  deleting.value = key.id
  error.value = ''
  try {
    await apiKeyService.remove(key.id)
    keys.value = keys.value.filter(item => item.id !== key.id)
  } catch (cause) { error.value = errorMessage(cause, t('settingsIntegrations.apiKeys.deleteFailed')) }
  finally { deleting.value = '' }
}

async function copy(value: string) {
  error.value = ''
  if (!await copyToClipboard(value)) error.value = t('settingsIntegrations.apiKeys.copyFailed')
}

onMounted(load)
</script>

<template>
  <section class="api-keys" aria-labelledby="api-keys-title" :aria-busy="loading">
    <h3 id="api-keys-title">{{ t('settingsIntegrations.apiKeys.title') }}</h3>
    <p class="api-keys-hint">{{ t('settingsIntegrations.apiKeys.description') }}</p>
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
          <div class="api-keys-actions">
            <el-button v-if="!key.revoked_at" plain :loading="revoking === key.id" :disabled="!!revoking || !!deleting" :aria-label="t('settingsIntegrations.apiKeys.revokeNamed', { name: key.name })" @click="revoke(key.id)">{{ t('settingsIntegrations.apiKeys.revoke') }}</el-button>
            <el-button type="danger" plain :loading="deleting === key.id" :disabled="!!revoking || !!deleting" :aria-label="t('settingsIntegrations.apiKeys.deleteNamed', { name: key.name })" @click="remove(key)">{{ t('common.delete') }}</el-button>
          </div>
        </li>
      </ul>
      <p v-else class="api-keys-help">{{ t('settingsIntegrations.apiKeys.empty') }}</p>
    </template>
    <el-dialog v-model="showSecret" :title="t('settingsIntegrations.apiKeys.saveTitle')" width="min(560px, 92vw)" append-to-body :close-on-click-modal="false" @close="secret = ''">
      <p class="api-keys-help">{{ t('settingsIntegrations.apiKeys.secretHelp') }}</p>
      <el-input :model-value="secret" readonly :aria-label="t('settingsIntegrations.apiKeys.newKey')" />
      <p class="api-keys-help">{{ t('settingsIntegrations.apiKeys.usage') }} <code>Authorization: Bearer …</code></p>
      <template #footer>
        <el-button @click="copy(secret)">{{ t('settingsIntegrations.apiKeys.copy') }}</el-button>
        <el-button type="primary" @click="showSecret = false">{{ t('settingsIntegrations.apiKeys.savedClose') }}</el-button>
      </template>
    </el-dialog>
  </section>
</template>

<style scoped>
.api-keys { min-width: 0; margin-top: 20px; padding-top: 20px; border-top: 1px solid var(--ui-border); }
.api-keys h3 { margin: 0 0 10px; color: var(--ui-text); font-size: var(--ui-font-body); font-weight: 650; }
.api-keys-hint { margin: 0 0 12px; color: var(--ui-text-muted); font-size: var(--ui-font-body-sm); line-height: 1.5; }
.api-keys-label { display: block; margin-bottom: 6px; color: var(--ui-text-muted); font-size: var(--ui-font-body-sm); font-weight: 600; }
.api-keys-row, .api-keys-list li { display: flex; align-items: center; gap: 12px; }
.api-keys-help { margin: 12px 0 0; color: var(--ui-text-muted); font-size: 13px; line-height: 1.6; }
.api-keys-error { margin-top: 8px; color: var(--el-color-danger); font-size: 13px; }
.api-keys-list { margin-top: 12px; }
.api-keys-list li { justify-content: space-between; padding: 10px 0; border-bottom: 1px solid var(--ui-border); }
.api-keys-list li > div { display: grid; min-width: 0; gap: 2px; overflow-wrap: anywhere; }
.api-keys-list small { color: var(--ui-text-muted); }
.api-keys-list .api-keys-actions { display: flex; flex-shrink: 0; flex-wrap: wrap; gap: 8px; }
.api-keys-actions :deep(.el-button + .el-button) { margin-left: 0; }
code { font-family: var(--font-mono, monospace); }
@media (max-width: 640px) { .api-keys-row { flex-wrap: wrap; } .api-keys-row > .el-input { flex-basis: 100%; } .api-keys :deep(.el-button) { min-height: 44px; } }
</style>
