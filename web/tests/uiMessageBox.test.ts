import assert from 'node:assert/strict'
import test from 'node:test'
import {
  isDestructiveConfirm,
  messageBoxOutcome,
  resolveMessageBoxOptions,
  validatePromptValue
} from '../src/components/ui/message-box/logic.ts'
import { MessageBox, messageBoxQueue, settleMessageBox } from '../src/components/ui/message-box/service.ts'
import { groupingKey, normalizeMessage, sonnerDuration } from '../src/components/ui/message/options.ts'

test('message box options accept (message, title, options) and (message, options)', () => {
  const withTitle = resolveMessageBoxOptions('confirm', 'Delete?', 'Warning', { confirmButtonText: 'Delete' })
  assert.equal(withTitle.title, 'Warning')
  assert.equal(withTitle.message, 'Delete?')
  assert.equal(withTitle.confirmButtonText, 'Delete')

  const optionsOnly = resolveMessageBoxOptions('confirm', 'Delete?', { title: 'From options', type: 'warning' })
  assert.equal(optionsOnly.title, 'From options')
  assert.equal(optionsOnly.type, 'warning')

  const bare = resolveMessageBoxOptions('confirm', 'Delete?')
  assert.equal(bare.title, '')
  assert.equal(bare.type, '')
})

test('message box defaults follow Element Plus per kind', () => {
  const confirm = resolveMessageBoxOptions('confirm', 'm')
  assert.equal(confirm.showCancelButton, true)
  assert.equal(confirm.closeOnClickModal, true)
  assert.equal(confirm.closeOnPressEscape, true)
  assert.equal(confirm.showInput, false)

  const alert = resolveMessageBoxOptions('alert', 'm')
  assert.equal(alert.showCancelButton, false)
  assert.equal(alert.closeOnClickModal, false)
  assert.equal(alert.closeOnPressEscape, false)

  const prompt = resolveMessageBoxOptions('prompt', 'm', 't', { inputValue: 'x', inputType: 'password' })
  assert.equal(prompt.showInput, true)
  assert.equal(prompt.showCancelButton, true)
  assert.equal(prompt.inputValue, 'x')
  assert.equal(prompt.inputType, 'password')
  assert.equal(resolveMessageBoxOptions('prompt', 'm').inputType, 'text')

  const overridden = resolveMessageBoxOptions('confirm', 'm', 't', { showCancelButton: false, closeOnClickModal: false })
  assert.equal(overridden.showCancelButton, false)
  assert.equal(overridden.closeOnClickModal, false)
})

test('prompt validation uses inputPattern and inputValidator like Element Plus', () => {
  assert.equal(validatePromptValue('abc', {}), null)
  assert.equal(validatePromptValue('', {}), null)

  assert.equal(validatePromptValue('123', { inputPattern: /^\d+$/ }), null)
  assert.equal(validatePromptValue('12a', { inputPattern: /^\d+$/, inputErrorMessage: 'Digits only' }), 'Digits only')
  // Empty string tells the host to use its localized default text.
  assert.equal(validatePromptValue('12a', { inputPattern: /^\d+$/ }), '')

  const global = /^a/g
  assert.equal(validatePromptValue('abc', { inputPattern: global }), null)
  assert.equal(validatePromptValue('abc', { inputPattern: global }), null)

  assert.equal(validatePromptValue('x', { inputValidator: () => true }), null)
  assert.equal(validatePromptValue('x', { inputValidator: () => false, inputErrorMessage: 'Bad' }), 'Bad')
  assert.equal(validatePromptValue('x', { inputValidator: () => 'Too short' }), 'Too short')
  assert.equal(validatePromptValue('x', { inputValidator: () => 'Too short', inputErrorMessage: 'Bad' }), 'Too short')

  // The pattern runs before the validator.
  assert.equal(validatePromptValue('x', { inputPattern: /^\d$/, inputValidator: () => 'validator', inputErrorMessage: 'pattern' }), 'pattern')
})

