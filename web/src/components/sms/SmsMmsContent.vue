<script setup lang="ts">
import { onUnmounted, ref } from 'vue'
import { t } from '../../i18n'
import { mmsService, type MmsPart } from '../../services/mms'

const props = defineProps<{ messageId: number }>()

type RenderedPart = MmsPart & { url?: string }

const state = ref<'idle' | 'loading' | 'loaded' | 'error'>('idle')
const error = ref('')
const subject = ref('')
const parts = ref<RenderedPart[]>([])
const objectUrls: string[] = []

async function load() {
  state.value = 'loading'
  error.value = ''
  const result = await mmsService.get(props.messageId)
  if (!result.ok) {
    error.value = result.error.message
    state.value = 'error'
    return
  }
  subject.value = result.data.subject
  const rendered: RenderedPart[] = []
  for (const part of result.data.parts) {
    if (part.text !== undefined) {
      rendered.push(part)
      continue
    }
    const image = await mmsService.imagePart(props.messageId, part.index)
    if (image.ok) {
      const url = URL.createObjectURL(image.data)
      objectUrls.push(url)
      rendered.push({ ...part, url })
    }
  }
  parts.value = rendered
  state.value = 'loaded'
}

onUnmounted(() => {
  for (const url of objectUrls) URL.revokeObjectURL(url)
})
</script>

<template>
  <div class="sms-mms">
    <button v-if="state === 'idle'" type="button" class="sms-mms-action" @click="load">{{ t('messaging.sms.mms.open') }}</button>
    <p v-else-if="state === 'loading'" class="sms-mms-note">{{ t('messaging.sms.mms.loading') }}</p>
    <template v-else-if="state === 'error'">
      <p class="sms-mms-note is-error">{{ t('messaging.sms.mms.failed', { message: error }) }}</p>
      <button type="button" class="sms-mms-action" @click="load">{{ t('messaging.sms.mms.retry') }}</button>
    </template>
    <template v-else>
      <strong v-if="subject" class="sms-mms-subject">{{ subject }}</strong>
      <p v-if="parts.length === 0" class="sms-mms-note">{{ t('messaging.sms.mms.empty') }}</p>
      <template v-for="part in parts" :key="part.index">
        <img v-if="part.url" :src="part.url" :alt="part.name || t('messaging.sms.mms.imageAlt', { index: part.index + 1 })" class="sms-mms-image" loading="lazy">
        <p v-else class="sms-mms-text">{{ part.text }}</p>
      </template>
    </template>
  </div>
</template>

<style scoped>
.sms-mms { margin-top: 6px; display: grid; gap: 6px; justify-items: start; }
.sms-mms-action { padding: 4px 10px; border: 1px solid var(--ui-border); border-radius: var(--ui-radius-sm); background: var(--ui-surface); color: var(--ui-text); font-size: var(--ui-font-body-sm); cursor: pointer; }
.sms-mms-action:hover { border-color: var(--ui-primary); }
.sms-mms-note { margin: 0; color: var(--ui-text-muted); font-size: var(--ui-font-caption); }
.sms-mms-note.is-error { color: var(--ui-danger); }
.sms-mms-subject { color: var(--ui-text); font-size: var(--ui-font-body-sm); }
.sms-mms-text { margin: 0; white-space: pre-wrap; overflow-wrap: anywhere; color: var(--ui-text); }
.sms-mms-image { display: block; max-width: min(320px, 100%); max-height: 420px; border: 1px solid var(--ui-border); border-radius: var(--ui-radius-md); object-fit: contain; background: var(--ui-surface-muted); }
</style>
