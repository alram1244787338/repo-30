import { useState, useEffect } from 'react'
import { Title, Card, Group, Badge, Text, Select, Button, Paper, SimpleGrid, ActionIcon, Tooltip } from '@mantine/core'
import { IconGripVertical, IconArrowRight } from '@tabler/icons-react'
import { notifications } from '@mantine/notifications'
import { listReviewOpinions, transitionReviewOpinionStage, updateReviewOpinionStatus } from '../services/reviewOpinion'
import type { ReviewOpinion } from '../types'
import StatusBadge from '../components/StatusBadge'
import DetailDrawer from '../components/DetailDrawer'
import { useAppStore } from '../stores/appStore'
import { anomalyTypeLabel, stageLabel, formatDateTime } from '../utils/formatters'

const STAGES = ['collection', 'initial_review', 'final_review', 'completed']

export default function ReviewBoard() {
  const [opinions, setOpinions] = useState<ReviewOpinion[]>([])
  const [filterStage, setFilterStage] = useState('')
  const { openDetailDrawer } = useAppStore()

  const fetchData = async () => {
    try {
      const res = await listReviewOpinions({ page_size: 50, status: filterStage || undefined })
      setOpinions(res.data || [])
    } catch {}
  }

  useEffect(() => { fetchData() }, [filterStage])

  const handleStageTransition = async (id: number, stage: string) => {
    try {
      await transitionReviewOpinionStage(id, stage)
      notifications.show({ title: '阶段流转成功', message: `已流转至${stageLabel(stage)}`, color: 'green' })
      fetchData()
    } catch (err) {
      notifications.show({ title: '流转失败', message: err instanceof Error ? err.message : '未知错误', color: 'red' })
    }
  }

  const handleClose = async (id: number) => {
    try {
      await updateReviewOpinionStatus(id, 'closed')
      notifications.show({ title: '关闭成功', message: '审核意见已关闭', color: 'green' })
      fetchData()
    } catch (err) {
      notifications.show({ title: '关闭失败', message: err instanceof Error ? err.message : '未知错误', color: 'red' })
    }
  }

  const groupedByStage = STAGES.reduce((acc, stage) => {
    acc[stage] = opinions.filter((o) => o.stage === stage)
    return acc
  }, {} as Record<string, ReviewOpinion[]>)

  return (
    <div>
      <Group justify="space-between" mb="md">
        <Title order={3}>审核意见协作看板</Title>
        <Select
          placeholder="筛选阶段"
          clearable
          value={filterStage || null}
          onChange={(v) => setFilterStage(v || '')}
          data={STAGES.map((s) => ({ value: s, label: stageLabel(s) }))}
        />
      </Group>

      <SimpleGrid cols={4} spacing="md">
        {STAGES.map((stage) => (
          <Paper key={stage} p="sm" withBorder bg="gray.0">
            <Text fw={600} size="sm" mb="sm" ta="center">{stageLabel(stage)} ({groupedByStage[stage]?.length || 0})</Text>
            <div style={{ display: 'flex', flexDirection: 'column', gap: 8 }}>
              {(groupedByStage[stage] || []).map((op) => (
                <Card key={op.id} shadow="xs" padding="sm" withBorder>
                  <Group justify="space-between" mb={4}>
                    <Text size="xs" fw={500}>{op.code}</Text>
                    <Badge size="xs" color={op.anomaly_type === 'normal' ? 'green' : op.anomaly_type === 'ingredient_inconsistent' ? 'red' : 'orange'}>
                      {anomalyTypeLabel(op.anomaly_type)}
                    </Badge>
                  </Group>
                  <Text size="xs" lineClamp={2}>{op.name}</Text>
                  <Text size="xs" c="dimmed" mt={4}>{op.owner} · {formatDateTime(op.created_at)}</Text>
                  <Group mt="xs" gap="xs">
                    <Button size="compact-xs" variant="subtle" onClick={() => openDetailDrawer(op as unknown as Record<string, unknown>)}>详情</Button>
                    {stage !== 'completed' && (
                      <Tooltip label={`流转至${stageLabel(STAGES[STAGES.indexOf(stage) + 1])}`}>
                        <ActionIcon size="xs" variant="subtle" onClick={() => {
                          const nextIdx = STAGES.indexOf(stage) + 1
                          if (nextIdx < STAGES.length) handleStageTransition(op.id, STAGES[nextIdx])
                        }}>
                          <IconArrowRight size={14} />
                        </ActionIcon>
                      </Tooltip>
                    )}
                    {stage === 'final_review' && op.anomaly_type === 'normal' && (
                      <Button size="compact-xs" color="green" onClick={() => handleClose(op.id)}>关闭</Button>
                    )}
                  </Group>
                </Card>
              ))}
            </div>
          </Paper>
        ))}
      </SimpleGrid>
      <DetailDrawer />
    </div>
  )
}
