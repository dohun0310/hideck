<script setup lang="ts">
import type { PaginationRootEmits, PaginationRootProps } from 'reka-ui'
import type { HTMLAttributes } from 'vue'
import { reactiveOmit } from '@vueuse/core'
import { cn } from 'cn'
import { PaginationRoot, useForwardPropsEmits } from 'reka-ui'
import { t } from '../../../i18n'
import PaginationContent from './PaginationContent.vue'
import PaginationEllipsis from './PaginationEllipsis.vue'
import PaginationItem from './PaginationItem.vue'
import PaginationLink from './PaginationLink.vue'
import PaginationNext from './PaginationNext.vue'
import PaginationPrevious from './PaginationPrevious.vue'

const props = defineProps<PaginationRootProps & { class?: HTMLAttributes['class'] }>()
const emits = defineEmits<PaginationRootEmits>()

const delegatedProps = reactiveOmit(props, 'class')
const forwarded = useForwardPropsEmits(delegatedProps, emits)
</script>

<template>
  <!-- Without a default slot this renders the standard previous / pages / next layout. -->
  <PaginationRoot
    v-slot="slotProps"
    data-slot="pagination"
    :aria-label="t('ui.pagination')"
    v-bind="forwarded"
    :class="cn('mx-auto flex w-full justify-center', props.class)"
  >
    <slot v-bind="slotProps">
      <PaginationContent v-slot="{ items }">
        <PaginationItem>
          <PaginationPrevious />
        </PaginationItem>
        <PaginationItem v-for="(item, index) in items" :key="item.type === 'page' ? `p${item.value}` : `e${index}`">
          <PaginationLink v-if="item.type === 'page'" :value="item.value" :is-active="item.value === slotProps.page" />
          <PaginationEllipsis v-else />
        </PaginationItem>
        <PaginationItem>
          <PaginationNext />
        </PaginationItem>
      </PaginationContent>
    </slot>
  </PaginationRoot>
</template>
