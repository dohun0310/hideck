<script setup lang="ts">
import { ref } from 'vue'
import { t } from '../../i18n'
import { Button } from '../ui/button'
import { Dialog, DialogContent, DialogFooter, DialogHeader, DialogTitle } from '../ui/dialog'
import { Label } from '../ui/label'
import { message } from '../ui/message'
import { Slider } from '../ui/slider'
import { Switch } from '../ui/switch'
import {
  defaultPhoneAudio, maxGainDB, microphoneOptions, readPhoneAudio, savePhoneAudio, type PhoneAudio
} from '../../services/phone-audio'

const open = ref(false)
const draft = ref<PhoneAudio>({ ...defaultPhoneAudio })
const gains = ['micGainDB', 'speakerGainDB'] as const
const error = ref('')

function show() {
  open.value = true
  error.value = ''
  try { draft.value = readPhoneAudio(window.localStorage) }
  catch (cause) {
    draft.value = { ...defaultPhoneAudio }
    error.value = cause instanceof Error ? cause.message : t('calls.audio.invalid')
  }
}

function save() {
  try { savePhoneAudio(window.localStorage, draft.value) }
  catch {
    error.value = t('calls.audio.saveError')
    return
  }
  open.value = false
  message.success(t('calls.audio.saved'))
}

function decibels(value: number) {
  return `${value > 0 ? '+' : ''}${value} dB`
}
</script>

<template>
  <Button variant="outline" class="phone-audio-button" @click="show">{{ t('calls.audio.title') }}</Button>
  <Dialog v-model:open="open">
    <DialogContent class="sm:max-w-[460px]">
      <DialogHeader>
        <DialogTitle>{{ t('calls.audio.title') }}</DialogTitle>
      </DialogHeader>
      <div class="audio-settings">
        <p v-if="error" class="audio-error" role="alert">{{ error }}</p>
        <div class="setting">
          <Label for="phone-audio-wideband">{{ t('calls.audio.wideband') }}</Label>
          <Switch id="phone-audio-wideband" v-model="draft.wideband" />
        </div>
        <p>{{ draft.wideband ? t('calls.audio.opus') : t('calls.audio.pcmu') }}</p>
        <div class="processing">
          <div v-for="key in microphoneOptions" :key="key" class="setting">
            <Label :for="`phone-audio-${key}`" class="font-normal">{{ t(`calls.audio.${key}`) }}</Label>
            <Switch :id="`phone-audio-${key}`" v-model="draft[key]" />
          </div>
        </div>
        <div v-for="key in gains" :key="key" class="gain">
          <div class="setting">
            <span>{{ t(`calls.audio.${key}`) }}</span>
            <output>{{ decibels(draft[key]) }}</output>
          </div>
          <Slider v-model="draft[key]" :min="-maxGainDB" :max="maxGainDB" :aria-label="t(`calls.audio.${key}`)" />
        </div>
        <p>{{ t('calls.audio.hint') }}</p>
      </div>
      <DialogFooter>
        <Button variant="outline" @click="draft = { ...defaultPhoneAudio }">{{ t('calls.audio.reset') }}</Button>
        <Button @click="save">{{ t('common.save') }}</Button>
      </DialogFooter>
    </DialogContent>
  </Dialog>
</template>

<style scoped>
.audio-settings { display: grid; gap: 12px; color: var(--ui-text); font-size: 14px; }
.setting { display: flex; align-items: center; justify-content: space-between; gap: 12px; }
.processing { border-block: 1px solid var(--ui-border); padding-block: 8px; }
.processing .setting { min-height: 38px; }
.gain { display: grid; gap: 10px; }
.audio-settings p { color: var(--ui-text-muted); font-size: 13px; line-height: 1.6; }
.audio-settings .audio-error { color: var(--ui-danger); }
.gain output { font-variant-numeric: tabular-nums; font-weight: 600; }
@media (max-width: 640px) { .phone-audio-button { min-height: 44px; } }
</style>
