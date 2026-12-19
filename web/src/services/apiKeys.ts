import { api } from '../stores/auth'

export type ApiKey = { id: string; name: string; prefix: string; created_at: string; revoked_at: string | null }
export type RestApiSettings = { enabled: boolean }

export const apiKeyService = {
  async settings() { return (await api.get<RestApiSettings>('/settings/rest-api')).data },
  async configure(enabled: boolean) { return (await api.put<RestApiSettings>('/settings/rest-api', { enabled })).data },
  async list() { return (await api.get<{ keys: ApiKey[] }>('/api-keys')).data.keys },
  async create(name: string) { return (await api.post<{ key: ApiKey; secret: string }>('/api-keys', { name })).data },
  async revoke(id: string) { await api.delete(`/api-keys/${encodeURIComponent(id)}`) },
  async remove(id: string) { await api.delete(`/api-keys/${encodeURIComponent(id)}/record`) }
}
