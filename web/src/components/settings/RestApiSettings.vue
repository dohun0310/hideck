<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { ElMessage, ElMessageBox, type InputInstance } from 'element-plus'
import { FileTextIcon } from '@lucide/vue'
import { t } from '../../i18n'
import { apiKeyService, type ApiKey } from '../../services/apiKeys'
import { errorMessage } from '../../services/http'
import { formatDeviceDateTime } from '../../utils/deviceTime'
import { copyToClipboard } from '../../utils/clipboard'

const props = defineProps<{ docsUrl: string }>()

const enabled = ref(false)
const loading = ref(true)
const saving = ref(false)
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
  try {
    const [settings, list] = await Promise.all([apiKeyService.settings(), apiKeyService.list()])
    enabled.value = settings.enabled
    keys.value = list
  } catch (cause) { error.value = errorMessage(cause, t('settingsIntegrations.restApi.loadFailed')) }
  finally { loading.value = false }
}

async function toggle(value: string | number | boolean) {
  saving.value = true
  error.value = ''
  try { enabled.value = (await apiKeyService.configure(Boolean(value))).enabled }
  catch (cause) { error.value = errorMessage(cause, t('settingsIntegrations.restApi.saveFailed')) }
  finally { saving.value = false }
}

function openDocs() {
  if (!props.docsUrl) {
    ElMessage.warning(t('settingsIntegrations.restApi.docsUnavailable'))
    return
  }
  window.open(props.docsUrl, '_blank', 'noopener,noreferrer')
}

async function create() {
  if (creating.value) return
  const keyName = name.value.trim()
  if (!keyName) {
    nameError.value = t('settingsIntegrations.restApi.nameRequired')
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
  } catch (cause) { error.value = errorMessage(cause, t('settingsIntegrations.restApi.createFailed')) }
  finally { creating.value = false }
}

async function revoke(id: string) {
  revoking.value = id
  error.value = ''
  try {
    await apiKeyService.revoke(id)
    keys.value = keys.value.map(item => item.id === id ? { ...item, revoked_at: new Date().toISOString() } : item)
  } catch (cause) { error.value = errorMessage(cause, t('settingsIntegrations.restApi.revokeFailed')) }
  finally { revoking.value = '' }
}

async function remove(key: ApiKey) {
  const message = key.revoked_at
    ? t('settingsIntegrations.restApi.deleteRevokedConfirm', { name: key.name })
    : t('settingsIntegrations.restApi.deleteActiveConfirm', { name: key.name })
  try {
    await ElMessageBox.confirm(message, t('settingsIntegrations.restApi.deleteTitle'), {
      confirmButtonText: t('common.delete'), cancelButtonText: t('common.cancel'), type: 'warning'
    })
  } catch { return }
  deleting.value = key.id
  error.value = ''
  try {
    await apiKeyService.remove(key.id)
    keys.value = keys.value.filter(item => item.id !== key.id)
  } catch (cause) { error.value = errorMessage(cause, t('settingsIntegrations.restApi.deleteFailed')) }
  finally { deleting.value = '' }
}

async function copy(value: string) {
  error.value = ''
  if (!await copyToClipboard(value)) error.value = t('settingsIntegrations.restApi.copyFailed')
}

onMounted(load)
</script>

