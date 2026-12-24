<script setup lang="ts">
import { computed, nextTick, onMounted, onUnmounted, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useSMSStore } from '../stores/sms'
import { usePollingScheduler } from '../composables/usePollingScheduler'
import { toAppError } from '../services/http'
import { resolveSmsThreadKey, type SmsThreadQueryParams } from '../services/sms'
import { fetchSmsMessageTarget, type SmsMessageTarget } from '../services/sms-message-target'
import { includeSmsTargetThread } from '../utils/smsMessageTarget'
import EmptyState from '../components/EmptyState.vue'
import ErrorState from '../components/ErrorState.vue'
import SmsDeviceRail from '../components/sms/SmsDeviceRail.vue'
import SmsThreadListPane from '../components/sms/SmsThreadListPane.vue'
import SmsConversationHeader from '../components/sms/SmsConversationHeader.vue'
import SmsMessageTimeline from '../components/sms/SmsMessageTimeline.vue'
import SmsComposer from '../components/sms/SmsComposer.vue'
import PhoneContactsDrawer from '../components/PhoneContactsDrawer.vue'
import { Button } from '../components/ui/button'
import { Dialog, DialogContent, DialogFooter, DialogHeader, DialogTitle } from '../components/ui/dialog'
import { Field, FieldGroup, FieldLabel } from '../components/ui/field'
import { Input } from '../components/ui/input'
import { message as uiMessage } from '../components/ui/message'
import { MessageBox } from '../components/ui/message-box'
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '../components/ui/select'
import { Textarea } from '../components/ui/textarea'
import type { DeviceMgmtListItem, SMSMessage } from '../types/api'
import { SendIcon, Trash2Icon, UserIcon } from '@lucide/vue'
import 'vue-virtual-scroller/dist/vue-virtual-scroller.css'
import { formatDeviceDate } from '../utils/deviceTime'
import { createSmsConversationContext, createSmsDeviceChannels } from '../utils/smsPresentation'
import { isNearTimelineEnd } from '../utils/timelineFollow'
import { t, useLocale } from '../i18n'
import { defaultPhoneCountryCode } from '../utils/locale'
import {
  SMS_THREAD_PAGE_SIZE,
  mergeSmsThreadPages,
  threadAlreadyHasLatest
} from '../utils/smsThreadMessages'

type SmsThread = {
  key: string
  imsi: string
  iccid: string
  peer: string
  deviceId?: string
  lastTs: number
  lastSmsId: number
  lastMessage: string
  lastDeviceName?: string
  localPhone?: string
  unreadCount: number
  peerLower: string
  lastMessageLower: string
}

const route = useRoute()
const router = useRouter()
const smsStore = useSMSStore()

const devices = ref<DeviceMgmtListItem[]>([])
const devicesLastOkAt = ref<number | null>(null)
const devicesError = ref<{ message: string; status?: number; method?: string; url?: string } | null>(null)

const loading = ref(false)
const threads = ref<SmsThread[]>([])
const messagesLastOkAt = ref<number | null>(null)
const messagesError = ref<{ message: string; status?: number; method?: string; url?: string } | null>(null)

const selectedDevice = ref<string>(typeof route.query.device === 'string' ? route.query.device : 'all')
const selectedThreadKey = ref<string>(typeof route.query.contact === 'string' ? route.query.contact : '')
const targetMessageQuery = ref<unknown>(route.query.latest === '1' ? undefined : route.query.message)
const messageTarget = ref<SmsMessageTarget | null>(null)
const viewingTarget = computed(() => !!messageTarget.value && route.query.latest !== '1')
const searchQuery = ref('')

const smsPageRef = ref<HTMLElement | null>(null)
const smsPageWidth = ref(0)
const threadsPane = ref<HTMLElement | null>(null)
const conversationPane = ref<HTMLElement | null>(null)
const SMS_NARROW_BREAKPOINT = 720
let smsPageResizeObserver: ResizeObserver | null = null

function syncSmsPageWidth() {
  smsPageWidth.value = smsPageRef.value?.clientWidth || 0
}

function dateKey(timestamp: string) {
  return formatDeviceDate(timestamp, { fallback: t('deviceSmsScreens.sms.unknownDate') })
}

const filteredThreads = computed(() => {
  const q = String(searchQuery.value || '').trim().toLowerCase()
  if (!q) return threads.value
  return threads.value.filter(t => {
    if (t.peerLower.includes(q)) return true
    return t.lastMessageLower.includes(q)
  })
})

const presentedThreads = computed(() => {
  return filteredThreads.value
})

const selectedThread = computed(() => {
  return threads.value.find(t => t.key === selectedThreadKey.value) || null
})

const loadingHistoryMore = ref(false)
const threadLoading = ref(false)
const threadMessages = ref<SMSMessage[]>([])
const threadHasMore = ref(false)

const canLoadMoreHistory = computed(() => {
  return !!selectedThread.value && threadHasMore.value
})

