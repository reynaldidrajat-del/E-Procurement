import { useState, useMemo, useCallback } from 'react';
import {
  useReactTable,
  getCoreRowModel,
  createColumnHelper,
  flexRender,
  type CellContext,
} from '@tanstack/react-table';
import {
  Table,
  TableHeader,
  TableBody,
  TableRow,
  TableHead,
  TableCell,
} from '@/components/ui';
import { useWBSAllocations, useUpdateWBSAllocation } from '../hooks/use-wbs-allocations';
import { useProjectBudget } from '../hooks/use-project-budget';
import type { WBSAllocation } from '../types/project-budget';

interface WBSBudgetAllocationTableProps {
  projectId: string;
}

/**
 * Format a number as IDR currency.
 */
function formatIDR(value: number): string {
  return new Intl.NumberFormat('id-ID', {
    style: 'currency',
    currency: 'IDR',
    minimumFractionDigits: 0,
    maximumFractionDigits: 0,
  }).format(value);
}

/**
 * Editable cell component for allocated budget inline editing.
 */
function EditableAllocationCell({
  getValue,
  row,
  onSave,
  projectBudgetTotal,
  totalAllocated,
}: CellContext<WBSAllocation, number> & {
  onSave: (wbsId: string, value: number) => void;
  projectBudgetTotal: number;
  totalAllocated: number;
}) {
  const initialValue = getValue();
  const [isEditing, setIsEditing] = useState(false);
  const [editValue, setEditValue] = useState(String(initialValue));
  const [error, setError] = useState('');

  const handleEdit = () => {
    setEditValue(String(initialValue));
    setError('');
    setIsEditing(true);
  };

  const handleCancel = () => {
    setIsEditing(false);
    setError('');
  };

  const handleSave = () => {
    const numericValue = Number(editValue);

    if (isNaN(numericValue) || numericValue < 0) {
      setError('Value must be a non-negative number');
      return;
    }

    // Validate: sum of all allocations (with this new value) <= project budget
    const otherAllocations = totalAllocated - initialValue;
    const newTotal = otherAllocations + numericValue;

    if (newTotal > projectBudgetTotal) {
      const available = projectBudgetTotal - otherAllocations;
      setError(`Exceeds project budget. Available: ${formatIDR(Math.max(0, available))}`);
      return;
    }

    setIsEditing(false);
    setError('');
    onSave(row.original.wbsId, numericValue);
  };

  const handleKeyDown = (e: React.KeyboardEvent) => {
    if (e.key === 'Enter') {
      handleSave();
    } else if (e.key === 'Escape') {
      handleCancel();
    }
  };

  if (!isEditing) {
    return (
      <button
        type="button"
        onClick={handleEdit}
        className="w-full cursor-pointer rounded px-2 py-1 text-left hover:bg-primary-50 focus:outline-none focus:ring-2 focus:ring-primary-500"
        aria-label={`Edit allocation for ${row.original.wbsName}`}
      >
        {formatIDR(initialValue)}
      </button>
    );
  }

  return (
    <div className="space-y-1">
      <div className="flex items-center gap-1">
        <input
          type="number"
          min="0"
          value={editValue}
          onChange={(e) => setEditValue(e.target.value)}
          onKeyDown={handleKeyDown}
          onBlur={handleSave}
          className="w-full rounded border border-secondary-300 px-2 py-1 text-sm focus:border-primary-500 focus:outline-none focus:ring-1 focus:ring-primary-500"
          aria-label={`Allocation amount for ${row.original.wbsName}`}
          autoFocus
        />
      </div>
      {error && (
        <p className="text-xs text-red-600" role="alert">
          {error}
        </p>
      )}
    </div>
  );
}

const columnHelper = createColumnHelper<WBSAllocation>();

