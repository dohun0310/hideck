<script setup lang="ts">
import { computed, nextTick, reactive, ref, watch } from 'vue'
import type { CarrierQueryRule } from '../../types/commands'
import { DatabaseIcon, PencilIcon, PlusIcon, RefreshCwIcon, RotateCcwIcon, SaveIcon, Trash2Icon } from '@lucide/vue'
import { carrierReplySenderError } from '../../utils/commandInput'
import { editableCarrierRule, isCarrierRuleOperationBlocked } from '../../utils/carrierRuleRuntime'
import { t } from '../../i18n'
import { Button } from '../ui/button'
import { Field, FieldError, FieldLabel } from '../ui/field'
import { Input } from '../ui/input'
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '../ui/select'
import { Sheet, SheetContent, SheetHeader, SheetTitle } from '../ui/sheet'
import { Switch } from '../ui/switch'
import { Tabs, TabsContent, TabsList, TabsTrigger } from '../ui/tabs'
import { Textarea } from '../ui/textarea'

const props = defineProps<{
  modelValue: boolean
  builtIn: CarrierQueryRule[]
  custom: CarrierQueryRule[]
  saving: boolean
  loading: boolean
  loaded: boolean
  error: string
  deletingId: string
  initialRule?: CarrierQueryRule | null
  initialTab: 'custom' | 'builtin'
}>()

const emit = defineEmits<{
  'update:modelValue': [value: boolean]
  save: [rule: CarrierQueryRule, updating: boolean]
  delete: [id: string]
  restore: [id: string]
  refresh: []
}>()

const activeTab = ref('custom')
const editingID = ref('')
const sendersText = ref('')
const limitationsText = ref('')
const submitAttempted = ref(false)
const restorePendingID = ref('')
const restoreInteractionError = ref('')
const restoreCancelButton = ref<{ $el?: HTMLElement } | null>(null)
let restoreTriggerElement: HTMLElement | null = null
const form = reactive<CarrierQueryRule>(blankRule())
const isExisting = computed(() => props.custom.some((rule) => rule.id === editingID.value))
const isBuiltInOverride = computed(() => !isExisting.value && props.builtIn.some((rule) => rule.id === editingID.value))
const builtInRuleIDs = computed(() => new Set(props.builtIn.map((rule) => rule.id)))
const isCurrentOverride = computed(() => isExisting.value && builtInRuleIDs.value.has(editingID.value))
const mutationBusy = computed(() => isCarrierRuleOperationBlocked({
  loading: props.loading,
  saving: props.saving,
  deletingId: props.deletingId
}))
const sendersError = computed(() => submitAttempted.value
  ? carrierReplySenderError(form.response_mode, sendersText.value)
  : '')
const formError = computed(() => submitAttempted.value ? validateRequiredFields() : '')

watch(() => props.modelValue, (open) => {
  if (!open) return
  restorePendingID.value = ''
  restoreInteractionError.value = ''
  restoreTriggerElement = null
  if (props.initialRule) startEditing(props.initialRule)
  else resetEditor(props.initialTab)
})

watch(() => props.initialRule, (rule) => {
  if (props.modelValue && rule) startEditing(rule)
})

watch(() => props.initialTab, (tab) => {
  if (props.modelValue && !props.initialRule) resetEditor(tab)
})

watch(() => props.custom.map((rule) => rule.id).join('\n'), () => {
  if (restorePendingID.value && !props.custom.some((rule) => rule.id === restorePendingID.value)) {
    const restoredID = restorePendingID.value
    restorePendingID.value = ''
    activeTab.value = 'builtin'
    restoreTriggerElement = null
    void focusBuiltInRule(restoredID)
  }
  if (!editingID.value || isExisting.value) return
  const restored = props.builtIn.find((rule) => rule.id === editingID.value)
  if (restored) assignRule(restored)
  else startNew()
})

watch(() => props.builtIn.map((rule) => rule.id).join('\n'), () => {
  const pendingID = restorePendingID.value
  if (!pendingID || isOverride(pendingID)) return
  restoreInteractionError.value = t('commandCenter.ruleEditor.sourceChanged')
  void cancelRestore()
})

function blankRule(): CarrierQueryRule {
  return {
    id: '', mcc: '', mnc: '', operator: '', transport: 'sms', destination: '', payload: '',
    response_mode: 'sms', expected_senders: [], parser_pattern: '', currency: '', cost_status: 'unknown',
    evidence_type: 'user', evidence_url: '', limitations: [], alternative: '', enabled: true, built_in: false
  }
}

