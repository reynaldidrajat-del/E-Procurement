import { Badge } from '@/components/ui';
import { CONTRACT_STATUS_LABELS, CONTRACT_STATUS_VARIANTS } from '../types';
import type { ContractStatus } from '../types';

interface ContractStatusBadgeProps {
  status: ContractStatus;
}

export function ContractStatusBadge({ status }: ContractStatusBadgeProps) {
  return (
    <Badge variant={CONTRACT_STATUS_VARIANTS[status] ?? 'default'}>
      {CONTRACT_STATUS_LABELS[status] ?? status}
    </Badge>
  );
}