const selectedThreadGroups = computed(() => {
  if (!selectedThread.value) return []
  const out: Array<{ date: string; items: SMSMessage[] }> = []
  let last = ''
  for (const m of threadMessages.value) {
    const key = dateKey(m.timestamp)
    if (!out.length || key !== last) {
      out.push({ date: key, items: [m] })
      last = key
    } else {
      out[out.length - 1].items.push(m)
    }
  }
  return out
})

const isNarrowLayout = computed(() => smsPageWidth.value > 0 && smsPageWidth.value < SMS_NARROW_BREAKPOINT)

const showSendModal = ref(false)
const showContactsPicker = ref(false)
const sending = ref(false)
const deletingMessageId = ref<number | null>(null)
const deletingThreadKey = ref<string | null>(null)
const showActionSheet = ref(false)
const actionSheetTarget = ref<{ type: 'thread'; thread: SmsThread } | { type: 'message'; message: SMSMessage } | null>(null)
const drafts = ref(new Map<string, string>())
const composer = computed({
  get: () => drafts.value.get(selectedThreadKey.value) ?? '',
  set(text: string) {
    const key = selectedThreadKey.value
    if (!key) return
    if (text) drafts.value.set(key, text)
    else drafts.value.delete(key)
  }
})
const GSM7_BASIC_CHARS = new Set(Array.from(`@£$¥èéùìòÇ\nØø\rÅåΔ_ΦΓΛΩΠΨΣΘΞ !"#¤%&'()*+,-./0123456789:;<=>?¡ABCDEFGHIJKLMNOPQRSTUVWXYZÄÖÑÜ§¿abcdefghijklmnopqrstuvwxyzäöñüà`))
const GSM7_EXT_CHARS = new Set(Array.from(`^{}\\[~]|€`))

function estimateSegments(text: string) {
  const raw = String(text || '')
  let gsm7Units = 0
  let isGSM7 = true
  for (const ch of Array.from(raw)) {
    if (GSM7_BASIC_CHARS.has(ch)) {
      gsm7Units += 1
      continue
    }
    if (GSM7_EXT_CHARS.has(ch)) {
      gsm7Units += 2
      continue
    }
    isGSM7 = false
    break
  }
  if (isGSM7) {
    const single = 160
    const multi = 153
    const parts = gsm7Units <= single ? 1 : Math.ceil(gsm7Units / multi)
    return { encoding: 'GSM7', parts, units: gsm7Units, unitName: 'septets' }
  }
  const ucs2Units = Array.from(raw).length
  const single = 70
  const multi = 67
  const parts = ucs2Units <= single ? 1 : Math.ceil(ucs2Units / multi)
  return { encoding: 'UCS2', parts, units: ucs2Units, unitName: 'chars' }
}

const composerLen = computed(() => Array.from(String(composer.value || '')).length)
const composerEstimate = computed(() => estimateSegments(String(composer.value || '')))
const detailScrollbar = ref<HTMLElement | null>(null)
const followingLatest = ref(true)
let followLatestTimer = 0

const { locale } = useLocale()
const phonePlaceholder = computed(() => `+${defaultPhoneCountryCode(locale.value)}…`)
const sendForm = ref({
  device_id: '',
  phone: '',
  message: ''
})
const sendEstimate = computed(() => estimateSegments(String(sendForm.value.message || '')))

const selectedSendDeviceId = ref('')
const sendDeviceOptions = computed(() => devices.value.map(d => ({ label: `${d.name || d.id}`, value: d.id })))

const deviceSidebarItems = computed(() => createSmsDeviceChannels(devices.value))
const conversationContext = computed(() => createSmsConversationContext({
  selectedDeviceId: selectedDevice.value,
  thread: selectedThread.value,
  devices: devices.value
}))

function normalizeQueryDevice(device: string) {
  const v = String(device || '').trim()
  if (!v || v === 'all') return undefined
  return v
}

function buildSmsQuery(device: string, contact?: string) {
  const nextContact = String(contact || '').trim()
  return {
    ...route.query,
    message: undefined,
    latest: undefined,
    device: normalizeQueryDevice(device),
    contact: nextContact || undefined
  }
}

async function markThreadSeen(thread: SmsThread | null) {
  if (!thread || threadMessages.value.length === 0) return true
  const hasDisplayedUnread = threadMessages.value.some(message => message.type === 1 && message.status === 0)
  if (thread.unreadCount <= 0 && !hasDisplayedUnread) return true
  const messageIDs = threadMessages.value.map(message => message.id)
  const scope = viewingTarget.value
    ? { message_ids: messageIDs }
    : { through_id: Math.max(...messageIDs) }
  if (!thread.iccid) {
    messagesError.value = { message: t('deviceSmsScreens.sms.missingReadIccid') }
    return false
  }
  const result = await smsStore.markThreadRead({ iccid: thread.iccid, peer: thread.peer, ...scope })
  if (!result.ok) {
    messagesError.value = result.error
    return false
  }
  threads.value = threads.value.map(item => (
    item.key === thread.key ? { ...item, unreadCount: result.data.unread_count } : item
  ))
  return true
}

