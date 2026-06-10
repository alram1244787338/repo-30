import { useState, useEffect } from 'react'
import { Title, Table, Group, Badge, Button, TextInput, Select, Paper, Modal, Textarea, Stack } from '@mantine/core'
import { notifications } from '@mantine/notifications'
import { listExceptionEvents, assignExceptionEvent, closeExceptionEvent, addExceptionEventRemark } from '../services/exceptionEvent'
import type { ExceptionEvent } from '../types'
import StatusBadge from '../components/StatusBadge'
import DetailDrawer from '../components/DetailDrawer'
import { useAppStore } from '../stores/appStore'
import { exceptionTypeLabel, priorityLabel, formatDateTime } from '../utils/formatters'
import { PRIORITY_LABELS, EXCEPTION_TYPE_LABELS } from '../types'

export default function ExceptionCenter() {
  const [items, setItems] = useState<ExceptionEvent[]>([])
  const [total, setTotal] = useState(0)
  const [statusFilter, setStatusFilter] = useState('')
  const [assignModal, setAssignModal] = useState<{ open: boolean; id: number | null }>({ open: false, id: null })
  const [closeModal, setCloseModal] = useState<{ open: boolean; id: number | null }>({ open: false, id: null })
  const [remarkModal, setRemarkModal] = useState<{ open: boolean; id: number | null }>({ open: false, id: null })
  const [assignee, setAssignee] = useState('')
  const [closeRemark, setCloseRemark] = useState('')
  const [remark, setRemark] = useState('')
  const { openDetailDrawer } = useAppStore()

  const fetchData = async () => {
    try {
      const res = await listExceptionEvents({ page_size: 50, status: statusFilter || undefined })
      setItems(res.data || [])
      setTotal(res.total)
    } catch {}
  }

  useEffect(() => { fetchData() }, [statusFilter])

  const handleAssign = async () => {
    if (!assignModal.id || !assignee) return
    try {
      await assignExceptionEvent(assignModal.id, assignee)
      notifications.show({ title: '分派成功', message: `已分派给 ${assignee}`, color: 'green' })
      setAssignModal({ open: false, id: null })
      setAssignee('')
      fetchData()
    } catch (err) {
      notifications.show({ title: '分派失败', message: err instanceof Error ? err.message : '未知错误', color: 'red' })
    }
  }

  const handleClose = async () => {
    if (!closeModal.id) return
    try {
      await closeExceptionEvent(closeModal.id, closeRemark)
      notifications.show({ title: '关闭成功', message: '异常事件已关闭', color: 'green' })
      setCloseModal({ open: false, id: null })
      setCloseRemark('')
      fetchData()
    } catch (err) {
      notifications.show({ title: '关闭失败', message: err instanceof Error ? err.message : '未知错误', color: 'red' })
    }
  }

  const handleAddRemark = async () => {
    if (!remarkModal.id || !remark) return
    try {
      await addExceptionEventRemark(remarkModal.id, remark)
      notifications.show({ title: '备注已添加', message: '备注已成功添加到异常事件', color: 'green' })
      setRemarkModal({ open: false, id: null })
      setRemark('')
      fetchData()
    } catch (err) {
      notifications.show({ title: '添加备注失败', message: err instanceof Error ? err.message : '未知错误', color: 'red' })
    }
  }

  const priorityColor = (p: string) => p === 'high' ? 'red' : p === 'medium' ? 'orange' : 'green'

  return (
    <div>
      <Group justify="space-between" mb="md">
        <Title order={3}>旧版误用与配料声明不一致异常中心</Title>
        <Select
          placeholder="筛选状态"
          clearable
          value={statusFilter || null}
          onChange={(v) => setStatusFilter(v || '')}
          data={[
            { value: 'open', label: '待处理' },
            { value: 'assigned', label: '已分派' },
            { value: 'closed', label: '已关闭' },
          ]}
        />
      </Group>

      <Paper withBorder>
        <Table striped highlightOnHover>
          <Table.Thead>
            <Table.Tr>
              <Table.Th>编号</Table.Th>
              <Table.Th>名称</Table.Th>
              <Table.Th>异常类型</Table.Th>
              <Table.Th>优先级</Table.Th>
              <Table.Th>状态</Table.Th>
              <Table.Th>负责人</Table.Th>
              <Table.Th>包材编码</Table.Th>
              <Table.Th>操作</Table.Th>
            </Table.Tr>
          </Table.Thead>
          <Table.Tbody>
            {items.map((item) => (
              <Table.Tr key={item.id}>
                <Table.Td>{item.code}</Table.Td>
                <Table.Td>{item.name}</Table.Td>
                <Table.Td><Badge size="sm" variant="light">{exceptionTypeLabel(item.exception_type)}</Badge></Table.Td>
                <Table.Td><Badge color={priorityColor(item.priority)} size="sm">{priorityLabel(item.priority)}</Badge></Table.Td>
                <Table.Td><StatusBadge status={item.status} /></Table.Td>
                <Table.Td>{item.owner}</Table.Td>
                <Table.Td><Badge variant="outline" size="sm">{item.material_code}</Badge></Table.Td>
                <Table.Td>
                  <Group gap="xs">
                    <Button size="xs" variant="subtle" onClick={() => openDetailDrawer(item as unknown as Record<string, unknown>)}>详情</Button>
                    {item.status === 'open' && <Button size="xs" color="orange" onClick={() => setAssignModal({ open: true, id: item.id })}>分派</Button>}
                    {(item.status === 'open' || item.status === 'assigned') && <Button size="xs" color="green" onClick={() => setCloseModal({ open: true, id: item.id })}>关闭</Button>}
                    <Button size="xs" variant="subtle" onClick={() => setRemarkModal({ open: true, id: item.id })}>备注</Button>
                  </Group>
                </Table.Td>
              </Table.Tr>
            ))}
          </Table.Tbody>
        </Table>
      </Paper>

      <Modal opened={assignModal.open} onClose={() => setAssignModal({ open: false, id: null })} title="分派异常">
        <Stack>
          <TextInput label="分派给" value={assignee} onChange={(e) => setAssignee(e.currentTarget.value)} placeholder="例：李品控" />
          <Button onClick={handleAssign}>确认分派</Button>
        </Stack>
      </Modal>

      <Modal opened={closeModal.open} onClose={() => setCloseModal({ open: false, id: null })} title="关闭异常">
        <Stack>
          <Textarea label="关闭备注" value={closeRemark} onChange={(e) => setCloseRemark(e.currentTarget.value)} placeholder="请填写关闭原因和复盘说明" />
          <Button onClick={handleClose} color="green">确认关闭</Button>
        </Stack>
      </Modal>

      <Modal opened={remarkModal.open} onClose={() => setRemarkModal({ open: false, id: null })} title="添加备注">
        <Stack>
          <Textarea label="备注内容" value={remark} onChange={(e) => setRemark(e.currentTarget.value)} placeholder="请填写备注" />
          <Button onClick={handleAddRemark}>添加备注</Button>
        </Stack>
      </Modal>

      <DetailDrawer />
    </div>
  )
}
