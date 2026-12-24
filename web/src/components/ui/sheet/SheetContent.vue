<script setup lang="ts">
import type { DialogContentEmits, DialogContentProps } from 'reka-ui'
import type { HTMLAttributes } from 'vue'
import { XIcon } from '@lucide/vue'
import { reactiveOmit } from '@vueuse/core'
import { cn } from 'cn'
import { DialogClose, DialogContent, DialogPortal, useForwardPropsEmits } from 'reka-ui'
import { t } from '../../../i18n'
import { useOverlayLifecycle } from '../dialog'
import SheetOverlay from './SheetOverlay.vue'

defineOptions({
  inheritAttrs: false
})

const props = withDefaults(defineProps<DialogContentProps & {
  class?: HTMLAttributes['class']
  overlayClass?: HTMLAttributes['class']
  // el-drawer direction: rtl -> right, ltr -> left, ttb -> top, btt -> bottom.
  side?: 'top' | 'right' | 'bottom' | 'left'
  showCloseButton?: boolean
  closeOnClickOutside?: boolean
  closeOnEscape?: boolean
}>(), {
  side: 'right',
  showCloseButton: true,
  closeOnClickOutside: true,
  closeOnEscape: true
})
const emits = defineEmits<DialogContentEmits & {
  opened: []
  closed: []
}>()

const delegatedProps = reactiveOmit(props, 'class', 'overlayClass', 'side', 'showCloseButton', 'closeOnClickOutside', 'closeOnEscape')
const forwarded = useForwardPropsEmits(delegatedProps, emits)

const lifecycle = useOverlayLifecycle(
  () => ({ closeOnClickOutside: props.closeOnClickOutside, closeOnEscape: props.closeOnEscape }),
  () => emits('opened'),
  () => emits('closed')
)
</script>

<template>
  <DialogPortal>
    <SheetOverlay :class="overlayClass" />
    <DialogContent
      data-slot="sheet-content"
      :data-side="side"
      v-bind="{ ...$attrs, ...forwarded }"
      :class="cn(
        'fixed z-50 flex flex-col gap-4 bg-background shadow-lg transition ease-in-out data-[state=closed]:animate-out data-[state=closed]:duration-300 data-[state=open]:animate-in data-[state=open]:duration-500',
        side === 'right'
          && 'inset-y-0 right-0 h-full w-3/4 border-l data-[state=closed]:slide-out-to-right data-[state=open]:slide-in-from-right sm:max-w-sm',
        side === 'left'
          && 'inset-y-0 left-0 h-full w-3/4 border-r data-[state=closed]:slide-out-to-left data-[state=open]:slide-in-from-left sm:max-w-sm',
        side === 'top'
          && 'inset-x-0 top-0 h-auto border-b data-[state=closed]:slide-out-to-top data-[state=open]:slide-in-from-top',
        side === 'bottom'
          && 'inset-x-0 bottom-0 h-auto border-t data-[state=closed]:slide-out-to-bottom data-[state=open]:slide-in-from-bottom',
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
        data-slot="sheet-close"
        class="absolute top-4 right-4 rounded-xs opacity-70 ring-offset-background transition-opacity hover:opacity-100 focus:ring-2 focus:ring-ring focus:ring-offset-2 focus:outline-hidden disabled:pointer-events-none data-[state=open]:bg-secondary"
      >
        <XIcon class="size-4" />
        <span class="sr-only">{{ t('ui.close') }}</span>
      </DialogClose>
    </DialogContent>
  </DialogPortal>
</template>