function scrollThreadToBottom() {
  followingLatest.value = true
  const snap = () => {
    const wrap = detailScrollbar.value
    if (!wrap) return
    wrap.scrollTop = wrap.scrollHeight
  }
  nextTick(() => {
    snap()
    requestAnimationFrame(() => {
      snap()
      requestAnimationFrame(snap)
    })
    window.clearTimeout(followLatestTimer)
    followLatestTimer = window.setTimeout(snap, 80)
  })
}

function getDetailWrap() {
  return detailScrollbar.value
}

async function loadMoreHistory() {
  if (!canLoadMoreHistory.value) return
  if (loadingHistoryMore.value) return
  if (!selectedThread.value) return
  if (threadMessages.value.length === 0) return
  const wrap = getDetailWrap()
  const prevTop = wrap?.scrollTop || 0
  const prevHeight = wrap?.scrollHeight || 0
  const requestThreadKey = selectedThreadKey.value
  loadingHistoryMore.value = true
  try {
    const oldest = threadMessages.value[0]
    const params: SmsThreadQueryParams = {
      peer: selectedThread.value.peer,
      limit: SMS_THREAD_PAGE_SIZE,
      before_ts: oldest.timestamp,
      before_id: oldest.id
    }
    if (selectedThread.value.iccid) {
      params.iccid = selectedThread.value.iccid
    } else if (selectedDevice.value && selectedDevice.value !== 'all') {
      params.device_id = selectedDevice.value
    } else {
      params.device_id = 'all'
      params.imsi = selectedThread.value.imsi
    }
    const result = await smsStore.fetchThread(params)
    if (selectedThreadKey.value !== requestThreadKey) return
    if (!result.ok) {
      messagesError.value = result.error
      return
    }
    const list = (result.data || []) as SMSMessage[]
    threadMessages.value = mergeSmsThreadPages(list, threadMessages.value)
    threadHasMore.value = list.length === params.limit
    await nextTick()
    requestAnimationFrame(() => {
      const w = getDetailWrap()
      if (!w) return
      const nextHeight = w.scrollHeight
      const delta = Math.max(0, nextHeight - prevHeight)
      w.scrollTop = prevTop + delta
    })
    messagesError.value = null
    if (viewingTarget.value) await markThreadSeen(selectedThread.value)
  } catch (error: unknown) {
    if (selectedThreadKey.value !== requestThreadKey) return
    messagesError.value = toAppError(error)
  } finally {
    loadingHistoryMore.value = false
  }
}

function onDetailScroll(e: Event) {
  const target = e.target as HTMLElement
  if (!target) return
  followingLatest.value = isNearTimelineEnd({
    scrollTop: target.scrollTop,
    clientHeight: target.clientHeight,
    scrollHeight: target.scrollHeight
  }, 160)
  if (target.scrollTop <= 80) {
    loadMoreHistory()
  }
}

let devicesFetchSeq = 0
let messagesFetchSeq = 0
let threadFetchSeq = 0
function showThreadActionSheet(thread: SmsThread) {
  actionSheetTarget.value = { type: 'thread', thread }
  showActionSheet.value = true
}

function showMessageActionSheet(message: SMSMessage) {
  actionSheetTarget.value = { type: 'message', message }
  showActionSheet.value = true
}

function closeActionSheet() {
  showActionSheet.value = false
  actionSheetTarget.value = null
}

async function onActionSheetDelete() {
  const target = actionSheetTarget.value
  closeActionSheet()
  if (!target) return
  if (target.type === 'thread') {
    await confirmDeleteThread(target.thread)
    return
  }
  await confirmDeleteMessage(target.message)
}

function clearSelectedThread(syncRoute = false) {
  targetMessageQuery.value = undefined
  messageTarget.value = null
  messagesFetchSeq += 1
  threadFetchSeq += 1
  selectedThreadKey.value = ''
  threadMessages.value = []
  threadHasMore.value = false
  threadLoading.value = false
  if (syncRoute) {
    void router.replace({ query: buildSmsQuery(selectedDevice.value) })
  }
}

async function fetchDevices() {
  const seq = ++devicesFetchSeq
  devicesError.value = null
  const result = await smsStore.fetchDevices()
  if (seq !== devicesFetchSeq) return false
  if (result.ok) {
    devices.value = (result.data || []) as DeviceMgmtListItem[]
    devicesLastOkAt.value = Date.now()
    if (selectedDevice.value !== 'all' && !devices.value.some(d => d.id === selectedDevice.value)) {
      selectedDevice.value = 'all'
      clearSelectedThread(false)
      void router.replace({ query: buildSmsQuery('all') })
    }
    return true
  }
  devicesError.value = result.error
  return false
}

