import { Drawer, Title, Text, Stack, Badge, Group, Divider } from '@mantine/core'
import { useAppStore } from '../stores/appStore'
import { statusLabel, statusColor, formatDateTime } from '../utils/formatters'

export default function DetailDrawer() {
  const { detailDrawerOpen, closeDetailDrawer, detailDrawerData } = useAppStore()

  if (!detailDrawerData) return null

  const entries = Object.entries(detailDrawerData).filter(([key]) => !['created_at', 'updated_at'].includes(key))

  const createdAt = detailDrawerData.created_at as string | undefined
  const updatedAt = detailDrawerData.updated_at as string | undefined

  return (
    <Drawer opened={detailDrawerOpen} onClose={closeDetailDrawer} title={<Title order={5}>详情</Title>} position="right" size="lg">
      <Stack gap="sm">
        {entries.map(([key, value]) => (
          <Group key={key} justify="space-between" wrap="nowrap">
            <Text size="sm" fw={500} c="dimmed">{key}</Text>
            {key === 'status' ? (
              <Badge color={statusColor(String(value))}>{statusLabel(String(value))}</Badge>
            ) : typeof value === 'object' && value !== null ? (
              <Text size="sm">{JSON.stringify(value)}</Text>
            ) : (
              <Text size="sm">{String(value !== undefined ? value : '-')}</Text>
            )}
          </Group>
        ))}
        <Divider my="xs" />
        {createdAt && (
          <Text size="xs" c="dimmed">创建时间: {formatDateTime(createdAt)}</Text>
        )}
        {updatedAt && (
          <Text size="xs" c="dimmed">更新时间: {formatDateTime(updatedAt)}</Text>
        )}
      </Stack>
    </Drawer>
  )
}