function assignRule(rule: CarrierQueryRule) {
  Object.assign(form, blankRule(), rule, {
    expected_senders: [...(rule.expected_senders || [])],
    limitations: [...(rule.limitations || [])],
    built_in: false
  })
  editingID.value = rule.id
  sendersText.value = (rule.expected_senders || []).join('\n')
  limitationsText.value = (rule.limitations || []).join('\n')
  submitAttempted.value = false
}

function startEditing(rule: CarrierQueryRule) {
  activeTab.value = 'custom'
  assignRule(editableCarrierRule(rule, props.custom))
}

function startNew() {
  resetEditor('custom')
}

function resetEditor(tab: 'custom' | 'builtin') {
  activeTab.value = tab
  Object.assign(form, blankRule())
  editingID.value = ''
  sendersText.value = ''
  limitationsText.value = ''
  submitAttempted.value = false
}

function isOverride(id: string): boolean {
  return builtInRuleIDs.value.has(id) && props.custom.some((rule) => rule.id === id)
}

function requestRestore(id: string, event: MouseEvent) {
  if (mutationBusy.value) return
  editingID.value = id
  restoreInteractionError.value = ''
  restoreTriggerElement = event.currentTarget instanceof HTMLElement ? event.currentTarget : null
  restorePendingID.value = id
  void focusRestoreCancel()
}

function confirmRestore() {
  if (!restorePendingID.value || mutationBusy.value) return
  if (!isOverride(restorePendingID.value)) {
    restoreInteractionError.value = t('commandCenter.ruleEditor.noLongerOverride')
    void cancelRestore()
    return
  }
  emit('restore', restorePendingID.value)
}

async function cancelRestore() {
  const trigger = restoreTriggerElement
  restorePendingID.value = ''
  restoreTriggerElement = null
  await nextTick()
  trigger?.focus()
}

async function focusRestoreCancel() {
  await nextTick()
  restoreCancelButton.value?.$el?.focus()
}

async function focusBuiltInRule(id: string) {
  await nextTick()
  const buttons = document.querySelectorAll<HTMLButtonElement>('.command-rule-drawer [data-builtin-rule-id]')
  for (const button of buttons) {
    if (button.dataset.builtinRuleId === id) {
      button.focus()
      return
    }
  }
}

function handleOpenChange(open: boolean) {
  if (!open && mutationBusy.value) return
  emit('update:modelValue', open)
}

function submit() {
  submitAttempted.value = true
  if (formError.value || sendersError.value) return
  emit('save', {
    ...form,
    expected_senders: lines(sendersText.value),
    limitations: lines(limitationsText.value),
    built_in: false
  }, isExisting.value)
}

function validateRequiredFields(): string {
  if (!form.id.trim()) return t('commandCenter.ruleEditor.idRequired')
  if (!/^[A-Za-z0-9][A-Za-z0-9_.-]*$/.test(form.id.trim())) return t('commandCenter.ruleEditor.idInvalid')
  if (!form.operator.trim()) return t('commandCenter.ruleEditor.operatorRequired')
  if (!/^\d{3}$/.test(form.mcc.trim())) return t('commandCenter.ruleEditor.mccInvalid')
  if (!/^\d{2,3}$/.test(form.mnc.trim())) return t('commandCenter.ruleEditor.mncInvalid')
  if (form.transport === 'sms' && (!form.destination?.trim() || !form.payload?.trim())) return t('commandCenter.ruleEditor.smsNeedsFields')
  if (form.transport === 'ussd' && !form.payload?.trim()) return t('commandCenter.ruleEditor.ussdNeedsCode')
  if (form.transport === 'unsupported' && !form.alternative?.trim()) return t('commandCenter.ruleEditor.unsupportedNeedsAlternative')
  if (form.transport === 'unsupported' && form.response_mode !== 'none') return t('commandCenter.ruleEditor.unsupportedNeedsNone')
  return sendersError.value
}

function lines(value: string) {
  return value.split('\n').map((item) => item.trim()).filter(Boolean)
}
</script>

