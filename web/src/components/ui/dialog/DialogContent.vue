<script setup lang="ts">
import type { DialogContentEmits, DialogContentProps } from 'reka-ui'
import type { HTMLAttributes } from 'vue'
import { XIcon } from '@lucide/vue'
import { reactiveOmit } from '@vueuse/core'
import { cn } from 'cn'
import { DialogClose, DialogContent, DialogPortal, useForwardPropsEmits } from 'reka-ui'
import { t } from '../../../i18n'
import DialogOverlay from './DialogOverlay.vue'
import { useOverlayLifecycle } from './useOverlayLifecycle'

defineOptions({
  inheritAttrs: false
})

const props = withDefaults(defineProps<DialogContentProps & {
  class?: HTMLAttributes['class']
  overlayClass?: HTMLAttributes['class']
  // el-dialog show-close.
  showCloseButton?: boolean
  // el-dialog close-on-click-modal.
  closeOnClickOutside?: boolean
  // el-dialog close-on-press-escape.
  closeOnEscape?: boolean
}>(), {
  showCloseButton: true,
  closeOnClickOutside: true,
  closeOnEscape: true
})
const emits = defineEmits<DialogContentEmits & {
  // Fires after the open animation ends (el-dialog @opened).
  opened: []
  // Fires after the close animation ends (el-dialog @closed).
  closed: []
}>()

const delegatedProps = reactiveOmit(props, 'class', 'overlayClass', 'showCloseButton', 'closeOnClickOutside', 'closeOnEscape')
const forwarded = useForwardPropsEmits(delegatedProps, emits)

const lifecycle = useOverlayLifecycle(
  () => ({ closeOnClickOutside: props.closeOnClickOutside, closeOnEscape: props.closeOnEscape }),
  () => emits('opened'),
  () => emits('closed')
)
</script>

<template>
  <DialogPortal>
    <DialogOverlay :class="overlayClass" />
    <DialogContent
      data-slot="dialog-content"
      v-bind="{ ...$attrs, ...forwarded }"
      :class="cn(
        'fixed top-[50%] left-[50%] z-50 grid w-full max-w-[calc(100%-2rem)] translate-x-[-50%] translate-y-[-50%] gap-4 rounded-xl border bg-background p-6 shadow-xl duration-200 outline-none data-[state=closed]:animate-out data-[state=closed]:fade-out-0 data-[state=closed]:zoom-out-95 data-[state=open]:animate-in data-[state=open]:fade-in-0 data-[state=open]:zoom-in-95 sm:max-w-lg',
        props.class
      )"
      @pointer-down-outside="lifecycle.onPointerDownOutside"
      @interact-outside="lifecycle.onInteractOutside"
      @escape-key-down="lifecycle.onEscapeKeyDown"
      @animationend="lifecycle.onAnimationEnd"
    >
      <slot />

      <DialogClose
        v-if="showCloseButton"
        data-slot="dialog-close"
        class="absolute top-4 right-4 rounded-xs opacity-70 ring-offset-background transition-opacity hover:opacity-100 focus:ring-2 focus:ring-ring focus:ring-offset-2 focus:outline-hidden disabled:pointer-events-none data-[state=open]:bg-accent data-[state=open]:text-muted-foreground [&_svg]:pointer-events-none [&_svg]:shrink-0 [&_svg:not([class*='size-'])]:size-4"
      >
        <XIcon />
        <span class="sr-only">{{ t('ui.close') }}</span>
      </DialogClose>
    </DialogContent>
  </DialogPortal>
</template>