test('message box actions map to Element Plus promise outcomes', () => {
  const plain = { showInput: false, distinguishCancelAndClose: false }
  assert.deepEqual(messageBoxOutcome('confirm', plain), { settled: 'resolve', value: 'confirm' })
  assert.deepEqual(messageBoxOutcome('cancel', plain), { settled: 'reject', value: 'cancel' })
  assert.deepEqual(messageBoxOutcome('close', plain), { settled: 'reject', value: 'cancel' })

  const distinguish = { showInput: false, distinguishCancelAndClose: true }
  assert.deepEqual(messageBoxOutcome('cancel', distinguish), { settled: 'reject', value: 'cancel' })
  assert.deepEqual(messageBoxOutcome('close', distinguish), { settled: 'reject', value: 'close' })

  const prompt = { showInput: true, distinguishCancelAndClose: false }
  assert.deepEqual(messageBoxOutcome('confirm', prompt, 'typed'), { settled: 'resolve', value: { value: 'typed', action: 'confirm' } })
  assert.deepEqual(messageBoxOutcome('cancel', prompt, 'typed'), { settled: 'reject', value: 'cancel' })
})

test('confirm button turns destructive for error boxes and danger classes', () => {
  assert.equal(isDestructiveConfirm({ type: 'error' }), true)
  assert.equal(isDestructiveConfirm({ type: 'warning' }), false)
  assert.equal(isDestructiveConfirm({ confirmButtonClass: 'el-button--danger' }), true)
  assert.equal(isDestructiveConfirm({ confirmButtonClass: 'danger' }), true)
  assert.equal(isDestructiveConfirm({ confirmButtonClass: 'is-plain danger' }), true)
  assert.equal(isDestructiveConfirm({ confirmButtonClass: 'dangerous-but-not' }), false)
  assert.equal(isDestructiveConfirm({}), false)
})

test('MessageBox queues calls and settles them in order', async () => {
  assert.equal(messageBoxQueue.length, 0)
  const first = MessageBox.confirm('First', 'Title')
  const second = MessageBox.prompt('Second', { inputValue: 'seed' })
  const third = MessageBox.confirm('Third', { distinguishCancelAndClose: true })
  assert.deepEqual(messageBoxQueue.map(entry => entry.options.message), ['First', 'Second', 'Third'])

  assert.equal(settleMessageBox(messageBoxQueue[0], 'confirm'), true)
  assert.equal(await first, 'confirm')

  const promptEntry = messageBoxQueue[0]
  assert.equal(promptEntry.options.kind, 'prompt')
  settleMessageBox(promptEntry, 'confirm', 'answer')
  assert.deepEqual(await second, { value: 'answer', action: 'confirm' })
  assert.equal(settleMessageBox(promptEntry, 'cancel'), false)

  settleMessageBox(messageBoxQueue[0], 'close')
  await assert.rejects(third, (reason) => reason === 'close')
  assert.equal(messageBoxQueue.length, 0)
})

test('MessageBox.close rejects every pending box', async () => {
  const a = MessageBox.alert('A')
  const b = MessageBox.confirm('B', { distinguishCancelAndClose: true })
  MessageBox.close()
  await assert.rejects(a, (reason) => reason === 'cancel')
  await assert.rejects(b, (reason) => reason === 'close')
  assert.equal(messageBoxQueue.length, 0)
})

test('message options normalize ElMessage strings and objects', () => {
  assert.deepEqual(normalizeMessage('Saved'), {
    message: 'Saved',
    type: 'info',
    duration: 3000,
    showClose: false,
    grouping: false,
    onClose: undefined
  })
  const normalized = normalizeMessage({ message: 'Failed', type: 'warning', duration: 0, showClose: true, grouping: true, zIndex: 9999 }, 'error')
  assert.equal(normalized.type, 'error')
  assert.equal(normalized.duration, 0)
  assert.equal(normalized.showClose, true)
  assert.equal(normalized.grouping, true)
  assert.equal(normalizeMessage(undefined).message, '')

  assert.equal(sonnerDuration(0), Number.POSITIVE_INFINITY)
  assert.equal(sonnerDuration(-1), Number.POSITIVE_INFINITY)
  assert.equal(sonnerDuration(1500), 1500)

  assert.equal(groupingKey(normalizeMessage('a', 'error')), groupingKey(normalizeMessage({ message: 'a', type: 'error' })))
  assert.notEqual(groupingKey(normalizeMessage('a', 'error')), groupingKey(normalizeMessage('a', 'success')))
})
