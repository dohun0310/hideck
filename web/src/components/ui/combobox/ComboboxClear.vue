<script setup lang="ts">
import type { ComboboxCancelProps } from 'reka-ui'
import type { HTMLAttributes } from 'vue'
import { XIcon } from '@lucide/vue'
import { reactiveOmit } from '@vueuse/core'
import { cn } from 'cn'
import { ComboboxCancel, useForwardProps } from 'reka-ui'
import { t } from '../../../i18n'
import { buttonVariants } from '../button'

// Clears the text and, when the root has reset-model-value-on-clear, the value too.
const props = defineProps<ComboboxCancelProps & { class?: HTMLAttributes['class'] }>()
const forwarded = useForwardProps(reactiveOmit(props, 'class'))
</script>

<template>
  <ComboboxCancel
    data-slot="combobox-clear"
    :aria-label="t('ui.clear')"
    v-bind="forwarded"
    :class="cn(buttonVariants({ variant: 'ghost', size: 'icon-xs' }), 'mr-1.5 shrink-0 text-muted-foreground', props.class)"
  >
    <slot>
      <XIcon class="pointer-events-none" />
    </slot>
  </ComboboxCancel>
</template>
