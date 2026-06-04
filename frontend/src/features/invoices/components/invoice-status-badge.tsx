import { Badge } from '@/components/ui';
import { INVOICE_STATUS_LABELS, INVOICE_STATUS_VARIANTS } from '../types';
import type { InvoiceStatus } from '../types';

interface InvoiceStatusBadgeProps {
  status: InvoiceStatus;
}

export function InvoiceStatusBadge({ status }: InvoiceStatusBadgeProps) {
  return (
    <Badge variant={INVOICE_STATUS_VARIANTS[status] ?? 'default'}>
      {INVOICE_STATUS_LABELS[status] ?? status}
    </Badge>
  );
}
