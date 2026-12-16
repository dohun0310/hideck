import { api } from '../stores/auth'
import { callService } from './http'

export type MmsPart = {
  index: number
  content_type: string
  name?: string
  size: number
  text?: string
}

export type MmsContent = {
  from: string
  subject: string
  date: string
  parts: MmsPart[]
}

export const mmsService = {
  get(messageId: number) {
    return callService(async () => {
      const res = await api.get<MmsContent>(`/sms/messages/${messageId}/mms`)
      return res.data
    })
  },
  imagePart(messageId: number, index: number) {
    return callService(async () => {
      const res = await api.get<Blob>(`/sms/messages/${messageId}/mms/parts/${index}`, { responseType: 'blob' })
      return res.data
    })
  }
}
