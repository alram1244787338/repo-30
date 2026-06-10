import { useState } from 'react'
import { Stepper, Button, Group, TextInput, Textarea, Select, Paper, Title } from '@mantine/core'
import { notifications } from '@mantine/notifications'
import { createLabelVersion } from '../services/labelVersion'
import { generateCode } from '../utils/formatters'

interface StepFormProps {
  onComplete?: () => void
}

export default function StepForm({ onComplete }: StepFormProps) {
  const [active, setActive] = useState(0)
  const [loading, setLoading] = useState(false)
  const [form, setForm] = useState({
    code: generateCode('LV'),
    name: '',
    owner: '',
    label_revision: 'V1.0',
    remark: '',
    declaration: '',
    declaration_owner: '',
    nutrition_name: '',
    nutrition_owner: '',
    nutrition_data: '',
  })

  const nextStep = () => setActive((current) => (current < 2 ? current + 1 : current))
  const prevStep = () => setActive((current) => (current > 0 ? current - 1 : current))

  const updateForm = (field: string, value: string) => {
    setForm((prev) => ({ ...prev, [field]: value }))
  }

  const handleSubmit = async () => {
    setLoading(true)
    try {
      await createLabelVersion({
        code: form.code,
        name: form.name,
        owner: form.owner,
        label_revision: form.label_revision,
        remark: form.remark,
      })
      notifications.show({ title: '创建成功', message: `标签版本 ${form.code} 已创建`, color: 'green' })
      onComplete?.()
    } catch (err) {
      notifications.show({ title: '创建失败', message: err instanceof Error ? err.message : '未知错误', color: 'red' })
    } finally {
      setLoading(false)
    }
  }

  return (
    <Paper p="lg" withBorder>
      <Title order={4} mb="md">分步创建标签版本</Title>
      <Stepper active={active} onStepClick={setActive}>
        <Stepper.Step label="标签版本" description="基本信息">
          <Stack gap="md">
            <TextInput label="编号" value={form.code} onChange={(e) => updateForm('code', e.currentTarget.value)} required />
            <TextInput label="名称" value={form.name} onChange={(e) => updateForm('name', e.currentTarget.value)} placeholder="例：纯牛奶标签V2.1" required />
            <TextInput label="负责人" value={form.owner} onChange={(e) => updateForm('owner', e.currentTarget.value)} placeholder="例：张法规" required />
            <TextInput label="标签版次" value={form.label_revision} onChange={(e) => updateForm('label_revision', e.currentTarget.value)} placeholder="例：V2.1" required />
            <Textarea label="备注" value={form.remark} onChange={(e) => updateForm('remark', e.currentTarget.value)} />
          </Stack>
        </Stepper.Step>

        <Stepper.Step label="配料声明" description="声明信息">
          <Stack gap="md">
            <TextInput label="配料声明" value={form.declaration} onChange={(e) => updateForm('declaration', e.currentTarget.value)} placeholder="例：生牛乳、白砂糖、乳酸菌" required />
            <TextInput label="声明负责人" value={form.declaration_owner} onChange={(e) => updateForm('declaration_owner', e.currentTarget.value)} />
          </Stack>
        </Stepper.Step>

        <Stepper.Step label="营养成分表" description="营养数据">
          <Stack gap="md">
            <TextInput label="营养成分表名称" value={form.nutrition_name} onChange={(e) => updateForm('nutrition_name', e.currentTarget.value)} placeholder="例：纯牛奶营养成分表" />
            <TextInput label="营养数据负责人" value={form.nutrition_owner} onChange={(e) => updateForm('nutrition_owner', e.currentTarget.value)} />
            <Textarea label="营养成分数据（JSON格式）" value={form.nutrition_data} onChange={(e) => updateForm('nutrition_data', e.currentTarget.value)} placeholder='{"energy":"261kJ","protein":"3.3g"}' autosize minRows={3} />
          </Stack>
        </Stepper.Step>
      </Stepper>

      <Group justify="flex-end" mt="xl">
        {active > 0 && <Button variant="default" onClick={prevStep}>上一步</Button>}
        {active < 2 && <Button onClick={nextStep}>下一步</Button>}
        {active === 2 && <Button onClick={handleSubmit} loading={loading}>提交创建</Button>}
      </Group>
    </Paper>
  )
}

function Stack({ gap, children }: { gap: string; children: React.ReactNode }) {
  return <div style={{ display: 'flex', flexDirection: 'column', gap }}>{children}</div>
}
