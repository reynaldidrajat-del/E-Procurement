import { useMemo } from 'react';
import {
  useReactTable,
  getCoreRowModel,
  createColumnHelper,
  flexRender,
} from '@tanstack/react-table';
import {
  Table,
  TableHeader,
  TableBody,
  TableRow,
  TableHead,
  TableCell,
} from '@/components/ui';
import { useWBSAllocations } from '../hooks/use-wbs-allocations';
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

const columnHelper = createColumnHelper<WBSAllocation>();

export function WBSBudgetAllocationTable({ projectId }: WBSBudgetAllocationTableProps) {
  const { data: allocations = [], isLoading: allocationsLoading } = useWBSAllocations(projectId);
  const { data: projectBudget, isLoading: budgetLoading } = useProjectBudget(projectId);

  const projectBudgetTotal = projectBudget?.totalAmount ?? 0;

  const totalAllocated = useMemo(
    () => projectBudget?.totalWbsAllocated ?? allocations.reduce((sum, a) => sum + a.allocatedBudget, 0),
    [allocations, projectBudget?.totalWbsAllocated],
  );

  const remainingBudget = projectBudgetTotal - totalAllocated;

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
        cell: (info) => formatIDR(info.getValue()),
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
    [],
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

      {remainingBudget < 0 && (
        <div className="rounded-md bg-red-50 p-3 text-sm text-red-700" role="alert">
          Total WBS allocations exceed the project budget by{' '}
          <strong>{formatIDR(Math.abs(remainingBudget))}</strong>. Adjust budget lines or
          request a project budget increase.
        </div>
      )}

      {/* WBS allocation table */}
      {allocations.length === 0 ? (
        <div className="py-8 text-center text-secondary-500">
          No WBS found for this project. Create WBS items and budget lines first.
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
