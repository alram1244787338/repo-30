import { useEffect, useState } from 'react'
import { Grid, Card, Text, Title, Group, Badge, SimpleGrid, Paper, Progress, RingProgress, Stack } from '@mantine/core'
import { IconReplace, IconArrowBack, IconPackage, IconClock } from '@tabler/icons-react'
import { getDashboardStats } from '../services/statistics'
import type { DashboardStats } from '../types'
import { formatPercent } from '../utils/formatters'
import DetailDrawer from '../components/DetailDrawer'

export default function Dashboard() {
  const [stats, setStats] = useState<DashboardStats | null>(null)
  const [loading, setLoading] = useState(true)

  useEffect(() => {
    getDashboardStats()
      .then((res) => {
        if (res.data) setStats(res.data)
      })
      .catch(() => {})
      .finally(() => setLoading(false))
  }, [])

  if (loading) return <Text>加载中...</Text>

  const statCards = [
    { title: '版本替换及时率', value: stats?.replacement_timeliness ?? 0, icon: IconReplace, color: 'blue' },
    { title: '审核退回率', value: stats?.review_return_rate ?? 0, icon: IconArrowBack, color: 'orange' },
    { title: '适用产品覆盖率', value: stats?.product_coverage ?? 0, icon: IconPackage, color: 'teal' },
    { title: '待处理事项', value: stats?.pending_items ?? 0, icon: IconClock, color: 'red', isCount: true },
  ]

  const breakdown = stats?.return_rate_breakdown

  return (
    <div>
      <Title order={3} mb="lg">业务驾驶舱</Title>
      <SimpleGrid cols={4} spacing="md" mb="xl">
        {statCards.map((card) => (
          <Card key={card.title} shadow="sm" padding="lg" withBorder>
            <Group justify="space-between" mb="md">
              <Text size="sm" c="dimmed">{card.title}</Text>
              <card.icon size={20} color={`var(--mantine-color-${card.color}-6)`} />
            </Group>
            {card.isCount ? (
              <Title order={2}>{card.value}</Title>
            ) : (
              <div>
                <Title order={2}>{formatPercent(card.value)}</Title>
                <Progress value={card.value} color={card.color} size="sm" mt="xs" />
              </div>
            )}
          </Card>
        ))}
      </SimpleGrid>

      <Grid>
        <Grid.Col span={6}>
          <Paper p="md" withBorder>
            <Title order={5} mb="md">审核退回率来源拆分</Title>
            <Stack gap="sm">
              {breakdown && [
                { label: '正常', value: breakdown.normal, color: 'green' },
                { label: '异常', value: breakdown.anomaly, color: 'red' },
                { label: '超时', value: breakdown.timeout, color: 'orange' },
                { label: '人工调整', value: breakdown.manual_adjustment, color: 'blue' },
              ].map((item) => (
                <Group key={item.label} justify="space-between">
                  <Group gap="xs">
                    <Badge color={item.color} variant="dot">{item.label}</Badge>
                  </Group>
                  <Group gap="xs">
                    <Text size="sm">{formatPercent(item.value)}</Text>
                    <Progress value={item.value} color={item.color} size="sm" style={{ width: 120 }} />
                  </Group>
                </Group>
              ))}
            </Stack>
          </Paper>
        </Grid.Col>
        <Grid.Col span={6}>
          <Paper p="md" withBorder>
            <Title order={5} mb="md">风险概览</Title>
            {(stats?.risk_overview ?? []).length === 0 ? (
              <Text c="dimmed" size="sm">暂无高风险项</Text>
            ) : (
              (stats?.risk_overview ?? []).map((item) => (
                <Group key={item.label_version_id} justify="space-between" py="xs">
                  <div>
                    <Text size="sm" fw={500}>{item.name}</Text>
                    <Text size="xs" c="dimmed">{item.code}</Text>
                  </div>
                  <Badge color={item.risk_level === 'high' ? 'red' : item.risk_level === 'medium' ? 'orange' : 'green'}>
                    {item.risk_score.toFixed(1)}
                  </Badge>
                </Group>
              ))
            )}
          </Paper>
        </Grid.Col>
      </Grid>
      <DetailDrawer />
    </div>
  )
}
