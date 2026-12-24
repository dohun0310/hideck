<script setup lang="ts">
import type { MessageBoxEntry } from './service'
import { CircleCheckIcon, CircleXIcon, InfoIcon, TriangleAlertIcon, XIcon } from '@lucide/vue'
import { cn } from 'cn'
import { computed, nextTick, onBeforeUnmount, ref, watch } from 'vue'
import { t } from '../../../i18n'
import {
  AlertDialog,
  AlertDialogContent,
  AlertDialogDescription,
  AlertDialogFooter,
  AlertDialogHeader,
  AlertDialogTitle
} from '../alert-dialog'
import { Button } from '../button'
import { Input } from '../input'
import { isDestructiveConfirm, validatePromptValue } from './logic'
import { messageBoxQueue, settleMessageBox } from './service'

const current = ref<MessageBoxEntry | null>(null)
const open = ref(false)
const inputValue = ref('')
const inputError = ref<string | null>(null)
const inputRef = ref<InstanceType<typeof Input> | null>(null)
const confirmRef = ref<InstanceType<typeof Button> | null>(null)
const cancelRef = ref<InstanceType<typeof Button> | null>(null)
let advanceTimer: ReturnType<typeof setTimeout> | undefined

const options = computed(() => current.value?.options)
const typeIcon = computed(() => {
  switch (options.value?.type) {
    case 'success': return { icon: CircleCheckIcon, class: 'text-green-600 dark:text-green-400' }
    case 'warning': return { icon: TriangleAlertIcon, class: 'text-orange-600 dark:text-orange-400' }
    case 'error': return { icon: CircleXIcon, class: 'text-destructive' }
    case 'info': return { icon: InfoIcon, class: 'text-muted-foreground' }
    default: return null
  }
})
const destructive = computed(() => (options.value ? isDestructiveConfirm(options.value) : false))
const errorText = computed(() => (inputError.value === null ? null : inputError.value || t('ui.inputInvalid')))

function showNext() {
  if (current.value || messageBoxQueue.length === 0) return
  const entry = messageBoxQueue[0]
  current.value = entry
  inputValue.value = entry.options.inputValue
  inputError.value = null
  open.value = true
}

watch(() => [...messageBoxQueue], (queue) => {
  // MessageBox.close() settles entries from outside; close the visible one too.
  if (current.value && open.value && !queue.includes(current.value)) open.value = false
  showNext()
}, { immediate: true })

// Element Plus validates while typing once the field has a value.
watch(inputValue, (value) => {
  if (!options.value?.showInput || !value) return
  inputError.value = validatePromptValue(value, options.value)
})

function finish(action: 'confirm' | 'cancel' | 'close') {
  const entry = current.value
  if (!entry || !open.value) return
  if (action === 'confirm' && entry.options.showInput) {
    const error = validatePromptValue(inputValue.value, entry.options)
    if (error !== null) {
      inputError.value = error
      void nextTick(() => inputRef.value?.focus())
      return
    }
  }
  open.value = false
  settleMessageBox(entry, action, inputValue.value)
  scheduleAdvance()
}

// Dismissals (Escape, backdrop, close button) report 'close' only when the caller asked for it.
function dismiss() {
  const entry = current.value
  if (!entry) return
  finish(entry.options.distinguishCancelAndClose ? 'close' : 'cancel')
}

function onOpenChange(value: boolean) {
  // reka-ui only requests closing here (Escape); buttons call finish() directly.
  if (!value) dismiss()
}

function onEscapeKeyDown(event: KeyboardEvent) {
  if (!options.value?.closeOnPressEscape) event.preventDefault()
}

function onOverlayClick() {
  if (options.value?.closeOnClickModal) dismiss()
}

function onOpenAutoFocus(event: Event) {
  event.preventDefault()
  void nextTick(() => {
    if (options.value?.showInput) {
      inputRef.value?.focus()
      inputRef.value?.select()
      return
    }
    const target = (cancelRef.value ?? confirmRef.value)?.$el as HTMLElement | undefined
    target?.focus()
  })
}

function onInputEnter(event: KeyboardEvent) {
  if (event.isComposing || options.value?.inputType === 'textarea') return
  event.preventDefault()
  finish('confirm')
}

function advance() {
  clearTimeout(advanceTimer)
  advanceTimer = undefined
  if (open.value) return
  current.value = null
  showNext()
}

// The next box waits for the exit animation; the timer covers reduced motion.
function scheduleAdvance() {
  clearTimeout(advanceTimer)
  advanceTimer = setTimeout(advance, 300)
}

function onAnimationEnd(event: AnimationEvent) {
  if (event.target !== event.currentTarget) return
  if ((event.currentTarget as HTMLElement).dataset.state === 'closed') advance()
}

onBeforeUnmount(() => clearTimeout(advanceTimer))
</script>

<template>
  <AlertDialog
    :open="open"
    @update:open="onOpenChange"
  >
    <AlertDialogContent
      v-if="current && options"
      :key="current.id"
      data-slot="message-box"
      :class="cn(options.customClass)"
      @escape-key-down="onEscapeKeyDown"
      @overlay-click="onOverlayClick"
      @open-auto-focus="onOpenAutoFocus"
      @animationend="onAnimationEnd"
    >
      <AlertDialogHeader :class="cn(options.showClose && 'pr-6')">
        <AlertDialogTitle
          :class="cn('flex items-center gap-2', !options.title && 'sr-only')"
        >
          <component
            :is="typeIcon.icon"
            v-if="typeIcon"
            :class="cn('size-5 shrink-0', typeIcon.class)"
            aria-hidden="true"
          />
          {{ options.title || t('ui.confirm') }}
        </AlertDialogTitle>
        <AlertDialogDescription class="whitespace-pre-line">
          {{ options.message }}
        </AlertDialogDescription>
      </AlertDialogHeader>

      <div
        v-if="options.showInput"
        class="grid gap-1.5"
      >
        <Input
          ref="inputRef"
          v-model="inputValue"
          :type="options.inputType"
          :placeholder="options.inputPlaceholder"
          :aria-invalid="errorText ? true : undefined"
          :aria-label="options.title || options.message"
          @keydown.enter="onInputEnter"
        />
        <p
          v-if="errorText"
          data-slot="message-box-error"
          role="alert"
          class="text-sm text-destructive"
        >
          {{ errorText }}
        </p>
      </div>

      <AlertDialogFooter>
        <Button
          v-if="options.showCancelButton"
          ref="cancelRef"
          variant="outline"
          :class="options.cancelButtonClass"
          @click="finish('cancel')"
        >
          {{ options.cancelButtonText || t('ui.cancel') }}
        </Button>
        <Button
          v-if="options.showConfirmButton"
          ref="confirmRef"
          :variant="destructive ? 'destructive' : 'default'"
          @click="finish('confirm')"
        >
          {{ options.confirmButtonText || t('ui.confirm') }}
        </Button>
      </AlertDialogFooter>

      <button
        v-if="options.showClose"
        type="button"
        data-slot="message-box-close"
        class="absolute top-4 right-4 rounded-xs opacity-70 ring-offset-background transition-opacity hover:opacity-100 focus:ring-2 focus:ring-ring focus:ring-offset-2 focus:outline-hidden [&_svg]:size-4"
        @click="dismiss"
      >
        <XIcon />
        <span class="sr-only">{{ t('ui.close') }}</span>
      </button>
    </AlertDialogContent>
  </AlertDialog>
</template>
