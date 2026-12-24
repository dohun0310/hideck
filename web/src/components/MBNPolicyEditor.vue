<script setup lang="ts">
import { computed, onUnmounted, ref, watch } from 'vue'
import { Button } from './ui/button'
import { Checkbox } from './ui/checkbox'
import { ComboboxSelect } from './ui/combobox'
import { Field, FieldLabel } from './ui/field'
import { Label } from './ui/label'
import { message } from './ui/message'
import { MessageBox } from './ui/message-box'
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from './ui/select'
import { ToggleGroup, ToggleGroupItem } from './ui/toggle-group'
import { mbnService, type MBNAsset, type MBNPolicy, type MBNSnapshot } from '../services/mbn'
import { t } from '../i18n'
const props = defineProps<{ deviceId: string; snapshot: MBNSnapshot; assets: MBNAsset[]; blocked: boolean }>()
const emit = defineEmits<{ error: [unknown] }>()
const scope = ref('sim'), mode = ref('inherit'), profile = ref(''), asset = ref(''), allowImport = ref(false), saving = ref(false)
const policies = ref<MBNPolicy[]>([])
const key = computed(() => scope.value === 'sim' ? `sim:${props.snapshot.owner.iccid}` : `device:${props.snapshot.owner.imei}`)
const simTail = computed(() => props.snapshot.owner.iccid.slice(-6))
const profileOptions = computed(() => props.snapshot.profiles.map(item => ({ value: item.name, label: item.name })))
let epoch = 0
function populate() {
  const policy = policies.value.find(item => item.key === key.value)
  mode.value = policy?.mode || 'inherit'; profile.value = policy?.profile || ''; asset.value = policy?.asset_id || ''; allowImport.value = policy?.allow_import || false
}
watch(() => [props.deviceId, props.snapshot.owner.iccid, props.snapshot.owner.imei], async () => {
  const current = ++epoch
  saving.value = false; policies.value = []; populate()
  try { const result = await mbnService.policies(props.deviceId); if (current === epoch) { policies.value = result; populate() } }
  catch (err) { if (current === epoch) emit('error', err) }
}, { immediate: true })
watch(key, populate)
async function save() {
  if (saving.value || props.blocked) return
  const id = props.deviceId, current = epoch, owner = props.snapshot.owner
  const selected = props.snapshot.profiles.find(item => item.name === profile.value)
  const policy = { key: key.value, mode: mode.value, model: owner.model, firmware: owner.firmware, profile: profile.value, version: selected?.version || '', asset_id: asset.value, allow_import: allowImport.value }
  saving.value = true
  try {
    await MessageBox.confirm(t('esimPolicy.mbn.policy.saveConfirm'), t('esimPolicy.mbn.policy.saveTitle'), { type: 'warning' })
    if (current !== epoch) return
    await mbnService.savePolicy(id, policy)
    if (current !== epoch) return
    policies.value = [...policies.value.filter(item => item.key !== policy.key), policy]
    message.success(t('esimPolicy.mbn.policy.saved'))
  } catch (err) { if (err !== 'cancel' && err !== 'close' && current === epoch) emit('error', err) }
  finally { if (current === epoch) saving.value = false }
}
onUnmounted(() => { epoch++ })
</script>
<template>
  <!-- A disabled fieldset blocks every control inside, as the el-form disabled prop did. -->
  <fieldset class="mbn-policy-form" :disabled="blocked || saving">
    <p>{{ scope === 'sim' ? t('esimPolicy.mbn.policy.simScopeNote', { tail: simTail }) : t('esimPolicy.mbn.policy.deviceScopeNote') }}</p>
    <Field><FieldLabel id="mbn-policy-scope-label">{{ t('esimPolicy.mbn.policy.scopeLabel') }}</FieldLabel><ToggleGroup v-model="scope" type="single" required variant="outline" aria-labelledby="mbn-policy-scope-label" :disabled="blocked || saving"><ToggleGroupItem value="sim">{{ t('esimPolicy.mbn.policy.scopeSim') }}</ToggleGroupItem><ToggleGroupItem value="device">{{ t('esimPolicy.mbn.policy.scopeDevice') }}</ToggleGroupItem></ToggleGroup></Field>
    <Field><FieldLabel for="mbn-policy-mode">{{ t('esimPolicy.mbn.policy.modeLabel') }}</FieldLabel><Select v-model="mode" :disabled="blocked || saving"><SelectTrigger id="mbn-policy-mode" class="w-full"><SelectValue /></SelectTrigger><SelectContent><SelectItem value="inherit">{{ scope === 'sim' ? t('esimPolicy.mbn.policy.inheritSim') : t('esimPolicy.mbn.policy.inheritDevice') }}</SelectItem><SelectItem value="autosel">{{ t('esimPolicy.mbn.policy.autoselOption') }}</SelectItem><SelectItem value="fixed">{{ t('esimPolicy.mbn.policy.fixedOption') }}</SelectItem></SelectContent></Select></Field>
    <template v-if="mode === 'fixed'"><Field><FieldLabel for="mbn-policy-profile">{{ t('esimPolicy.mbn.policy.fixedProfileLabel') }}</FieldLabel><ComboboxSelect id="mbn-policy-profile" v-model="profile" class="w-full" :options="profileOptions" :disabled="blocked || saving" :placeholder="t('esimPolicy.mbn.selectProfilePlaceholder')" /></Field><Field><FieldLabel for="mbn-policy-asset">{{ t('esimPolicy.mbn.policy.backupFileLabel') }}</FieldLabel><Select v-model="asset" :disabled="blocked || saving"><SelectTrigger id="mbn-policy-asset" class="w-full" clearable><SelectValue :placeholder="t('esimPolicy.mbn.policy.backupFilePlaceholder')" /></SelectTrigger><SelectContent><SelectItem v-for="item in assets" :key="item.id" :value="item.id">{{ item.name }}</SelectItem></SelectContent></Select></Field><div class="mbn-policy-check"><Checkbox id="mbn-policy-allow-import" v-model="allowImport" :disabled="!asset" /><Label for="mbn-policy-allow-import">{{ t('esimPolicy.mbn.policy.allowImportHint') }}</Label></div></template>
    <Button class="mbn-policy-save" :loading="saving" :disabled="mode === 'fixed' && !profile" @click="save">{{ t('esimPolicy.mbn.policy.saveButton') }}</Button>
  </fieldset>
</template>
<style scoped>
.mbn-policy-form { display: grid; gap: 12px; min-width: 0; margin: 0 0 20px; padding: 0; border: 0; } .mbn-policy-save { min-height: 44px; justify-self: start; }
.mbn-policy-check { display: flex; align-items: flex-start; gap: 8px; } .mbn-policy-check > [data-slot='checkbox'] { margin-top: 3px; } .mbn-policy-check > label { white-space: normal; line-height: 1.6; font-weight: 400; }
</style>