async function fetchMessages(silent = false) {
  const seq = ++messagesFetchSeq
  if (!silent) loading.value = true
  messagesError.value = null
  const result = await smsStore.fetchThreads(selectedDevice.value)
  if (seq !== messagesFetchSeq) return false
  if (targetMessageQuery.value !== undefined) {
    const target = await fetchSmsMessageTarget(targetMessageQuery.value)
    if (seq !== messagesFetchSeq) return false
    if (!target.ok) {
      messagesError.value = target.error
      loading.value = false
      return false
    }
    messageTarget.value = target.data
    selectedThreadKey.value = target.data.thread.key
  }
  if (result.ok) {
    threads.value = messageTarget.value ? includeSmsTargetThread(result.data, messageTarget.value.thread) : result.data
    messagesLastOkAt.value = Date.now()
  } else {
    messagesError.value = result.error
  }
  if (!silent) loading.value = false
  return result.ok
}

async function fetchThreadLatest(silent = false) {
  const t = selectedThread.value
  if (!t) {
    threadMessages.value = []
    threadHasMore.value = false
    return false
  }
  if (viewingTarget.value && messageTarget.value?.thread.key === t.key) {
    threadMessages.value = messageTarget.value.messages
    threadHasMore.value = messageTarget.value.hasMore
    return true
  }
  if (silent && threadAlreadyHasLatest(threadMessages.value, t.lastSmsId)) {
    return true
  }
  const seq = ++threadFetchSeq
  if (!silent) threadLoading.value = true
  const params: SmsThreadQueryParams = { peer: t.peer, limit: SMS_THREAD_PAGE_SIZE }
  if (t.iccid) {
    params.iccid = t.iccid
  } else if (selectedDevice.value && selectedDevice.value !== 'all') {
    params.device_id = selectedDevice.value
  } else {
    params.device_id = 'all'
    params.imsi = t.imsi
  }
  const result = await smsStore.fetchThread(params)
  if (seq !== threadFetchSeq) return false
  if (result.ok) {
    const list = (result.data || []) as SMSMessage[]
    if (silent && threadMessages.value.length > 0) {
      threadMessages.value = mergeSmsThreadPages(threadMessages.value, list)
      if (!threadHasMore.value) threadHasMore.value = list.length === params.limit
    } else {
      threadMessages.value = list
      threadHasMore.value = list.length === params.limit
    }
  } else {
    messagesError.value = result.error
  }
  if (!silent) threadLoading.value = false
  return result.ok
}

async function ensureThreadSelection(options: { syncRoute?: boolean; silent?: boolean; scrollToBottom?: boolean } = {}) {
  const syncRoute = options.syncRoute === true
  const silent = options.silent === true
  const scrollToBottom = options.scrollToBottom ?? !viewingTarget.value

  const requestedKey = selectedThreadKey.value
  let current = selectedThread.value
  if (!current && requestedKey) {
    const resolvedKey = resolveSmsThreadKey(requestedKey, threads.value)
    if (resolvedKey) {
      selectedThreadKey.value = resolvedKey
      current = selectedThread.value
      if (resolvedKey !== requestedKey) {
        void router.replace({ query: buildSmsQuery(selectedDevice.value, resolvedKey) })
      }
    }
  }
  if (current) {
    const previousCount = threadMessages.value.length
    const previousLastId = threadMessages.value.at(-1)?.id
    const ok = await fetchThreadLatest(silent)
    if (ok) {
      await applyThreadSeen(current)
      const changed = threadMessages.value.length !== previousCount || threadMessages.value.at(-1)?.id !== previousLastId
      if (!viewingTarget.value && (scrollToBottom || (silent && followingLatest.value && changed))) {
        scrollThreadToBottom()
      }
    }
    return
  }

  threadMessages.value = []
  threadHasMore.value = false
  if (requestedKey) {
    selectedThreadKey.value = ''
    void router.replace({ query: buildSmsQuery(selectedDevice.value) })
    return
  }
  if (isNarrowLayout.value || filteredThreads.value.length === 0) return
  await selectThread(filteredThreads.value[0].key, { syncRoute, silent, scrollToBottom })
}

async function openThread(key: string) {
  // Selection changes synchronously; move focus without waiting for the history request.
  void selectThread(key)
  if (!isNarrowLayout.value) return
  await nextTick()
  conversationPane.value?.focus({ preventScroll: true })
}

async function returnToThreads() {
  clearSelectedThread(true)
  await nextTick()
  threadsPane.value?.focus({ preventScroll: true })
}

async function selectThread(key: string, options: { syncRoute?: boolean; silent?: boolean; scrollToBottom?: boolean } = {}) {
  if (!key) return
  if (selectedThreadKey.value === key && threadMessages.value.length > 0) return
  targetMessageQuery.value = undefined
  messageTarget.value = null
  messagesFetchSeq += 1

  const syncRoute = options.syncRoute !== false
  const silent = options.silent === true
  const scrollToBottom = options.scrollToBottom !== false
  followingLatest.value = scrollToBottom

  selectedThreadKey.value = key
  threadFetchSeq += 1
  threadMessages.value = []
  threadHasMore.value = false
  threadLoading.value = false
  messagesError.value = null
  if (syncRoute) {
    void router.replace({ query: buildSmsQuery(selectedDevice.value, key) })
  }

  const t = threads.value.find(x => x.key === key) || null
  if (!t) {
    threadMessages.value = []
    threadHasMore.value = false
    return
  }

  const ok = await fetchThreadLatest(silent)
  if (!ok) return
  await applyThreadSeen(t)
  if (scrollToBottom) scrollThreadToBottom()
}

