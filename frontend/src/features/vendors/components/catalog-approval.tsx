import { useEffect, useState } from 'react';
import { useForm } from 'react-hook-form';
import { zodResolver } from '@hookform/resolvers/zod';
import {
  Button,
  Badge,
  Input,
  Select,
  Modal,
  Table,
  TableHeader,
  TableBody,
  TableRow,
  TableHead,
  TableCell,
} from '@/components/ui';
import { useCatalogItems, useApproveCatalogItem, useRejectCatalogItem } from '../hooks/use-vendor-catalog';
import {
  approveCatalogItemSchema,
  rejectCatalogItemSchema,
  type ApproveCatalogItemFormValues,
  type RejectCatalogItemFormValues,
} from '../schemas/vendor-schema';
import type { CatalogItem, CatalogItemStatus, CatalogItemType, CatalogListQueryParams } from '../types';

const statusVariant: Record<CatalogItemStatus, 'default' | 'success' | 'danger' | 'info'> = {
  draft: 'info',
  submitted: 'default',
  approved: 'success',
  rejected: 'danger',
};

const statusLabel: Record<CatalogItemStatus, string> = {
  draft: 'Draft',
  submitted: 'Submitted',
  approved: 'Approved',
  rejected: 'Rejected',
};

interface CatalogApprovalProps {
  vendorId?: string;
  title?: string;
  description?: string;
  pageSize?: number;
  showHeader?: boolean;
  showVendorColumn?: boolean;
}

export function CatalogApproval({
  vendorId,
  title = 'Catalog Approval',
  description,
  pageSize = 10,
  showHeader = true,
  showVendorColumn = vendorId === undefined,
}: CatalogApprovalProps) {
  const [params, setParams] = useState<CatalogListQueryParams>({
    page: 1,
    pageSize,
    search: '',
    status: undefined,
    itemType: undefined,
    vendorId,
  });

  const [approvingItem, setApprovingItem] = useState<CatalogItem | undefined>(undefined);
  const [rejectingItem, setRejectingItem] = useState<CatalogItem | undefined>(undefined);

  const { data, isLoading } = useCatalogItems(params);
  const emptyStateColSpan = showVendorColumn ? 7 : 6;

  useEffect(() => {
    setParams((prev) => {
      if (prev.pageSize === pageSize && prev.vendorId === vendorId) {
        return prev;
      }

      return { ...prev, page: 1, pageSize, vendorId };
    });
  }, [pageSize, vendorId]);

  const handleSearch = (value: string) => {
    setParams((prev) => ({ ...prev, search: value, page: 1 }));
  };

  const handleStatusFilter = (value: string) => {
    setParams((prev) => ({
      ...prev,
      status: value === '' ? undefined : (value as CatalogItemStatus),
      page: 1,
    }));
  };

  const handleTypeFilter = (value: string) => {
    setParams((prev) => ({
      ...prev,
      itemType: value === '' ? undefined : (value as CatalogItemType),
      page: 1,
    }));
  };

  return (
    <div className="space-y-4">
      {showHeader && (
        <div>
          <h2 className="text-lg font-semibold text-secondary-900">{title}</h2>
          {description && <p className="mt-1 text-sm text-secondary-500">{description}</p>}
        </div>
      )}

      <div className="flex flex-wrap items-center gap-3">
        <div className="w-64">
          <Input
            placeholder="Search catalog items..."
            value={params.search ?? ''}
            onChange={(event) => handleSearch(event.target.value)}
          />
        </div>
        <div className="w-40">
          <Select
            options={[
              { value: '', label: 'All Statuses' },
              { value: 'submitted', label: 'Submitted' },
              { value: 'approved', label: 'Approved' },
              { value: 'rejected', label: 'Rejected' },
            ]}
            value={params.status ?? ''}
            onChange={(event) => handleStatusFilter(event.target.value)}
          />
        </div>
        <div className="w-40">
          <Select
            options={[
              { value: '', label: 'All Types' },
              { value: 'material', label: 'Material' },
              { value: 'service', label: 'Service' },
            ]}
            value={params.itemType ?? ''}
            onChange={(event) => handleTypeFilter(event.target.value)}
          />
        </div>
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
                {showVendorColumn && <TableHead>Vendor</TableHead>}
                <TableHead>Type</TableHead>
                <TableHead>Category</TableHead>
                <TableHead>Name</TableHead>
                <TableHead>Status</TableHead>
                <TableHead>UNSPSC</TableHead>
                <TableHead>Actions</TableHead>
              </TableRow>
            </TableHeader>
            <TableBody>
              {data?.data.map((item) => (
                <TableRow key={item.id}>
                  {showVendorColumn && <TableCell className="text-sm">{item.vendorName ?? '-'}</TableCell>}
                  <TableCell>
                    <Badge variant="info" size="sm">
                      {item.itemType}
                    </Badge>
                  </TableCell>
                  <TableCell className="text-sm">{item.category}</TableCell>
                  <TableCell className="text-sm font-medium">{item.name}</TableCell>
                  <TableCell>
                    <Badge variant={statusVariant[item.status]}>
                      {statusLabel[item.status]}
                    </Badge>
                  </TableCell>
                  <TableCell className="text-sm">{item.unspscCode ?? '-'}</TableCell>
                  <TableCell>
                    {item.status === 'submitted' && (
                      <div className="flex gap-1">
                        <Button
                          variant="ghost"
                          size="sm"
                          onClick={() => setApprovingItem(item)}
                        >
                          Approve
                        </Button>
                        <Button
                          variant="ghost"
                          size="sm"
                          onClick={() => setRejectingItem(item)}
                        >
                          Reject
                        </Button>
                      </div>
                    )}
                  </TableCell>
                </TableRow>
              ))}
              {data?.data.length === 0 && (
                <TableRow>
                  <TableCell colSpan={emptyStateColSpan} className="text-center text-secondary-500">
                    No catalog items found.
                  </TableCell>
                </TableRow>
              )}
            </TableBody>
          </Table>

          {data?.pagination && (
            <div className="flex items-center justify-between">
              <p className="text-sm text-secondary-600">
                Showing {data.data.length} of {data.pagination.totalItems} items
              </p>
              <div className="flex gap-2">
                <Button
                  variant="outline"
                  size="sm"
                  disabled={!data.pagination.hasPrevious}
                  onClick={() => setParams((prev) => ({ ...prev, page: (prev.page ?? 1) - 1 }))}
                >
                  Previous
                </Button>
                <Button
                  variant="outline"
                  size="sm"
                  disabled={!data.pagination.hasNext}
                  onClick={() => setParams((prev) => ({ ...prev, page: (prev.page ?? 1) + 1 }))}
                >
                  Next
                </Button>
              </div>
            </div>
          )}
        </>
      )}

      {approvingItem && (
        <CatalogApproveModal
          item={approvingItem}
          onClose={() => setApprovingItem(undefined)}
        />
      )}

      {rejectingItem && (
        <CatalogRejectModal
          item={rejectingItem}
          onClose={() => setRejectingItem(undefined)}
        />
      )}
    </div>
  );
}

