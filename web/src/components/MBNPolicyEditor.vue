<script setup lang="ts">
import { computed, onUnmounted, ref, watch } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { mbnService, type MBNAsset, type MBNPolicy, type MBNSnapshot } from '../services/mbn'
import { t } from '../i18n'
const props = defineProps<{ deviceId: string; snapshot: MBNSnapshot; assets: MBNAsset[]; blocked: boolean }>()
const emit = defineEmits<{ error: [unknown] }>()
const scope = ref('sim'), mode = ref('inherit'), profile = ref(''), asset = ref(''), allowImport = ref(false), saving = ref(false)
const policies = ref<MBNPolicy[]>([])
const key = computed(() => scope.value === 'sim' ? `sim:${props.snapshot.owner.iccid}` : `device:${props.snapshot.owner.imei}`)
const simTail = computed(() => props.snapshot.owner.iccid.slice(-6))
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
    await ElMessageBox.confirm(t('esimPolicy.mbn.policy.saveConfirm'), t('esimPolicy.mbn.policy.saveTitle'), { type: 'warning' })
    if (current !== epoch) return
    await mbnService.savePolicy(id, policy)
    if (current !== epoch) return
    policies.value = [...policies.value.filter(item => item.key !== policy.key), policy]
    ElMessage.success(t('esimPolicy.mbn.policy.saved'))
  } catch (err) { if (err !== 'cancel' && err !== 'close' && current === epoch) emit('error', err) }
  finally { if (current === epoch) saving.value = false }
}
onUnmounted(() => { epoch++ })
</script>
<template>
  <el-form label-position="top" :disabled="blocked || saving">
    <p>{{ scope === 'sim' ? t('esimPolicy.mbn.policy.simScopeNote', { tail: simTail }) : t('esimPolicy.mbn.policy.deviceScopeNote') }}</p>
    <el-form-item :label="t('esimPolicy.mbn.policy.scopeLabel')"><el-radio-group v-model="scope"><el-radio-button value="sim">{{ t('esimPolicy.mbn.policy.scopeSim') }}</el-radio-button><el-radio-button value="device">{{ t('esimPolicy.mbn.policy.scopeDevice') }}</el-radio-button></el-radio-group></el-form-item>
    <el-form-item :label="t('esimPolicy.mbn.policy.modeLabel')"><el-select v-model="mode"><el-option :label="scope === 'sim' ? t('esimPolicy.mbn.policy.inheritSim') : t('esimPolicy.mbn.policy.inheritDevice')" value="inherit" /><el-option :label="t('esimPolicy.mbn.policy.autoselOption')" value="autosel" /><el-option :label="t('esimPolicy.mbn.policy.fixedOption')" value="fixed" /></el-select></el-form-item>
    <template v-if="mode === 'fixed'"><el-form-item :label="t('esimPolicy.mbn.policy.fixedProfileLabel')"><el-select v-model="profile" filterable :placeholder="t('esimPolicy.mbn.selectProfilePlaceholder')"><el-option v-for="item in snapshot.profiles" :key="item.name" :label="item.name" :value="item.name" /></el-select></el-form-item><el-form-item :label="t('esimPolicy.mbn.policy.backupFileLabel')"><el-select v-model="asset" clearable :placeholder="t('esimPolicy.mbn.policy.backupFilePlaceholder')"><el-option v-for="item in assets" :key="item.id" :label="item.name" :value="item.id" /></el-select></el-form-item><el-checkbox v-model="allowImport" :disabled="!asset">{{ t('esimPolicy.mbn.policy.allowImportHint') }}</el-checkbox></template>
    <el-button type="primary" :loading="saving" :disabled="mode === 'fixed' && !profile" @click="save">{{ t('esimPolicy.mbn.policy.saveButton') }}</el-button>
  </el-form>
</template>
<style scoped>
.el-form { display: grid; gap: 12px; margin-bottom: 20px; } .el-button { min-height: 44px; justify-self: start; } :deep(.el-checkbox__label) { white-space: normal; line-height: 1.6; }
</style>