async function applyThreadSeen(thread: SmsThread) {
  await markThreadSeen(thread)
}

async function handleSelectDevice(deviceId: string, options: { syncRoute?: boolean; silent?: boolean } = {}) {
  const nextDevice = String(deviceId || 'all').trim() || 'all'
  const syncRoute = options.syncRoute !== false
  const silent = options.silent === true

  selectedDevice.value = nextDevice
  clearSelectedThread(false)
  if (syncRoute) {
    void router.replace({ query: buildSmsQuery(nextDevice) })
  }

  const ok = await fetchMessages(silent)
  if (!ok || selectedDevice.value !== nextDevice) return
  await ensureThreadSelection({ syncRoute, silent, scrollToBottom: !viewingTarget.value })
}

async function fetchMessagesAndThread(silent = false) {
  const ok = await fetchMessages(silent)
  if (!ok) return
  await ensureThreadSelection({ syncRoute: false, silent, scrollToBottom: !silent })
}

async function refreshAll() {
  await fetchDevices()
  await fetchMessagesAndThread()
}

async function showLatestMessages(moveFocus = false) {
  followingLatest.value = true
  if (viewingTarget.value) {
    const contact = selectedThreadKey.value
    targetMessageQuery.value = undefined
    messageTarget.value = null
    void router.replace({ query: { ...route.query, contact, latest: '1' } })
    if (moveFocus) {
      await nextTick()
      conversationPane.value?.focus({ preventScroll: true })
    }
    const ok = await fetchThreadLatest(false)
    if (ok) scrollThreadToBottom()
    return
  }
  scrollThreadToBottom()
}

async function pollRefresh() {
  if (loading.value || threadLoading.value || loadingHistoryMore.value) return
  try {
    await fetchMessagesAndThread(true)
  } catch {
    // Ignore polling failures; scheduler keeps retrying.
  }
}

usePollingScheduler(pollRefresh, 5000, {
  maxIntervalMs: 60000,
  backgroundIntervalMs: 15000
})

watch(
  () => [route.query.device, route.query.contact, route.query.latest === '1' ? undefined : route.query.message] as const,
  async ([device, contact, target], [, previousContact]) => {
    if (route.path !== '/sms') return
    const nextDevice = typeof device === 'string' ? device : 'all'
    const nextContact = typeof contact === 'string' ? contact : ''
    const deviceChanged = nextDevice !== selectedDevice.value
    const targetChanged = target !== targetMessageQuery.value
    const contactChanged = contact !== previousContact && nextContact !== selectedThreadKey.value
    if (!deviceChanged && !targetChanged && !contactChanged) return

    selectedDevice.value = nextDevice
    clearSelectedThread(false)
    selectedThreadKey.value = nextContact
    targetMessageQuery.value = target
    if (await fetchMessages()) {
      await ensureThreadSelection({ syncRoute: false, scrollToBottom: !viewingTarget.value })
    }
  }
)

watch(
  () => isNarrowLayout.value,
  async (isNarrow) => {
    if (isNarrow) return
    if (selectedThreadKey.value) return
    if (filteredThreads.value.length === 0) return
    await selectThread(filteredThreads.value[0].key, { syncRoute: true, scrollToBottom: true })
  }
)

onMounted(async () => {
  syncSmsPageWidth()
  if (typeof ResizeObserver !== 'undefined') {
    smsPageResizeObserver = new ResizeObserver(() => {
      syncSmsPageWidth()
    })
    if (smsPageRef.value) {
      smsPageResizeObserver.observe(smsPageRef.value)
    }
  } else {
    window.addEventListener('resize', syncSmsPageWidth, { passive: true })
  }
  const initialDevice = selectedDevice.value
  let [, messagesOk] = await Promise.all([fetchDevices(), fetchMessages()])
  if (!messagesOk && selectedDevice.value !== initialDevice) {
    messagesOk = await fetchMessages()
  }
  if (messagesOk) await ensureThreadSelection({ syncRoute: false, silent: false, scrollToBottom: !viewingTarget.value })
})

onUnmounted(() => {
  messagesFetchSeq += 1
  devicesFetchSeq += 1
  threadFetchSeq += 1
  smsPageResizeObserver?.disconnect()
  smsPageResizeObserver = null
  window.removeEventListener('resize', syncSmsPageWidth)
  window.clearTimeout(followLatestTimer)
})

function openSendModal() {
  sendForm.value.phone = ''
  sendForm.value.message = ''
  selectedSendDeviceId.value = selectedDevice.value !== 'all' ? selectedDevice.value : (devices.value[0]?.id || '')
  showSendModal.value = true
}

function applyContactNumber(number: string) {
  sendForm.value.phone = number
  showContactsPicker.value = false
}

