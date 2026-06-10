import { Badge } from '@mantine/core'
import { statusColor, statusLabel } from '../utils/formatters'

interface StatusBadgeProps {
  status: string
  size?: 'xs' | 'sm' | 'md' | 'lg' | 'xl'
}

export default function StatusBadge({ status, size = 'sm' }: StatusBadgeProps) {
  return (
    <Badge color={statusColor(status)} size={size} variant="filled">
      {statusLabel(status)}
    </Badge>
  )
}
