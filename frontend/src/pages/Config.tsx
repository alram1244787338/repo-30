import { useState, useEffect } from 'react'
import { Title, Paper, Table, Group, Button, Textarea, TextInput, Stack, Badge, JsonInput, NumberInput } from '@mantine/core'
import { notifications } from '@mantine/notifications'
import { getConfigs, updateConfig, seedData } from '../services/config'
import type { ConfigSetting } from '../types'

export default function Config() {
  const [configs, setConfigs] = useState<ConfigSetting[]>([])
  const [newKey, setNewKey] = useState('')
  const [newValue, setNewValue] = useState('')
  const [newCategory, setNewCategory] = useState('general')
  const [newDesc, setNewDesc] = useState('')

  const fetchData = async () => {
    try {
      const res = await getConfigs()
      setConfigs(res.data || [])
    } catch {}
  }

  useEffect(() => { fetchData() }, [])

  const handleUpdate = async (cfg: ConfigSetting) => {
    try {
      await updateConfig({ key: cfg.key, value: cfg.value, category: cfg.category, description: cfg.description })
      notifications.show({ title: '配置已更新', message: '配置项已成功更新', color: 'green' })
      fetchData()
    } catch (err) {
      notifications.show({ title: '更新失败', message: err instanceof Error ? err.message : '未知错误', color: 'red' })
    }
  }

  const handleCreate = async () => {
    if (!newKey || !newValue) return
    try {
      let parsedValue: Record<string, unknown>
      try {
        parsedValue = JSON.parse(newValue)
      } catch {
        parsedValue = { value: newValue }
      }
      await updateConfig({ key: newKey, value: parsedValue, category: newCategory, description: newDesc })
      notifications.show({ title: '配置已创建', message: '新配置项已成功创建', color: 'green' })
      setNewKey('')
      setNewValue('')
      setNewDesc('')
      fetchData()
    } catch (err) {
      notifications.show({ title: '创建失败', message: err instanceof Error ? err.message : '未知错误', color: 'red' })
    }
  }

  const handleSeed = async () => {
    try {
      await seedData()
      notifications.show({ title: 'Seed 数据已加载', message: '数据库已重置为初始状态', color: 'green' })
      fetchData()
    } catch (err) {
      notifications.show({ title: 'Seed 失败', message: err instanceof Error ? err.message : '未知错误', color: 'red' })
    }
  }

  const categoryColor = (cat: string): string => {
    const colors: Record<string, string> = {
      threshold: 'red',
      scoring: 'blue',
      state_machine: 'violet',
      statistics: 'teal',
      general: 'gray',
    }
    return colors[cat] || 'gray'
  }

  return (
    <div>
      <Group justify="space-between" mb="lg">
        <Title order={3}>配置页</Title>
        <Button onClick={handleSeed}>重置 Seed 数据</Button>
      </Group>

      <Paper p="md" withBorder mb="lg">
        <Title order={5} mb="md">新增配置项</Title>
        <Stack gap="sm">
          <TextInput label="配置键" value={newKey} onChange={(e) => setNewKey(e.currentTarget.value)} placeholder="例：misuse_threshold_days" />
          <Textarea label="配置值（JSON）" value={newValue} onChange={(e) => setNewValue(e.currentTarget.value)} placeholder='例：{"days": 7}' autosize minRows={2} />
          <TextInput label="分类" value={newCategory} onChange={(e) => setNewCategory(e.currentTarget.value)} placeholder="例：threshold" />
          <TextInput label="描述" value={newDesc} onChange={(e) => setNewDesc(e.currentTarget.value)} placeholder="配置说明" />
          <Button onClick={handleCreate}>创建配置</Button>
        </Stack>
      </Paper>

      <Paper withBorder>
        <Table striped highlightOnHover>
          <Table.Thead>
            <Table.Tr>
              <Table.Th>键</Table.Th>
              <Table.Th>值</Table.Th>
              <Table.Th>分类</Table.Th>
              <Table.Th>描述</Table.Th>
              <Table.Th>操作</Table.Th>
            </Table.Tr>
          </Table.Thead>
          <Table.Tbody>
            {configs.map((cfg) => (
              <Table.Tr key={cfg.id}>
                <Table.Td><Text size="sm" fw={500}>{cfg.key}</Text></Table.Td>
                <Table.Td><Text size="xs" style={{ fontFamily: 'monospace' }}>{JSON.stringify(cfg.value)}</Text></Table.Td>
                <Table.Td><Badge size="sm" color={categoryColor(cfg.category)}>{cfg.category}</Badge></Table.Td>
                <Table.Td><Text size="xs" c="dimmed">{cfg.description}</Text></Table.Td>
                <Table.Td>
                  <Button size="xs" variant="subtle" onClick={() => handleUpdate(cfg)}>更新</Button>
                </Table.Td>
              </Table.Tr>
            ))}
          </Table.Tbody>
        </Table>
      </Paper>
    </div>
  )
}

function Text({ size, fw, c, style, children }: { size?: string; fw?: number; c?: string; style?: React.CSSProperties; children: React.ReactNode }) {
  return <span style={{ fontSize: size, fontWeight: fw, color: c === 'dimmed' ? '#868e96' : undefined, ...style }}>{children}</span>
}
