import api from './api'
import type { DashboardStats, ReturnRateBreakdown, TimelineEvent, ReportData, APIResponse } from '../types'

export async function getDashboardStats(): Promise<APIResponse<DashboardStats>> {
  const { data } = await api.get('/statistics/dashboard')
  return data
}

export async function getRejectionRateBreakdown(): Promise<APIResponse<ReturnRateBreakdown>> {
  const { data } = await api.get('/statistics/rejection-rate')
  return data
}

export async function getTimeline(entityType: string, entityId: number): Promise<APIResponse<TimelineEvent[]>> {
  const { data } = await api.get(`/statistics/timeline/${entityType}/${entityId}`)
  return data
}

export async function getReport(): Promise<APIResponse<ReportData>> {
  const { data } = await api.get('/statistics/report')
  return data
}

export async function batchRecalculate(): Promise<APIResponse> {
  const { data } = await api.post('/statistics/batch-recalculate')
  return data
}

export async function calculateRisk(labelVersionId: number): Promise<APIResponse> {
  const { data } = await api.post('/risk/calculate', { label_version_id: labelVersionId })
  return data
}
