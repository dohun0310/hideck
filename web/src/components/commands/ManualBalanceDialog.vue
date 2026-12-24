<script setup lang="ts">
import { t } from '../../i18n'
import { reactive, ref, watch } from 'vue'
import type { DeviceMgmtListItem } from '../../types/api'
import type { BalanceQuery, ManualBalanceInput } from '../../types/commands'
import { prepareManualBalanceInput } from '../../utils/manualBalance'
import { Button } from '../ui/button'
import { Dialog, DialogContent, DialogFooter, DialogHeader, DialogTitle } from '../ui/dialog'
import { Field, FieldGroup, FieldLabel } from '../ui/field'
import { Input } from '../ui/input'

const props = defineProps<{
  modelValue: boolean
  device?: DeviceMgmtListItem
  existing?: BalanceQuery
  saving: boolean
  clearing: boolean
}>()

const emit = defineEmits<{
  'update:modelValue': [value: boolean]
  save: [input: ManualBalanceInput]
  clear: []
}>()

const form = reactive({ amount: '', currency: '' })
const error = ref('')

watch(
  () => [props.modelValue, props.existing?.updated_at] as const,
  ([open]) => {
    if (!open) return
    form.amount = props.existing?.amount || ''
    form.currency = props.existing?.currency || ''
    error.value = ''
  }
)

function submit() {
  try {
    const input = prepareManualBalanceInput(form.amount, form.currency)
    error.value = ''
    emit('save', input)
  } catch (cause) {
    error.value = cause instanceof Error ? cause.message : t('commandCenter.manualDialog.invalid')
  }
}
</script>

<template>
  <Dialog
    :open="modelValue"
    @update:open="emit('update:modelValue', $event)"
  >
    <DialogContent class="sm:max-w-[440px]" :close-on-click-outside="!saving && !clearing">
      <DialogHeader>
        <DialogTitle>{{ t('commandCenter.manualDialog.title') }}</DialogTitle>
      </DialogHeader>
      <div>
        <div class="manual-balance-context">
          <strong>{{ device?.name || device?.id || t('commandCenter.manualDialog.noDevice') }}</strong>
          <span>{{ existing ? t('commandCenter.manualDialog.existingHint') : t('commandCenter.manualDialog.newHint') }}</span>
        </div>
        <form @submit.prevent="submit">
          <div v-if="error" class="manual-balance-error" role="alert">{{ error }}</div>
          <FieldGroup class="gap-4">
            <Field>
              <FieldLabel for="manual-balance-amount" required>{{ t('commandCenter.manualDialog.amount') }}</FieldLabel>
              <Input id="manual-balance-amount" v-model="form.amount" inputmode="decimal" :placeholder="t('commandCenter.manualDialog.amountPlaceholder')" :disabled="saving || clearing" />
            </Field>
            <Field>
              <FieldLabel for="manual-balance-currency">{{ t('commandCenter.manualDialog.currency') }}</FieldLabel>
              <Input id="manual-balance-currency" v-model="form.currency" maxlength="12" :placeholder="t('commandCenter.manualDialog.currencyPlaceholder')" :disabled="saving || clearing" />
            </Field>
          </FieldGroup>
          <p>{{ t('commandCenter.manualDialog.note') }}</p>
        </form>
      </div>
      <DialogFooter class="manual-balance-actions">
        <Button v-if="existing" variant="outline" class="text-destructive" :loading="clearing" :disabled="saving" @click="emit('clear')">
          {{ t('commandCenter.manualDialog.clear') }}
        </Button>
        <span />
        <Button variant="outline" :disabled="saving || clearing" @click="emit('update:modelValue', false)">{{ t('common.cancel') }}</Button>
        <Button :loading="saving" :disabled="clearing" @click="submit">{{ t('commandCenter.manualDialog.save') }}</Button>
      </DialogFooter>
    </DialogContent>
  </Dialog>
</template>

<style scoped>
.manual-balance-context { margin-bottom: 16px; padding: 12px; border: 1px solid var(--ui-border); border-radius: var(--ui-radius-lg); background: var(--ui-surface-muted); }
.manual-balance-context strong, .manual-balance-context span { display: block; }
.manual-balance-context strong { color: var(--ui-text); font-size: var(--ui-font-body); }
.manual-balance-context span, p { margin: 4px 0 0; color: var(--ui-text-muted); font-size: var(--ui-font-body-sm); line-height: 1.5; }
.manual-balance-error { margin-bottom: 12px; padding: 9px 11px; border: 1px solid color-mix(in srgb, var(--ui-danger) 38%, var(--ui-border)); color: var(--ui-danger); font-size: var(--ui-font-body-sm); }
.manual-balance-actions { width: 100%; display: grid; grid-template-columns: auto 1fr auto auto; gap: 8px; }
.manual-balance-actions > button { min-height: 42px; }
@media (max-width: 520px) {
  .manual-balance-actions { grid-template-columns: 1fr 1fr; }
  .manual-balance-actions > span { display: none; }
  .manual-balance-actions > button { min-height: 44px; }
}
</style>