async function handleSendModal() {
  if (!selectedSendDeviceId.value || !sendForm.value.phone || !sendForm.value.message) {
    uiMessage.warning(t('deviceSmsScreens.sms.completeForm'))
    return
  }
  sending.value = true
  try {
    const result = await smsStore.send({
      device_id: selectedSendDeviceId.value,
      phone: sendForm.value.phone,
      message: sendForm.value.message
    })
    if (!result.ok) throw new Error(result.error.message || t('deviceSmsScreens.sms.sendFailed'))
    if (result.data.submissionWarning) {
      uiMessage.warning(result.data.submissionWarning)
    } else {
      const parts = result.data.partsTotal
      uiMessage.success(parts > 1
        ? t('deviceSmsScreens.sms.submittedMultipart', { parts })
        : t('deviceSmsScreens.sms.submitted'))
    }
    showSendModal.value = false
    setTimeout(async () => {
      await fetchMessagesAndThread()
    }, 800)
  } catch (e: unknown) {
    const err = toAppError(e)
    uiMessage.error(t('deviceSmsScreens.sms.sendFailedDetail', { error: err.message || t('deviceSmsScreens.sms.unknownError') }))
  } finally {
    sending.value = false
  }
}

async function sendToCurrentThread() {
  const thread = selectedThread.value
  if (sending.value || !thread) return
  const text = String(composer.value || '').trim()
  if (!text) return
  if (!thread.iccid) {
    uiMessage.error(t('deviceSmsScreens.sms.missingSendIccid'))
    return
  }
  sending.value = true
  try {
    const result = await smsStore.send({ iccid: thread.iccid, phone: thread.peer, message: text })
    if (!result.ok) throw new Error(result.error.message || t('deviceSmsScreens.sms.sendFailed'))
    if (result.data.submissionWarning) {
      uiMessage.warning(result.data.submissionWarning)
    }
    drafts.value.delete(thread.key)
    if (viewingTarget.value && selectedThreadKey.value === thread.key) {
      showLatestMessages()
      return
    }
    scrollThreadToBottom()
    setTimeout(async () => {
      await fetchMessagesAndThread()
    }, 800)
  } catch (e: unknown) {
    const err = toAppError(e)
    uiMessage.error(t('deviceSmsScreens.sms.sendFailedDetail', { error: err.message || t('deviceSmsScreens.sms.unknownError') }))
  } finally {
    sending.value = false
  }
}

async function confirmDeleteMessage(message: SMSMessage) {
  if (!message.id || deletingMessageId.value === message.id) return
  try {
    await MessageBox.confirm(
      t('deviceSmsScreens.sms.deleteMessagePrompt'),
      t('deviceSmsScreens.sms.deleteMessageTitle'),
      {
        confirmButtonText: t('common.delete'),
        cancelButtonText: t('common.cancel'),
        type: 'warning'
      }
    )
  } catch {
    return
  }

  deletingMessageId.value = message.id
  try {
    const result = await smsStore.deleteMessage(message.id)
    if (!result.ok) throw new Error(result.error.message || t('deviceSmsScreens.sms.deleteFailed'))
    uiMessage.success(t('deviceSmsScreens.sms.messageDeleted'))
    if (messageTarget.value?.message.id === message.id) {
      clearSelectedThread(true)
      await fetchMessages(false)
      return
    }
    await fetchMessagesAndThread()
    if (result.data.thread_empty) {
      clearSelectedThread(true)
    }
  } catch (e: unknown) {
    const err = toAppError(e)
    uiMessage.error(t('deviceSmsScreens.sms.deleteFailedDetail', { error: err.message || t('deviceSmsScreens.sms.unknownError') }))
  } finally {
    deletingMessageId.value = null
  }
}

async function confirmDeleteThread(thread: SmsThread) {
  if (deletingThreadKey.value === thread.key) return
  if (!thread.iccid) {
    uiMessage.error(t('deviceSmsScreens.sms.missingDeleteIccid'))
    return
  }
  try {
    await MessageBox.confirm(
      t('deviceSmsScreens.sms.deleteConversationPrompt', { peer: thread.peer }),
      t('deviceSmsScreens.sms.deleteConversationTitle'),
      {
        confirmButtonText: t('deviceSmsScreens.sms.deleteConversation'),
        cancelButtonText: t('common.cancel'),
        type: 'warning'
      }
    )
  } catch {
    return
  }

  deletingThreadKey.value = thread.key
  try {
    const payload = { iccid: thread.iccid, peer: thread.peer }
    const result = await smsStore.deleteThread(payload)
    if (!result.ok) throw new Error(result.error.message || t('deviceSmsScreens.sms.deleteFailed'))
    uiMessage.success(t('deviceSmsScreens.sms.conversationDeleted'))
    const deletingCurrent = selectedThreadKey.value === thread.key
    if (deletingCurrent) clearSelectedThread(true)
    await fetchMessages(false)
  } catch (e: unknown) {
    const err = toAppError(e)
    uiMessage.error(t('deviceSmsScreens.sms.deleteFailedDetail', { error: err.message || t('deviceSmsScreens.sms.unknownError') }))
  } finally {
    deletingThreadKey.value = null
  }
}

