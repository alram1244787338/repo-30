import { BrowserRouter, Routes, Route, Navigate } from 'react-router-dom'
import { AppShell, NavLink, Text, Group } from '@mantine/core'
import { IconDashboard, IconFilePlus, IconClipboardCheck, IconLock, IconAlertTriangle, IconTimeline, IconSettings, IconReport } from '@tabler/icons-react'
import Dashboard from './pages/Dashboard'
import LabelVersionCreate from './pages/LabelVersionCreate'
import ReviewBoard from './pages/ReviewBoard'
import FreezeReview from './pages/FreezeReview'
import ExceptionCenter from './pages/ExceptionCenter'
import Timeline from './pages/Timeline'
import Config from './pages/Config'
import Report from './pages/Report'
import { useAppStore } from './stores/appStore'

const navItems = [
  { label: '业务驾驶舱', icon: IconDashboard, path: '/dashboard' },
  { label: '比对标签版本', icon: IconFilePlus, path: '/label-version-create' },
  { label: '审核意见看板', icon: IconClipboardCheck, path: '/review-board' },
  { label: '冻结生效复核', icon: IconLock, path: '/freeze-review' },
  { label: '异常中心', icon: IconAlertTriangle, path: '/exception-center' },
  { label: '追溯时间线', icon: IconTimeline, path: '/timeline' },
  { label: '配置页', icon: IconSettings, path: '/config' },
  { label: '报表页', icon: IconReport, path: '/report' },
]

function AppLayout() {
  const { activeNav, setActiveNav } = useAppStore()

  return (
    <AppShell navbar={{ width: 240, breakpoint: 'sm' }} padding="md">
      <AppShell.Navbar p="xs">
        <Group p="md" justify="center">
          <Text fw={700} size="lg">食品标签版本运营协同系统</Text>
        </Group>
        {navItems.map((item) => (
          <NavLink
            key={item.path}
            label={item.label}
            leftSection={<item.icon size={20} />}
            active={activeNav === item.path}
            onClick={() => {
              setActiveNav(item.path)
              window.location.hash = item.path
            }}
          />
        ))}
      </AppShell.Navbar>
      <AppShell.Main>
        <Routes>
          <Route path="/dashboard" element={<Dashboard />} />
          <Route path="/label-version-create" element={<LabelVersionCreate />} />
          <Route path="/review-board" element={<ReviewBoard />} />
          <Route path="/freeze-review" element={<FreezeReview />} />
          <Route path="/exception-center" element={<ExceptionCenter />} />
          <Route path="/timeline" element={<Timeline />} />
          <Route path="/config" element={<Config />} />
          <Route path="/report" element={<Report />} />
          <Route path="*" element={<Navigate to="/dashboard" replace />} />
        </Routes>
      </AppShell.Main>
    </AppShell>
  )
}

export default function App() {
  return (
    <BrowserRouter>
      <AppLayout />
    </BrowserRouter>
  )
}
