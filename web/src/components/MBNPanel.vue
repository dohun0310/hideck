<script setup lang="ts">
import { computed, ref, toRef, watch } from 'vue'
import { FileIcon, RefreshCwIcon } from '@lucide/vue'
import { useMBN } from '../composables/useMBN'
import { mbnStatusLabel, mbnStageLabel, mbnKindLabel, type MBNProfile } from '../services/mbn'
import MBNFileLibrary from './MBNFileLibrary.vue'
import MBNPolicyEditor from './MBNPolicyEditor.vue'
import { Alert, AlertDescription, AlertTitle } from './ui/alert'
import { Button } from './ui/button'
import { Checkbox, CheckboxGroup } from './ui/checkbox'
import { ComboboxSelect } from './ui/combobox'
import { Field, FieldLabel } from './ui/field'
import { Input } from './ui/input'
import { Label } from './ui/label'
import { MessageBox } from './ui/message-box'
import { NumberField } from './ui/number-field'
import { Pagination } from './ui/pagination'
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from './ui/select'
import { Switch } from './ui/switch'
import { Tabs, TabsContent, TabsList, TabsTrigger } from './ui/tabs'
import { t } from '../i18n'

const props = defineProps<{ deviceId: string }>()
const { snapshot, operations, assets, error, loading, submitting, active, inspect, refreshJobs, refreshFiles, start, cancel, bindCurrent, report } = useMBN(toRef(props, 'deviceId'))
const selected = ref(''), auto = ref(false), candidates = ref<string[]>([]), goal = ref('registration'), target = ref('')
const recovery = ref(180), registration = ref(120), stability = ref(30), page = ref(1)
const probeURL = ref(''), allowData = ref(false), allowNativeIMS = ref(false)
const blocked = computed(() => !!active.value || submitting.value || loading.value)
const current = computed(() => snapshot.value?.profiles.find(item => item.activated)?.name || t('esimPolicy.mbn.panel.unconfirmed'))
const profileOptions = computed(() => (snapshot.value?.profiles || []).map(item => ({ value: item.name, label: item.name })))
const history = computed(() => operations.value.slice((page.value - 1) * 8, page.value * 8))
watch(() => props.deviceId, () => { selected.value = ''; candidates.value = []; page.value = 1 })
async function remove(profile: MBNProfile) {
  if (blocked.value) return
  const original = snapshot.value, id = props.deviceId, replacement = selected.value
  try {
    const result = await MessageBox.prompt(t('esimPolicy.mbn.panel.deletePrompt', { name: profile.name }), t('esimPolicy.mbn.panel.deleteTitle'), { inputValidator: value => value === profile.name || t('esimPolicy.mbn.panel.deleteNameHint'), confirmButtonText: t('esimPolicy.profile.confirmDelete'), cancelButtonText: t('common.cancel'), type: 'warning' })
    if (props.deviceId !== id || snapshot.value !== original) return
    await start({ kind: 'delete', profile: profile.name, confirm_name: result.value, accept_no_backup: true, replacement }, t('esimPolicy.mbn.panel.deleteConfirmNote'))
  } catch (err) { if (err !== 'cancel' && err !== 'close') report(err) }
}
function move(index: number, delta: number) {
  const next = [...candidates.value], other = index + delta
  if (other < 0 || other >= next.length) return
  ;[next[index], next[other]] = [next[other]!, next[index]!]; candidates.value = next
}
</script>

