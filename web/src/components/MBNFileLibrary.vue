<script setup lang="ts">
import { ref } from 'vue'
import { FileIcon, UploadIcon } from '@lucide/vue'
import { Button } from './ui/button'
import { Field, FieldLabel } from './ui/field'
import { Input } from './ui/input'
import { MessageBox } from './ui/message-box'
import { mbnService, type MBNAsset } from '../services/mbn'
import { t } from '../i18n'
const props = defineProps<{ assets: MBNAsset[]; blocked: boolean; canImport: boolean }>()
const emit = defineEmits<{ refresh: []; error: [unknown]; import: [string] }>()
const uploading = ref(false), model = ref(''), firmware = ref(''), source = ref('')
const fileInput = ref<HTMLInputElement | null>(null)
const fileName = ref(''), fileSaved = ref(false)
async function upload(event: Event) {
  const input = event.target as HTMLInputElement, file = input.files?.[0]
  if (!file || props.blocked || uploading.value) return
  fileName.value = file.name
  fileSaved.value = false
  uploading.value = true
  try { await mbnService.upload(file, { model: model.value, firmware: firmware.value, source: source.value }); fileSaved.value = true; emit('refresh') }
  catch (err) { emit('error', err) }
  finally { uploading.value = false; input.value = '' }
}
async function download(asset: MBNAsset) {
  try {
    const blob = await mbnService.download(asset.id), url = URL.createObjectURL(blob)
    const link = document.createElement('a'); link.href = url; link.download = asset.name; link.click()
    setTimeout(() => URL.revokeObjectURL(url), 1000)
  } catch (err) { emit('error', err) }
}
async function remove(asset: MBNAsset) {
  try {
    await MessageBox.confirm(t('esimPolicy.mbn.file.deleteConfirm', { name: asset.name }), t('esimPolicy.mbn.file.deleteTitle'), { type: 'warning' })
    await mbnService.deleteFile(asset.id); emit('refresh')
  } catch (err) { if (err !== 'cancel' && err !== 'close') emit('error', err) }
}
</script>
<template>
  <div class="mbn-files">
    <p class="mbn-file-note">{{ t('esimPolicy.mbn.file.uploadNote') }}</p>
    <!-- A disabled fieldset blocks every control inside, as the el-form disabled prop did. -->
    <fieldset class="mbn-file-form" :disabled="blocked || uploading">
      <Field><FieldLabel for="mbn-file-model">{{ t('esimPolicy.mbn.file.modelLabel') }}</FieldLabel><Input id="mbn-file-model" v-model="model" :placeholder="t('esimPolicy.mbn.file.modelPlaceholder')" /></Field>
      <Field><FieldLabel for="mbn-file-firmware">{{ t('esimPolicy.mbn.file.firmwareLabel') }}</FieldLabel><Input id="mbn-file-firmware" v-model="firmware" :placeholder="t('esimPolicy.mbn.file.firmwarePlaceholder')" /></Field>
      <Field class="mbn-source-field"><FieldLabel for="mbn-file-source">{{ t('esimPolicy.mbn.file.sourceLabel') }}</FieldLabel><Input id="mbn-file-source" v-model="source" :placeholder="t('esimPolicy.mbn.file.sourcePlaceholder')" /></Field>
      <div class="mbn-upload">
        <UploadIcon class="mbn-upload-icon" aria-hidden="true" />
        <div class="mbn-upload-copy">
          <strong>{{ t('esimPolicy.mbn.file.uploadTitle') }}</strong>
          <p>{{ t('esimPolicy.mbn.file.uploadHint') }}</p>
          <span v-if="fileName" class="mbn-selected-file" aria-live="polite">{{ uploading ? t('esimPolicy.mbn.file.uploadingPrefix') : fileSaved ? t('esimPolicy.mbn.file.savedPrefix') : t('esimPolicy.mbn.file.lastSelectedPrefix') }}{{ fileName }}</span>
        </div>
        <Button variant="outline" class="mbn-action" :loading="uploading" :disabled="blocked || uploading" @click="fileInput?.click()">{{ uploading ? t('esimPolicy.mbn.file.uploading') : t('esimPolicy.mbn.file.chooseFile') }}</Button>
        <input ref="fileInput" class="mbn-file-input" type="file" accept=".mbn" :disabled="blocked || uploading" @change="upload" />
      </div>
    </fieldset>
    <p class="mbn-file-hint">{{ t('esimPolicy.mbn.file.compatHint') }}</p>
    <div v-if="!assets.length" class="mbn-files-empty"><FileIcon class="mbn-empty-icon" aria-hidden="true" /><strong>{{ t('esimPolicy.mbn.file.noFiles') }}</strong><p>{{ t('esimPolicy.mbn.file.noFilesHint') }}</p></div>
    <article v-for="asset in assets" :key="asset.id"><strong>{{ asset.name }}</strong><span>{{ asset.size.toLocaleString() }} {{ t('esimPolicy.mbn.file.bytes') }} · {{ asset.model || t('esimPolicy.mbn.file.modelUndeclared') }} · {{ asset.firmware || t('esimPolicy.mbn.file.firmwareUndeclared') }}</span><small>SHA-256: {{ asset.sha256 }}</small><span>{{ t('esimPolicy.mbn.file.sourceLabel') }}: {{ asset.source || t('esimPolicy.mbn.file.notProvided') }}</span><div class="mbn-file-actions"><Button variant="outline" class="mbn-action" @click="download(asset)">{{ t('esimPolicy.mbn.file.downloadOriginal') }}</Button><Button variant="outline" class="mbn-action" :disabled="blocked || !canImport" @click="emit('import', asset.id)">{{ t('esimPolicy.mbn.kind.import') }}</Button><Button variant="outline" class="mbn-action text-destructive hover:text-destructive" :disabled="blocked" @click="remove(asset)">{{ t('esimPolicy.mbn.file.deleteTitle') }}</Button></div></article>
  </div>
