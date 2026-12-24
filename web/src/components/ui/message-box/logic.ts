// Pure logic for the ElMessageBox-compatible service: option defaults, prompt validation and
// the mapping from a user action to the promise outcome. Kept free of Vue so it is unit tested.

export type MessageBoxType = 'success' | 'info' | 'warning' | 'error' | ''
export type MessageBoxKind = 'alert' | 'confirm' | 'prompt'
// 'close' means the box was dismissed by Escape, the backdrop or the close button.
export type MessageBoxAction = 'confirm' | 'cancel' | 'close'

export interface MessageBoxOptions {
  title?: string
  message?: string
  type?: MessageBoxType
  confirmButtonText?: string
  cancelButtonText?: string
  showConfirmButton?: boolean
  showCancelButton?: boolean
  showClose?: boolean
  closeOnClickModal?: boolean
  closeOnPressEscape?: boolean
  distinguishCancelAndClose?: boolean
  customClass?: string
  confirmButtonClass?: string
  cancelButtonClass?: string
  inputPlaceholder?: string
  inputValue?: string
  inputType?: string
  inputPattern?: RegExp
  inputValidator?: (value: string) => boolean | string
  inputErrorMessage?: string
}

export interface ResolvedMessageBoxOptions extends MessageBoxOptions {
  kind: MessageBoxKind
  title: string
  message: string
  type: MessageBoxType
  showConfirmButton: boolean
  showCancelButton: boolean
  showClose: boolean
  closeOnClickModal: boolean
  closeOnPressEscape: boolean
  distinguishCancelAndClose: boolean
  showInput: boolean
  inputValue: string
  inputType: string
}

export interface PromptResult {
  value: string
  action: 'confirm'
}

export type MessageBoxOutcome =
  | { settled: 'resolve', value: 'confirm' | PromptResult }
  | { settled: 'reject', value: 'cancel' | 'close' }

/**
 * Accepts the Element Plus call shapes `(message, title, options)` and `(message, options)`.
 */
export function resolveMessageBoxOptions(
  kind: MessageBoxKind,
  message: string,
  titleOrOptions?: string | MessageBoxOptions,
  maybeOptions?: MessageBoxOptions
): ResolvedMessageBoxOptions {
  const options: MessageBoxOptions = typeof titleOrOptions === 'object' && titleOrOptions !== null
    ? { ...titleOrOptions }
    : { ...maybeOptions, title: titleOrOptions ?? maybeOptions?.title }
  const isAlert = kind === 'alert'
  return {
    ...options,
    kind,
    title: options.title ?? '',
    message: message ?? options.message ?? '',
    type: options.type ?? '',
    showConfirmButton: options.showConfirmButton ?? true,
    showCancelButton: options.showCancelButton ?? !isAlert,
    showClose: options.showClose ?? true,
    // Element Plus alert boxes ignore the backdrop and Escape by default.
    closeOnClickModal: options.closeOnClickModal ?? !isAlert,
    closeOnPressEscape: options.closeOnPressEscape ?? !isAlert,
    distinguishCancelAndClose: options.distinguishCancelAndClose ?? false,
    showInput: kind === 'prompt',
    inputValue: options.inputValue ?? '',
    inputType: options.inputType ?? 'text'
  }
}

/**
 * Returns null when the value is accepted, otherwise the error text. An empty string means
 * "invalid without a custom message"; the host then shows its localized default.
 */
export function validatePromptValue(value: string, options: Pick<MessageBoxOptions, 'inputPattern' | 'inputValidator' | 'inputErrorMessage'>): string | null {
  const fallback = options.inputErrorMessage ?? ''
  if (options.inputPattern) {
    // A global or sticky RegExp keeps lastIndex between test() calls.
    options.inputPattern.lastIndex = 0
    if (!options.inputPattern.test(value)) return fallback
  }
  if (options.inputValidator) {
    const result = options.inputValidator(value)
    if (result === false) return fallback
    if (typeof result === 'string') return result
  }
  return null
}

/**
 * Maps the action that closed the box to the promise outcome, matching Element Plus:
 * confirm resolves ('confirm' or { value, action } for prompts); everything else rejects with
 * 'cancel', or 'close' for a dismissal when distinguishCancelAndClose is set.
 */
export function messageBoxOutcome(
  action: MessageBoxAction,
  options: Pick<ResolvedMessageBoxOptions, 'showInput' | 'distinguishCancelAndClose'>,
  inputValue = ''
): MessageBoxOutcome {
  if (action === 'confirm') {
    return { settled: 'resolve', value: options.showInput ? { value: inputValue, action: 'confirm' } : 'confirm' }
  }
  if (action === 'close' && options.distinguishCancelAndClose) return { settled: 'reject', value: 'close' }
  return { settled: 'reject', value: 'cancel' }
}

// A confirm button turns destructive for error boxes or an Element Plus "danger" class.
export function isDestructiveConfirm(options: Pick<MessageBoxOptions, 'type' | 'confirmButtonClass'>): boolean {
  return options.type === 'error' || /(^|[\s-])danger(\s|$)/.test(options.confirmButtonClass ?? '')
}
