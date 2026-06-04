import { useMemo, useState, type FormEvent } from 'react';
import { Badge, Button, Input, Select } from '@/components/ui';
import { useBudgetSummary, useCreateBudgetTransfer } from '../hooks/use-budgets';
import type { BudgetLine } from '../types';

interface BudgetTransferFormProps {
  projectId: string;
  onSuccess: () => void;
  onCancel: () => void;
}

const currencyFormatter = new Intl.NumberFormat('id-ID', {
  style: 'currency',
  currency: 'IDR',
  maximumFractionDigits: 0,
});

function formatCurrency(value: number): string {
  return currencyFormatter.format(value);
}

function lineLabel(line: BudgetLine): string {
  const typeLabel = line.isUnbudgeted ? 'Unbudgeted' : line.isContingency ? 'Contingency' : 'Budgeted';
  return `${line.wbsCode ?? line.wbsId} / ${line.costCodeCode ?? line.costCodeId} - ${typeLabel} - available ${formatCurrency(line.availableBudget)}`;
}

function toAmount(value: string): number {
  const parsed = Number(value);
  return Number.isFinite(parsed) ? parsed : 0;
}

export function BudgetTransferForm({ projectId, onSuccess, onCancel }: BudgetTransferFormProps) {
  const { data: summary, isLoading } = useBudgetSummary(projectId);
  const createTransfer = useCreateBudgetTransfer(projectId);

  const [fromBudgetLineId, setFromBudgetLineId] = useState('');
  const [toBudgetLineId, setToBudgetLineId] = useState('');
  const [amount, setAmount] = useState('');
  const [description, setDescription] = useState('');
  const [reason, setReason] = useState('');
  const [notes, setNotes] = useState('');
  const [formError, setFormError] = useState('');

  const budgetLines = summary?.lines ?? [];
  const sourceLines = useMemo(
    () => budgetLines.filter((line) => !line.isUnbudgeted && line.availableBudget > 0),
    [budgetLines],
  );
  const destinationLines = useMemo(
    () => budgetLines.filter((line) => line.id !== fromBudgetLineId),
    [budgetLines, fromBudgetLineId],
  );

  const sourceLine = budgetLines.find((line) => line.id === fromBudgetLineId);
  const destinationLine = budgetLines.find((line) => line.id === toBudgetLineId);
  const transferAmount = toAmount(amount);

  const handleSubmit = (event: FormEvent<HTMLFormElement>) => {
    event.preventDefault();
    setFormError('');

    if (!fromBudgetLineId || !toBudgetLineId) {
      setFormError('Select source and destination budget lines.');
      return;
    }
    if (fromBudgetLineId === toBudgetLineId) {
      setFormError('Source and destination budget lines must be different.');
      return;
    }
    if (!sourceLine || transferAmount <= 0) {
      setFormError('Transfer amount must be greater than zero.');
      return;
    }
    if (transferAmount > sourceLine.availableBudget) {
      setFormError('Transfer amount exceeds source available budget.');
      return;
    }
    if (description.trim().length < 3 || reason.trim().length < 10) {
      setFormError('Description and reason are required for transfer audit trail.');
      return;
    }

    createTransfer.mutate(
      {
        description: description.trim(),
        reason: reason.trim(),
        items: [
          {
            fromBudgetLineId,
            toBudgetLineId,
            amount: transferAmount,
            notes: notes.trim() || undefined,
          },
        ],
      },
      {
        onSuccess,
        onError: () => setFormError('Failed to submit transfer. Check source availability and try again.'),
      },
    );
  };

  return (
    <form onSubmit={handleSubmit} className="space-y-5">
      <div className="grid gap-4 md:grid-cols-2">
        <Select
          label="From Budget Line"
          value={fromBudgetLineId}
          onChange={(event) => {
            setFromBudgetLineId(event.target.value);
            if (event.target.value === toBudgetLineId) {
              setToBudgetLineId('');
            }
          }}
          options={sourceLines.map((line) => ({ value: line.id, label: lineLabel(line) }))}
          placeholder={isLoading ? 'Loading budget lines...' : 'Select source line'}
          disabled={isLoading || sourceLines.length === 0}
        />
        <Select
          label="To Budget Line"
          value={toBudgetLineId}
          onChange={(event) => setToBudgetLineId(event.target.value)}
          options={destinationLines.map((line) => ({ value: line.id, label: lineLabel(line) }))}
          placeholder={isLoading ? 'Loading budget lines...' : 'Select destination line'}
          disabled={isLoading || destinationLines.length === 0}
        />
      </div>

      <div className="grid gap-4 md:grid-cols-3">
        <Input
          label="Transfer Amount"
          type="number"
          min="0"
          step="0.01"
          value={amount}
          onChange={(event) => setAmount(event.target.value)}
        />
        <div className="rounded-md border border-secondary-200 bg-secondary-50 px-4 py-3">
          <div className="text-xs font-medium uppercase text-secondary-500">Source Available</div>
          <div className="mt-1 text-sm font-semibold text-secondary-900">
            {sourceLine ? formatCurrency(sourceLine.availableBudget) : '-'}
          </div>
        </div>
        <div className="rounded-md border border-secondary-200 bg-secondary-50 px-4 py-3">
          <div className="text-xs font-medium uppercase text-secondary-500">Destination Type</div>
          <div className="mt-1">
            {destinationLine ? (
              <Badge variant={destinationLine.isUnbudgeted ? 'danger' : destinationLine.isContingency ? 'warning' : 'info'}>
                {destinationLine.isUnbudgeted ? 'Unbudgeted' : destinationLine.isContingency ? 'Contingency' : 'Budgeted'}
              </Badge>
            ) : (
              <span className="text-sm text-secondary-500">-</span>
            )}
          </div>
        </div>
      </div>

      <Input
        label="Description"
        value={description}
        onChange={(event) => setDescription(event.target.value)}
        placeholder="Move budget from structure works to unbudgeted design change"
      />
      <Input
        label="Reason"
        value={reason}
        onChange={(event) => setReason(event.target.value)}
        placeholder="Explain the business reason and approval context"
      />
      <Input
        label="Line Notes"
        value={notes}
        onChange={(event) => setNotes(event.target.value)}
        placeholder="Optional transfer line note"
      />

      {formError && (
        <div className="rounded-md bg-red-50 p-3 text-sm text-red-700" role="alert">
          {formError}
        </div>
      )}

      <div className="flex justify-end gap-3 pt-2">
        <Button type="button" variant="outline" onClick={onCancel}>
          Cancel
        </Button>
        <Button type="submit" isLoading={createTransfer.isPending}>
          Submit Transfer
        </Button>
      </div>
    </form>
  );
}
