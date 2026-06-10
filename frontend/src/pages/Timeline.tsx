import { useState } from 'react'
import { Title, Select, Button, Group, Paper, Timeline as MantineTimeline, Text, Badge, Stack } from '@mantine/core'
import { getTimeline } from '../services/statistics'
import type { TimelineEvent } from '../types'
import { formatDateTime } from '../utils/formatters'

const ENTITY_TYPES = [
  { value: 'label_version', label: '标签版本' },
  { value: 'review_opinion', label: '审核意见' },
  { value: 'exception_event', label: '异常事件' },
]

export default function Timeline() {
  const [entityType, setEntityType] = useState('label_version')
  const [entityId, setEntityId] = useState('1')
  const [events, setEvents] = useState<TimelineEvent[]>([])
  const [loading, setLoading] = useState(false)

  const fetchTimeline = async () => {
    setLoading(true)
    try {
      const res = await getTimeline(entityType, Number(entityId))
      setEvents(res.data || [])
    } catch {
      setEvents([])
    } finally {
      setLoading(false)
    }
  }

  const actionColor = (action: string): string => {
    const colors: Record<string, string> = {
      create: 'green',
      review: 'blue',
      freeze: 'cyan',
      approve: 'teal',
      reject: 'red',
      close: 'gray',
      assign: 'orange',
      exception_handle: 'red',
      recheck: 'violet',
    }
    return colors[action] || 'gray'
  }

  return (
    <div>
      <Title order={3} mb="lg">审核意见追溯时间线</Title>

      <Paper p="md" withBorder mb="lg">
        <Group>
          <Select
            label="实体类型"
            value={entityType}
            onChange={(v) => setEntityType(v || 'label_version')}
            data={ENTITY_TYPES}
          />
          <Select
            label="实体ID"
            value={entityId}
            onChange={(v) => setEntityId(v || '1')}
            data={[1, 2, 3, 4, 5, 6, 7, 8].map((i) => ({ value: i.toString(), label: `ID: ${i}` }))}
          />
          <Button onClick={fetchTimeline} loading={loading} mt="xl">查询时间线</Button>
        </Group>
      </Paper>

      {events.length === 0 && !loading && (
        <Text c="dimmed" ta="center" mt="xl">请选择实体类型和ID后点击查询</Text>
      )}

      <MantineTimeline active={events.length - 1} bulletSize={24} lineWidth={2}>
        {events.map((event) => (
          <MantineTimeline.Item
            key={event.id}
            title={
              <Group gap="xs">
                <Badge color={actionColor(event.action)} size="sm">{event.action}</Badge>
                <Text size="sm" fw={500}>{event.description}</Text>
              </Group>
            }
          >
            <Text size="xs" c="dimmed">
              操作人: {event.operator} · {formatDateTime(event.created_at)}
            </Text>
            <Text size="xs" c="dimmed">
              实体: {event.entity_type} #{event.entity_id}
            </Text>
          </MantineTimeline.Item>
        ))}
      </MantineTimeline>
    </div>
  )
}
