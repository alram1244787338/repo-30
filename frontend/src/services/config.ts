import api from './api'
import type { ConfigSetting, APIResponse } from '../types'

export async function getConfigs(): Promise<APIResponse<ConfigSetting[]>> {
  const { data } = await api.get('/configs')
  return data
}

export async function updateConfig(payload: Partial<ConfigSetting>): Promise<APIResponse<ConfigSetting>> {
  const { data } = await api.post('/configs', payload)
  return data
}

export async function seedData(): Promise<APIResponse> {
  const { data } = await api.post('/seed')
  return data
}
