<script setup lang="ts">
import { t } from '../i18n'

defineProps<{ disabled?: boolean; allowPlus?: boolean; plusDisabled?: boolean }>()

defineEmits<{ digit: [digit: string] }>()

const keys = [
  { digit: '1', letters: '' }, { digit: '2', letters: 'ABC' }, { digit: '3', letters: 'DEF' },
  { digit: '4', letters: 'GHI' }, { digit: '5', letters: 'JKL' }, { digit: '6', letters: 'MNO' },
  { digit: '7', letters: 'PQRS' }, { digit: '8', letters: 'TUV' }, { digit: '9', letters: 'WXYZ' },
  { digit: '*', letters: '' }, { digit: '0', letters: '' }, { digit: '#', letters: '' }
]
</script>

<template>
  <div class="dial-pad-group">
    <div class="dial-pad" role="group" :aria-label="t('calls.dialPad.label')">
      <button
        v-for="key in keys"
        :key="key.digit"
        type="button"
        class="dial-key"
        :disabled="disabled"
        :aria-label="t('calls.dialPad.key', { key: key.digit }) + (key.letters ? `, ${key.letters}` : '')"
        @click="$emit('digit', key.digit)"
      >
        <span>{{ key.digit }}</span>
        <small>{{ key.letters }}</small>
      </button>
    </div>
    <button
      v-if="allowPlus"
      type="button"
      class="dial-plus"
      :aria-label="t('calls.dialPad.plusAria')"
      :disabled="disabled || plusDisabled"
      @click="$emit('digit', '+')"
    >
      <span aria-hidden="true">+</span> {{ t('calls.dialPad.international') }}
    </button>
  </div>
</template>

<style scoped>
.dial-pad-group { width: 276px; max-width: 100%; }
.dial-pad {
  margin: 0 auto;
  display: grid;
  grid-template-columns: repeat(3, 1fr);
  gap: 6px;
}

.dial-key {
  min-height: 52px;
  display: flex;
  align-items: center;
  justify-content: center;
  flex-direction: column;
  border: 0;
  border-radius: var(--ui-radius-sm);
  background: var(--ui-surface-muted);
  color: var(--ui-text);
  cursor: pointer;
}

.dial-key:hover:not(:disabled) {
  background: var(--ui-border-muted);
}

.dial-key:active:not(:disabled) { background: var(--ui-surface-strong); }
.dial-key:disabled { cursor: not-allowed; opacity: .45; }
.dial-key span { font-variant-numeric: tabular-nums; font-size: 22px; line-height: 1; }
.dial-key small { min-height: 12px; margin-top: 4px; color: var(--ui-text-muted); font-size: var(--ui-font-caption); letter-spacing: .05em; }
.dial-plus {
  min-height: 44px;
  width: 100%;
  margin-top: 6px;
  border: 0;
  border-radius: var(--ui-radius-sm);
  background: none;
  color: var(--ui-text-muted);
  cursor: pointer;
}
.dial-plus span { font-size: 20px; vertical-align: -1px; }
.dial-plus:hover:not(:disabled) { color: var(--ui-text); background: var(--ui-surface-muted); }
.dial-key:focus-visible, .dial-plus:focus-visible { outline: 2px solid var(--ui-primary); outline-offset: 2px; }
.dial-plus:disabled { cursor: not-allowed; opacity: .45; }

</style>
