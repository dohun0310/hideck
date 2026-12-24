import type { ExternalToast } from 'vue-sonner'
import type { MessageParams, MessageType, NormalizedMessage } from './options'
import { toast } from 'vue-sonner'
import { groupingKey, normalizeMessage, sonnerDuration } from './options'

export type { MessageOptions, MessageParams, MessageType } from './options'
export { DEFAULT_MESSAGE_DURATION, groupingKey, normalizeMessage, sonnerDuration } from './options'

export interface MessageHandle {
  close: () => void
}

type ToastId = string | number

// Visible grouped toasts by type and text, so a repeated call reuses the toast.
const grouped = new Map<string, ToastId>()

function sonnerFor(type: MessageType) {
  switch (type) {
    case 'success': return toast.success
    case 'warning': return toast.warning
    case 'error': return toast.error
    case 'info': return toast.info
    default: return toast
  }
}

function show(normalized: NormalizedMessage): MessageHandle {
  const key = groupingKey(normalized)
  const existing = normalized.grouping ? grouped.get(key) : undefined
  let closed = false
  const release = () => {
    if (grouped.get(key) === id) grouped.delete(key)
    if (closed) return
    closed = true
    normalized.onClose?.()
  }
  const data: ExternalToast = {
    duration: sonnerDuration(normalized.duration),
    closeButton: normalized.showClose,
    classes: { title: 'whitespace-pre-line' },
    onDismiss: release,
    onAutoClose: release
  }
  if (existing !== undefined) data.id = existing
  const id: ToastId = sonnerFor(normalized.type)(normalized.message, data)
  if (normalized.grouping) grouped.set(key, id)
  return { close: () => { toast.dismiss(id) } }
}

type MessageFn = (params?: MessageParams) => MessageHandle

export interface MessageService extends MessageFn {
  success: MessageFn
  warning: MessageFn
  info: MessageFn
  error: MessageFn
  primary: MessageFn
  // Closes every visible message (ElMessage.closeAll).
  close: () => void
  closeAll: () => void
}

/**
 * ElMessage-compatible toast service backed by vue-sonner. Needs <Toaster /> from ../sonner
 * mounted once. `message('Saved')`, `message.error({ message, duration: 0, showClose: true })`;
 * every call returns `{ close }`.
 */
export const message: MessageService = Object.assign(
  (params?: MessageParams) => show(normalizeMessage(params)),
  {
    success: (params?: MessageParams) => show(normalizeMessage(params, 'success')),
    warning: (params?: MessageParams) => show(normalizeMessage(params, 'warning')),
    info: (params?: MessageParams) => show(normalizeMessage(params, 'info')),
    error: (params?: MessageParams) => show(normalizeMessage(params, 'error')),
    primary: (params?: MessageParams) => show(normalizeMessage(params, 'primary')),
    close: () => { toast.dismiss() },
    closeAll: () => { toast.dismiss() }
  }
)
