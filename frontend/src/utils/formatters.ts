import dayjs from 'dayjs'
import { STATUS_LABELS, PRIORITY_LABELS, EXCEPTION_TYPE_LABELS, ANOMALY_TYPE_LABELS, STAGE_LABELS } from '../types'

export function formatDate(date: string | null | undefined): string {
  if (!date) return '-'
  return dayjs(date).format('YYYY-MM-DD')
}

export function formatDateTime(date: string | null | undefined): string {
  if (!date) return '-'
  return dayjs(date).format('YYYY-MM-DD HH:mm')
}

export function statusLabel(status: string): string {
  return STATUS_LABELS[status] || status
}

export function priorityLabel(priority: string): string {
  return PRIORITY_LABELS[priority] || priority
}

export function exceptionTypeLabel(type: string): string {
  return EXCEPTION_TYPE_LABELS[type] || type
}

export function anomalyTypeLabel(type: string): string {
  return ANOMALY_TYPE_LABELS[type] || type
}

export function stageLabel(stage: string): string {
  return STAGE_LABELS[stage] || stage
}

export function riskLevelColor(level: string): string {
  switch (level) {
    case 'high': return 'red'
    case 'medium': return 'orange'
    case 'low': return 'green'
    default: return 'gray'
  }
}

export function statusColor(status: string): string {
  const colors: Record<string, string> = {
    draft: 'gray',
    under_review: 'blue',
    approved: 'teal',
    rejected: 'red',
    frozen: 'cyan',
    effective: 'green',
    replaced: 'violet',
    archived: 'dark',
    open: 'red',
    assigned: 'orange',
    closed: 'green',
    pending: 'yellow',
    planned: 'blue',
    conflict: 'red',
    expired: 'dark',
    active: 'green',
    inactive: 'gray',
  }
  return colors[status] || 'gray'
}

export function formatPercent(value: number): string {
  return `${value.toFixed(1)}%`
}

export function generateCode(prefix: string): string {
  const now = dayjs()
  const random = Math.floor(Math.random() * 1000).toString().padStart(3, '0')
  return `${prefix}-${now.format('YYYYMMDD')}-${random}`
}

export function exportToCSV(data: Record<string, unknown>[], filename: string): void {
  if (data.length === 0) return
  const headers = Object.keys(data[0])
  const csvContent = [
    headers.join(','),
    ...data.map(row => headers.map(h => JSON.stringify(row[h] ?? '')).join(',')),
  ].join('\n')
  const blob = new Blob(['\uFEFF' + csvContent], { type: 'text/csv;charset=utf-8;' })
  const link = document.createElement('a')
  link.href = URL.createObjectURL(blob)
  link.download = `${filename}.csv`
  link.click()
}

export function exportToJSON(data: unknown, filename: string): void {
  const jsonContent = JSON.stringify(data, null, 2)
  const blob = new Blob([jsonContent], { type: 'application/json' })
  const link = document.createElement('a')
  link.href = URL.createObjectURL(blob)
  link.download = `${filename}.json`
  link.click()
}
