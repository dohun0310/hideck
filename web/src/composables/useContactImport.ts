import { ref } from 'vue'
import { phoneContactsService } from '../services/phone-contacts'
import { contactImportFilesFromDataTransfer, dataTransferHasFiles } from '../utils/contactImportFile'
import { t } from '../i18n'
import { message } from '../components/ui/message'

type ContactImportOptions = Readonly<{
  deviceId: () => string | undefined
  reloadContacts: (options?: Readonly<{ fresh?: boolean }>) => Promise<unknown>
  onComplete?: () => void
}>

type ImportTotals = {
  imported: number
  skipped: number
  failed: number
  lastError: string
}

function invalidFileMessage() {
  return t('calls.import.invalidFile')
}

function errorMessage(error: unknown, fallback: string) {
  const responseMessage = (error as { response?: { data?: { message?: unknown } } })
    ?.response?.data?.message
  if (typeof responseMessage === 'string' && responseMessage.trim()) return responseMessage.trim()
  return error instanceof Error && error.message ? error.message : fallback
}

function successMessage(totals: ImportTotals) {
  return t('calls.import.imported', { count: totals.imported })
    + (totals.skipped ? t('calls.import.skipped', { count: totals.skipped }) : '')
    + (totals.failed ? t('calls.import.filesFailed', { count: totals.failed }) : '')
}

export function useContactImport(options: ContactImportOptions) {
  const importing = ref(false)
  const dropActive = ref(false)
  let dropDepth = 0

  function resetDropState() {
    dropDepth = 0
    dropActive.value = false
  }

  function onDragEnter(event: DragEvent) {
    if (!dataTransferHasFiles(event.dataTransfer) || importing.value) return
    event.preventDefault()
    dropDepth += 1
    dropActive.value = true
  }

  function onDragOver(event: DragEvent) {
    if (!dataTransferHasFiles(event.dataTransfer) || importing.value) return
    event.preventDefault()
    if (event.dataTransfer) event.dataTransfer.dropEffect = 'copy'
  }

  function onDragLeave(event: DragEvent) {
    if (!dataTransferHasFiles(event.dataTransfer)) return
    event.preventDefault()
    dropDepth = Math.max(0, dropDepth - 1)
    if (dropDepth === 0) dropActive.value = false
  }

  async function importFiles(files: File[]) {
    if (!files.length || importing.value) return
    importing.value = true
    const totals: ImportTotals = { imported: 0, skipped: 0, failed: 0, lastError: '' }
    try {
      for (const file of files) await importFile(file, totals)
      await finishImport(totals)
    } finally {
      importing.value = false
    }
  }

  async function importFile(file: File, totals: ImportTotals) {
    try {
      const result = await phoneContactsService.importFile(file, options.deviceId())
      totals.imported += result.imported
      totals.skipped += result.skipped
    } catch (error) {
      totals.failed += 1
      totals.lastError = errorMessage(error, t('calls.import.failed'))
    }
  }

  async function finishImport(totals: ImportTotals) {
    if (!totals.imported && !totals.skipped) {
      message.error({ message: totals.lastError || t('calls.import.noContacts') })
      return
    }
    options.onComplete?.()
    try {
      await options.reloadContacts({ fresh: true })
    } catch (error) {
      message.error({
        message: t('calls.import.refreshFailed', { summary: successMessage(totals), error: errorMessage(error, t('calls.import.reloadContacts')) })
      })
      return
    }
    message.success({ message: successMessage(totals) })
  }

  async function onDrop(event: DragEvent) {
    event.preventDefault()
    resetDropState()
    const files = contactImportFilesFromDataTransfer(event.dataTransfer)
    if (!files.length) {
      message.error({ message: invalidFileMessage() })
      return
    }
    await importFiles(files)
  }

  async function onImportFile(event: Event) {
    const input = event.target as HTMLInputElement
    const files = Array.from(input.files || [])
    input.value = ''
    await importFiles(files)
  }

  return {
    importing,
    dropActive,
    resetDropState,
    onDragEnter,
    onDragOver,
    onDragLeave,
    onDrop,
    onImportFile
  }
}
