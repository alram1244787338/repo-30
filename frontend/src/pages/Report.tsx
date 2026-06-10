import { useState, useEffect } from 'react'
import { Title, Paper, Group, Button, SimpleGrid, Text, Badge, Table } from '@mantine/core'
import { LineChart, Line, XAxis, YAxis, CartesianGrid, Tooltip, ResponsiveContainer, BarChart, Bar } from 'recharts'
import { getReport } from '../services/statistics'
import type { ReportData } from '../types'
import { exportToCSV, exportToJSON } from '../utils/formatters'

export default function Report() {
  const [report, setReport] = useState<ReportData | null>(null)
  const [loading, setLoading] = useState(true)

  useEffect(() => {
    getReport()
      .then((res) => { if (res.data) setReport(res.data) })
      .catch(() => {})
      .finally(() => setLoading(false))
  }, [])

  const handleExportCSV = () => {
    if (!report) return
    const data = report.closure_rate_data.map((item) => ({
      分类: item.category,
      总数: item.total,
      已关闭: item.closed,
      闭环率: item.closure_rate.toFixed(1) + '%',
    }))
    exportToCSV(data, 'food-label-report')
  }

  const handleExportJSON = () => {
    if (!report) return
    exportToJSON(report, 'food-label-report')
  }

  if (loading) return <Text>加载中...</Text>

  return (
    <div>
      <Group justify="space-between" mb="lg">
        <Title order={3}>报表页</Title>
        <Group>
          <Button variant="default" onClick={handleExportCSV}>导出 CSV</Button>
          <Button variant="default" onClick={handleExportJSON}>导出 JSON</Button>
        </Group>
      </Group>

      <SimpleGrid cols={2} spacing="md" mb="lg">
        <Paper p="md" withBorder>
          <Title order={5} mb="md">版本替换及时率趋势</Title>
          <ResponsiveContainer width="100%" height={300}>
            <LineChart data={report?.trend_data || []}>
              <CartesianGrid strokeDasharray="3 3" />
              <XAxis dataKey="period" tick={{ fontSize: 12 }} />
              <YAxis tick={{ fontSize: 12 }} />
              <Tooltip />
              <Line type="monotone" dataKey="value" stroke="#228be6" strokeWidth={2} name="及时率(%)" />
            </LineChart>
          </ResponsiveContainer>
        </Paper>

        <Paper p="md" withBorder>
          <Title order={5} mb="md">标签版本风险排名</Title>
          <ResponsiveContainer width="100%" height={300}>
            <BarChart data={report?.ranking_data || []} layout="vertical">
              <CartesianGrid strokeDasharray="3 3" />
              <XAxis type="number" tick={{ fontSize: 12 }} />
              <YAxis dataKey="name" type="category" tick={{ fontSize: 11 }} width={120} />
              <Tooltip />
              <Bar dataKey="score" fill="#ff6b6b" name="风险分" />
            </BarChart>
          </ResponsiveContainer>
        </Paper>
      </SimpleGrid>

      <Paper p="md" withBorder>
        <Title order={5} mb="md">异常闭环率统计</Title>
        <Table striped highlightOnHover>
          <Table.Thead>
            <Table.Tr>
              <Table.Th>异常分类</Table.Th>
              <Table.Th>总数</Table.Th>
              <Table.Th>已关闭</Table.Th>
              <Table.Th>闭环率</Table.Th>
            </Table.Tr>
          </Table.Thead>
          <Table.Tbody>
            {(report?.closure_rate_data || []).map((item, idx) => (
              <Table.Tr key={idx}>
                <Table.Td>{item.category}</Table.Td>
                <Table.Td>{item.total}</Table.Td>
                <Table.Td>{item.closed}</Table.Td>
                <Table.Td>
                  <Badge color={item.closure_rate >= 80 ? 'green' : item.closure_rate >= 50 ? 'orange' : 'red'}>
                    {item.closure_rate.toFixed(1)}%
                  </Badge>
                </Table.Td>
              </Table.Tr>
            ))}
          </Table.Tbody>
        </Table>
      </Paper>
    </div>
  )
}
