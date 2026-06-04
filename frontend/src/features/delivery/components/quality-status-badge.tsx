import { Badge } from '@/components/ui';
import { QUALITY_STATUS_LABELS, QUALITY_STATUS_VARIANTS } from '../types';
import type { QualityStatus } from '../types';

interface QualityStatusBadgeProps {
  status: QualityStatus;
}

export function QualityStatusBadge({ status }: QualityStatusBadgeProps) {
  return (
    <Badge variant={QUALITY_STATUS_VARIANTS[status]}>
      {QUALITY_STATUS_LABELS[status]}
    </Badge>
  );
}
