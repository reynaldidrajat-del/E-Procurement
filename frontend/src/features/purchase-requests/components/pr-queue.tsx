import { useState } from 'react';
import {
  Button,
  Badge,
  Table,
  TableHeader,
  TableBody,
  TableRow,
  TableHead,
  TableCell,
} from '@/components/ui';
import { formatLocaleDate } from '@/lib/utils';
import { usePRQueue } from '../hooks/use-purchase-requests';
import type { PurchaseRequest } from '../types';

interface PRQueueProps {
  onSelectPR: (pr: PurchaseRequest) => void;
}

export function PRQueue({ onSelectPR }: PRQueueProps) {
  const [params, setParams] = useState({ limit: 20, offset: 0 });
  const { data, isLoading } = usePRQueue(params);

  const queue = data?.purchase_requests ?? [];
  const total = data?.total ?? 0;
  const hasNext = params.offset + params.limit < total;
  const hasPrevious = params.offset > 0;

  const formatCurrency = (value: number) => {
    return new Intl.NumberFormat('id-ID', {
      style: 'currency',
      currency: 'IDR',
      minimumFractionDigits: 0,
      maximumFractionDigits: 0,
    }).format(value);
  };

  const priorityVariant: Record<string, 'success' | 'warning' | 'danger' | 'info' | 'default'> = {
    low: 'default',
    normal: 'info',
    high: 'warning',
    urgent: 'danger',
  };

  return (
    <div className="space-y-4">
      <div className="flex items-center justify-between">
        <div>
          <h1 className="text-xl font-semibold text-secondary-900">Procurement Queue</h1>
          <p className="mt-1 text-sm text-secondary-600">
            Approved purchase requests ready for RFQ conversion
          </p>
        </div>
        <Badge variant="info">{total} PR{total !== 1 ? 's' : ''} in queue</Badge>
      </div>

      {isLoading ? (
        <div className="flex justify-center py-8">
          <div className="h-6 w-6 animate-spin rounded-full border-4 border-primary-600 border-t-transparent" />
        </div>
      ) : (
        <>
          <Table>
            <TableHeader>
              <TableRow>
                <TableHead>PR Number</TableHead>
                <TableHead>Title</TableHead>
                <TableHead>Priority</TableHead>
                <TableHead>Estimated Value</TableHead>
                <TableHead>Approved Date</TableHead>
                <TableHead>Actions</TableHead>
              </TableRow>
            </TableHeader>
            <TableBody>
              {queue.map((pr) => (
                <TableRow key={pr.id}>
                  <TableCell className="font-mono text-sm">{pr.prNumber}</TableCell>
                  <TableCell className="max-w-[250px] truncate">{pr.title}</TableCell>
                  <TableCell>
                    <Badge variant={priorityVariant[pr.priority] ?? 'default'}>
                      {pr.priority.charAt(0).toUpperCase() + pr.priority.slice(1)}
                    </Badge>
                  </TableCell>
                  <TableCell className="font-medium">
                    {formatCurrency(pr.estimatedValue)}
                  </TableCell>
                  <TableCell className="text-sm text-secondary-600">
                    {formatLocaleDate(pr.updatedAt)}
                  </TableCell>
                  <TableCell>
                    <Button
                      variant="ghost"
                      size="sm"
                      onClick={() => onSelectPR(pr)}
                    >
                      View
                    </Button>
                  </TableCell>
                </TableRow>
              ))}
              {queue.length === 0 && (
                <TableRow>
                  <TableCell colSpan={6} className="text-center text-secondary-500">
                    No approved purchase requests in the queue.
                  </TableCell>
                </TableRow>
              )}
            </TableBody>
          </Table>

          {total > 0 && (
            <div className="flex items-center justify-between">
              <p className="text-sm text-secondary-600">
                Showing {params.offset + 1}–{Math.min(params.offset + params.limit, total)} of {total}
              </p>
              <div className="flex gap-2">
                <Button
                  variant="outline"
                  size="sm"
                  disabled={!hasPrevious}
                  onClick={() =>
                    setParams((prev) => ({
                      ...prev,
                      offset: Math.max(0, prev.offset - prev.limit),
                    }))
                  }
                >
                  Previous
                </Button>
                <Button
                  variant="outline"
                  size="sm"
                  disabled={!hasNext}
                  onClick={() =>
                    setParams((prev) => ({
                      ...prev,
                      offset: prev.offset + prev.limit,
                    }))
                  }
                >
                  Next
                </Button>
              </div>
            </div>
          )}
        </>
      )}
    </div>
  );
}
