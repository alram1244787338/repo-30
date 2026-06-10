import { useState, useEffect } from 'react'
import { Title, Select, Button, Group, Paper, Text, Badge, Stack, Divider } from '@mantine/core'
import { notifications } from '@mantine/notifications'
import { listLabelVersions } from '../services/labelVersion'
import { calculateRisk } from '../services/statistics'
import type { LabelVersion, RiskCalculateResult } from '../types'
import RiskRadar from '../components/RiskRadar'
import ScoreMatrix from '../components/ScoreMatrix'

export default function FreezeReview() {
  const [labelVersions, setLabelVersions] = useState<LabelVersion[]>([])
  const [selectedId, setSelectedId] = useState<number | null>(null)
  const [riskResult, setRiskResult] = useState<RiskCalculateResult | null>(null)
  const [loading, setLoading] = useState(false)

  useEffect(() => {
    listLabelVersions({ page_size: 50 }).then((res) => {
      setLabelVersions(res.data || [])
    }).catch(() => {})
  }, [])

  const handleCalculate = async () => {
    if (!selectedId) return
    setLoading(true)
    try {
      const res = await calculateRisk(selectedId)
      if (res.data) {
        setRiskResult(res.data as RiskCalculateResult)
        notifications.show({ title: '风险计算完成', message: '风险评分和解释已生成', color: 'green' })
      }
    } catch (err) {
      notifications.show({ title: '计算失败', message: err instanceof Error ? err.message : '未知错误', color: 'red' })
    } finally {
      setLoading(false)
    }
  }

  return (
    <div>
      <Title order={3} mb="lg">冻结生效版本复核</Title>

      <Paper p="md" withBorder mb="lg">
        <Group>
          <Select
            label="选择标签版本"
            placeholder="请选择"
            value={selectedId?.toString() || null}
            onChange={(v) => setSelectedId(v ? Number(v) : null)}
            data={labelVersions.map((lv) => ({
              value: lv.id.toString(),
              label: `${lv.code} - ${lv.name} (${lv.label_revision})`,
            }))}
            searchable
            style={{ flex: 1 }}
          />
          <Button onClick={handleCalculate} loading={loading} mt="xl">计算风险分</Button>
        </Group>
      </Paper>

      {riskResult && (
        <Group align="flex-start" gap="md">
          <div style={{ flex: 1 }}>
            <RiskRadar riskResult={riskResult} />
          </div>
          <div style={{ flex: 1 }}>
            <ScoreMatrix riskResult={riskResult} />
          </div>
        </Group>
      )}

      {riskResult && (
        <Paper p="md" withBorder mt="md">
          <Title order={5} mb="sm">规则解释</Title>
          <Stack gap="xs">
            {riskResult.explanations.map((exp, idx) => (
              <div key={idx}>
                <Group gap="xs">
                  <Badge variant="dot" color={exp.weighted > 20 ? 'red' : exp.weighted > 10 ? 'orange' : 'green'}>
                    {exp.factor}
                  </Badge>
                  <Text size="sm">原始分: {exp.score.toFixed(1)} × 权重: {(exp.weight * 100).toFixed(0)}% = 加权分: {exp.weighted.toFixed(1)}</Text>
                </Group>
                <Text size="xs" c="dimmed" ml={30}>{exp.detail}</Text>
              </div>
            ))}
            <Divider my="xs" />
            <Text size="sm" fw={500}>
              业务规则：版本替换及时率根据标签版本状态、配料声明完整性、比对标签版本准时情况和异常次数加权计算。
            </Text>
          </Stack>
        </Paper>
      )}
    </div>
  )
}
