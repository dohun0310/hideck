<script setup lang="ts">
import { onMounted, onUnmounted, ref } from 'vue'
import { t } from '../../i18n'
import { mmsService, type MmsPart } from '../../services/mms'

// Renders an MMS notification as one message bubble: the stored summary until
// the body is retrieved, then the MMS subject, text and images in its place.
const props = defineProps<{ messageId: number; summary: string }>()

type RenderedPart = MmsPart & { url?: string }

const state = ref<'loading' | 'loaded' | 'error'>('loading')
const error = ref('')
const subject = ref('')
const parts = ref<RenderedPart[]>([])
const objectUrls: string[] = []
let disposed = false

async function load() {
  state.value = 'loading'
  error.value = ''
  const result = await mmsService.get(props.messageId)
  if (disposed) return
  if (!result.ok) {
    error.value = result.error.message
    state.value = 'error'
    return
  }
  const rendered: RenderedPart[] = []
  for (const part of result.data.parts) {
    if (part.text !== undefined) {
      if (part.text.trim()) rendered.push(part)
      continue
    }
    const image = await mmsService.imagePart(props.messageId, part.index)
    if (disposed) return
    if (image.ok) {
      const url = URL.createObjectURL(image.data)
      objectUrls.push(url)
      rendered.push({ ...part, url })
    }
  }
  subject.value = result.data.subject
  parts.value = rendered
  state.value = 'loaded'
}

onMounted(load)

onUnmounted(() => {
  disposed = true
  for (const url of objectUrls) URL.revokeObjectURL(url)
})
</script>

<template>
  <div class="sms-mms-bubble" :aria-busy="state === 'loading'">
    <template v-if="state === 'loaded' && (subject || parts.length > 0)">
      <strong v-if="subject" class="sms-mms-subject">{{ subject }}</strong>
      <template v-for="part in parts" :key="part.index">
        <img v-if="part.url" :src="part.url" :alt="part.name || t('messaging.sms.mms.imageAlt', { index: part.index + 1 })" class="sms-mms-image" loading="lazy">
        <span v-else class="sms-mms-text">{{ part.text }}</span>
      </template>
    </template>
    <template v-else>
      <span class="sms-mms-text">{{ summary }}</span>
      <span v-if="state === 'loading'" class="sms-mms-note">{{ t('messaging.sms.mms.loading') }}</span>
      <span v-else-if="state === 'loaded'" class="sms-mms-note">{{ t('messaging.sms.mms.empty') }}</span>
      <span v-else class="sms-mms-note is-error">
        {{ t('messaging.sms.mms.failed', { message: error }) }}
        <button type="button" class="sms-mms-retry" @click="load">{{ t('messaging.sms.mms.retry') }}</button>
      </span>
    </template>
  </div>
</template>

<style scoped>
.sms-mms-bubble { display: grid; gap: 8px; justify-items: start; }
.sms-mms-subject { font-weight: 700; }
.sms-mms-text { white-space: pre-wrap; overflow-wrap: anywhere; }
.sms-mms-note { color: var(--ui-text-muted); font-size: var(--ui-font-caption); }
.sms-mms-note.is-error { color: var(--ui-danger); }
.sms-mms-retry { margin-left: 6px; padding: 0; border: 0; background: none; color: var(--ui-primary); font: inherit; text-decoration: underline; cursor: pointer; }
.sms-mms-image { display: block; max-width: min(320px, 100%); max-height: 420px; border-radius: var(--ui-radius-md); object-fit: contain; }
</style>
