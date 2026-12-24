<script setup lang="ts">
import type { ToasterProps } from 'vue-sonner'
import { CircleCheckIcon, InfoIcon, Loader2Icon, OctagonXIcon, TriangleAlertIcon, XIcon } from '@lucide/vue'
import { useMutationObserver } from '@vueuse/core'
import { cn } from 'cn'
import { computed, ref } from 'vue'
import { Toaster as Sonner } from 'vue-sonner'
import 'vue-sonner/style.css'
import { t } from '../../../i18n'

const props = defineProps<ToasterProps>()

// HiDeck switches themes with the html.dark class, so follow that instead of the media query.
const isDark = ref(typeof document !== 'undefined' && document.documentElement.classList.contains('dark'))
if (typeof document !== 'undefined') {
  useMutationObserver(document.documentElement, () => {
    isDark.value = document.documentElement.classList.contains('dark')
  }, { attributes: true, attributeFilter: ['class'] })
}

const toastOptions = computed(() => ({
  closeButtonAriaLabel: t('ui.closeNotification'),
  ...props.toastOptions,
  classes: {
    // Messages may contain line breaks; render each one on its own line.
    title: 'whitespace-pre-line',
    ...props.toastOptions?.classes
  }
}))
</script>

<template>
  <Sonner
    v-bind="props"
    :class="cn('toaster group', props.class)"
    :theme="props.theme ?? (isDark ? 'dark' : 'light')"
    :container-aria-label="props.containerAriaLabel ?? t('ui.notifications')"
    :toast-options="toastOptions"
    :style="{
      fontFamily: 'inherit',
      '--normal-bg': 'var(--popover)',
      '--normal-text': 'var(--popover-foreground)',
      '--normal-border': 'var(--border)',
      '--border-radius': 'var(--radius)',
      ...props.style
    }"
  >
    <template #success-icon>
      <CircleCheckIcon class="size-4" />
    </template>
    <template #info-icon>
      <InfoIcon class="size-4" />
    </template>
    <template #warning-icon>
      <TriangleAlertIcon class="size-4" />
    </template>
    <template #error-icon>
      <OctagonXIcon class="size-4" />
    </template>
    <template #loading-icon>
      <div>
        <Loader2Icon class="size-4 animate-spin" />
      </div>
    </template>
    <template #close-icon>
      <XIcon class="size-4" />
    </template>
  </Sonner>
</template>