<template>
  <Sheet :open="modelValue" @update:open="handleOpenChange">
    <SheetContent
      side="right"
      class="command-rule-drawer w-[min(720px,100vw)] gap-0 sm:max-w-none"
      overlay-class="command-rule-tray-scrim"
      :close-on-click-outside="!mutationBusy"
      :close-on-escape="!mutationBusy"
      :show-close-button="!mutationBusy"
    >
      <SheetHeader class="rule-drawer-header">
        <SheetTitle class="rule-drawer-title">{{ t('commandCenter.ruleEditor.title') }}</SheetTitle>
      </SheetHeader>
      <div class="rule-drawer-body">
        <section class="source-banner" :aria-label="t('commandCenter.ruleEditor.sourceAria')">
          <DatabaseIcon class="source-icon" aria-hidden="true" />
          <div>
            <strong>{{ t('commandCenter.ruleEditor.liveLibrary') }}</strong>
            <span>{{ t('commandCenter.ruleEditor.liveLibraryHint') }}</span>
          </div>
          <div class="source-summary">
            <small>{{ t('commandCenter.rules.builtInCount', { count: loaded ? builtIn.length : '—' }) }}</small>
            <small>{{ t('commandCenter.rules.customCount', { count: loaded ? custom.length : '—' }) }}</small>
          </div>
          <Button variant="ghost" :loading="loading" :disabled="mutationBusy" @click="emit('refresh')">
            <RefreshCwIcon v-if="!loading" class="size-4" /><span>{{ t('common.refresh') }}</span>
          </Button>
        </section>

        <div v-if="error" class="source-error" role="alert">
          <span>{{ error }}</span>
          <Button variant="ghost" :disabled="loading || mutationBusy" @click="emit('refresh')">{{ t('commandCenter.ruleEditor.reload') }}</Button>
        </div>
        <div v-if="restoreInteractionError" class="source-error" role="alert">
          <span>{{ restoreInteractionError }}</span>
          <Button variant="ghost" @click="restoreInteractionError = ''">{{ t('commandCenter.ruleEditor.close') }}</Button>
        </div>

        <section
          v-if="restorePendingID"
          class="restore-confirmation"
          role="alertdialog"
          aria-modal="false"
          aria-labelledby="restore-built-in-title"
          aria-describedby="restore-built-in-description"
        >
          <div>
            <strong id="restore-built-in-title">{{ t('commandCenter.ruleEditor.restoreTitle', { id: restorePendingID }) }}</strong>
            <span id="restore-built-in-description">{{ t('commandCenter.ruleEditor.restoreDescription') }}</span>
          </div>
          <Button ref="restoreCancelButton" variant="outline" :disabled="mutationBusy" @click="cancelRestore">{{ t('common.cancel') }}</Button>
          <Button
            class="warning-solid"
            :loading="deletingId === restorePendingID"
            :disabled="mutationBusy"
            @click="confirmRestore"
          >
            {{ t('commandCenter.ruleEditor.confirmRestore') }}
          </Button>
        </section>

        <Tabs v-model="activeTab" class="rule-tabs" :unmount-on-hide="false">
          <TabsList variant="line" class="rule-tab-list">
            <TabsTrigger value="custom">{{ t('commandCenter.ruleEditor.customTab', { count: loaded ? custom.length : '—' }) }}</TabsTrigger>
            <TabsTrigger value="builtin">{{ t('commandCenter.ruleEditor.builtInTab', { count: loaded ? builtIn.length : '—' }) }}</TabsTrigger>
          </TabsList>
          <TabsContent value="custom">
            <div class="inventory-heading">
              <div>
                <strong>{{ t('commandCenter.ruleEditor.customRules') }}</strong>
                <span>{{ t('commandCenter.ruleEditor.customRulesHint') }}</span>
              </div>
              <Button variant="outline" :disabled="mutationBusy" @click="startNew">
                <PlusIcon class="size-4" />{{ t('commandCenter.ruleEditor.newRule') }}
              </Button>
            </div>

            <div v-if="loading && !loaded" class="inventory-state">{{ t('commandCenter.ruleEditor.loadingCustom') }}</div>
            <div v-else-if="!loaded" class="inventory-state">{{ t('commandCenter.ruleEditor.customNotLoaded') }}</div>
            <div v-else-if="!custom.length" class="inventory-state">{{ t('commandCenter.ruleEditor.noCustom') }}</div>
            <div v-else class="custom-list" :aria-label="t('commandCenter.ruleEditor.customListAria')">
              <article v-for="rule in custom" :key="rule.id" :class="{ selected: editingID === rule.id }">
                <button type="button" class="rule-select" :disabled="mutationBusy" @click="assignRule(rule)">
                  <span>
                    <strong>{{ rule.operator || rule.id }}</strong>
                    <small>{{ rule.id }} · {{ rule.mcc }}/{{ rule.mnc }} · {{ t(isOverride(rule.id) ? 'commandCenter.ruleEditor.overrideTag' : 'commandCenter.ruleEditor.customTag') }}</small>
                  </span>
                  <em :class="{ disabled: !rule.enabled }">{{ t(rule.enabled ? 'commandCenter.ruleEditor.enabled' : 'commandCenter.ruleEditor.disabled') }}</em>
                </button>
                <div class="row-actions">
                  <Button variant="ghost" size="icon" :aria-label="t('commandCenter.ruleEditor.editAria', { id: rule.id })" :disabled="mutationBusy" @click="assignRule(rule)">
                    <PencilIcon class="size-4" />
                  </Button>
                  <Button
                    v-if="isOverride(rule.id)"
                    variant="ghost"
                    size="icon"
                    class="warning-text"
                    :aria-label="t('commandCenter.ruleEditor.restoreAria', { id: rule.id })"
                    :title="t('commandCenter.ruleEditor.restoreAria', { id: rule.id })"
                    :loading="deletingId === rule.id"
                    :disabled="mutationBusy"
                    @click="requestRestore(rule.id, $event)"
                  >
                    <RotateCcwIcon v-if="deletingId !== rule.id" class="size-4" />
                  </Button>
                  <Button
                    v-else
                    variant="ghost"
                    size="icon"
                    class="text-destructive"
                    :aria-label="t('commandCenter.ruleEditor.deleteAria', { id: rule.id })"
                    :loading="deletingId === rule.id"
                    :disabled="mutationBusy"
                    @click="emit('delete', rule.id)"
                  >
                    <Trash2Icon v-if="deletingId !== rule.id" class="size-4" />
                  </Button>
                </div>
              </article>
            </div>

            <div class="editor-heading">
              <div>
                <span>{{ t(isExisting ? 'commandCenter.ruleEditor.editMode' : isBuiltInOverride ? 'commandCenter.ruleEditor.overrideMode' : 'commandCenter.ruleEditor.createMode') }}</span>
                <h3>{{ t(isExisting ? 'commandCenter.ruleEditor.editHeading' : isBuiltInOverride ? 'commandCenter.ruleEditor.overrideHeading' : 'commandCenter.ruleEditor.newHeading', { id: editingID }) }}</h3>
              </div>
              <Button v-if="isExisting" variant="ghost" :disabled="mutationBusy" @click="startNew">{{ t('commandCenter.ruleEditor.exitEdit') }}</Button>
            </div>

            <form class="rule-form" @submit.prevent="submit">
              <div v-if="formError && !sendersError" class="form-error" role="alert">{{ formError }}</div>
              <div class="form-grid">
                <Field class="rule-field">
                  <FieldLabel for="rule-field-id" required>{{ t('commandCenter.ruleEditor.fields.id') }}</FieldLabel>
                  <Input id="rule-field-id" v-model="form.id" :disabled="isExisting || isBuiltInOverride || mutationBusy" placeholder="carrier_variant" />
                </Field>
            <Field class="rule-field">
              <FieldLabel for="rule-field-operator" required>{{ t('commandCenter.ruleEditor.fields.operator') }}</FieldLabel>
              <Input id="rule-field-operator" v-model="form.operator" :disabled="mutationBusy" />
            </Field>
            <Field class="rule-field">
              <FieldLabel for="rule-field-mcc" required>MCC</FieldLabel>
              <Input id="rule-field-mcc" v-model="form.mcc" :disabled="mutationBusy" maxlength="3" />
            </Field>
            <Field class="rule-field">
              <FieldLabel for="rule-field-mnc" required>MNC</FieldLabel>
              <Input id="rule-field-mnc" v-model="form.mnc" :disabled="mutationBusy" maxlength="3" />
            </Field>
            <Field class="rule-field">
              <FieldLabel for="rule-field-spn">{{ t('commandCenter.ruleEditor.fields.spn') }}</FieldLabel>
              <Input id="rule-field-spn" v-model="form.spn" :disabled="mutationBusy" />
            </Field>
            <Field class="rule-field">
              <FieldLabel for="rule-field-variant">{{ t('commandCenter.ruleEditor.fields.variant') }}</FieldLabel>
              <Input id="rule-field-variant" v-model="form.variant" :disabled="mutationBusy" />
            </Field>
                <Field class="rule-field">
                  <FieldLabel for="rule-field-transport" required>{{ t('commandCenter.ruleEditor.fields.transport') }}</FieldLabel>
                  <Select :model-value="form.transport" :disabled="mutationBusy" @update:model-value="form.transport = $event as CarrierQueryRule['transport']">
                    <SelectTrigger id="rule-field-transport" class="w-full">
                      <SelectValue />
                    </SelectTrigger>
                    <SelectContent>
                      <SelectItem value="sms">SMS</SelectItem>
                      <SelectItem value="ussd">USSD / USSI</SelectItem>
                      <SelectItem value="unsupported">{{ t('commandCenter.ruleEditor.transportUnsupported') }}</SelectItem>
                    </SelectContent>
                  </Select>
                </Field>
                <Field class="rule-field">
                  <FieldLabel for="rule-field-response-mode" required>{{ t('commandCenter.ruleEditor.fields.responseMode') }}</FieldLabel>
                  <Select :model-value="form.response_mode" :disabled="mutationBusy" @update:model-value="form.response_mode = $event as CarrierQueryRule['response_mode']">
                    <SelectTrigger id="rule-field-response-mode" class="w-full">
                      <SelectValue />
                    </SelectTrigger>
                    <SelectContent>
                      <SelectItem value="sms">{{ t('commandCenter.ruleEditor.responseSms') }}</SelectItem>
                      <SelectItem value="direct">{{ t('commandCenter.ruleEditor.responseDirect') }}</SelectItem>
                      <SelectItem value="none">{{ t('commandCenter.ruleEditor.responseNone') }}</SelectItem>
                    </SelectContent>
                  </Select>
                </Field>
            <Field class="rule-field">
              <FieldLabel for="rule-field-destination">{{ t('commandCenter.ruleEditor.fields.destination') }}</FieldLabel>
              <Input id="rule-field-destination" v-model="form.destination" :disabled="mutationBusy" />
            </Field>
            <Field class="rule-field">
              <FieldLabel for="rule-field-payload">{{ t('commandCenter.ruleEditor.fields.payload') }}</FieldLabel>
              <Input id="rule-field-payload" v-model="form.payload" :disabled="mutationBusy" />
            </Field>
            <Field class="rule-field">
              <FieldLabel for="rule-field-currency">{{ t('commandCenter.ruleEditor.fields.currency') }}</FieldLabel>
              <Input id="rule-field-currency" v-model="form.currency" :disabled="mutationBusy" placeholder="GBP" />
            </Field>
            <Field class="rule-field">
              <FieldLabel for="rule-field-cost-status">{{ t('commandCenter.ruleEditor.fields.costStatus') }}</FieldLabel>
              <Input id="rule-field-cost-status" v-model="form.cost_status" :disabled="mutationBusy" />
            </Field>
              </div>
              <Field class="rule-field" :invalid="!!sendersError">
                <FieldLabel for="rule-field-senders" :required="form.response_mode === 'sms'">{{ t('commandCenter.ruleEditor.fields.senders') }}</FieldLabel>
                <Textarea id="rule-field-senders" v-model="sendersText" :rows="2" class="min-h-0 resize-y" :disabled="mutationBusy" :aria-invalid="!!sendersError || undefined" />
                <FieldError :errors="sendersError" />
              </Field>
          <Field class="rule-field">
            <FieldLabel for="rule-field-parser-pattern">{{ t('commandCenter.ruleEditor.fields.parserPattern') }}</FieldLabel>
            <Textarea id="rule-field-parser-pattern" v-model="form.parser_pattern" :rows="2" class="min-h-0 resize-y" :disabled="mutationBusy" />
          </Field>
          <Field class="rule-field">
            <FieldLabel for="rule-field-evidence-type">{{ t('commandCenter.ruleEditor.fields.evidenceType') }}</FieldLabel>
            <Input id="rule-field-evidence-type" v-model="form.evidence_type" :disabled="mutationBusy" />
          </Field>
          <Field class="rule-field">
            <FieldLabel for="rule-field-evidence-url">{{ t('commandCenter.ruleEditor.fields.evidenceUrl') }}</FieldLabel>
            <Input id="rule-field-evidence-url" v-model="form.evidence_url" :disabled="mutationBusy" />
          </Field>
          <Field class="rule-field">
            <FieldLabel for="rule-field-limitations">{{ t('commandCenter.ruleEditor.fields.limitations') }}</FieldLabel>
            <Textarea id="rule-field-limitations" v-model="limitationsText" :rows="2" class="min-h-0 resize-y" :disabled="mutationBusy" />
          </Field>
          <Field class="rule-field">
            <FieldLabel for="rule-field-alternative">{{ t('commandCenter.ruleEditor.fields.alternative') }}</FieldLabel>
            <Textarea id="rule-field-alternative" v-model="form.alternative" :rows="2" class="min-h-0 resize-y" :disabled="mutationBusy" />
          </Field>
              <Field orientation="horizontal" class="rule-field rule-switch">
                <Switch id="rule-field-enabled" v-model="form.enabled" :disabled="mutationBusy" />
                <FieldLabel for="rule-field-enabled">{{ t('commandCenter.ruleEditor.fields.enabled') }}</FieldLabel>
              </Field>
              <div class="form-actions">
                <Button
                  v-if="isCurrentOverride"
                  variant="outline"
                  class="warning-text"
                  :loading="deletingId === form.id"
                  :disabled="mutationBusy"
                  @click="requestRestore(form.id, $event)"
                >
                  {{ t('commandCenter.ruleEditor.restoreBuiltIn') }}
                </Button>
                <Button
                  v-else-if="isExisting"
                  variant="outline"
                  class="text-destructive"
                  :loading="deletingId === form.id"
                  :disabled="mutationBusy"
                  @click="emit('delete', form.id)"
                >
                  <Trash2Icon v-if="deletingId !== form.id" class="size-4" />{{ t('common.delete') }}
                </Button>
                <Button type="submit" :loading="saving" :disabled="mutationBusy">
                  <SaveIcon v-if="!saving" class="size-4" />{{ t(isExisting ? 'commandCenter.ruleEditor.saveChanges' : isBuiltInOverride ? 'commandCenter.ruleEditor.saveOverride' : 'commandCenter.ruleEditor.createRule') }}
                </Button>
              </div>
            </form>
          </TabsContent>

          <TabsContent value="builtin">
            <div class="readonly-note">
              <strong>{{ t('commandCenter.ruleEditor.readonlyTitle') }}</strong>
              <span>{{ t('commandCenter.ruleEditor.readonlyHint') }}</span>
            </div>
            <div v-if="loading && !loaded" class="inventory-state">{{ t('commandCenter.ruleEditor.loadingBuiltIn') }}</div>
            <div v-else-if="!loaded" class="inventory-state">{{ t('commandCenter.ruleEditor.builtInNotLoaded') }}</div>
            <div v-else-if="!builtIn.length" class="inventory-state">{{ t('commandCenter.ruleEditor.noBuiltIn') }}</div>
            <div v-else class="builtin-list">
              <article v-for="rule in builtIn" :key="rule.id" :class="{ overridden: isOverride(rule.id) }">
                <div>
                  <span class="builtin-identity">
                    <strong>{{ rule.operator }}</strong>
                    <small v-if="isOverride(rule.id)">{{ t('commandCenter.ruleEditor.overriddenTag') }}</small>
                  </span>
                  <code>{{ rule.mcc }}/{{ rule.mnc }}</code>
                  <span class="builtin-actions">
                    <Button
                      variant="ghost"
                      :disabled="mutationBusy"
                      :data-builtin-rule-id="rule.id"
                      @click="startEditing(rule)"
                    >
                      <PencilIcon class="size-4" />{{ t(isOverride(rule.id) ? 'commandCenter.ruleEditor.editOverride' : 'commandCenter.ruleEditor.overrideEdit') }}
                    </Button>
                    <Button
                      v-if="isOverride(rule.id)"
                      variant="ghost"
                      class="warning-text"
                      :loading="deletingId === rule.id"
                      :disabled="mutationBusy"
                      @click="requestRestore(rule.id, $event)"
                    >
                      {{ t('commandCenter.ruleEditor.restoreShort') }}
                    </Button>
                  </span>
                </div>
                <p v-if="rule.transport !== 'unsupported'">{{ rule.transport.toUpperCase() }} · {{ rule.destination || rule.payload }} · {{ rule.payload }}</p>
                <p v-else>{{ rule.alternative }}</p>
                <a v-if="rule.evidence_url" :href="rule.evidence_url" target="_blank" rel="noreferrer">{{ t('commandCenter.ruleEditor.evidenceLink') }}</a>
              </article>
            </div>
          </TabsContent>
        </Tabs>
      </div>
    </SheetContent>
  </Sheet>
