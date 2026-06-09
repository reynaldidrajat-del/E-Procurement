import { useState, useMemo, useCallback } from 'react';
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
import { useBOQAvailableForPR } from '../hooks/use-boq-lines';
import { useWBSAllocations } from '../hooks/use-wbs-allocations';
import type { BOQLineAvailable } from '../services/boq-api';

export interface PRBOQSelection {
  wbsId: string;
  boqLineId: string;
  itemDescription: string;
  category: string;
  unit: string;
  unitPrice: number;
  quantity: number;
  totalPrice: number;
}

export interface PRBOQSelectorProps {
  projectId: string;
  wbsId: string;
  onSelectionChange: (selections: PRBOQSelection[], total: number) => void;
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

interface QuantityInputCellProps {
  line: BOQLineAvailable;
  value: number;
  onChange: (lineId: string, quantity: number) => void;
}

function QuantityInputCell({ line, value, onChange }: QuantityInputCellProps) {
  const [error, setError] = useState('');

  const handleChange = (e: React.ChangeEvent<HTMLInputElement>) => {
    const numValue = Number(e.target.value);

    if (isNaN(numValue) || numValue < 0) {
      setError('Must be >= 0');
      return;
    }

    if (numValue > line.remainingQuantity) {
      setError(`Max: ${line.remainingQuantity}`);
      return;
    }

    setError('');
    onChange(line.id, numValue);
  };

  return (
    <div className="space-y-1">
      <input
        type="number"
        min="0"
        max={line.remainingQuantity}
        step="any"
        value={value || ''}
        onChange={handleChange}
        placeholder="0"
        className="w-24 rounded border border-secondary-300 px-2 py-1 text-sm focus:border-primary-500 focus:outline-none focus:ring-1 focus:ring-primary-500"
        aria-label={`Quantity for ${line.itemDescription}`}
      />
      {error && (
        <p className="text-xs text-red-600" role="alert">
          {error}
        </p>
      )}
    </div>
  );
}

const columnHelper = createColumnHelper<BOQLineAvailable>();

export function PRBOQSelector({ projectId, wbsId, onSelectionChange }: PRBOQSelectorProps) {
  const { data: availableLines = [], isLoading: linesLoading } = useBOQAvailableForPR(projectId, wbsId);
  const { data: allocations = [] } = useWBSAllocations(projectId);

  const [quantities, setQuantities] = useState<Record<string, number>>({});

  // Find the WBS allocation to get remaining budget
  const wbsAllocation = useMemo(
    () => allocations.find((a) => a.wbsId === wbsId),
    [allocations, wbsId],
  );

  const wbsRemainingBudget = wbsAllocation?.remainingBudget ?? 0;

  // Calculate PR total from selected lines
  const prTotal = useMemo(() => {
    return availableLines.reduce((sum, line) => {
      const qty = quantities[line.id] || 0;
      return sum + qty * line.unitPrice;
    }, 0);
  }, [availableLines, quantities]);

  const isBudgetExceeded = prTotal > wbsRemainingBudget;

  // Build selections and notify parent
  const notifyParent = useCallback(
    (newQuantities: Record<string, number>) => {
      const selections: PRBOQSelection[] = availableLines
        .filter((line) => (newQuantities[line.id] || 0) > 0)
        .map((line) => {
          const qty = newQuantities[line.id] || 0;
          return {
            wbsId,
            boqLineId: line.id,
            itemDescription: line.itemDescription,
            category: line.category,
            unit: line.unit,
            unitPrice: line.unitPrice,
            quantity: qty,
            totalPrice: qty * line.unitPrice,
          };
        });

      const total = selections.reduce((sum, s) => sum + s.totalPrice, 0);
      onSelectionChange(selections, total);
    },
    [availableLines, onSelectionChange],
  );

  const handleQuantityChange = useCallback(
    (lineId: string, quantity: number) => {
      const newQuantities = { ...quantities, [lineId]: quantity };
      setQuantities(newQuantities);
      notifyParent(newQuantities);
    },
    [quantities, notifyParent],
  );

  const columns = useMemo(
    () => [
      columnHelper.accessor('itemDescription', {
        header: 'Item Description',
        cell: (info) => (
          <span className="text-sm">{info.getValue()}</span>
        ),
      }),
      columnHelper.accessor('category', {
        header: 'Category',
        cell: (info) => (
          <span className="inline-block rounded bg-secondary-100 px-2 py-0.5 text-xs capitalize text-secondary-700">
            {info.getValue()}
          </span>
        ),
      }),
      columnHelper.accessor('unit', {
        header: 'Unit',
        cell: (info) => <span className="text-sm">{info.getValue()}</span>,
      }),
      columnHelper.accessor('unitPrice', {
        header: 'Unit Price',
        cell: (info) => (
          <span className="text-sm">{formatIDR(info.getValue())}</span>
        ),
      }),
      columnHelper.accessor('remainingQuantity', {
        header: 'Available Qty',
        cell: (info) => (
          <span className="font-mono text-sm">{info.getValue()}</span>
        ),
      }),
      columnHelper.display({
        id: 'requestedQty',
        header: 'Request Qty',
        cell: ({ row }) => (
          <QuantityInputCell
            line={row.original}
            value={quantities[row.original.id] || 0}
            onChange={handleQuantityChange}
          />
        ),
      }),
      columnHelper.display({
        id: 'lineTotal',
        header: 'Line Total',
        cell: ({ row }) => {
          const qty = quantities[row.original.id] || 0;
          const total = qty * row.original.unitPrice;
          return (
            <span className="text-sm font-medium">
              {total > 0 ? formatIDR(total) : '-'}
            </span>
          );
        },
      }),
    ],
    [quantities, handleQuantityChange],
  );

  const table = useReactTable({
    data: availableLines,
    columns,
    getCoreRowModel: getCoreRowModel(),
  });

  if (linesLoading) {
    return (
      <div className="flex items-center justify-center py-8 text-secondary-500">
        Loading available BOQ lines...
      </div>
    );
  }

  if (availableLines.length === 0) {
    return (
      <div className="rounded-lg border border-secondary-200 bg-secondary-50 p-6 text-center text-secondary-500">
        No available BOQ lines for this WBS. All items may have been fully procured.
      </div>
    );
  }

  return (
    <div className="space-y-4">
      {/* Budget summary bar */}
      <div className="flex flex-wrap items-center gap-4 rounded-lg border border-secondary-200 bg-secondary-50 px-4 py-3">
        <div className="text-sm">
          <span className="text-secondary-600">WBS Remaining Budget:</span>{' '}
          <span className="font-semibold text-secondary-900">
            {formatIDR(wbsRemainingBudget)}
          </span>
        </div>
        <div className="text-sm">
          <span className="text-secondary-600">PR Total:</span>{' '}
          <span
            className={`font-semibold ${
              isBudgetExceeded ? 'text-red-600' : 'text-green-700'
            }`}
          >
            {formatIDR(prTotal)}
          </span>
        </div>
        {prTotal > 0 && (
          <div className="text-sm">
            <span className="text-secondary-600">After PR:</span>{' '}
            <span
              className={`font-semibold ${
                isBudgetExceeded ? 'text-red-600' : 'text-secondary-900'
              }`}
            >
              {formatIDR(wbsRemainingBudget - prTotal)}
            </span>
          </div>
        )}
      </div>

      {/* Budget exceeded warning */}
      {isBudgetExceeded && (
        <div className="rounded-md bg-red-50 p-3 text-sm text-red-700" role="alert">
          PR total exceeds WBS remaining budget by{' '}
          <strong>{formatIDR(prTotal - wbsRemainingBudget)}</strong>. Reduce quantities or
          request a budget increase.
        </div>
      )}

      {/* BOQ lines table */}
      <Table aria-label="Available BOQ lines for PR">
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

      {/* Selection summary */}
      {prTotal > 0 && (
        <div className="flex items-center justify-between rounded-lg border border-primary-200 bg-primary-50 px-4 py-3">
          <span className="text-sm text-primary-700">
            {Object.values(quantities).filter((q) => q > 0).length} item(s) selected
          </span>
          <span className="text-lg font-semibold text-primary-900">
            Total: {formatIDR(prTotal)}
          </span>
        </div>
      )}
    </div>
  );
}