interface CatalogApproveModalProps {
  item: CatalogItem;
  onClose: () => void;
}

function CatalogApproveModal({ item, onClose }: CatalogApproveModalProps) {
  const approveMutation = useApproveCatalogItem(item.id);

  const {
    register,
    handleSubmit,
    formState: { errors },
  } = useForm<ApproveCatalogItemFormValues>({
    resolver: zodResolver(approveCatalogItemSchema),
    defaultValues: {
      unspscCode: '',
      internalCategory: '',
    },
  });

  const onSubmit = (data: ApproveCatalogItemFormValues) => {
    approveMutation.mutate(
      {
        unspscCode: data.unspscCode || undefined,
        internalCategory: data.internalCategory || undefined,
      },
      { onSuccess: () => onClose() },
    );
  };

  return (
    <Modal isOpen onClose={onClose} title="Approve Catalog Item" size="md">
      <form onSubmit={handleSubmit(onSubmit)} className="space-y-4">
        <div className="rounded-md bg-secondary-50 p-3">
          <p className="text-sm text-secondary-700">
            <strong>Name:</strong> {item.name}
          </p>
          <p className="text-sm text-secondary-700">
            <strong>Category:</strong> {item.category}
            {item.subcategory && ` / ${item.subcategory}`}
          </p>
          <p className="text-sm text-secondary-700">
            <strong>Type:</strong> {item.itemType}
          </p>
          {item.specification && (
            <p className="mt-1 text-sm text-secondary-600">
              <strong>Specification:</strong> {item.specification}
            </p>
          )}
          {item.brand && (
            <p className="text-sm text-secondary-600">
              <strong>Brand:</strong> {item.brand}
            </p>
          )}
        </div>

        <Input
          label="UNSPSC Code (optional)"
          placeholder="e.g., 30101500"
          error={errors.unspscCode?.message}
          {...register('unspscCode')}
        />

        <Input
          label="Internal Category (optional)"
          placeholder="Map to internal category"
          error={errors.internalCategory?.message}
          {...register('internalCategory')}
        />

        <div className="flex justify-end gap-2 pt-2">
          <Button type="button" variant="outline" onClick={onClose}>
            Cancel
          </Button>
          <Button type="submit" disabled={approveMutation.isPending}>
            {approveMutation.isPending ? 'Approving...' : 'Approve Item'}
          </Button>
        </div>
      </form>
    </Modal>
  );
}

interface CatalogRejectModalProps {
  item: CatalogItem;
  onClose: () => void;
}

function CatalogRejectModal({ item, onClose }: CatalogRejectModalProps) {
  const rejectMutation = useRejectCatalogItem(item.id);

  const {
    register,
    handleSubmit,
    formState: { errors },
  } = useForm<RejectCatalogItemFormValues>({
    resolver: zodResolver(rejectCatalogItemSchema),
    defaultValues: {
      reason: '',
    },
  });

  const onSubmit = (data: RejectCatalogItemFormValues) => {
    rejectMutation.mutate(
      { reason: data.reason },
      { onSuccess: () => onClose() },
    );
  };

  return (
    <Modal isOpen onClose={onClose} title="Reject Catalog Item" size="md">
      <form onSubmit={handleSubmit(onSubmit)} className="space-y-4">
        <div className="rounded-md bg-secondary-50 p-3">
          <p className="text-sm text-secondary-700">
            <strong>Name:</strong> {item.name}
          </p>
          <p className="text-sm text-secondary-700">
            <strong>Category:</strong> {item.category}
            {item.subcategory && ` / ${item.subcategory}`}
          </p>
          <p className="text-sm text-secondary-700">
            <strong>Type:</strong> {item.itemType}
          </p>
        </div>

        <Input
          label="Rejection Reason"
          placeholder="Provide reason for rejection (min 10 characters)"
          error={errors.reason?.message}
          {...register('reason')}
        />

        <div className="flex justify-end gap-2 pt-2">
          <Button type="button" variant="outline" onClick={onClose}>
            Cancel
          </Button>
          <Button type="submit" disabled={rejectMutation.isPending}>
            {rejectMutation.isPending ? 'Rejecting...' : 'Reject Item'}
          </Button>
        </div>
      </form>
    </Modal>
  );
}
