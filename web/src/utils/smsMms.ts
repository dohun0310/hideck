// Inbound MMS notifications are stored by the backend as a readable summary
// starting with this label, with the MMSC content location on the last line.
export const MMS_NOTIFICATION_LABEL = '[MMS 알림]'

const CONTENT_LOCATION_LINE = /\n+https?:\/\/\S+\s*$/

export function isMmsNotification(message: Readonly<{ type: number; content: string }>): boolean {
  return message.type === 1 && message.content.startsWith(MMS_NOTIFICATION_LABEL)
}

// The content location only matters to the backend; hide it in the bubble.
export function mmsNotificationText(content: string): string {
  return content.replace(CONTENT_LOCATION_LINE, '')
}
