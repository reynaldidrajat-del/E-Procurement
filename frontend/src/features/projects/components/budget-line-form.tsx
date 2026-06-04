import { useMemo, useState, type FormEvent } from 'react';
import { Button, Input, Select } from '@/components/ui';
import { useCostCodes } from '../hooks/use-cost-codes';
import { useCreateBudgetLine } from '../hooks/use-budgets';
import { useWBSTree } from '../hooks/use-wbs';
import type { WBSNode } from '../types';

interface BudgetLineFormProps {
  projectId: string;
  onSuccess: () => void;
  onCancel: () => void;
}

type BudgetLineType = 'budgeted' | 'contingency' | 'unbudgeted';

function flattenWBS(nodes: WBSNode[], prefix = ''): Array<{ id: string; label: string }> {
  return nodes.flatMap((node) => {
    const label = `${prefix}${node.code} - ${node.name}`;
    const children = node.children ? flattenWBS(node.children, `${prefix}  `) : [];
    return [{ id: node.id, label }, ...children];
  });
}

function toNumber(value: string): number {
  const parsed = Number(value);
  return Number.isFinite(parsed) ? parsed : 0;
}

export function BudgetLineForm({ projectId, onSuccess, onCancel }: BudgetLineFormProps) {
  const { data: wbsTree = [], isLoading: isWbsLoading } = useWBSTree(projectId);
  const { data: costCodes = [], isLoading: isCostCodesLoading } = useCostCodes(projectId);
  const createBudgetLine = useCreateBudgetLine(projectId);

  const [wbsId, setWbsId] = useState('');
  const [costCodeId, setCostCodeId] = useState('');
  const [lineType, setLineType] = useState<BudgetLineType>('budgeted');
  const [originalBudget, setOriginalBudget] = useState('');
  const [approvedBudget, setApprovedBudget] = useState('');
  const [revisedBudget, setRevisedBudget] = useState('');
  const [forecastFinalCost, setForecastFinalCost] = useState('');
  const [notes, setNotes] = useState('');
  const [formError, setFormError] = useState('');

  const wbsOptions = useMemo(
    () => flattenWBS(wbsTree).map((node) => ({ value: node.id, label: node.label })),
    [wbsTree],
  );

  const costCodeOptions = useMemo(
    () => costCodes.map((costCode) => ({
      value: costCode.id,
      label: `${costCode.code} - ${costCode.name}`,
    })),
    [costCodes],
  );

  const isUnbudgeted = lineType === 'unbudgeted';
  const isFormLoading = isWbsLoading || isCostCodesLoading;

  const handleSubmit = (event: FormEvent<HTMLFormElement>) => {
    event.preventDefault();
    setFormError('');

    if (!wbsId || !costCodeId) {
      setFormError('Select WBS and cost code before saving.');
      return;
    }

    const payload = {
      wbsId,
      costCodeId,
      originalBudget: isUnbudgeted ? 0 : toNumber(originalBudget),
      approvedBudget: isUnbudgeted ? 0 : toNumber(approvedBudget),
      revisedBudget: isUnbudgeted ? 0 : toNumber(revisedBudget),
      forecastFinalCost: toNumber(forecastFinalCost),
      isContingency: lineType === 'contingency',
      isUnbudgeted,
      notes: notes.trim() || undefined,
    };

    createBudgetLine.mutate(payload, {
      onSuccess,
      onError: () => setFormError('Failed to create budget line. Check whether the WBS/cost code already has a budget line.'),
    });
  };

  return (
    <form onSubmit={handleSubmit} className="space-y-5">
      <div className="grid gap-4 md:grid-cols-2">
        <Select
          label="WBS"
          value={wbsId}
          onChange={(event) => setWbsId(event.target.value)}
          options={wbsOptions}
          placeholder={isFormLoading ? 'Loading WBS...' : 'Select WBS'}
          disabled={isFormLoading}
        />
        <Select
          label="Cost Code"
          value={costCodeId}
          onChange={(event) => setCostCodeId(event.target.value)}
          options={costCodeOptions}
          placeholder={isFormLoading ? 'Loading cost codes...' : 'Select cost code'}
          disabled={isFormLoading}
        />
      </div>

      <div>
        <label className="mb-2 block text-sm font-medium text-secondary-700">Budget line type</label>
        <div className="grid gap-2 sm:grid-cols-3">
          {(['budgeted', 'contingency', 'unbudgeted'] as const).map((type) => (
            <button
              key={type}
              type="button"
              onClick={() => setLineType(type)}
              className={`rounded-md border px-3 py-2 text-left text-sm transition-colors ${
                lineType === type
                  ? 'border-primary-500 bg-primary-50 text-primary-700'
                  : 'border-secondary-200 bg-white text-secondary-700 hover:border-secondary-300'
              }`}
            >
              <span className="block font-medium capitalize">{type}</span>
            </button>
          ))}
        </div>
      </div>

      <div className="grid gap-4 md:grid-cols-2">
        <Input
          label="Original Budget"
          type="number"
          min="0"
          step="0.01"
          value={isUnbudgeted ? '0' : originalBudget}
          onChange={(event) => setOriginalBudget(event.target.value)}
          disabled={isUnbudgeted}
        />
        <Input
          label="Approved Budget"
          type="number"
          min="0"
          step="0.01"
          value={isUnbudgeted ? '0' : approvedBudget}
          onChange={(event) => setApprovedBudget(event.target.value)}
          disabled={isUnbudgeted}
        />
        <Input
          label="Revised Budget"
          type="number"
          min="0"
          step="0.01"
          value={isUnbudgeted ? '0' : revisedBudget}
          onChange={(event) => setRevisedBudget(event.target.value)}
          disabled={isUnbudgeted}
        />
        <Input
          label={isUnbudgeted ? 'Unbudgeted Exposure / Forecast' : 'Forecast Final Cost'}
          type="number"
          min="0"
          step="0.01"
          value={forecastFinalCost}
          onChange={(event) => setForecastFinalCost(event.target.value)}
        />
      </div>

      <Input
        label="Notes"
        value={notes}
        onChange={(event) => setNotes(event.target.value)}
        helperText={isUnbudgeted ? 'Use notes to explain why this cost is outside approved budget.' : undefined}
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
        <Button type="submit" isLoading={createBudgetLine.isPending}>
          Save Budget Line
        </Button>
      </div>
    </form>
  );
}
