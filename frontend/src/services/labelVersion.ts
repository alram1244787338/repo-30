import api from './api'
import type { LabelVersion, APIResponse, PaginatedResponse, PaginationQuery } from '../types'

export async function listLabelVersions(query?: PaginationQuery): Promise<PaginatedResponse<LabelVersion>> {
  const { data } = await api.get('/label-versions', { params: query })
  return data
}

export async function getLabelVersion(id: number): Promise<APIResponse<LabelVersion>> {
  const { data } = await api.get(`/label-versions/${id}`)
  return data
}

export async function createLabelVersion(payload: Partial<LabelVersion>): Promise<APIResponse<LabelVersion>> {
  const { data } = await api.post('/label-versions', payload)
  return data
}

export async function updateLabelVersion(id: number, payload: Partial<LabelVersion>): Promise<APIResponse<LabelVersion>> {
  const { data } = await api.put(`/label-versions/${id}`, payload)
  return data
}

export async function transitionLabelVersionStatus(id: number, status: string, remark?: string): Promise<APIResponse<LabelVersion>> {
  const { data } = await api.put(`/label-versions/${id}/status`, { status, remark })
  return data
}

export async function deleteLabelVersion(id: number): Promise<APIResponse> {
  const { data } = await api.delete(`/label-versions/${id}`)
  return data
}
