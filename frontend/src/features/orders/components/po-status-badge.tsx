import { Badge } from '@/components/ui';
import { PO_STATUS_LABELS, PO_STATUS_VARIANTS } from '../types';
import type { POStatus } from '../types';

interface POStatusBadgeProps {
  status: POStatus;
}

export function POStatusBadge({ status }: POStatusBadgeProps) {
  return (
    <Badge variant={PO_STATUS_VARIANTS[status] ?? 'default'}>
      {PO_STATUS_LABELS[status] ?? status}
    </Badge>
  );
}
