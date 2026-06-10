import api from './api'
import type { ExceptionEvent, APIResponse, PaginatedResponse, PaginationQuery } from '../types'

export async function listExceptionEvents(query?: PaginationQuery): Promise<PaginatedResponse<ExceptionEvent>> {
  const { data } = await api.get('/exception-events', { params: query })
  return data
}

export async function getExceptionEvent(id: number): Promise<APIResponse<ExceptionEvent>> {
  const { data } = await api.get(`/exception-events/${id}`)
  return data
}

export async function createExceptionEvent(payload: Partial<ExceptionEvent>): Promise<APIResponse<ExceptionEvent>> {
  const { data } = await api.post('/exception-events', payload)
  return data
}

export async function assignExceptionEvent(id: number, assignee: string): Promise<APIResponse<ExceptionEvent>> {
  const { data } = await api.put(`/exception-events/${id}/assign`, { assignee })
  return data
}

export async function closeExceptionEvent(id: number, remark?: string, assignee?: string): Promise<APIResponse<ExceptionEvent>> {
  const { data } = await api.put(`/exception-events/${id}/close`, { remark, assignee })
  return data
}

export async function addExceptionEventRemark(id: number, remark: string): Promise<APIResponse<ExceptionEvent>> {
  const { data } = await api.put(`/exception-events/${id}/remark`, { remark })
  return data
}
