import type { MessageBoxAction, MessageBoxKind, MessageBoxOptions, PromptResult, ResolvedMessageBoxOptions } from './logic'
import { shallowReactive } from 'vue'
import { messageBoxOutcome, resolveMessageBoxOptions } from './logic'

export interface MessageBoxEntry {
  id: number
  options: ResolvedMessageBoxOptions
  resolve: (value: unknown) => void
  reject: (reason: unknown) => void
}

// Pending boxes in call order. MessageBoxHost shows the first one; the rest wait their turn.
export const messageBoxQueue = shallowReactive<MessageBoxEntry[]>([])

let nextId = 1

function open(kind: MessageBoxKind, message: string, titleOrOptions?: string | MessageBoxOptions, options?: MessageBoxOptions) {
  return new Promise<unknown>((resolve, reject) => {
    messageBoxQueue.push({
      id: nextId++,
      options: resolveMessageBoxOptions(kind, message, titleOrOptions, options),
      resolve,
      reject
    })
  })
}

/**
 * Settles a box with the given action and removes it from the queue. Returns false when the
 * entry was already settled.
 */
export function settleMessageBox(entry: MessageBoxEntry, action: MessageBoxAction, inputValue = ''): boolean {
  const index = messageBoxQueue.indexOf(entry)
  if (index === -1) return false
  messageBoxQueue.splice(index, 1)
  const outcome = messageBoxOutcome(action, entry.options, inputValue)
  if (outcome.settled === 'resolve') entry.resolve(outcome.value)
  else entry.reject(outcome.value)
  return true
}

type BoxFn<T> = {
  (message: string, title?: string, options?: MessageBoxOptions): Promise<T>
  (message: string, options?: MessageBoxOptions): Promise<T>
}

export interface MessageBoxService {
  confirm: BoxFn<'confirm'>
  alert: BoxFn<'confirm'>
  prompt: BoxFn<PromptResult>
  // Dismisses every pending box as if the user closed it.
  close: () => void
}

/**
 * ElMessageBox-compatible dialogs. Requires <MessageBoxHost /> mounted once in the app.
 * confirm/alert resolve 'confirm'; prompt resolves { value, action: 'confirm' }. Cancelling
 * rejects with 'cancel' (or 'close' for Escape/backdrop/close button when
 * distinguishCancelAndClose is set), so callers keep their existing try/catch.
 */
export const MessageBox: MessageBoxService = {
  confirm: ((message: string, titleOrOptions?: string | MessageBoxOptions, options?: MessageBoxOptions) =>
    open('confirm', message, titleOrOptions, options)) as BoxFn<'confirm'>,
  alert: ((message: string, titleOrOptions?: string | MessageBoxOptions, options?: MessageBoxOptions) =>
    open('alert', message, titleOrOptions, options)) as BoxFn<'confirm'>,
  prompt: ((message: string, titleOrOptions?: string | MessageBoxOptions, options?: MessageBoxOptions) =>
    open('prompt', message, titleOrOptions, options)) as BoxFn<PromptResult>,
  close: () => {
    for (const entry of [...messageBoxQueue]) settleMessageBox(entry, 'close')
  }
}
