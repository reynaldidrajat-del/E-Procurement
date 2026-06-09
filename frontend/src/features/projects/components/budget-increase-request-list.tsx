import { useState } from 'react';
import {
  Badge,
  Button,
  Card,
  CardContent,
  CardHeader,
  CardTitle,
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from '@/components/ui';
import { formatLocaleDate } from '@/lib/utils';
import {
  useApproveIncrease,
  useBudgetIncreaseRequests,
  useRejectIncrease,
} from '../hooks/use-budget-versions';
import type { BudgetIncreaseRequestStatus } from '../types/budget-version';

interface BudgetIncreaseRequestListProps {
  projectId: string;
}

const statusVariant: Record<BudgetIncreaseRequestStatus, 'success' | 'warning' | 'danger'> = {
  pending: 'warning',
  approved: 'success',
  rejected: 'danger',
};

const currencyFormatter = new Intl.NumberFormat('id-ID', {
  style: 'currency',
  currency: 'IDR',
  maximumFractionDigits: 0,
});

function formatCurrency(value: number): string {
  return currencyFormatter.format(value);
}

export function BudgetIncreaseRequestList({ projectId }: BudgetIncreaseRequestListProps) {
  const { data: requests = [], isLoading } = useBudgetIncreaseRequests(projectId);
  const approveIncrease = useApproveIncrease(projectId);
  const rejectIncrease = useRejectIncrease(projectId);
  const [rejectingId, setRejectingId] = useState<string | undefined>(undefined);
  const [rejectReason, setRejectReason] = useState('');

  const pendingCount = requests.filter((request) => request.status === 'pending').length;

  const handleReject = (requestId: string) => {
    rejectIncrease.mutate(
      {
        requestId,
        data: { reason: rejectReason },
      },
      {
        onSuccess: () => {
          setRejectingId(undefined);
          setRejectReason('');
        },
      },
    );
  };

  return (
    <Card>
      <CardHeader className="flex flex-row items-center justify-between">
        <div>
          <CardTitle>Budget Increase Requests</CardTitle>
          <p className="mt-1 text-sm text-secondary-500">
            Review overbudget requests and approve additions into the next budget version.
          </p>
        </div>
        <Badge variant={pendingCount > 0 ? 'warning' : 'default'}>
          {pendingCount} pending
        </Badge>
      </CardHeader>
      <CardContent>
        {isLoading ? (
          <div className="flex justify-center py-8">
            <div className="h-6 w-6 animate-spin rounded-full border-4 border-primary-600 border-t-transparent" />
          </div>
        ) : requests.length === 0 ? (
          <div className="rounded-md border border-dashed border-secondary-300 p-6 text-center text-sm text-secondary-500">
            No budget increase requests recorded yet.
          </div>
        ) : (
          <div className="overflow-x-auto">
            <Table>
              <TableHeader>
                <TableRow>
                  <TableHead>Created</TableHead>
                  <TableHead className="text-right">Amount</TableHead>
                  <TableHead>Justification</TableHead>
                  <TableHead>Status</TableHead>
                  <TableHead className="text-right">Action</TableHead>
                </TableRow>
              </TableHeader>
              <TableBody>
                {requests.map((request) => (
                  <TableRow key={request.id}>
                    <TableCell className="whitespace-nowrap text-sm text-secondary-600">
                      {formatLocaleDate(request.createdAt)}
                    </TableCell>
                    <TableCell className="text-right text-sm font-medium">
                      {formatCurrency(request.requestedAmount)}
                    </TableCell>
                    <TableCell>
                      <div className="max-w-md text-sm text-secondary-700">
                        {request.justification}
                      </div>
                      {request.supportingDocuments.length > 0 && (
                        <div className="mt-1 text-xs text-secondary-500">
                          Docs: {request.supportingDocuments.join(', ')}
                        </div>
                      )}
                    </TableCell>
                    <TableCell>
                      <Badge variant={statusVariant[request.status]}>
                        {request.status}
                      </Badge>
                    </TableCell>
                    <TableCell className="min-w-64 text-right">
                      {request.status !== 'pending' ? (
                        <span className="text-sm text-secondary-500">-</span>
                      ) : rejectingId === request.id ? (
                        <div className="space-y-2 text-left">
                          <textarea
                            rows={3}
                            value={rejectReason}
                            onChange={(event) => setRejectReason(event.target.value)}
                            className="w-full rounded-md border border-secondary-300 px-3 py-2 text-sm shadow-sm focus:border-primary-500 focus:outline-none focus:ring-1 focus:ring-primary-500"
                            placeholder="Rejection reason..."
                          />
                          <div className="flex justify-end gap-2">
                            <Button
                              type="button"
                              variant="ghost"
                              size="sm"
                              onClick={() => {
                                setRejectingId(undefined);
                                setRejectReason('');
                              }}
                            >
                              Cancel
                            </Button>
                            <Button
                              type="button"
                              size="sm"
                              disabled={rejectReason.trim().length < 10}
                              isLoading={rejectIncrease.isPending}
                              onClick={() => handleReject(request.id)}
                            >
                              Confirm Reject
                            </Button>
                          </div>
                        </div>
                      ) : (
                        <div className="flex justify-end gap-2">
                          <Button
                            type="button"
                            size="sm"
                            isLoading={approveIncrease.isPending}
                            onClick={() => approveIncrease.mutate(request.id)}
                          >
                            Approve
                          </Button>
                          <Button
                            type="button"
                            variant="outline"
                            size="sm"
                            onClick={() => setRejectingId(request.id)}
                          >
                            Reject
                          </Button>
                        </div>
                      )}
                    </TableCell>
                  </TableRow>
                ))}
              </TableBody>
            </Table>
          </div>
        )}
      </CardContent>
    </Card>
  );
}
