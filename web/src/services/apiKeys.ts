import { api } from '../stores/auth'

export type ApiKey = { id: string; name: string; prefix: string; created_at: string }

export const apiKeyService = {
  async list() { return (await api.get<{ keys: ApiKey[] }>('/api-keys')).data.keys },
  async create(name: string) { return (await api.post<{ key: ApiKey; secret: string }>('/api-keys', { name })).data },
  async remove(id: string) { await api.delete(`/api-keys/${encodeURIComponent(id)}`) }
}
