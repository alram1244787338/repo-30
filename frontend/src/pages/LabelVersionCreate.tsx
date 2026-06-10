import { useState, useEffect } from 'react'
import { Title, Table, Group, Badge, Button, TextInput, Select, Paper, Modal, Stack } from '@mantine/core'
import { notifications } from '@mantine/notifications'
import { listLabelVersions, createLabelVersion, transitionLabelVersionStatus } from '../services/labelVersion'
import type { LabelVersion } from '../types'
import StatusBadge from '../components/StatusBadge'
import DetailDrawer from '../components/DetailDrawer'
import StepForm from '../components/StepForm'
import { useAppStore } from '../stores/appStore'
import { formatDateTime } from '../utils/formatters'

export default function LabelVersionCreate() {
  const [items, setItems] = useState<LabelVersion[]>([])
  const [total, setTotal] = useState(0)
  const [page, setPage] = useState(1)
  const [showCreate, setShowCreate] = useState(false)
  const [statusFilter, setStatusFilter] = useState('')
  const { openDetailDrawer } = useAppStore()

  const fetchData = async () => {
    try {
      const res = await listLabelVersions({ page, page_size: 20, status: statusFilter || undefined })
      setItems(res.data || [])
      setTotal(res.total)
    } catch {}
  }

  useEffect(() => { fetchData() }, [page, statusFilter])

  const handleTransition = async (id: number, status: string) => {
    try {
      await transitionLabelVersionStatus(id, status)
      notifications.show({ title: '状态变更成功', message: `已变更为${status}`, color: 'green' })
      fetchData()
    } catch (err) {
      notifications.show({ title: '状态变更失败', message: err instanceof Error ? err.message : '未知错误', color: 'red' })
    }
  }

  return (
    <div>
      <Group justify="space-between" mb="md">
        <Title order={3}>比对标签版本</Title>
        <Button onClick={() => setShowCreate(true)}>新建标签版本</Button>
      </Group>

      <Group mb="md">
        <Select
          placeholder="筛选状态"
          clearable
          value={statusFilter || null}
          onChange={(v) => setStatusFilter(v || '')}
          data={[
            { value: 'draft', label: '草稿' },
            { value: 'under_review', label: '审核中' },
            { value: 'approved', label: '已批准' },
            { value: 'frozen', label: '已冻结' },
            { value: 'effective', label: '已生效' },
            { value: 'replaced', label: '已替换' },
            { value: 'rejected', label: '已退回' },
          ]}
        />
      </Group>

      <Paper withBorder>
        <Table striped highlightOnHover>
          <Table.Thead>
            <Table.Tr>
              <Table.Th>编号</Table.Th>
              <Table.Th>名称</Table.Th>
              <Table.Th>状态</Table.Th>
              <Table.Th>负责人</Table.Th>
              <Table.Th>标签版次</Table.Th>
              <Table.Th>创建时间</Table.Th>
              <Table.Th>操作</Table.Th>
            </Table.Tr>
          </Table.Thead>
          <Table.Tbody>
            {items.map((item) => (
              <Table.Tr key={item.id}>
                <Table.Td>{item.code}</Table.Td>
                <Table.Td>{item.name}</Table.Td>
                <Table.Td><StatusBadge status={item.status} /></Table.Td>
                <Table.Td>{item.owner}</Table.Td>
                <Table.Td><Badge variant="outline">{item.label_revision}</Badge></Table.Td>
                <Table.Td>{formatDateTime(item.created_at)}</Table.Td>
                <Table.Td>
                  <Group gap="xs">
                    <Button size="xs" variant="subtle" onClick={() => openDetailDrawer(item as unknown as Record<string, unknown>)}>详情</Button>
                    {item.status === 'draft' && <Button size="xs" onClick={() => handleTransition(item.id, 'under_review')}>提交审核</Button>}
                    {item.status === 'under_review' && <Button size="xs" color="teal" onClick={() => handleTransition(item.id, 'approved')}>批准</Button>}
                    {item.status === 'approved' && <Button size="xs" color="cyan" onClick={() => handleTransition(item.id, 'frozen')}>冻结</Button>}
                    {item.status === 'frozen' && <Button size="xs" color="green" onClick={() => handleTransition(item.id, 'effective')}>生效</Button>}
                  </Group>
                </Table.Td>
              </Table.Tr>
            ))}
          </Table.Tbody>
        </Table>
      </Paper>

      <Group justify="space-between" mt="md">
        <Text size="sm" c="dimmed">共 {total} 条</Text>
        <Group>
          <Button size="xs" variant="default" disabled={page <= 1} onClick={() => setPage(p => p - 1)}>上一页</Button>
          <Button size="xs" variant="default" disabled={items.length < 20} onClick={() => setPage(p => p + 1)}>下一页</Button>
        </Group>
      </Group>

      <Modal opened={showCreate} onClose={() => setShowCreate(false)} title="创建标签版本" size="lg">
        <StepForm onComplete={() => { setShowCreate(false); fetchData() }} />
      </Modal>

      <DetailDrawer />
    </div>
  )
}

function Text({ size, c, children }: { size?: string; c?: string; children: React.ReactNode }) {
  return <span style={{ fontSize: size, color: c === 'dimmed' ? '#868e96' : undefined }}>{children}</span>
}
