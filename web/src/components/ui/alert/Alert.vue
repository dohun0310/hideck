<script setup lang="ts">
import type { HTMLAttributes } from 'vue'
import type { AlertVariants } from '.'
import { CircleCheckIcon, CircleXIcon, InfoIcon, TriangleAlertIcon, XIcon } from '@lucide/vue'
import { cn } from 'cn'
import { computed } from 'vue'
import { t } from '../../../i18n'
import { alertVariants } from '.'
import AlertDescription from './AlertDescription.vue'
import AlertTitle from './AlertTitle.vue'

const props = defineProps<{
  variant?: AlertVariants['variant']
  title?: string
  description?: string
  // Shows the variant icon (el-alert show-icon). An #icon slot always wins.
  showIcon?: boolean
  // Shows a close button that emits `close` (el-alert closable). Hiding is up to the caller.
  closable?: boolean
  class?: HTMLAttributes['class']
}>()

const emits = defineEmits<{
  close: [event: MouseEvent]
}>()

const variantIcon = computed(() => {
  switch (props.variant) {
    case 'destructive': return CircleXIcon
    case 'warning': return TriangleAlertIcon
    case 'success': return CircleCheckIcon
    default: return InfoIcon
  }
})
</script>

<template>
  <div
    data-slot="alert"
    role="alert"
    :class="cn(alertVariants({ variant }), closable && 'pr-10', props.class)"
  >
    <slot name="icon">
      <component
        :is="variantIcon"
        v-if="showIcon"
        aria-hidden="true"
      />
    </slot>
    <AlertTitle v-if="title || $slots.title">
      <slot name="title">
        {{ title }}
      </slot>
    </AlertTitle>
    <AlertDescription v-if="description || $slots.description">
      <slot name="description">
        {{ description }}
      </slot>
    </AlertDescription>
    <slot />
    <button
      v-if="closable"
      type="button"
      data-slot="alert-close"
      class="absolute top-3 right-3 inline-flex size-5 items-center justify-center rounded-xs opacity-70 transition-opacity hover:opacity-100 focus-visible:ring-[3px] focus-visible:ring-ring/50 focus-visible:outline-hidden [&>svg]:size-4"
      @click="emits('close', $event)"
    >
      <XIcon />
      <span class="sr-only">{{ t('ui.close') }}</span>
    </button>
  </div>
</template>
