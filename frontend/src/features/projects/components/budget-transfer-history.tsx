import { Badge, Button, Card, CardContent, CardHeader, CardTitle, Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui';
import { formatLocaleDate } from '@/lib/utils';
import { useApproveBudgetTransfer, useBudgetTransfers } from '../hooks/use-budgets';
import type { BudgetTransferStatus } from '../types';

interface BudgetTransferHistoryProps {
  projectId: string;
}

const currencyFormatter = new Intl.NumberFormat('id-ID', {
  style: 'currency',
  currency: 'IDR',
  maximumFractionDigits: 0,
});

const statusVariant: Record<BudgetTransferStatus, 'success' | 'warning' | 'danger' | 'info' | 'default'> = {
  draft: 'default',
  submitted: 'warning',
  approved: 'success',
  rejected: 'danger',
  cancelled: 'default',
};

function formatCurrency(value: number): string {
  return currencyFormatter.format(value);
}

export function BudgetTransferHistory({ projectId }: BudgetTransferHistoryProps) {
  const { data: transfers = [], isLoading } = useBudgetTransfers(projectId);
  const approveTransfer = useApproveBudgetTransfer(projectId);

  return (
    <Card>
      <CardHeader className="flex flex-row items-center justify-between">
        <div>
          <CardTitle>Budget Transfer History</CardTitle>
          <p className="mt-1 text-sm text-secondary-500">Submitted transfers stay visible as an audit trail before and after approval.</p>
        </div>
        <Badge variant="info">{transfers.length} records</Badge>
      </CardHeader>
      <CardContent>
        {isLoading ? (
          <div className="flex justify-center py-8">
            <div className="h-6 w-6 animate-spin rounded-full border-4 border-primary-600 border-t-transparent" />
          </div>
        ) : transfers.length === 0 ? (
          <div className="rounded-md border border-dashed border-secondary-300 p-6 text-center text-sm text-secondary-500">
            No budget transfers submitted yet.
          </div>
        ) : (
          <div className="overflow-x-auto">
            <Table>
              <TableHeader>
                <TableRow>
                  <TableHead>Transfer</TableHead>
                  <TableHead>Description</TableHead>
                  <TableHead>Movement</TableHead>
                  <TableHead className="text-right">Amount</TableHead>
                  <TableHead>Status</TableHead>
                  <TableHead>Created</TableHead>
                  <TableHead className="text-right">Action</TableHead>
                </TableRow>
              </TableHeader>
              <TableBody>
                {transfers.map((transfer) => {
                  const firstItem = transfer.items[0];
                  return (
                    <TableRow key={transfer.id}>
                      <TableCell className="font-mono text-xs">{transfer.transferNumber}</TableCell>
                      <TableCell>
                        <div className="font-medium text-secondary-900">{transfer.description}</div>
                        <div className="mt-1 max-w-xs truncate text-xs text-secondary-500">{transfer.reason}</div>
                      </TableCell>
                      <TableCell className="min-w-80 text-xs">
                        {firstItem ? (
                          <div className="space-y-1">
                            <div className="text-secondary-500">From: {firstItem.fromBudgetLineLabel}</div>
                            <div className="text-secondary-700">To: {firstItem.toBudgetLineLabel}</div>
                          </div>
                        ) : (
                          <span className="text-secondary-500">-</span>
                        )}
                      </TableCell>
                      <TableCell className="text-right font-medium">{formatCurrency(transfer.totalAmount)}</TableCell>
                      <TableCell>
                        <Badge variant={statusVariant[transfer.status] ?? 'default'}>{transfer.status}</Badge>
                      </TableCell>
                      <TableCell>{formatLocaleDate(transfer.createdAt)}</TableCell>
                      <TableCell className="text-right">
                        {transfer.status === 'submitted' ? (
                          <Button
                            size="sm"
                            variant="outline"
                            onClick={() => approveTransfer.mutate(transfer.id)}
                            isLoading={approveTransfer.isPending}
                          >
                            Approve & Apply
                          </Button>
                        ) : (
                          <span className="text-xs text-secondary-500">{transfer.status === 'approved' ? 'Applied' : '-'}</span>
                        )}
                      </TableCell>
                    </TableRow>
                  );
                })}
              </TableBody>
            </Table>
          </div>
        )}
      </CardContent>
    </Card>
  );
}