</script>

<template>
  <div ref="smsPageRef" class="app-page sms-page">
    <ErrorState
      v-if="devicesError"
      class="mb-4"
      :title="t('deviceSmsScreens.sms.deviceListLoadFailed')"
      :message="devicesError.message"
      :status-code="devicesError.status"
      :request-method="devicesError.method"
      :request-url="devicesError.url"
      :last-success-at="devicesLastOkAt"
      :retry-text="t('common.retry')"
      @retry="fetchDevices"
    />

    <ErrorState
      v-if="messagesError"
      class="mb-6"
      :title="t('deviceSmsScreens.sms.loadFailed')"
      :message="messagesError.message"
      :status-code="messagesError.status"
      :request-method="messagesError.method"
      :request-url="messagesError.url"
      :last-success-at="messagesLastOkAt"
      :retry-text="t('common.retry')"
      @retry="refreshAll"
    />

    <div class="sms-workspace" :class="{ 'is-narrow': isNarrowLayout }">
      <aside
        v-show="!isNarrowLayout || !selectedThread"
        ref="threadsPane"
        class="sms-navigation"
        :aria-label="t('messaging.sms.threads.aria')"
        tabindex="-1"
      >
        <h2 class="sms-navigation-title">{{ t('nav.sms') }}</h2>
        <SmsDeviceRail
          :items="deviceSidebarItems"
          :selected-id="selectedDevice"
          @select="(deviceId) => void handleSelectDevice(deviceId)"
        />
        <SmsThreadListPane
          v-model="searchQuery"
          :items="presentedThreads"
          :selected-key="selectedThreadKey"
          :loading="loading"
          :deleting-key="deletingThreadKey"
          @select="openThread"
          @delete="(thread) => void confirmDeleteThread(thread)"
          @open-actions="showThreadActionSheet"
          @new-message="openSendModal"
        />
      </aside>

      <section
        v-show="!isNarrowLayout || selectedThread"
        ref="conversationPane"
        class="sms-conversation-pane"
        aria-labelledby="sms-conversation-title"
        tabindex="-1"
      >
        <SmsConversationHeader
          :peer="selectedThread?.peer || ''"
          :context="conversationContext"
          :loading="threadLoading"
          :show-back="isNarrowLayout"
          @back="returnToThreads"
          @refresh="() => void fetchMessagesAndThread(false)"
          @latest="() => void showLatestMessages()"
          @delete="selectedThread && void confirmDeleteThread(selectedThread)"
        />

        <div v-if="viewingTarget" class="sms-target-notice" role="status">
          <span>{{ t('deviceSmsScreens.sms.viewingAlert') }}</span>
          <Button variant="ghost" class="sms-target-latest" @click="showLatestMessages(true)">{{ t('deviceSmsScreens.sms.backToLatest') }}</Button>
        </div>

        <div v-if="!selectedThread" class="flex-1 flex items-center justify-center p-6">
          <EmptyState :title="t('deviceSmsScreens.sms.selectConversation')" :subtitle="t('deviceSmsScreens.sms.selectConversationHint')" />
        </div>

        <div v-else ref="detailScrollbar" class="sms-detail-scroll" tabindex="0" role="region" aria-labelledby="sms-conversation-title" @scroll="onDetailScroll">
          <SmsMessageTimeline
            :groups="selectedThreadGroups"
            :loading="threadLoading"
            :can-load-more="canLoadMoreHistory"
            :loading-more="loadingHistoryMore"
            :deleting-id="deletingMessageId"
            :highlighted-id="viewingTarget ? messageTarget?.message.id : undefined"
            @load-more="loadMoreHistory"
            @delete="(message) => void confirmDeleteMessage(message)"
            @open-actions="showMessageActionSheet"
          />
        </div>

        <SmsComposer
          v-if="selectedThread"
          v-model="composer"
          :encoding="composerEstimate.encoding"
          :parts="composerEstimate.parts"
          :length="composerLen"
          :sending="sending"
          @send="sendToCurrentThread"
        />
      </section>
    </div>

    <Dialog v-model:open="showActionSheet">
      <DialogContent class="sm:max-w-[400px]">
        <DialogHeader>
          <DialogTitle>{{ t('deviceSmsScreens.sms.actions') }}</DialogTitle>
        </DialogHeader>
        <DialogFooter>
          <Button variant="outline" @click="closeActionSheet">{{ t('common.cancel') }}</Button>
          <Button variant="outline" class="text-destructive" @click="void onActionSheetDelete()">
            <Trash2Icon class="size-4" aria-hidden="true" />
            {{ actionSheetTarget?.type === 'thread' ? t('deviceSmsScreens.sms.deleteConversation') : t('deviceSmsScreens.sms.deleteMessage') }}
          </Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>

    <!-- Send Modal -->
    <Dialog v-model:open="showSendModal">
      <DialogContent class="max-h-[calc(100dvh-2rem)] overflow-y-auto sm:max-w-[520px]">
        <DialogHeader>
          <DialogTitle>{{ t('deviceSmsScreens.sms.sendTitle') }}</DialogTitle>
        </DialogHeader>
        <form class="mt-2" @submit.prevent>
          <FieldGroup class="gap-5">
            <Field>
              <FieldLabel for="sms-send-device">{{ t('deviceSmsScreens.sms.sendingDevice') }}</FieldLabel>
              <Select v-model="selectedSendDeviceId">
                <SelectTrigger id="sms-send-device" class="w-full min-h-11">
                  <SelectValue :placeholder="t('deviceSmsScreens.sms.selectDevice')" />
                </SelectTrigger>
                <SelectContent>
                  <SelectItem v-for="opt in sendDeviceOptions" :key="opt.value" :value="opt.value">{{ opt.label }}</SelectItem>
                </SelectContent>
              </Select>
            </Field>
            <Field>
              <FieldLabel for="sms-send-phone">{{ t('deviceSmsScreens.sms.recipientNumber') }}</FieldLabel>
              <div class="sms-recipient-field">
                <Input id="sms-send-phone" v-model="sendForm.phone" class="sms-recipient-input" :placeholder="phonePlaceholder" />
                <Button variant="outline" class="sms-contact-picker-button" :aria-label="t('deviceSmsScreens.sms.chooseFromContacts')" @click="showContactsPicker = true">
                  <UserIcon class="size-4" aria-hidden="true" />
                  {{ t('deviceSmsScreens.sms.contacts') }}
                </Button>
              </div>
              <small class="text-xs text-[var(--ui-text-muted)]">{{ t('deviceSmsScreens.sms.recipientHint') }}</small>
            </Field>
            <Field>
              <FieldLabel for="sms-send-message">{{ t('deviceSmsScreens.sms.messageBody') }}</FieldLabel>
              <Textarea
                id="sms-send-message"
                v-model="sendForm.message"
                :rows="4"
                class="min-h-24 max-h-60 resize-none"
                :placeholder="t('deviceSmsScreens.sms.messagePlaceholder')"
              />
              <div class="mt-2 text-xs flex justify-end text-[var(--ui-muted)]">
                {{ t('deviceSmsScreens.sms.segmentEstimate', { encoding: sendEstimate.encoding, parts: sendEstimate.parts, length: Array.from(String(sendForm.message || '')).length }) }}
              </div>
            </Field>
          </FieldGroup>
        </form>
        <DialogFooter class="gap-3">
          <Button variant="outline" @click="showSendModal = false">{{ t('common.cancel') }}</Button>
          <Button :loading="sending" @click="handleSendModal">
            <SendIcon v-if="!sending" class="size-4" aria-hidden="true" />
            {{ t('deviceSmsScreens.sms.send') }}
          </Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>

    <PhoneContactsDrawer
      v-model="showContactsPicker"
      :device-id="selectedSendDeviceId"
      kind="sms"
      @select="applyContactNumber"
    />
  </div>
