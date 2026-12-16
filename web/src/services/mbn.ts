import { api } from '../stores/auth'
import { t } from '../i18n'

export type MBNProfile = { index: number; name: string; version: string; date: string; selected: boolean; activated: boolean; origin: string }
export type MBNOwner = { device_id: string; imei: string; iccid: string; model: string; firmware: string; generation: number; identity_generation: number }
export type MBNSnapshot = { owner: MBNOwner; autosel: boolean; profiles: MBNProfile[]; capabilities: { list: boolean; select: boolean; autosel: boolean; add: boolean; delete: boolean; export: boolean } }
export type MBNAsset = { id: string; name: string; sha256: string; size: number; source: string; model: string; firmware: string }
export type MBNPolicy = { key: string; mode: string; model: string; firmware: string; profile: string; version: string; asset_id: string; allow_import: boolean }
export type MBNRequest = {
  expected_owner?: MBNOwner;
  request_id: string; kind: 'apply' | 'import' | 'delete' | 'trial' | 'restore'; profile?: string; autosel?: boolean; asset_id?: string;
  confirm_name?: string; accept_no_backup?: boolean; accept_unknown_compatibility?: boolean; replacement?: string;
  candidates?: string[]; goal?: string; target_plmn?: string; recovery_seconds?: number; registration_seconds?: number; stability_seconds?: number; restore_operation?: string;
  probe_url?: string; allow_data?: boolean; allow_native_ims?: boolean
}
export type MBNOperation = {
  id: string; device_id: string; status: string; stage: string; error?: string; warning?: string; cancel_requested: boolean; created_at: string;
  original: MBNSnapshot; current: MBNSnapshot; request: MBNRequest;
  results: { profile: string; passed: boolean; error?: string; plmn: string }[]
}
const base = (id: string) => `/devices/${encodeURIComponent(id)}/mbn`
export const mbnService = {
  async status(id: string) { return (await api.get<MBNSnapshot>(base(id))).data },
  async operations(id: string) { return (await api.get<{ items: MBNOperation[] | null }>(`${base(id)}/operations`)).data.items || [] },
  async start(id: string, request: MBNRequest) { return (await api.post<{ operation: MBNOperation }>(`${base(id)}/operations`, request)).data.operation },
  async cancel(id: string, operation: string) { await api.post(`${base(id)}/operations/${encodeURIComponent(operation)}/cancel`) },
  async files() { return (await api.get<{ items: MBNAsset[] | null }>('/mbn/files')).data.items || [] },
  async upload(file: File, metadata: { model: string; firmware: string; source: string }) {
    const data = new FormData(); data.append('file', file)
    Object.entries(metadata).forEach(([key, value]) => data.append(key, value))
    return (await api.post<MBNAsset>('/mbn/files', data)).data
  },
  async download(id: string) { return (await api.get<Blob>(`/mbn/files/${encodeURIComponent(id)}`, { responseType: 'blob' })).data },
  async deleteFile(id: string) { await api.delete(`/mbn/files/${encodeURIComponent(id)}`) },
  async policies(id: string) { return (await api.get<{ items: MBNPolicy[] }>(`${base(id)}/policies`)).data.items },
  async savePolicy(id: string, policy: MBNPolicy) { await api.put(`${base(id)}/policies`, policy) }
}

export const mbnRunning = (op: MBNOperation) => ['queued', 'running', 'cancelling'].includes(op.status)
// Label maps translate at render time so a locale switch updates existing views.
export const mbnStatusLabel = (status: string) => {
  switch (status) {
    case 'queued': return t('esimPolicy.mbn.status.queued')
    case 'running': return t('esimPolicy.mbn.status.running')
    case 'cancelling': return t('esimPolicy.mbn.status.cancelling')
    case 'succeeded': return t('esimPolicy.mbn.status.succeeded')
    case 'failed': return t('esimPolicy.mbn.status.failed')
    case 'cancelled': return t('esimPolicy.mbn.status.cancelled')
    case 'needs_attention': return t('esimPolicy.mbn.status.needsAttention')
    default: return status
  }
}
export const mbnKindLabel = (kind: string) => {
  switch (kind) {
    case 'apply': return t('esimPolicy.mbn.kind.apply')
    case 'import': return t('esimPolicy.mbn.kind.import')
    case 'delete': return t('esimPolicy.mbn.kind.delete')
    case 'trial': return t('esimPolicy.mbn.kind.trial')
    case 'restore': return t('esimPolicy.mbn.kind.restore')
    default: return kind
  }
}
export const mbnStageLabel = (stage: string) => {
  switch (stage) {
    case 'queued': return t('esimPolicy.mbn.stage.queued')
    case 'reading_original': return t('esimPolicy.mbn.stage.readingOriginal')
    case 'original_saved': return t('esimPolicy.mbn.stage.originalSaved')
    case 'preparing': return t('esimPolicy.mbn.stage.preparing')
    case 'applying': return t('esimPolicy.mbn.stage.applying')
    case 'waiting_reboot': return t('esimPolicy.mbn.stage.waitingReboot')
    case 'verifying': return t('esimPolicy.mbn.stage.verifying')
    case 'uploading_to_modem': return t('esimPolicy.mbn.stage.uploadingToModem')
    case 'importing': return t('esimPolicy.mbn.stage.importing')
    case 'deleting': return t('esimPolicy.mbn.stage.deleting')
    case 'restoring': return t('esimPolicy.mbn.stage.restoring')
    case 'observing_registration': return t('esimPolicy.mbn.stage.observingRegistration')
    case 'candidate_complete': return t('esimPolicy.mbn.stage.candidateComplete')
    case 'restored': return t('esimPolicy.mbn.stage.restored')
    case 'resuming': return t('esimPolicy.mbn.stage.resuming')
    default: return stage
  }
}