export function WBSBudgetAllocationTable({ projectId }: WBSBudgetAllocationTableProps) {
  const { data: allocations = [], isLoading: allocationsLoading } = useWBSAllocations(projectId);
  const { data: projectBudget, isLoading: budgetLoading } = useProjectBudget(projectId);
  const updateAllocation = useUpdateWBSAllocation(projectId);

  const [allocationError, setAllocationError] = useState('');

  const projectBudgetTotal = projectBudget?.totalAmount ?? 0;

  const totalAllocated = useMemo(
    () => allocations.reduce((sum, a) => sum + a.allocatedBudget, 0),
    [allocations],
  );

  const remainingBudget = projectBudgetTotal - totalAllocated;

  const handleSaveAllocation = useCallback(
    (wbsId: string, value: number) => {
      setAllocationError('');
      updateAllocation.mutate(
        { wbsId, data: { allocatedBudget: value } },
        {
          onError: (err: Error) => {
            setAllocationError(
              err.message || 'Failed to update allocation. Please try again.',
            );
          },
        },
      );
    },
    [updateAllocation],
  );

  const columns = useMemo(
    () => [
      columnHelper.accessor('wbsCode', {
        header: 'WBS Code',
        cell: (info) => (
          <span className="font-mono text-sm">{info.getValue()}</span>
        ),
      }),
      columnHelper.accessor('wbsName', {
        header: 'WBS Name',
        cell: (info) => info.getValue(),
      }),
      columnHelper.accessor('allocatedBudget', {
        header: 'Allocated Budget',
        cell: (info) => (
          <EditableAllocationCell
            {...info}
            onSave={handleSaveAllocation}
            projectBudgetTotal={projectBudgetTotal}
            totalAllocated={totalAllocated}
          />
        ),
      }),
      columnHelper.accessor('committedAmount', {
        header: 'Committed',
        cell: (info) => formatIDR(info.getValue()),
      }),
      columnHelper.accessor('spentAmount', {
        header: 'Spent',
        cell: (info) => formatIDR(info.getValue()),
      }),
      columnHelper.accessor('remainingBudget', {
        header: 'Remaining',
        cell: (info) => {
          const value = info.getValue();
          return (
            <span className={value < 0 ? 'font-semibold text-red-600' : ''}>
              {formatIDR(value)}
            </span>
          );
        },
      }),
    ],
    [handleSaveAllocation, projectBudgetTotal, totalAllocated],
  );

  const table = useReactTable({
    data: allocations,
    columns,
    getCoreRowModel: getCoreRowModel(),
  });

  const isLoading = allocationsLoading || budgetLoading;

  if (isLoading) {
    return (
      <div className="flex items-center justify-center py-8 text-secondary-500">
        Loading WBS allocations...
      </div>
    );
  }

  return (
    <div className="space-y-4">
      {/* Project budget summary bar */}
      <div className="flex flex-wrap items-center gap-4 rounded-lg border border-secondary-200 bg-secondary-50 px-4 py-3">
        <div className="text-sm">
          <span className="text-secondary-600">Project Budget:</span>{' '}
          <span className="font-semibold text-secondary-900">
            {formatIDR(projectBudgetTotal)}
          </span>
        </div>
        <div className="text-sm">
          <span className="text-secondary-600">Total Allocated:</span>{' '}
          <span className="font-semibold text-secondary-900">
            {formatIDR(totalAllocated)}
          </span>
        </div>
        <div className="text-sm">
          <span className="text-secondary-600">Remaining:</span>{' '}
          <span
            className={`font-semibold ${
              remainingBudget < 0 ? 'text-red-600' : 'text-green-700'
            }`}
          >
            {formatIDR(remainingBudget)}
          </span>
        </div>
      </div>

      {/* Error messages */}
      {allocationError && (
        <div className="rounded-md bg-red-50 p-3 text-sm text-red-700" role="alert">
          {allocationError}
        </div>
      )}

      {remainingBudget < 0 && (
        <div className="rounded-md bg-red-50 p-3 text-sm text-red-700" role="alert">
          Total WBS allocations exceed the project budget by{' '}
          <strong>{formatIDR(Math.abs(remainingBudget))}</strong>. Please reduce allocations.
        </div>
      )}

      {updateAllocation.isPending && (
        <div className="text-sm text-secondary-500">Saving allocation...</div>
      )}

      {/* WBS allocation table */}
      {allocations.length === 0 ? (
        <div className="py-8 text-center text-secondary-500">
          No WBS found for this project. Create WBS items first to allocate budget.
        </div>
      ) : (
        <Table aria-label="WBS budget allocation table">
          <TableHeader>
            {table.getHeaderGroups().map((headerGroup) => (
              <TableRow key={headerGroup.id}>
                {headerGroup.headers.map((header) => (
                  <TableHead key={header.id}>
                    {header.isPlaceholder
                      ? null
                      : flexRender(header.column.columnDef.header, header.getContext())}
                  </TableHead>
                ))}
              </TableRow>
            ))}
          </TableHeader>
          <TableBody>
            {table.getRowModel().rows.map((row) => (
              <TableRow key={row.id}>
                {row.getVisibleCells().map((cell) => (
                  <TableCell key={cell.id}>
                    {flexRender(cell.column.columnDef.cell, cell.getContext())}
                  </TableCell>
                ))}
              </TableRow>
            ))}
          </TableBody>
        </Table>
      )}
    </div>
  );
}