</template>

<style scoped>
:global(.command-rule-tray-scrim) { background: color-mix(in srgb, #000 54%, transparent); }
:global(.command-rule-drawer) { border-radius: var(--ui-radius-lg) 0 0 var(--ui-radius-lg); background: var(--ui-surface); }
.rule-drawer-header { min-height: 64px; padding: 10px 64px 10px 18px; border-bottom: 1px solid var(--ui-border); color: var(--ui-text); justify-content: center; }
.rule-drawer-title { font-size: 18px; font-weight: 650; }
.rule-drawer-body { flex: 1 1 auto; min-height: 0; padding: 0 18px 24px; overflow-y: auto; }
.source-banner { min-width: 0; margin-bottom: 12px; padding: 11px 0; border-bottom: 1px solid var(--ui-border); display: grid; grid-template-columns: auto minmax(0, 1fr) auto auto; align-items: center; gap: 10px; }
.rule-tab-list { width: 100%; height: auto; justify-content: flex-start; border-bottom: 1px solid var(--ui-border); }
.rule-tab-list > button { flex: 0 0 auto; min-height: 44px; padding-inline: 12px; }
:global(.command-rule-drawer [data-slot="sheet-close"]) { top: 10px; right: 10px; width: 44px; height: 44px; display: grid; place-items: center; }
.source-banner > .source-icon { width: 20px; height: 20px; color: var(--ui-primary); }
.source-banner strong, .source-banner span { display: block; }
.source-banner strong { color: var(--ui-text); font-size: var(--ui-font-body-sm); }
.source-banner span { margin-top: 2px; color: var(--ui-muted); font-size: var(--ui-font-body-sm); }
.source-summary { display: flex; gap: 6px; }
.source-summary small { padding: 4px 8px; border: 1px solid var(--ui-border); border-radius: var(--ui-radius-sm); color: var(--ui-text-muted); font-size: var(--ui-font-caption); white-space: nowrap; }
.source-banner > button { min-height: 40px; color: var(--ui-primary); }
.source-error, .form-error { padding: 10px 12px; border: 1px solid color-mix(in srgb, var(--ui-danger) 38%, var(--ui-border)); background: color-mix(in srgb, var(--ui-danger) 7%, transparent); color: var(--ui-danger); font-size: var(--ui-font-body-sm); }
.source-error { margin-bottom: 12px; display: flex; align-items: center; justify-content: space-between; gap: 10px; }
.source-error > button { color: var(--ui-danger); }
.restore-confirmation { position: sticky; top: 8px; z-index: 4; margin: 12px 0; padding: 12px; border: 1px solid color-mix(in srgb, var(--ui-warning) 48%, var(--ui-border)); border-radius: var(--ui-radius-md); background: var(--ui-surface-strong); box-shadow: var(--ui-shadow-md); display: grid; grid-template-columns: minmax(0, 1fr) auto auto; align-items: center; gap: 8px; }
.restore-confirmation strong, .restore-confirmation span { display: block; }
.restore-confirmation strong { color: var(--ui-text); font-size: var(--ui-font-body); }
.restore-confirmation span { margin-top: 3px; color: var(--ui-text-muted); font-size: var(--ui-font-body-sm); line-height: 1.45; }
.restore-confirmation > button { min-height: 40px; }
.warning-solid { background: var(--ui-warning); color: #fff; }
.warning-solid:hover { background: color-mix(in srgb, var(--ui-warning) 88%, #000); }
.warning-text { color: var(--ui-warning); }
.inventory-heading, .editor-heading { display: flex; align-items: center; justify-content: space-between; gap: 12px; }
.inventory-heading { padding: 4px 0 12px; }
.inventory-heading strong, .inventory-heading span { display: block; }
.inventory-heading strong { color: var(--ui-text); font-size: 13px; }
.inventory-heading span { margin-top: 3px; color: var(--ui-muted); font-size: var(--ui-font-body-sm); }
.inventory-heading > button { min-height: 40px; }
.inventory-state { min-height: 88px; border-block: 1px solid var(--ui-border); color: var(--ui-muted); display: grid; place-items: center; font-size: var(--ui-font-caption); }
.custom-list { border-top: 1px solid var(--ui-border); }
.custom-list article { min-width: 0; min-height: 56px; border-bottom: 1px solid var(--ui-border); display: grid; grid-template-columns: minmax(0, 1fr) auto; align-items: center; transition: background-color 120ms ease; }
.custom-list article.selected { background: color-mix(in srgb, var(--ui-primary) 8%, transparent); box-shadow: inset 2px 0 var(--ui-primary); }
.rule-select { min-width: 0; min-height: 55px; padding: 8px 10px; border: 0; background: transparent; color: inherit; display: flex; align-items: center; justify-content: space-between; gap: 10px; text-align: left; cursor: pointer; }
.rule-select:disabled { cursor: not-allowed; opacity: .5; }
.rule-select > span { min-width: 0; }
.rule-select strong, .rule-select small { display: block; min-width: 0; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
.rule-select strong { color: var(--ui-text); font-size: var(--ui-font-body-sm); }
.rule-select small { margin-top: 3px; color: var(--ui-muted); font: var(--ui-font-body-sm) ui-monospace, SFMono-Regular, Menlo, monospace; }
.rule-select em { padding: 3px 6px; border: 1px solid color-mix(in srgb, var(--ui-success) 42%, var(--ui-border)); border-radius: 999px; color: var(--ui-success); font-size: var(--ui-font-caption); font-style: normal; white-space: nowrap; }
.rule-select em.disabled { border-color: var(--ui-border); color: var(--ui-muted); }
.row-actions { padding-right: 3px; display: flex; }
.row-actions > button { width: 40px; height: 40px; padding: 0; }
.editor-heading { margin-top: 22px; padding: 15px 0 11px; border-top: 1px solid var(--ui-border); }
.editor-heading span { color: var(--ui-primary); font: var(--ui-font-caption)/1.2 ui-monospace, SFMono-Regular, Menlo, monospace; letter-spacing: .14em; }
.editor-heading h3 { margin: 4px 0 0; color: var(--ui-text); font-size: 15px; }
.form-grid { display: grid; grid-template-columns: 1fr 1fr; gap: 0 14px; }
.form-error { margin-bottom: 14px; }
.rule-field { margin-bottom: 15px; gap: 8px; }
.rule-form [data-slot="input"], .rule-form [data-slot="select-trigger"], .form-actions > button { min-height: 44px; }
.form-actions { position: sticky; bottom: 0; z-index: 2; padding: 12px 0; display: flex; justify-content: flex-end; gap: 8px; background: var(--ui-surface); border-top: 1px solid var(--ui-border); }
.readonly-note { padding: 12px 0 14px; border-bottom: 1px solid var(--ui-border); }
.readonly-note strong, .readonly-note span { display: block; }
.readonly-note strong { color: var(--ui-primary); font-size: var(--ui-font-body-sm); }
.readonly-note span { margin-top: 4px; color: var(--ui-muted); font-size: var(--ui-font-body-sm); line-height: 1.5; }
.builtin-list article { padding: 13px 2px; border-bottom: 1px solid var(--ui-border); }
.builtin-list article.overridden { background: color-mix(in srgb, var(--ui-warning) 6%, transparent); box-shadow: inset 2px 0 var(--ui-warning); }
.builtin-list article > div { display: grid; grid-template-columns: minmax(0, 1fr) auto auto; align-items: center; gap: 12px; }
.builtin-identity strong, .builtin-identity small { display: block; }
.builtin-identity small { margin-top: 3px; color: var(--ui-warning); font-size: var(--ui-font-caption); }
.builtin-actions { display: flex; align-items: center; }
.builtin-actions > button { min-height: 40px; color: var(--ui-primary); }
.builtin-actions > button.warning-text { color: var(--ui-warning); }
.builtin-list code, .builtin-list p { color: var(--ui-muted); font-size: var(--ui-font-body-sm); }
.builtin-list p { margin: 6px 0; line-height: 1.5; }
.builtin-list a { color: var(--ui-primary); font-size: var(--ui-font-body-sm); }
@media (max-width: 560px) {
  :global(.command-rule-drawer) { border-radius: 0; }
  .source-banner { grid-template-columns: auto minmax(0, 1fr) auto; }
  .source-summary { grid-column: 2 / -1; flex-wrap: wrap; }
  .source-banner > button, .inventory-heading > button, .source-error > button, .row-actions > button { min-height: 44px; }
  .restore-confirmation { grid-template-columns: 1fr 1fr; }
  .restore-confirmation > div { grid-column: 1 / -1; }
  .restore-confirmation > button { min-height: 44px; }
  .form-grid { grid-template-columns: 1fr; }
  .inventory-heading { align-items: flex-start; }
  .inventory-heading span { max-width: 210px; }
  .rule-select { min-height: 60px; padding-inline: 8px; }
  .row-actions > button { width: 44px; height: 44px; }
  .builtin-list article > div { grid-template-columns: minmax(0, 1fr) auto; }
  .builtin-actions { grid-column: 1 / -1; justify-self: start; flex-wrap: wrap; }
  .builtin-actions > button { min-height: 44px; }
}
@media (prefers-reduced-motion: reduce) { .custom-list article { transition: none; } }
</style>
