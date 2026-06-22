import { useState, useMemo, useCallback, useEffect } from 'react';
import {
  useReactTable,
  getCoreRowModel,
  getFilteredRowModel,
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
  Button,
  Badge,
  Input,
  Select,
  Modal,
} from '@/components/ui';
import { useForm } from 'react-hook-form';
import { zodResolver } from '@hookform/resolvers/zod';
import { getApiErrorMessage } from '@/lib/api';
import { useMasterMaterials } from '@/features/master-materials/hooks/use-master-materials';
import type { MasterMaterial } from '@/features/master-materials/types';
import { useBOQLines, useCreateBOQLine, useDeleteBOQLine } from '../hooks/use-boq-lines';
import { createBOQLineSchema, type CreateBOQLineFormValues } from '../schemas/boq-line-schema';
import type { BOQLine, BOQCategory } from '../types/boq';
import { BOQImportDialog } from './boq-import-dialog';

interface BOQManagementTableProps {
  projectId: string;
  wbsId: string;
}

const CATEGORY_OPTIONS = [
  { value: '', label: 'All Categories' },
  { value: 'labor', label: 'Labor' },
  { value: 'material', label: 'Material' },
  { value: 'equipment', label: 'Equipment' },
  { value: 'subcontract', label: 'Subcontract' },
  { value: 'other', label: 'Other' },
];

const CATEGORY_FORM_OPTIONS = CATEGORY_OPTIONS.filter((o) => o.value !== '');
const MASTER_MATERIAL_PAGE_SIZE = 100;
const EMPTY_BOQ_LINES: BOQLine[] = [];
const EMPTY_MASTER_MATERIALS: MasterMaterial[] = [];

const DEFAULT_CREATE_BOQ_LINE_VALUES: CreateBOQLineFormValues = {
  masterMaterialId: '',
  itemDescription: '',
  category: 'material',
  quantity: 0,
  unit: '',
  unitPrice: 0,
};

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

function formatMoney(value: number, currency = 'IDR'): string {
  return new Intl.NumberFormat('id-ID', {
    style: 'currency',
    currency,
    minimumFractionDigits: 0,
    maximumFractionDigits: 0,
  }).format(value);
}

function getStatusBadgeVariant(status: string): 'success' | 'warning' | 'danger' | 'default' {
  switch (status) {
    case 'active':
      return 'success';
    case 'consumed':
      return 'warning';
    case 'cancelled':
      return 'danger';
    default:
      return 'default';
  }
}

function formatMasterMaterialOption(material: MasterMaterial): string {
  return `${material.materialCode} - ${material.materialName}`;
}

function getMaterialDetailText(material: MasterMaterial): string {
  const category = material.subcategory
    ? `${material.category} / ${material.subcategory}`
    : material.category;
  const specification = material.specification ? ` | Spec: ${material.specification}` : '';
  const referencePrice =
    material.referencePrice > 0
      ? ` | Reference: ${formatMoney(material.referencePrice, material.currency)}`
      : '';

  return `Category: ${category} | Unit: ${material.unit}${referencePrice}${specification}`;
}

const columnHelper = createColumnHelper<BOQLine>();

