import { Table, Badge, Paper, Title, Group, Text } from '@mantine/core'
import type { RiskCalculateResult } from '../types'
import { riskLevelColor } from '../utils/formatters'

interface ScoreMatrixProps {
  riskResult: RiskCalculateResult | null
}

export default function ScoreMatrix({ riskResult }: ScoreMatrixProps) {
  if (!riskResult) {
    return (
      <Paper p="md" withBorder>
        <Title order={5}>评分矩阵</Title>
        <Text c="dimmed" size="sm" mt="sm">暂无评分数据</Text>
      </Paper>
    )
  }

  const rows = riskResult.explanations.map((exp, idx) => (
    <Table.Tr key={idx}>
      <Table.Td>{exp.factor}</Table.Td>
      <Table.Td>{exp.score.toFixed(1)}</Table.Td>
      <Table.Td>{(exp.weight * 100).toFixed(0)}%</Table.Td>
      <Table.Td>{exp.weighted.toFixed(1)}</Table.Td>
      <Table.Td><Text size="sm" c="dimmed">{exp.detail}</Text></Table.Td>
    </Table.Tr>
  ))

  return (
    <Paper p="md" withBorder>
      <Group justify="space-between" mb="sm">
        <Title order={5}>评分矩阵</Title>
        <Badge color={riskLevelColor(riskResult.risk_level)} size="lg">
          总分: {riskResult.risk_score.toFixed(1)} — {riskResult.risk_level === 'high' ? '高风险' : riskResult.risk_level === 'medium' ? '中风险' : '低风险'}
        </Badge>
      </Group>
      <Table striped highlightOnHover>
        <Table.Thead>
          <Table.Tr>
            <Table.Th>评估因子</Table.Th>
            <Table.Th>原始分</Table.Th>
            <Table.Th>权重</Table.Th>
            <Table.Th>加权分</Table.Th>
            <Table.Th>说明</Table.Th>
          </Table.Tr>
        </Table.Thead>
        <Table.Tbody>{rows}</Table.Tbody>
      </Table>
    </Paper>
  )
}
