// ElMessageBox-compatible confirm/alert/prompt built on the kit alert dialog.
//
// Mount <MessageBoxHost /> exactly once (App.vue, next to <Toaster />). Then
//   await MessageBox.confirm(text, title, { type: 'warning', confirmButtonText })
// resolves 'confirm' and rejects 'cancel' ('close' with distinguishCancelAndClose when the box
// is dismissed by Escape, the backdrop or the close button). Concurrent calls queue up and show
// one at a time. Element Plus defaults kept: confirm/prompt close on backdrop and Escape, alert
// does not; type 'error' or a confirmButtonClass containing "danger" makes the confirm button
// destructive. dangerouslyUseHTMLString, beforeClose, callback and center are not supported.
export {
  isDestructiveConfirm,
  messageBoxOutcome,
  resolveMessageBoxOptions,
  validatePromptValue
} from './logic'
export type {
  MessageBoxAction,
  MessageBoxKind,
  MessageBoxOptions,
  MessageBoxOutcome,
  MessageBoxType,
  PromptResult,
  ResolvedMessageBoxOptions
} from './logic'
export { default as MessageBoxHost } from './MessageBoxHost.vue'
export { MessageBox, messageBoxQueue, settleMessageBox } from './service'
export type { MessageBoxEntry, MessageBoxService } from './service'
