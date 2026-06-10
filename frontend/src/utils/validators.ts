export function validateRequired(value: unknown, fieldName: string): string | null {
  if (value === null || value === undefined || value === '') {
    return `${fieldName}不能为空`
  }
  return null
}

export function validateCode(code: string): string | null {
  if (!code) return '编号不能为空'
  if (!/^[A-Z]{2,4}-\d{4}-\d{3}$/.test(code) && !/^[A-Z]{2,4}-\d{4}-\d{2,3}$/.test(code)) {
    return '编号格式不正确，示例：LV-2025-001'
  }
  return null
}

export function validateLabelRevision(revision: string): string | null {
  if (!revision) return '标签版次不能为空'
  if (!/^V\d+\.\d+$/.test(revision)) {
    return '标签版次格式不正确，示例：V2.1'
  }
  return null
}

export function validateMaterialCode(code: string): string | null {
  if (!code) return '包材编码不能为空'
  if (!/^MAT-[A-Z]+-\d+$/.test(code)) {
    return '包材编码格式不正确，示例：MAT-TB-250'
  }
  return null
}

export function validateEffectiveBatch(batch: string): string | null {
  if (!batch) return '生效批次不能为空'
  if (!/^B\d{4}-\d{3}$/.test(batch)) {
    return '生效批次格式不正确，示例：B2025-001'
  }
  return null
}
