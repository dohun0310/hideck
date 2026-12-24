<script setup lang="ts">
import type { HTMLAttributes } from 'vue'
import type { FieldErrorItem } from '.'
import { computed } from 'vue'
import { cn } from 'cn'

const props = defineProps<{
  class?: HTMLAttributes['class']
  // One message or a list; duplicates are dropped and several messages render as a list.
  errors?: FieldErrorItem | FieldErrorItem[]
}>()

const messages = computed(() => {
  const list = Array.isArray(props.errors) ? props.errors : [props.errors]
  const texts = list
    .map(error => (typeof error === 'string' ? error : error?.message))
    .filter((message): message is string => Boolean(message))
  return [...new Set(texts)]
})
</script>

<template>
  <div
    v-if="$slots.default || messages.length"
    role="alert"
    data-slot="field-error"
    :class="cn('text-sm font-normal text-destructive', props.class)"
  >
    <slot v-if="$slots.default" />
    <template v-else-if="messages.length === 1">
      {{ messages[0] }}
    </template>
    <ul v-else class="ml-4 flex list-disc flex-col gap-1">
      <li v-for="message in messages" :key="message">
        {{ message }}
      </li>
    </ul>
  </div>
</template>
