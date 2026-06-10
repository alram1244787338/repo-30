import { create } from 'zustand'

interface AppState {
  activeNav: string
  setActiveNav: (nav: string) => void
  detailDrawerOpen: boolean
  detailDrawerData: Record<string, unknown> | null
  openDetailDrawer: (data: Record<string, unknown>) => void
  closeDetailDrawer: () => void
  riskResult: Record<string, unknown> | null
  setRiskResult: (result: Record<string, unknown> | null) => void
}

export const useAppStore = create<AppState>((set) => ({
  activeNav: '/dashboard',
  setActiveNav: (nav) => set({ activeNav: nav }),
  detailDrawerOpen: false,
  detailDrawerData: null,
  openDetailDrawer: (data) => set({ detailDrawerOpen: true, detailDrawerData: data }),
  closeDetailDrawer: () => set({ detailDrawerOpen: false, detailDrawerData: null }),
  riskResult: null,
  setRiskResult: (result) => set({ riskResult: result }),
}))
