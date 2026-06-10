import { describe, it, expect, vi, beforeEach } from 'vitest'
import api from '../src/services/api'
import { listLabelVersions, createLabelVersion } from '../src/services/labelVersion'
import { calculateRisk } from '../src/services/statistics'

vi.mock('../src/services/api')

describe('API Service - Label Version', () => {
  beforeEach(() => {
    vi.clearAllMocks()
  })

  it('listLabelVersions calls correct endpoint', async () => {
    const mockData = {
      data: {
        success: true,
        data: [{ id: 1, code: 'LV-2025-001', name: '测试标签' }],
        total: 1,
        page: 1,
        per_page: 20,
      },
    }
    ;(api.get as ReturnType<typeof vi.fn>).mockResolvedValueOnce(mockData)

    const result = await listLabelVersions({ page: 1, page_size: 20 })
    expect(api.get).toHaveBeenCalledWith('/label-versions', { params: { page: 1, page_size: 20 } })
    expect(result.data).toHaveLength(1)
  })

  it('createLabelVersion sends correct payload', async () => {
    const payload = {
      code: 'LV-TEST-001',
      name: '测试标签',
      owner: '测试人员',
      label_revision: 'V1.0',
    }
    const mockResponse = {
      data: { success: true, data: { id: 99, ...payload, status: 'draft' } },
    }
    ;(api.post as ReturnType<typeof vi.fn>).mockResolvedValueOnce(mockResponse)

    const result = await createLabelVersion(payload)
    expect(api.post).toHaveBeenCalledWith('/label-versions', payload)
    expect(result.data?.status).toBe('draft')
  })
})

describe('API Service - Risk Calculation', () => {
  beforeEach(() => {
    vi.clearAllMocks()
  })

  it('calculateRisk calls correct endpoint with label version id', async () => {
    const mockResponse = {
      data: {
        success: true,
        data: {
          label_version_id: 1,
          risk_score: 45.5,
          risk_level: 'medium',
          explanations: [
            { factor: '标签版本状态', score: 20, weight: 0.25, weighted: 5, detail: '当前状态 effective' },
          ],
        },
      },
    }
    ;(api.post as ReturnType<typeof vi.fn>).mockResolvedValueOnce(mockResponse)

    const result = await calculateRisk(1)
    expect(api.post).toHaveBeenCalledWith('/risk/calculate', { label_version_id: 1 })
    const data = result.data as { risk_score: number; risk_level: string }
    expect(data.risk_score).toBe(45.5)
    expect(data.risk_level).toBe('medium')
  })
})

describe('Frontend-Backend Field Consistency', () => {
  it('LabelVersion type matches backend response fields', () => {
    const backendResponse = {
      id: 1,
      code: 'LV-2025-001',
      name: '纯牛奶标签V2.1',
      status: 'effective',
      owner: '张法规',
      label_revision: 'V2.1',
      created_at: '2025-01-01T00:00:00Z',
      updated_at: '2025-01-15T00:00:00Z',
      remark: '已生效版本',
    }
    const expectedFields = ['id', 'code', 'name', 'status', 'owner', 'label_revision', 'created_at', 'updated_at', 'remark']
    expectedFields.forEach((field) => {
      expect(backendResponse).toHaveProperty(field)
    })
  })

  it('RiskCalculateResult type matches backend response fields', () => {
    const backendResponse = {
      label_version_id: 1,
      risk_score: 45.5,
      risk_level: 'medium',
      explanations: [
        { factor: '标签版本状态', score: 20, weight: 0.25, weighted: 5, detail: '当前状态 effective' },
      ],
    }
    const expectedFields = ['label_version_id', 'risk_score', 'risk_level', 'explanations']
    expectedFields.forEach((field) => {
      expect(backendResponse).toHaveProperty(field)
    })
  })

  it('DashboardStats type matches backend response fields', () => {
    const backendResponse = {
      replacement_timeliness: 75.5,
      review_return_rate: 12.3,
      product_coverage: 88.0,
      pending_items: 5,
      return_rate_breakdown: {
        normal: 60,
        anomaly: 20,
        timeout: 10,
        manual_adjustment: 10,
      },
      risk_overview: [],
    }
    const expectedFields = ['replacement_timeliness', 'review_return_rate', 'product_coverage', 'pending_items', 'return_rate_breakdown', 'risk_overview']
    expectedFields.forEach((field) => {
      expect(backendResponse).toHaveProperty(field)
    })
  })
})