export function BOQManagementTable({ projectId, wbsId }: BOQManagementTableProps) {
  const { data: boqSummary, isLoading } = useBOQLines(projectId, wbsId);
  const createLine = useCreateBOQLine(projectId, wbsId);
  const deleteLine = useDeleteBOQLine(projectId, wbsId);

  const [categoryFilter, setCategoryFilter] = useState('');
  const [searchText, setSearchText] = useState('');
  const [isCreateModalOpen, setIsCreateModalOpen] = useState(false);
  const [isImportModalOpen, setIsImportModalOpen] = useState(false);
  const [deleteConfirmId, setDeleteConfirmId] = useState<string | null>(null);

  const lines = boqSummary?.lines ?? EMPTY_BOQ_LINES;
  const totalBOQValue = boqSummary?.totalBOQValue ?? 0;
  const allocatedBudget = boqSummary?.allocatedBudget ?? 0;
  const isOverBudget = boqSummary?.isOverBudget ?? false;
  const overBudgetAmount = boqSummary?.overBudgetAmount ?? 0;

  // Filter lines by category and search text
  const filteredLines = useMemo(() => {
    let result = lines;
    if (categoryFilter) {
      result = result.filter((line) => line.category === categoryFilter);
    }
    if (searchText.trim()) {
      const search = searchText.toLowerCase().trim();
      result = result.filter((line) =>
        line.itemDescription.toLowerCase().includes(search),
      );
    }
    return result;
  }, [lines, categoryFilter, searchText]);

  const columns = useMemo(
    () => [
      columnHelper.accessor('itemDescription', {
        header: 'Item Description',
        cell: (info) => (
          <span className="max-w-xs truncate" title={info.getValue()}>
            {info.getValue()}
          </span>
        ),
      }),
      columnHelper.accessor('category', {
        header: 'Category',
        cell: (info) => (
          <Badge variant="info" size="sm">
            {info.getValue()}
          </Badge>
        ),
      }),
      columnHelper.accessor('quantity', {
        header: 'Quantity',
        cell: (info) => info.getValue().toLocaleString('id-ID'),
      }),
      columnHelper.accessor('unit', {
        header: 'Unit',
        cell: (info) => info.getValue(),
      }),
      columnHelper.accessor('unitPrice', {
        header: 'Unit Price',
        cell: (info) => formatIDR(info.getValue()),
      }),
      columnHelper.accessor('totalPrice', {
        header: 'Total Price',
        cell: (info) => (
          <span className="font-medium">{formatIDR(info.getValue())}</span>
        ),
      }),
      columnHelper.accessor('procuredQuantity', {
        header: 'Procured Qty',
        cell: (info) => info.getValue().toLocaleString('id-ID'),
      }),
      columnHelper.accessor('remainingQuantity', {
        header: 'Remaining Qty',
        cell: (info) => {
          const value = info.getValue();
          return (
            <span className={value <= 0 ? 'text-red-600 font-medium' : ''}>
              {value.toLocaleString('id-ID')}
            </span>
          );
        },
      }),
      columnHelper.accessor('status', {
        header: 'Status',
        cell: (info) => (
          <Badge variant={getStatusBadgeVariant(info.getValue())} size="sm">
            {info.getValue()}
          </Badge>
        ),
      }),
      columnHelper.display({
        id: 'actions',
        header: 'Actions',
        cell: (info) => (
          <Button
            variant="danger"
            size="sm"
            onClick={() => setDeleteConfirmId(info.row.original.id)}
            disabled={deleteLine.isPending}
            aria-label={`Delete ${info.row.original.itemDescription}`}
          >
            Delete
          </Button>
        ),
      }),
    ],
    [deleteLine.isPending],
  );

  const table = useReactTable({
    data: filteredLines,
    columns,
    getCoreRowModel: getCoreRowModel(),
    getFilteredRowModel: getFilteredRowModel(),
  });

  const handleDelete = useCallback(
    (lineId: string) => {
      deleteLine.mutate(lineId, {
        onSuccess: () => setDeleteConfirmId(null),
      });
    },
    [deleteLine],
  );

  const handleCloseCreateModal = useCallback(() => {
    createLine.reset();
    setIsCreateModalOpen(false);
  }, [createLine]);

  if (isLoading) {
    return (
      <div className="flex items-center justify-center py-8 text-secondary-500">
        Loading BOQ lines...
      </div>
    );
  }

  return (
    <div className="space-y-4">
      {/* Budget summary header with overbudget warning */}
      <div
        className={`flex flex-wrap items-center gap-4 rounded-lg border px-4 py-3 ${
          isOverBudget
            ? 'border-red-300 bg-red-50'
            : 'border-secondary-200 bg-secondary-50'
        }`}
      >
        <div className="text-sm">
          <span className="text-secondary-600">BOQ Total:</span>{' '}
          <span className="font-semibold text-secondary-900">
            {formatIDR(totalBOQValue)}
          </span>
        </div>
        <div className="text-sm">
          <span className="text-secondary-600">WBS Allocation:</span>{' '}
          <span className="font-semibold text-secondary-900">
            {formatIDR(allocatedBudget)}
          </span>
        </div>
        {isOverBudget && (
          <div className="text-sm font-semibold text-red-700" role="alert">
            Warning: Over budget by {formatIDR(overBudgetAmount)}
          </div>
        )}
      </div>

      {/* Toolbar: search, filter, add button */}
      <div className="flex flex-wrap items-end gap-3">
        <div className="w-64">
          <Input
            placeholder="Search item description..."
            value={searchText}
            onChange={(e) => setSearchText(e.target.value)}
            aria-label="Search BOQ items"
          />
        </div>
        <div className="w-48">
          <Select
            options={CATEGORY_OPTIONS}
            value={categoryFilter}
            onChange={(e) => setCategoryFilter(e.target.value)}
            aria-label="Filter by category"
          />
        </div>
        <div className="ml-auto flex flex-wrap gap-2">
          <Button variant="outline" onClick={() => setIsImportModalOpen(true)}>
            Import JSON
          </Button>
          <Button onClick={() => setIsCreateModalOpen(true)}>
            Add BOQ Line
          </Button>
        </div>
      </div>

      {/* BOQ table */}
      {filteredLines.length === 0 ? (
        <div className="py-8 text-center text-secondary-500">
          {lines.length === 0
            ? 'No BOQ lines found. Add a new line to get started.'
            : 'No BOQ lines match the current filters.'}
        </div>
      ) : (
        <Table aria-label="BOQ management table">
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

      {/* Create BOQ line modal */}
      <CreateBOQLineModal
        isOpen={isCreateModalOpen}
        onClose={handleCloseCreateModal}
        onSubmit={(values) => {
          createLine.mutate(
            {
              itemDescription: values.itemDescription,
              masterMaterialId: values.masterMaterialId,
              category: values.category as BOQCategory,
              quantity: values.quantity,
              unit: values.unit,
              unitPrice: values.unitPrice,
            },
            {
              onSuccess: handleCloseCreateModal,
            },
          );
        }}
        isSubmitting={createLine.isPending}
        serverError={
          createLine.error
            ? getApiErrorMessage(createLine.error, 'Failed to create BOQ line.')
            : undefined
        }
      />

      <BOQImportDialog
        projectId={projectId}
        wbsId={wbsId}
        isOpen={isImportModalOpen}
        onClose={() => setIsImportModalOpen(false)}
      />

      {/* Delete confirmation modal */}
      <Modal
        isOpen={!!deleteConfirmId}
        onClose={() => setDeleteConfirmId(null)}
        title="Confirm Delete"
        size="sm"
      >
        <div className="space-y-4">
          <p className="text-sm text-secondary-700">
            Are you sure you want to delete this BOQ line? This action cannot be undone.
          </p>
          <div className="flex justify-end gap-2">
            <Button variant="outline" onClick={() => setDeleteConfirmId(null)}>
              Cancel
            </Button>
            <Button
              variant="danger"
              isLoading={deleteLine.isPending}
              onClick={() => deleteConfirmId && handleDelete(deleteConfirmId)}
            >
              Delete
            </Button>
          </div>
        </div>
      </Modal>
    </div>
  );
}

// --- Create BOQ Line Modal ---

interface CreateBOQLineModalProps {
  isOpen: boolean;
  onClose: () => void;
  onSubmit: (values: CreateBOQLineFormValues) => void;
  isSubmitting: boolean;
  serverError?: string | undefined;
}

function CreateBOQLineModal({
  isOpen,
  onClose,
  onSubmit,
  isSubmitting,
  serverError,
}: CreateBOQLineModalProps) {
  const [selectedMaterialId, setSelectedMaterialId] = useState('');
  const [materialSearch, setMaterialSearch] = useState('');
  const masterMaterialParams = useMemo(
    () => ({
      page: 1,
      pageSize: MASTER_MATERIAL_PAGE_SIZE,
      active: 'active' as const,
      search: materialSearch.trim(),
    }),
    [materialSearch],
  );
  const {
    data: masterMaterialsResponse,
    isLoading: isMasterMaterialsLoading,
    isError: isMasterMaterialsError,
  } = useMasterMaterials(masterMaterialParams);

  const masterMaterials = masterMaterialsResponse?.data ?? EMPTY_MASTER_MATERIALS;
  const selectedMaterial = masterMaterials.find((material) => material.id === selectedMaterialId);
  const masterMaterialOptions = useMemo(
    () =>
      masterMaterials.map((material) => ({
        value: material.id,
        label: formatMasterMaterialOption(material),
      })),
    [masterMaterials],
  );

  const {
    register,
    handleSubmit,
    reset,
    setValue,
    watch,
    formState: { errors },
  } = useForm<CreateBOQLineFormValues>({
    resolver: zodResolver(createBOQLineSchema),
    defaultValues: DEFAULT_CREATE_BOQ_LINE_VALUES,
  });
  const quantity = watch('quantity');
  const unitPrice = watch('unitPrice');
  const estimatedTotal =
    Number.isFinite(quantity) && Number.isFinite(unitPrice)
      ? quantity * unitPrice
      : 0;

  useEffect(() => {
    if (!isOpen) {
      setSelectedMaterialId('');
      setMaterialSearch('');
      reset(DEFAULT_CREATE_BOQ_LINE_VALUES);
    }
  }, [isOpen, reset]);

  const handleClose = () => {
    setSelectedMaterialId('');
    setMaterialSearch('');
    reset(DEFAULT_CREATE_BOQ_LINE_VALUES);
    onClose();
  };

  const handleMaterialChange = (materialId: string) => {
    setSelectedMaterialId(materialId);
    const material = masterMaterials.find((candidate) => candidate.id === materialId);

    setValue('masterMaterialId', materialId, { shouldDirty: true, shouldValidate: true });
    setValue('category', 'material', { shouldDirty: true, shouldValidate: true });

    if (!material) {
      setValue('itemDescription', '', { shouldDirty: true, shouldValidate: true });
      setValue('unit', '', { shouldDirty: true, shouldValidate: true });
      setValue('unitPrice', 0, { shouldDirty: true, shouldValidate: true });
      return;
    }

    setValue('itemDescription', material.materialName, { shouldDirty: true, shouldValidate: true });
    setValue('unit', material.unit, { shouldDirty: true, shouldValidate: true });
    if (material.referencePrice > 0) {
      setValue('unitPrice', material.referencePrice, { shouldDirty: true, shouldValidate: true });
    }
  };

  const handleFormSubmit = (values: CreateBOQLineFormValues) => {
    onSubmit(values);
  };

  const materialSelectPlaceholder = isMasterMaterialsLoading
    ? 'Loading master materials...'
    : isMasterMaterialsError
      ? 'Unable to load master materials'
      : masterMaterials.length === 0
        ? 'No active master materials found'
        : 'Select master material';

  const materialHelperText = selectedMaterial
    ? getMaterialDetailText(selectedMaterial)
    : 'BOQ item description and unit are populated from master material.';
  const unitPriceHelperText =
    selectedMaterial && selectedMaterial.referencePrice > 0
      ? `Auto-filled from master material reference price (${formatMoney(
          selectedMaterial.referencePrice,
          selectedMaterial.currency,
        )}). Adjust if this BOQ estimate needs a different price.`
      : 'No reference price is available for this master material. Enter the BOQ unit price manually.';

  return (
    <Modal isOpen={isOpen} onClose={handleClose} title="Add BOQ Line" size="md">
      <form onSubmit={handleSubmit(handleFormSubmit)} className="space-y-4">
        {serverError && (
          <div className="rounded-md border border-red-200 bg-red-50 px-3 py-2 text-sm text-red-700" role="alert">
            {serverError}
          </div>
        )}

        <Input
          label="Search Master Material"
          value={materialSearch}
          onChange={(event) => setMaterialSearch(event.target.value)}
          placeholder="Search code, material, category, or specification"
        />

        <Select
          label="Master Material"
          value={selectedMaterialId}
          options={masterMaterialOptions}
          placeholder={materialSelectPlaceholder}
          helperText={materialHelperText}
          error={errors.masterMaterialId?.message}
          disabled={isMasterMaterialsLoading || isMasterMaterialsError || masterMaterials.length === 0}
          onChange={(event) => handleMaterialChange(event.target.value)}
        />

        <Input
          label="Item Description"
          {...register('itemDescription')}
          error={errors.itemDescription?.message}
          helperText="Auto-filled from the selected master material."
          placeholder="Select master material first"
          readOnly
        />

        <Select
          label="Category"
          options={CATEGORY_FORM_OPTIONS}
          {...register('category')}
          error={errors.category?.message}
        />

        <div className="grid grid-cols-2 gap-4">
          <Input
            label="Quantity"
            type="number"
            step="any"
            {...register('quantity', { valueAsNumber: true })}
            error={errors.quantity?.message}
            placeholder="0"
          />
          <Input
            label="Unit"
            {...register('unit')}
            error={errors.unit?.message}
            helperText="Auto-filled from master material."
            placeholder="Select master material first"
            readOnly
          />
        </div>

        <Input
          label="Unit Price (IDR)"
          type="number"
          step="any"
          {...register('unitPrice', { valueAsNumber: true })}
          error={errors.unitPrice?.message}
          helperText={unitPriceHelperText}
          placeholder="0"
        />

        <div className="rounded-md border border-secondary-200 bg-secondary-50 px-3 py-2 text-sm">
          <span className="text-secondary-600">Estimated Total:</span>{' '}
          <span className="font-semibold text-secondary-900">
            {formatIDR(estimatedTotal)}
          </span>
        </div>

        <div className="flex justify-end gap-2 pt-2">
          <Button type="button" variant="outline" onClick={handleClose}>
            Cancel
          </Button>
          <Button
            type="submit"
            isLoading={isSubmitting}
            disabled={!selectedMaterialId || isSubmitting || isMasterMaterialsLoading || isMasterMaterialsError}
          >
            Add Line
          </Button>
        </div>
      </form>
    </Modal>
  );
}
