import { useMemo, useState } from 'react';
import type { FormEvent } from 'react';
import {
  Badge,
  Button,
  Card,
  CardContent,
  CardHeader,
  CardTitle,
  Input,
  Select,
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from '@/components/ui';
import { formatLocaleDate } from '@/lib/utils';
import { useBudgetTransfers, useCreateBudgetTransfer } from '../hooks/use-budget-transfer';
import { useWBSAllocations } from '../hooks/use-wbs-allocations';

interface WBSBudgetTransferPanelProps {
  projectId: string;
}

const currencyFormatter = new Intl.NumberFormat('id-ID', {
  style: 'currency',
  currency: 'IDR',
  maximumFractionDigits: 0,
});

function formatCurrency(value: number): string {
  return currencyFormatter.format(value);
}

export function WBSBudgetTransferPanel({ projectId }: WBSBudgetTransferPanelProps) {
  const { data: allocations = [], isLoading: allocationsLoading } = useWBSAllocations(projectId);
  const { data: transfers = [], isLoading: transfersLoading } = useBudgetTransfers(projectId);
  const createTransfer = useCreateBudgetTransfer(projectId);

  const [sourceWbsId, setSourceWbsId] = useState('');
  const [destinationWbsId, setDestinationWbsId] = useState('');
  const [amount, setAmount] = useState('');
  const [reason, setReason] = useState('');
  const [formError, setFormError] = useState('');

  const sourceAllocation = allocations.find((allocation) => allocation.wbsId === sourceWbsId);
  const destinationOptions = allocations.filter((allocation) => allocation.wbsId !== sourceWbsId);
  const amountValue = Number(amount);

  const sourceOptions = useMemo(
    () =>
      allocations
        .filter((allocation) => allocation.remainingBudget > 0)
        .map((allocation) => ({
          value: allocation.wbsId,
          label: `${allocation.wbsCode} - ${allocation.wbsName} (${formatCurrency(allocation.remainingBudget)} available)`,
        })),
    [allocations],
  );

  const handleSubmit = (event: FormEvent<HTMLFormElement>) => {
    event.preventDefault();
    setFormError('');

    if (!sourceWbsId || !destinationWbsId) {
      setFormError('Source and destination WBS are required.');
      return;
    }
    if (sourceWbsId === destinationWbsId) {
      setFormError('Source and destination WBS must be different.');
      return;
    }
    if (!Number.isFinite(amountValue) || amountValue <= 0) {
      setFormError('Transfer amount must be greater than zero.');
      return;
    }
    if (sourceAllocation && amountValue > sourceAllocation.remainingBudget) {
      setFormError(`Transfer exceeds source remaining budget: ${formatCurrency(sourceAllocation.remainingBudget)}.`);
      return;
    }
    if (reason.trim().length < 10) {
      setFormError('Reason must be at least 10 characters.');
      return;
    }

    createTransfer.mutate(
      {
        sourceWbsId,
        destinationWbsId,
        amount: amountValue,
        reason: reason.trim(),
      },
      {
        onSuccess: () => {
          setSourceWbsId('');
          setDestinationWbsId('');
          setAmount('');
          setReason('');
        },
      },
    );
  };

  return (
    <Card>
      <CardHeader>
        <CardTitle>WBS Budget Transfers</CardTitle>
        <p className="mt-1 text-sm text-secondary-500">
          Move unused budget between WBS within the same project without changing the total project budget.
        </p>
      </CardHeader>
      <CardContent className="space-y-6">
        <form onSubmit={handleSubmit} className="space-y-4">
          {formError && (
            <div className="rounded-md bg-red-50 p-3 text-sm text-red-700" role="alert">
              {formError}
            </div>
          )}
          {createTransfer.error && (
            <div className="rounded-md bg-red-50 p-3 text-sm text-red-700" role="alert">
              Transfer failed. Confirm source budget and destination WBS allocation are valid.
            </div>
          )}

          <div className="grid grid-cols-1 gap-4 lg:grid-cols-3">
            <Select
              label="Source WBS"
              value={sourceWbsId}
              disabled={allocationsLoading || sourceOptions.length === 0}
              options={[
                {
                  value: '',
                  label: sourceOptions.length === 0 ? 'No WBS with remaining budget' : 'Select source...',
                },
                ...sourceOptions,
              ]}
              onChange={(event) => {
                setSourceWbsId(event.target.value);
                if (event.target.value === destinationWbsId) {
                  setDestinationWbsId('');
                }
              }}
            />

            <Select
              label="Destination WBS"
              value={destinationWbsId}
              disabled={allocationsLoading || !sourceWbsId}
              options={[
                { value: '', label: 'Select destination...' },
                ...destinationOptions.map((allocation) => ({
                  value: allocation.wbsId,
                  label: `${allocation.wbsCode} - ${allocation.wbsName}`,
                })),
              ]}
              onChange={(event) => setDestinationWbsId(event.target.value)}
            />

            <Input
              label="Transfer Amount"
              type="number"
              min="0.01"
              step="0.01"
              value={amount}
              helperText={amountValue > 0 ? formatCurrency(amountValue) : undefined}
              onChange={(event) => setAmount(event.target.value)}
            />
          </div>

          <div>
            <label className="mb-1 block text-sm font-medium text-secondary-700">
              Reason
            </label>
            <textarea
              rows={3}
              value={reason}
              onChange={(event) => setReason(event.target.value)}
              className="w-full rounded-md border border-secondary-300 px-3 py-2 text-sm shadow-sm focus:border-primary-500 focus:outline-none focus:ring-1 focus:ring-primary-500"
            />
          </div>

          <div className="flex justify-end">
            <Button type="submit" isLoading={createTransfer.isPending}>
              Transfer WBS Budget
            </Button>
          </div>
        </form>

        <div>
          <div className="mb-3 flex items-center justify-between">
            <h3 className="text-sm font-semibold text-secondary-900">Transfer History</h3>
            <Badge variant="default">{transfers.length} records</Badge>
          </div>

          {transfersLoading ? (
            <div className="flex justify-center py-8">
              <div className="h-6 w-6 animate-spin rounded-full border-4 border-primary-600 border-t-transparent" />
            </div>
          ) : transfers.length === 0 ? (
            <div className="rounded-md border border-dashed border-secondary-300 p-6 text-center text-sm text-secondary-500">
              No WBS budget transfers recorded yet.
            </div>
          ) : (
            <div className="overflow-x-auto">
              <Table>
                <TableHeader>
                  <TableRow>
                    <TableHead>Transfer</TableHead>
                    <TableHead>From</TableHead>
                    <TableHead>To</TableHead>
                    <TableHead className="text-right">Amount</TableHead>
                    <TableHead>Status</TableHead>
                    <TableHead>Date</TableHead>
                  </TableRow>
                </TableHeader>
                <TableBody>
                  {transfers.map((transfer) => (
                    <TableRow key={transfer.id}>
                      <TableCell className="font-mono text-xs">{transfer.transferNumber}</TableCell>
                      <TableCell className="text-sm">
                        {transfer.sourceWbsCode} - {transfer.sourceWbsName}
                      </TableCell>
                      <TableCell className="text-sm">
                        {transfer.destWbsCode} - {transfer.destWbsName}
                      </TableCell>
                      <TableCell className="text-right text-sm font-medium">
                        {formatCurrency(transfer.amount)}
                      </TableCell>
                      <TableCell>
                        <Badge variant={transfer.status === 'approved' ? 'success' : 'default'}>
                          {transfer.status}
                        </Badge>
                      </TableCell>
                      <TableCell className="whitespace-nowrap text-sm text-secondary-600">
                        {formatLocaleDate(transfer.createdAt)}
                      </TableCell>
                    </TableRow>
                  ))}
                </TableBody>
              </Table>
            </div>
          )}
        </div>
      </CardContent>
    </Card>
  );
}