<template>
  <section class="mbn-panel" :aria-label="t('esimPolicy.mbn.panel.ariaLabel')">
    <header class="mbn-panel-header"><p>{{ t('esimPolicy.mbn.panel.intro') }}</p><Button variant="outline" class="mbn-action" :loading="loading" :disabled="!!active" @click="inspect()"><RefreshCwIcon v-if="!loading" class="size-4" aria-hidden="true" />{{ snapshot ? t('esimPolicy.mbn.panel.refreshProfiles') : t('esimPolicy.mbn.panel.readProfiles') }}</Button></header>
    <Alert v-if="error" variant="destructive" show-icon><AlertTitle class="line-clamp-none">{{ error }}</AlertTitle></Alert>
    <Alert v-if="active" variant="info"><AlertTitle class="line-clamp-none">{{ `${mbnStatusLabel(active.status)} · ${mbnStageLabel(active.stage)}` }}</AlertTitle><AlertDescription class="mbn-active"><p>{{ t('esimPolicy.mbn.panel.activeHint') }}</p><Button variant="outline" class="mbn-action" :disabled="active.cancel_requested" @click="cancel">{{ active.cancel_requested ? t('esimPolicy.mbn.status.cancelling') : t('esimPolicy.mbn.panel.cancelTask') }}</Button></AlertDescription></Alert>
    <div v-if="!snapshot" class="mbn-empty"><FileIcon class="mbn-empty-icon" aria-hidden="true" /><div><strong>{{ t('esimPolicy.mbn.panel.emptyTitle') }}</strong><p>{{ t('esimPolicy.mbn.panel.emptyHint') }}</p></div></div>
    <template v-if="snapshot">
      <div class="mbn-summary">
        <div class="mbn-summary-current"><span>{{ t('esimPolicy.mbn.panel.currentProfile') }}</span><strong>{{ current }}</strong></div>
        <div><span>{{ t('esimPolicy.mbn.panel.moduleFirmware') }}</span><strong>{{ snapshot.owner.model }}</strong><small>{{ snapshot.owner.firmware }}</small></div>
        <div><span>{{ t('esimPolicy.mbn.panel.autoSelect') }}</span><strong>{{ snapshot.autosel ? t('esimPolicy.panel.on') : t('esimPolicy.panel.off') }}</strong><small>AutoSel</small></div>
      </div>
      <Tabs default-value="profiles" :unmount-on-hide="false" class="mbn-tabs">
        <TabsList variant="line" class="mbn-tab-list">
          <TabsTrigger value="profiles" class="mbn-tab">{{ t('esimPolicy.mbn.panel.tabProfiles') }}</TabsTrigger>
          <TabsTrigger value="files" class="mbn-tab">{{ t('esimPolicy.mbn.panel.tabFiles') }}</TabsTrigger>
          <TabsTrigger value="binding" class="mbn-tab">{{ t('esimPolicy.mbn.panel.tabSimBinding') }}</TabsTrigger>
          <TabsTrigger value="trial" class="mbn-tab">{{ t('esimPolicy.mbn.panel.tabTrial') }}</TabsTrigger>
        </TabsList>
        <TabsContent value="profiles" class="mbn-pane">
          <!-- A disabled fieldset blocks every control inside, as the el-form disabled prop did. -->
          <fieldset class="mbn-controls" :disabled="blocked">
            <Field><FieldLabel for="mbn-use-profile" class="mbn-label">{{ t('esimPolicy.mbn.panel.useProfile') }}</FieldLabel><ComboboxSelect id="mbn-use-profile" v-model="selected" class="w-full" :options="profileOptions" :disabled="blocked" :placeholder="t('esimPolicy.mbn.selectProfilePlaceholder')" /><p class="mbn-field-hint">{{ t('esimPolicy.mbn.panel.replacementHint') }}</p></Field>
            <Field><FieldLabel for="mbn-autosel" class="mbn-label">{{ t('esimPolicy.mbn.panel.autoSelectLabel') }}</FieldLabel><div class="mbn-switch-row"><Switch id="mbn-autosel" v-model="auto" :disabled="blocked" /><span>{{ t('esimPolicy.mbn.panel.autoSelectHint') }}</span></div></Field>
            <Button class="mbn-action mbn-controls-submit" :disabled="!snapshot.capabilities.autosel || (!auto && (!selected || !snapshot.capabilities.select))" :loading="submitting" @click="start({ kind: 'apply', profile: selected, autosel: auto }, t('esimPolicy.mbn.panel.applyConfirm'))">{{ t('esimPolicy.mbn.panel.applyAndRestart') }}</Button>
          </fieldset>
          <div class="mbn-list-heading"><h4>{{ t('esimPolicy.mbn.panel.profilesInModule') }}</h4><span>{{ t('esimPolicy.mbn.panel.profileCount', { count: snapshot.profiles.length }) }}</span></div>
          <ul class="mbn-profiles"><li v-for="p in snapshot.profiles" :key="p.name"><div><strong>{{ p.name }}</strong><small>{{ t('esimPolicy.mbn.panel.version') }} {{ p.version || t('esimPolicy.mbn.panel.unknown') }} · {{ t('esimPolicy.mbn.panel.date') }} {{ p.date || t('esimPolicy.mbn.panel.unknown') }}</small><div class="mbn-profile-status"><span v-if="p.activated" class="is-current">{{ t('esimPolicy.mbn.panel.inUse') }}</span><span v-if="p.selected">{{ t('esimPolicy.mbn.panel.selected') }}</span><span v-if="!p.selected && !p.activated">{{ t('esimPolicy.mbn.panel.notEnabled') }}</span></div></div><Button variant="outline" class="mbn-action text-destructive hover:text-destructive" :disabled="blocked || !snapshot.capabilities.delete" @click="remove(p)">{{ t('common.delete') }}</Button></li></ul>
        </TabsContent>
        <TabsContent value="files" class="mbn-pane"><MBNFileLibrary :assets="assets" :blocked="blocked" :can-import="snapshot.capabilities.add" @refresh="refreshFiles" @error="report" @import="id => start({ kind: 'import', asset_id: id, accept_unknown_compatibility: true }, t('esimPolicy.mbn.panel.importConfirm'))" /></TabsContent>
        <TabsContent value="binding" class="mbn-pane"><MBNPolicyEditor :device-id="deviceId" :snapshot="snapshot" :assets="assets" :blocked="blocked" @error="report" /><Button variant="outline" class="mbn-action" :disabled="blocked" @click="bindCurrent">{{ t('esimPolicy.mbn.panel.bindCurrent') }}</Button></TabsContent>
        <TabsContent value="trial" class="mbn-pane">
          <p>{{ t('esimPolicy.mbn.panel.trialIntro') }}</p>
          <fieldset class="mbn-trial" :disabled="blocked">
            <Field><FieldLabel id="mbn-trial-candidates-label" class="mbn-label">{{ t('esimPolicy.mbn.panel.trialCandidates') }}</FieldLabel><CheckboxGroup v-model="candidates" class="gap-0" aria-labelledby="mbn-trial-candidates-label" :disabled="blocked"><div v-for="(p, index) in snapshot.profiles" :key="p.name" class="mbn-check"><Checkbox :id="`mbn-candidate-${index}`" :value="p.name" /><Label :for="`mbn-candidate-${index}`">{{ p.name }}</Label></div></CheckboxGroup></Field>
            <ol class="mbn-order"><li v-for="(name, index) in candidates" :key="name"><span>{{ name }}</span><Button variant="outline" class="mbn-action" :disabled="index === 0" @click="move(index, -1)">{{ t('esimPolicy.mbn.panel.moveUp') }}</Button><Button variant="outline" class="mbn-action" :disabled="index === candidates.length - 1" @click="move(index, 1)">{{ t('esimPolicy.mbn.panel.moveDown') }}</Button></li></ol>
            <Field><FieldLabel for="mbn-trial-goal" class="mbn-label">{{ t('esimPolicy.mbn.panel.trialGoal') }}</FieldLabel><Select v-model="goal" :disabled="blocked"><SelectTrigger id="mbn-trial-goal" class="w-full"><SelectValue /></SelectTrigger><SelectContent><SelectItem value="registration">{{ t('esimPolicy.mbn.panel.goalRegistration') }}</SelectItem><SelectItem value="data">{{ t('esimPolicy.mbn.panel.goalData') }}</SelectItem><SelectItem value="ims">{{ t('esimPolicy.mbn.panel.goalIms') }}</SelectItem></SelectContent></Select></Field>
            <template v-if="goal === 'data'"><Field><FieldLabel for="mbn-trial-probe" class="mbn-label">{{ t('esimPolicy.mbn.panel.probeUrlLabel') }}</FieldLabel><Input id="mbn-trial-probe" v-model="probeURL" placeholder="https://…" /></Field><div class="mbn-check"><Checkbox id="mbn-trial-allow-data" v-model="allowData" /><Label for="mbn-trial-allow-data">{{ t('esimPolicy.mbn.panel.allowData') }}</Label></div></template>
            <div v-if="goal === 'ims'" class="mbn-check"><Checkbox id="mbn-trial-allow-ims" v-model="allowNativeIMS" /><Label for="mbn-trial-allow-ims">{{ t('esimPolicy.mbn.panel.allowNativeIms') }}</Label></div>
            <Field><FieldLabel for="mbn-trial-target" class="mbn-label">{{ t('esimPolicy.mbn.panel.targetPlmn') }}</FieldLabel><Input id="mbn-trial-target" v-model="target" /></Field>
            <div class="mbn-times"><Field><FieldLabel for="mbn-trial-recovery" class="mbn-label">{{ t('esimPolicy.mbn.panel.recoverySeconds') }}</FieldLabel><NumberField id="mbn-trial-recovery" v-model="recovery" class="mbn-number" :min="1" :disabled="blocked" /></Field><Field><FieldLabel for="mbn-trial-registration" class="mbn-label">{{ t('esimPolicy.mbn.panel.registrationSeconds') }}</FieldLabel><NumberField id="mbn-trial-registration" v-model="registration" class="mbn-number" :min="1" :disabled="blocked" /></Field><Field><FieldLabel for="mbn-trial-stability" class="mbn-label">{{ t('esimPolicy.mbn.panel.stabilitySeconds') }}</FieldLabel><NumberField id="mbn-trial-stability" v-model="stability" class="mbn-number" :min="1" :disabled="blocked" /></Field></div>
            <Button class="mbn-action mbn-trial-submit" :disabled="!candidates.length || (goal === 'data' && (!allowData || !probeURL)) || (goal === 'ims' && !allowNativeIMS)" @click="start({ kind: 'trial', candidates, goal, target_plmn: target, recovery_seconds: recovery, registration_seconds: registration, stability_seconds: stability, probe_url: probeURL, allow_data: allowData, allow_native_ims: allowNativeIMS }, t('esimPolicy.mbn.panel.trialConfirm'))">{{ t('esimPolicy.mbn.panel.startTrial') }}</Button>
          </fieldset>
        </TabsContent>
      </Tabs>
    </template>
    <section class="mbn-history"><header><h4>{{ t('esimPolicy.mbn.panel.history') }}</h4><Button variant="outline" class="mbn-action" @click="refreshJobs()">{{ t('esimPolicy.mbn.panel.refreshHistory') }}</Button></header><p v-if="!operations.length">{{ t('esimPolicy.mbn.panel.noHistory') }}</p><article v-for="op in history" :key="op.id"><header><strong>{{ mbnKindLabel(op.request.kind) }} · {{ mbnStatusLabel(op.status) }}</strong><time>{{ new Date(op.created_at).toLocaleString() }}</time></header><p>{{ mbnStageLabel(op.stage) }}</p><p v-if="op.error" role="alert" class="mbn-error">{{ op.error }}</p><p v-if="op.warning">{{ op.warning }}</p><ul v-if="op.results?.length"><li v-for="result in op.results" :key="result.profile">{{ result.profile }}: {{ result.passed ? t('esimPolicy.mbn.panel.goalReached') : result.error }} {{ result.plmn }}</li></ul><Button v-if="op.original?.profiles?.length && !['queued', 'running', 'cancelling'].includes(op.status)" variant="outline" class="mbn-action justify-self-start" :disabled="blocked" @click="start({ kind: 'restore', restore_operation: op.id }, t('esimPolicy.mbn.panel.restoreConfirm'))">{{ t('esimPolicy.mbn.panel.restoreButton') }}</Button></article><Pagination v-if="operations.length > 8" v-model:page="page" :items-per-page="8" :total="operations.length" /></section>
  </section>