<template>
  <section class="api-settings" aria-labelledby="api-settings-title" :aria-busy="loading">
    <div class="api-heading">
      <div><h2 id="api-settings-title">{{ t('settingsIntegrations.restApi.title') }}</h2><p>{{ t('settingsIntegrations.restApi.description') }}</p></div>
      <el-switch :model-value="enabled" :loading="saving" :disabled="loading || saving" :aria-label="t('settingsIntegrations.restApi.enableAria')" @change="toggle" />
    </div>
    <p v-if="error" class="api-error" role="alert">{{ error }} <el-button v-if="!loading" text @click="load">{{ t('settingsIntegrations.restApi.reload') }}</el-button></p>
    <p v-if="loading" role="status">{{ t('settingsIntegrations.restApi.loading') }}</p>
    <template v-else>
      <div class="api-docs">
        <div><span class="api-label">{{ t('settingsIntegrations.restApi.docs') }}</span><small>{{ t('settingsIntegrations.restApi.docsHint') }}</small></div>
        <el-button :disabled="!docsUrl" @click="openDocs"><el-icon><FileTextIcon /></el-icon>{{ t('settingsIntegrations.restApi.openDocs') }}</el-button>
      </div>
      <p class="api-help">{{ t('settingsIntegrations.restApi.statusHelp', { status: enabled ? t('settingsIntegrations.restApi.enabled') : t('settingsIntegrations.restApi.disabled') }) }} {{ t('settingsIntegrations.restApi.permissionsHelp') }}</p>
      <form @submit.prevent="create">
        <label class="api-label" for="api-key-name">{{ t('settingsIntegrations.restApi.keyName') }} <span class="api-required">{{ t('settingsIntegrations.restApi.required') }}</span></label>
        <div class="api-row">
          <el-input id="api-key-name" ref="nameInput" v-model="name" maxlength="80" :aria-label="t('settingsIntegrations.restApi.newKeyName')" aria-required="true" :aria-invalid="!!nameError" :aria-describedby="nameError ? 'api-key-name-error' : undefined" :placeholder="t('settingsIntegrations.restApi.namePlaceholder')" :disabled="creating" @input="nameError = ''" />
          <el-button type="primary" native-type="submit" :loading="creating" :disabled="loading || creating">{{ t('settingsIntegrations.restApi.create') }}</el-button>
        </div>
        <p v-if="nameError" id="api-key-name-error" class="api-name-error" role="alert">{{ nameError }}</p>
      </form>
      <ul class="api-key-list" :aria-label="t('settingsIntegrations.restApi.list')">
        <li v-for="key in keys" :key="key.id">
          <div><strong>{{ key.name }}</strong><code>{{ key.prefix }}…</code><small>{{ formatDeviceDateTime(key.created_at) }} · {{ key.revoked_at ? t('settingsIntegrations.restApi.revoked') : t('settingsIntegrations.restApi.active') }}</small></div>
          <div class="api-key-actions">
            <el-button v-if="!key.revoked_at" plain :loading="revoking === key.id" :disabled="!!revoking || !!deleting" :aria-label="t('settingsIntegrations.restApi.revokeNamed', { name: key.name })" @click="revoke(key.id)">{{ t('settingsIntegrations.restApi.revoke') }}</el-button>
            <el-button type="danger" plain :loading="deleting === key.id" :disabled="!!revoking || !!deleting" :aria-label="t('settingsIntegrations.restApi.deleteNamed', { name: key.name })" @click="remove(key)">{{ t('common.delete') }}</el-button>
          </div>
        </li>
      </ul>
      <p v-if="!keys.length" class="api-help">{{ t('settingsIntegrations.restApi.empty') }}</p>
    </template>
    <el-dialog v-model="showSecret" :title="t('settingsIntegrations.restApi.saveTitle')" width="min(560px, 92vw)" append-to-body :close-on-click-modal="false" @close="secret = ''">
      <p>{{ t('settingsIntegrations.restApi.secretHelp') }}</p>
      <el-input :model-value="secret" readonly :aria-label="t('settingsIntegrations.restApi.newKey')" />
      <p class="api-help">{{ t('settingsIntegrations.restApi.usage') }} <code>Authorization: Bearer …</code></p>
      <p v-if="!enabled" class="api-help">{{ t('settingsIntegrations.restApi.disabledHint') }}</p>
      <template #footer>
        <el-button @click="copy(secret)">{{ t('settingsIntegrations.restApi.copy') }}</el-button>
        <el-button type="primary" @click="showSecret = false">{{ t('settingsIntegrations.restApi.savedClose') }}</el-button>
      </template>
    </el-dialog>
  </section>
</template>

<style scoped>
.api-settings { min-width: 0; }
.api-heading, .api-row, .api-docs, .api-key-list li { display: flex; align-items: center; gap: 12px; }
.api-heading { justify-content: space-between; margin-bottom: 16px; }
.api-heading h2 { color: var(--ui-text); font-size: var(--ui-font-title); font-weight: var(--ui-font-weight-title); }
.api-heading > div { min-width: 0; }
.api-heading :deep(.el-switch) { flex-shrink: 0; }
p, small { color: var(--ui-text-muted); }
.api-docs { justify-content: space-between; padding: 12px 0; border-top: 1px solid var(--ui-border); border-bottom: 1px solid var(--ui-border); }
.api-docs > div { display: grid; min-width: 0; gap: 2px; }
.api-docs :deep(.el-icon) { margin-right: 6px; }
.api-label { display: block; margin-bottom: 8px; font-weight: 600; }
.api-docs .api-label { margin-bottom: 0; }
.api-help { margin: 12px 0 16px; font-size: 13px; line-height: 1.6; }
.api-required { color: var(--ui-text-muted); font-size: 13px; font-weight: 400; }
.api-name-error { margin-top: 8px; color: var(--el-color-danger); font-size: 13px; line-height: 1.6; }
.api-error { color: var(--el-color-danger); margin-bottom: 12px; }
.api-key-list { margin: 16px 0; }
.api-key-list li { justify-content: space-between; padding: 12px 0; border-bottom: 1px solid var(--ui-border); }
.api-key-list li > div:first-child { display: grid; min-width: 0; gap: 4px; overflow-wrap: anywhere; }
.api-key-list .api-key-actions { display: flex; flex-shrink: 0; flex-wrap: wrap; gap: 8px; }
.api-key-actions :deep(.el-button + .el-button) { margin-left: 0; }
code { font-family: var(--font-mono, monospace); }
@media (max-width: 640px) { .api-row, .api-docs { flex-wrap: wrap; } .api-row > .el-input { flex-basis: 100%; } .api-settings :deep(.el-button) { min-height: 44px; } }
</style>
