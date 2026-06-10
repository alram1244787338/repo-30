import { Radar, RadarChart, PolarGrid, PolarAngleAxis, PolarRadiusAxis, ResponsiveContainer, Tooltip } from 'recharts'
import type { RiskCalculateResult } from '../types'
import { Paper, Title, Text } from '@mantine/core'

interface RiskRadarProps {
  riskResult: RiskCalculateResult | null
  height?: number
}

export default function RiskRadar({ riskResult, height = 350 }: RiskRadarProps) {
  if (!riskResult) {
    return (
      <Paper p="md" withBorder>
        <Title order={5}>风险雷达</Title>
        <Text c="dimmed" size="sm" mt="sm">请选择标签版本并计算风险分</Text>
      </Paper>
    )
  }

  const chartData = riskResult.explanations.map((exp) => ({
    factor: exp.factor,
    score: Math.round(exp.weighted * 10) / 10,
    fullMark: 100,
  }))

  return (
    <Paper p="md" withBorder>
      <Title order={5} mb="sm">
        风险雷达 — 总分 {riskResult.risk_score.toFixed(1)}（{riskResult.risk_level === 'high' ? '高风险' : riskResult.risk_level === 'medium' ? '中风险' : '低风险'}）
      </Title>
      <ResponsiveContainer width="100%" height={height}>
        <RadarChart data={chartData}>
          <PolarGrid />
          <PolarAngleAxis dataKey="factor" tick={{ fontSize: 12 }} />
          <PolarRadiusAxis angle={30} domain={[0, 100]} />
          <Tooltip />
          <Radar name="风险分" dataKey="score" stroke="#ff6b6b" fill="#ff6b6b" fillOpacity={0.3} />
        </RadarChart>
      </ResponsiveContainer>
    </Paper>
  )
}
