import { describe, it, expect, vi, beforeEach } from 'vitest'
import { render, screen, waitFor } from '@testing-library/react'
import axios from 'axios'
import Dashboard from '../src/pages/Dashboard'

vi.mock('axios')
const mockedAxios = axios as unknown as { get: ReturnType<typeof vi.fn>; post: ReturnType<typeof vi.fn> }

describe('Dashboard Page', () => {
  beforeEach(() => {
    vi.clearAllMocks()
  })

  it('renders dashboard title', async () => {
    mockedAxios.get.mockResolvedValueOnce({
      data: {
        success: true,
        data: {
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
        },
      },
    })

    render(<Dashboard />)
    await waitFor(() => {
      expect(screen.getByText('业务驾驶舱')).toBeDefined()
    })
  })

  it('displays statistics cards', async () => {
    mockedAxios.get.mockResolvedValueOnce({
      data: {
        success: true,
        data: {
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
        },
      },
    })

    render(<Dashboard />)
    await waitFor(() => {
      expect(screen.getByText('版本替换及时率')).toBeDefined()
      expect(screen.getByText('审核退回率')).toBeDefined()
      expect(screen.getByText('适用产品覆盖率')).toBeDefined()
      expect(screen.getByText('待处理事项')).toBeDefined()
    })
  })
})