</template>

<style scoped>
.sms-workspace {
  display: grid;
  grid-template-columns: clamp(260px, 30%, 340px) minmax(0, 1fr);
  grid-template-rows: minmax(0, 1fr);
  height: max(420px, calc(100dvh - 150px));
  min-width: 0;
  border-block: 1px solid var(--ui-border);
  background: var(--ui-surface);
}

.sms-navigation,
.sms-conversation-pane {
  display: flex;
  flex-direction: column;
  min-width: 0;
  min-height: 0;
}

.sms-navigation { border-inline-end: 1px solid var(--ui-border); }
.sms-navigation-title { margin: 0; padding: 12px 14px 0; color: var(--ui-text); font-size: var(--ui-font-section); font-weight: 650; }
.sms-workspace.is-narrow { grid-template-columns: minmax(0, 1fr); }
.sms-workspace.is-narrow .sms-navigation { border-inline-end: 0; }
.sms-navigation:focus-visible,
.sms-conversation-pane:focus-visible,
.sms-detail-scroll:focus-visible { outline: 2px solid var(--ui-primary); outline-offset: -2px; }

.sms-detail-scroll {
  flex: 1;
  min-height: 0;
  overflow-y: auto;
  overscroll-behavior-y: contain;
  scrollbar-width: thin;
}

.sms-target-notice {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  justify-content: space-between;
  gap: 0 12px;
  padding-inline: 14px;
  border-bottom: 1px solid var(--ui-border);
  background: var(--ui-surface-muted);
  color: var(--ui-text);
  font-size: var(--ui-font-body-sm);
}
.sms-target-latest { min-height: 44px; }

.sms-recipient-field {
  display: grid;
  grid-template-columns: minmax(0, 1fr) auto;
  gap: 8px;
  width: 100%;
}
.sms-recipient-field .sms-recipient-input { min-width: 0; min-height: 44px; }
.sms-contact-picker-button { min-width: 88px; min-height: 44px; margin: 0; }

@media (max-width: 820px) {
  .sms-workspace { height: max(360px, calc(100dvh - 164px - env(safe-area-inset-bottom))); }
}
</style>
