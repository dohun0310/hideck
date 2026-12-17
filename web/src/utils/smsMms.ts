// Inbound MMS notifications are stored by the backend as a readable summary
// starting with this label, with the MMSC content location on the last line.
export const MMS_NOTIFICATION_LABEL = '[MMS 알림]'

const CONTENT_LOCATION_LINE = /\n+https?:\/\/\S+\s*$/

export function isMmsNotification(message: Readonly<{ type: number; content: string }>): boolean {
  return message.type === 1 && message.content.startsWith(MMS_NOTIFICATION_LABEL)
}

// Return the readable snippet, not the notification label, sender or MMSC URL.
export function mmsNotificationText(content: string): string {
  if (!content.startsWith(MMS_NOTIFICATION_LABEL)) return content
  const detail = content.slice(MMS_NOTIFICATION_LABEL.length).replace(CONTENT_LOCATION_LINE, '').trim()
  const preview = detail.replace(/^[^\r\n]*?—\s*/, '').trim()
  if (preview === detail || /^https?:\/\/\S+$/i.test(preview)) return ''
  return preview
}
