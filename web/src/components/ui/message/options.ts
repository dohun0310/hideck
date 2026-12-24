// Pure option handling for the ElMessage-compatible `message` service.

export type MessageType = 'success' | 'warning' | 'info' | 'error' | 'primary'

export interface MessageOptions {
  message?: string
  type?: MessageType
  // Milliseconds before the message hides. 0 keeps it until closed.
  duration?: number
  showClose?: boolean
  // Shows a single toast for identical type and text while it is visible.
  grouping?: boolean
  // Accepted for Element Plus compatibility and ignored; toasts stack above dialogs.
  zIndex?: number
  onClose?: () => void
}

export type MessageParams = string | MessageOptions

export interface NormalizedMessage {
  message: string
  type: MessageType
  duration: number
  showClose: boolean
  grouping: boolean
  onClose?: () => void
}

export const DEFAULT_MESSAGE_DURATION = 3000

export function normalizeMessage(params: MessageParams | undefined, forcedType?: MessageType): NormalizedMessage {
  const options: MessageOptions = typeof params === 'string' ? { message: params } : { ...params }
  const duration = options.duration ?? DEFAULT_MESSAGE_DURATION
  return {
    message: options.message == null ? '' : String(options.message),
    type: forcedType ?? options.type ?? 'info',
    duration: Number.isFinite(duration) ? duration : DEFAULT_MESSAGE_DURATION,
    showClose: options.showClose ?? false,
    grouping: options.grouping ?? false,
    onClose: options.onClose
  }
}

// vue-sonner treats Infinity as sticky; Element Plus uses 0 (or less) for that.
export function sonnerDuration(duration: number): number {
  return duration > 0 ? duration : Number.POSITIVE_INFINITY
}

export function groupingKey(message: NormalizedMessage): string {
  return `${message.type}\u0000${message.message}`
}
