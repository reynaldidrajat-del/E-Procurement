import {
  Badge,
  Button,
  Table,
  TableHeader,
  TableBody,
  TableRow,
  TableHead,
  TableCell,
} from '@/components/ui';
import { formatDateTime } from '@/lib/utils';
import type { AuditLog } from '../types';
import type { PaginationMeta } from '@/types';

interface AuditLogTableProps {
  logs: AuditLog[];
  pagination: PaginationMeta | undefined;
  isLoading: boolean;
  onPageChange: (page: number) => void;
  onViewDetail: (log: AuditLog) => void;
}

const actionVariant: Partial<Record<string, 'success' | 'warning' | 'danger' | 'info' | 'default'>> = {
  create: 'success',
  update: 'info',
  delete: 'danger',
  approve: 'success',
  reject: 'danger',
  submit: 'info',
  login: 'default',
  login_failed: 'danger',
  logout: 'default',
  upload: 'info',
  download: 'default',
  export: 'default',
  status_change: 'warning',
  bid_submit: 'info',
  bid_open: 'warning',
  escalate: 'danger',
};

const objectTypeLabel: Partial<Record<string, string>> = {
  user: 'User',
  role: 'Role',
  project: 'Project',
  vendor: 'Vendor',
  purchase_request: 'PR',
  rfq: 'RFQ',
  bid: 'Bid',
  evaluation: 'Evaluation',
  approval: 'Approval',
  purchase_order: 'PO',
  contract: 'Contract',
  variation_order: 'VO',
  invoice: 'Invoice',
  grn: 'GRN',
  document: 'Document',
  notification: 'Notification',
  budget: 'Budget',
};

function toLabel(value: string): string {
  return value.replace(/_/g, ' ').replace(/\b\w/g, (char) => char.toUpperCase());
}

export function AuditLogTable({
  logs,
  pagination,
  isLoading,
  onPageChange,
  onViewDetail,
}: AuditLogTableProps) {
  if (isLoading) {
    return (
      <div className="flex justify-center py-8">
        <div className="h-6 w-6 animate-spin rounded-full border-4 border-primary-600 border-t-transparent" />
      </div>
    );
  }

  return (
    <div>
      <div className="overflow-x-auto">
        <Table>
          <TableHeader>
            <TableRow>
              <TableHead>Timestamp</TableHead>
              <TableHead>Actor</TableHead>
              <TableHead>Action</TableHead>
              <TableHead>Object</TableHead>
              <TableHead>IP Address</TableHead>
              <TableHead>Details</TableHead>
            </TableRow>
          </TableHeader>
          <TableBody>
            {logs.map((log) => (
              <TableRow key={log.id}>
                <TableCell className="whitespace-nowrap text-xs text-secondary-600">
                  {formatDateTime(log.timestamp, 'yyyy-MM-dd HH:mm:ss.SSS')}
                </TableCell>
                <TableCell>
                  <div className="flex flex-col">
                    <span className="text-sm font-medium text-secondary-900">
                      {log.actorName}
                    </span>
                    <span className="text-xs text-secondary-500">{log.actorType}</span>
                  </div>
                </TableCell>
                <TableCell>
                  <Badge variant={actionVariant[log.action] ?? 'default'}>
                    {log.action.replace(/_/g, ' ')}
                  </Badge>
                </TableCell>
                <TableCell>
                  <div className="flex flex-col">
                    <span className="text-xs font-medium text-secondary-700">
                      {objectTypeLabel[log.objectType] ?? toLabel(log.objectType)}
                    </span>
                    <span className="max-w-[200px] truncate text-xs text-secondary-500" title={log.objectLabel ?? log.objectId}>
                      {log.objectLabel ?? log.objectId}
                    </span>
                  </div>
                </TableCell>
                <TableCell className="text-xs text-secondary-500">
                  {log.ipAddress}
                </TableCell>
                <TableCell>
                  <Button
                    variant="ghost"
                    size="sm"
                    onClick={() => onViewDetail(log)}
                  >
                    View
                  </Button>
                </TableCell>
              </TableRow>
            ))}
            {logs.length === 0 && (
              <TableRow>
                <TableCell colSpan={6} className="text-center text-secondary-500">
                  No audit log entries found.
                </TableCell>
              </TableRow>
            )}
          </TableBody>
        </Table>
      </div>

      {/* Pagination */}
      {pagination && pagination.totalPages > 1 && (
        <div className="mt-4 flex items-center justify-between border-t border-secondary-200 pt-4">
          <p className="text-sm text-secondary-600">
            Showing page {pagination.page} of {pagination.totalPages} ({pagination.totalItems} total entries)
          </p>
          <div className="flex gap-2">
            <Button
              variant="ghost"
              size="sm"
              disabled={!pagination.hasPrevious}
              onClick={() => onPageChange(pagination.page - 1)}
            >
              Previous
            </Button>
            <Button
              variant="ghost"
              size="sm"
              disabled={!pagination.hasNext}
              onClick={() => onPageChange(pagination.page + 1)}
            >
              Next
            </Button>
          </div>
        </div>
      )}
    </div>
  );
}