</template>

<style scoped>
.mbn-panel { display: grid; grid-template-columns: minmax(0, 1fr); gap: 12px; color: var(--ui-text); min-width: 0; }
header { display: flex; gap: 12px; flex-wrap: wrap; align-items: center; justify-content: space-between; }
h4, p { margin: 0; } h4 { font-size: var(--ui-font-body); font-weight: 650; } p { line-height: 1.6; color: var(--ui-text-muted); }
.mbn-panel-header > p { flex: 1; min-width: 200px; max-width: 60ch; font-size: var(--ui-font-body-sm); }
.mbn-empty { display: flex; align-items: center; gap: 12px; padding: 8px 0; border-block: 1px solid var(--ui-border); }
.mbn-empty-icon { width: 24px; height: 24px; flex-shrink: 0; color: var(--ui-text-muted); }
.mbn-empty strong { font-size: var(--ui-font-body-sm); }
.mbn-empty p { margin-top: 4px; font-size: var(--ui-font-body-sm); }
.mbn-summary { display: grid; grid-template-columns: minmax(0, 1.5fr) minmax(0, 1fr) minmax(0, .6fr); border-block: 1px solid var(--ui-border); overflow-wrap: anywhere; }
.mbn-summary > div { display: grid; align-content: start; gap: 4px; padding: 8px; min-width: 0; }
.mbn-summary > div + div { border-left: 1px solid var(--ui-border); }
.mbn-summary span { font-size: var(--ui-font-caption); color: var(--ui-text-muted); }
.mbn-summary strong { font-size: var(--ui-font-body-sm); font-weight: 650; }
fieldset { min-width: 0; margin: 0; padding: 0; border: 0; }
.mbn-controls { display: grid; grid-template-columns: repeat(2, minmax(0, 1fr)); gap: 16px 22px; margin: 16px 0 12px; }
.mbn-controls-submit { grid-column: 1 / -1; justify-self: start; }
.mbn-switch-row { display: flex; align-items: center; gap: 12px; min-height: 36px; }
.mbn-switch-row span { color: var(--ui-text-muted); font-size: var(--ui-font-body-sm); }
.mbn-trial { display: grid; gap: 16px; margin-top: 16px; }
.mbn-trial-submit { justify-self: start; }
.mbn-check { display: flex; align-items: center; gap: 8px; min-height: 44px; max-width: 100%; }
.mbn-check > label { font-weight: 400; white-space: normal; overflow-wrap: anywhere; }
.mbn-number { width: 180px; }
.mbn-field-hint { margin-top: 6px; font-size: 12px; }
.mbn-list-heading { display: flex; align-items: center; justify-content: space-between; gap: 12px; }
.mbn-list-heading span { font-size: var(--ui-font-caption); color: var(--ui-text-muted); }
.mbn-profiles, .mbn-order { padding: 0; list-style: none; } .mbn-profiles li, .mbn-order li { display: flex; align-items: center; gap: 12px; padding: 8px 0; border-bottom: 1px solid var(--ui-border-muted); }
.mbn-profiles { margin: 12px 0 0; }
.mbn-profiles li:last-child { border-bottom: 0; }
.mbn-profiles li > div { display: grid; gap: 6px; flex: 1; overflow-wrap: anywhere; min-width: 0; } small { font-size: var(--ui-font-caption); color: var(--ui-text-muted); }
.mbn-profiles strong { font-size: var(--ui-font-body-sm); font-weight: 650; }
.mbn-profile-status { display: flex; flex-wrap: wrap; gap: 6px; }
.mbn-profile-status span { font-size: var(--ui-font-caption); color: var(--ui-text-muted); }
.mbn-profile-status span + span::before { content: '·'; margin-right: 6px; color: var(--ui-text-muted); }
.mbn-profile-status .is-current { color: var(--ui-success); }
.mbn-order li span { flex: 1; overflow-wrap: anywhere; } .mbn-times { display: flex; gap: 16px; flex-wrap: wrap; } .mbn-times > * { width: auto; }
.mbn-history { display: grid; grid-template-columns: minmax(0, 1fr); gap: 12px; padding-top: 10px; border-top: 1px solid var(--ui-border); } article { display: grid; gap: 8px; padding: 8px 0; border-top: 1px solid var(--ui-border-muted); overflow-wrap: anywhere; }
.mbn-error { color: var(--ui-danger); } time { font-variant-numeric: tabular-nums; font-size: var(--ui-font-caption); color: var(--ui-text-muted); }
.mbn-label { color: var(--ui-text-muted); font: 700 var(--ui-font-caption) ui-monospace, SFMono-Regular, Menlo, monospace; line-height: 1.5; letter-spacing: .08em; }
.mbn-action { min-height: 44px; }
.mbn-active { gap: 8px; }
.mbn-tabs { min-width: 0; }
.mbn-tab-list { width: 100%; justify-content: flex-start; border-bottom: 1px solid var(--ui-border); }
.mbn-tab { flex: 0 0 auto; }
.mbn-tab[data-state='active'] { color: var(--ui-text); font-weight: 650; }
.mbn-tab::after { background-color: var(--ui-accent); }
.mbn-pane { min-width: 0; }
@media (max-width: 600px) {
  .mbn-summary { grid-template-columns: minmax(0, 1fr) minmax(0, 1fr); }
  .mbn-summary-current { grid-column: 1 / -1; }
  .mbn-summary > div:nth-child(2) { border-left: 0; }
  .mbn-summary > div:not(:first-child) { border-top: 1px solid var(--ui-border); }
  .mbn-empty { padding: 16px; align-items: flex-start; }
  .mbn-panel-header { flex-direction: column; align-items: stretch; }
  .mbn-panel-header > p { min-width: 0; }
  .mbn-controls { grid-template-columns: minmax(0, 1fr); }
  .mbn-times { display: grid; grid-template-columns: minmax(0, 1fr); gap: 0; }
  .mbn-number { width: 100%; }
  .mbn-tab-list { height: 44px; }
  .mbn-tab { flex: 1; min-width: 0; padding: 0 6px; font-size: 13px; }
}
</style>