</template>
<style scoped>
.mbn-files, article { display: grid; gap: 16px; min-width: 0; }
p { margin: 0; line-height: 1.6; color: var(--ui-text-muted); }
.mbn-file-note { font-size: 13px; max-width: 70ch; }
.mbn-file-form { display: grid; grid-template-columns: repeat(2, minmax(0, 1fr)); gap: 16px; min-width: 0; margin: 0; padding: 0; border: 0; }
.mbn-source-field, .mbn-upload { grid-column: 1 / -1; }
.mbn-upload { display: flex; align-items: center; gap: 12px; padding: 16px; border: 1px solid var(--ui-border); border-radius: var(--ui-radius-md); background: var(--ui-surface-muted); }
.mbn-upload-icon { width: 24px; height: 24px; flex-shrink: 0; color: var(--ui-text-muted); }
.mbn-upload-copy { flex: 1; min-width: 0; }
.mbn-upload-copy strong { font-size: var(--ui-font-body-sm); font-weight: 650; }
.mbn-upload-copy p { margin-top: 4px; font-size: var(--ui-font-body-sm); }
.mbn-selected-file { display: block; margin-top: 8px; font-size: 12px; overflow-wrap: anywhere; color: var(--ui-text); }
.mbn-file-input { display: none; }
.mbn-file-hint { font-size: 12px; }
.mbn-files-empty { display: grid; justify-items: center; gap: 8px; padding: 24px 16px; border-radius: var(--ui-radius-md); background: var(--ui-surface-muted); text-align: center; }
.mbn-empty-icon { width: 24px; height: 24px; color: var(--ui-text-muted); }
.mbn-files-empty strong { font-size: var(--ui-font-body-sm); font-weight: 650; }
.mbn-files-empty p { max-width: 42ch; font-size: 13px; }
article { padding: 16px; border: 1px solid var(--ui-border); border-radius: var(--ui-radius-md); overflow-wrap: anywhere; }
.mbn-file-actions { display: flex; gap: 8px; flex-wrap: wrap; }
small { font-size: 13px; color: var(--ui-text-muted); }
.mbn-action { min-height: 44px; }
@media (max-width: 600px) {
  .mbn-file-form { grid-template-columns: minmax(0, 1fr); }
  .mbn-upload { display: grid; grid-template-columns: 24px minmax(0, 1fr); gap: 12px; }
  .mbn-upload > .mbn-action { grid-column: 1 / -1; }
  .mbn-file-actions .mbn-action { flex: 1 1 120px; }
}
</style>
