import api from './api'
import type { ReviewOpinion, APIResponse, PaginatedResponse, PaginationQuery } from '../types'

export async function listReviewOpinions(query?: PaginationQuery): Promise<PaginatedResponse<ReviewOpinion>> {
  const { data } = await api.get('/review-opinions', { params: query })
  return data
}

export async function getReviewOpinion(id: number): Promise<APIResponse<ReviewOpinion>> {
  const { data } = await api.get(`/review-opinions/${id}`)
  return data
}

export async function createReviewOpinion(payload: Partial<ReviewOpinion>): Promise<APIResponse<ReviewOpinion>> {
  const { data } = await api.post('/review-opinions', payload)
  return data
}

export async function updateReviewOpinionStatus(id: number, status: string, anomalyType?: string): Promise<APIResponse<ReviewOpinion>> {
  const { data } = await api.put(`/review-opinions/${id}/status`, { status, anomaly_type: anomalyType })
  return data
}

export async function transitionReviewOpinionStage(id: number, stage: string): Promise<APIResponse<ReviewOpinion>> {
  const { data } = await api.put(`/review-opinions/${id}/stage`, { stage })
  return data
}
