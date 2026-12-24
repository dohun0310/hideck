<script setup lang="ts">
import type { TabsRootEmits, TabsRootProps } from 'reka-ui'
import type { HTMLAttributes } from 'vue'
import { reactiveOmit } from '@vueuse/core'
import { cn } from 'cn'
import { TabsRoot, useForwardPropsEmits } from 'reka-ui'

const props = withDefaults(defineProps<TabsRootProps & { class?: HTMLAttributes['class'] }>(), {
  orientation: 'horizontal'
})
const emits = defineEmits<TabsRootEmits>()

const delegatedProps = reactiveOmit(props, 'class')
const forwarded = useForwardPropsEmits(delegatedProps, emits)
</script>

<template>
  <TabsRoot
    v-slot="slotProps"
    data-slot="tabs"
    :data-orientation="orientation"
    v-bind="forwarded"
    :class="cn('group/tabs flex gap-2 data-[orientation=horizontal]:flex-col', props.class)"
  >
    <slot v-bind="slotProps" />
  </TabsRoot>
</template>
