import { useState } from 'react';
import { useForm } from 'react-hook-form';
import { zodResolver } from '@hookform/resolvers/zod';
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
import { getApiErrorMessage } from '@/lib/api';
import { formatLocaleDate, formatRelativeDate } from '@/lib/utils';
import { PageHeader } from '@/components/shared/operational-layout';
import { InvoiceStatusBadge } from '@/features/invoices/components/invoice-status-badge';
import { createInvoiceSchema, type CreateInvoiceFormValues } from '@/features/invoices/schemas/invoice-schema';
import { useCreateInvoice, useInvoices } from '@/features/invoices/hooks/use-invoices';
import { NotificationFullList } from '@/features/notifications/components/notification-full-list';
import { NotificationPreferences } from '@/features/notifications/components/notification-preferences';
import { useNotifications } from '@/features/notifications/hooks/use-notifications';
import { POStatusBadge } from '@/features/orders/components/po-status-badge';
import { useAcknowledgePO, usePurchaseOrders } from '@/features/orders/hooks/use-purchase-orders';
import type { PurchaseOrder } from '@/features/orders/types';
import { CatalogManagement } from './catalog-management';

interface VendorWorkspaceProps {
  vendorId: string;
}

type OrderStatusFilter = 'all' | 'issued' | 'acknowledged' | 'partially_delivered' | 'fully_delivered' | 'closed';

const orderStatusOptions = [
  { value: 'all', label: 'All statuses' },
  { value: 'issued', label: 'Issued' },
  { value: 'acknowledged', label: 'Acknowledged' },
  { value: 'partially_delivered', label: 'Partially Delivered' },
  { value: 'fully_delivered', label: 'Fully Delivered' },
  { value: 'closed', label: 'Closed' },
];

const sourcingEventTypes = new Set(['rfq_invitation', 'bid_deadline_reminder', 'escalation']);

export function VendorCatalogWorkspace({ vendorId }: VendorWorkspaceProps) {
  return (
    <div className="space-y-5">
      <PageHeader
        eyebrow="Vendor Portal"
        title="Catalog"
        description="Maintain material and service offerings that procurement can review and use for sourcing."
      />
      <CatalogManagement vendorId={vendorId} />
    </div>
  );
}

export function VendorOrdersWorkspace({ vendorId }: VendorWorkspaceProps) {
  const [statusFilter, setStatusFilter] = useState<OrderStatusFilter>('all');
  const { data, isLoading } = usePurchaseOrders({ vendorId, pageSize: 100 });

  const purchaseOrders = data?.data ?? [];
  const filteredOrders =
    statusFilter === 'all'
      ? purchaseOrders
      : purchaseOrders.filter((order) => order.status === statusFilter);

  return (
    <div className="space-y-5">
      <PageHeader
        eyebrow="Vendor Portal"
        title="Purchase Orders"
        description="Review issued purchase orders, acknowledge receipt, and track fulfillment status."
      />

      <Card>
        <CardHeader>
          <div className="flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between">
            <CardTitle>Order Inbox</CardTitle>
            <div className="w-full sm:w-56">
              <Select
                aria-label="Filter purchase orders by status"
                options={orderStatusOptions}
                value={statusFilter}
                onChange={(event) => setStatusFilter(event.target.value as OrderStatusFilter)}
              />
            </div>
          </div>
        </CardHeader>
        <CardContent>
          {isLoading ? (
            <div className="flex justify-center py-8">
              <div className="h-6 w-6 animate-spin rounded-full border-4 border-primary-600 border-t-transparent" />
            </div>
          ) : (
            <div className="overflow-x-auto">
              <Table>
                <TableHeader>
                  <TableRow>
                    <TableHead>PO Number</TableHead>
                    <TableHead>Project</TableHead>
                    <TableHead className="text-right">Value</TableHead>
                    <TableHead>Status</TableHead>
                    <TableHead>Issued</TableHead>
                    <TableHead className="text-right">Action</TableHead>
                  </TableRow>
                </TableHeader>
                <TableBody>
                  {filteredOrders.map((order) => (
                    <TableRow key={order.id}>
                      <TableCell className="font-mono text-sm">{order.poNumber}</TableCell>
                      <TableCell className="font-mono text-sm">{order.projectCode ?? '-'}</TableCell>
                      <TableCell className="text-right text-sm">{formatCurrency(order.grandTotal, order.currency)}</TableCell>
                      <TableCell><POStatusBadge status={order.status} /></TableCell>
                      <TableCell className="text-sm text-secondary-600">
                        {order.issuedAt ? formatLocaleDate(order.issuedAt) : '-'}
                      </TableCell>
                      <TableCell className="text-right">
                        <VendorOrderAction order={order} />
                      </TableCell>
                    </TableRow>
                  ))}
                  {filteredOrders.length === 0 && (
                    <TableRow>
                      <TableCell colSpan={6} className="py-8 text-center text-sm text-secondary-500">
                        No purchase orders found for this filter.
                      </TableCell>
                    </TableRow>
                  )}
                </TableBody>
              </Table>
            </div>
          )}
        </CardContent>
      </Card>
    </div>
  );
}

export function VendorInvoicesWorkspace({ vendorId }: VendorWorkspaceProps) {
  const [showSubmitForm, setShowSubmitForm] = useState(false);
  const { data, isLoading } = useInvoices({ vendorId, pageSize: 100 });

  const invoices = data?.data ?? [];

  return (
    <div className="space-y-5">
      <PageHeader
        eyebrow="Vendor Portal"
        title="Invoices"
        description="Submit PO-based invoices and monitor verification, payment approval, and paid status."
        actions={
          <Button type="button" onClick={() => setShowSubmitForm((current) => !current)}>
            {showSubmitForm ? 'Close Form' : 'Submit Invoice'}
          </Button>
        }
      />

      {showSubmitForm && (
        <VendorInvoiceSubmitForm
          vendorId={vendorId}
          onSubmitted={() => setShowSubmitForm(false)}
          onCancel={() => setShowSubmitForm(false)}
        />
      )}

      <Card>
        <CardHeader>
          <CardTitle>Invoice History</CardTitle>
        </CardHeader>
        <CardContent>
          {isLoading ? (
            <div className="flex justify-center py-8">
              <div className="h-6 w-6 animate-spin rounded-full border-4 border-primary-600 border-t-transparent" />
            </div>
          ) : (
            <div className="overflow-x-auto">
              <Table>
                <TableHeader>
                  <TableRow>
                    <TableHead>Invoice No.</TableHead>
                    <TableHead>PO / Contract</TableHead>
                    <TableHead>Type</TableHead>
                    <TableHead className="text-right">Total</TableHead>
                    <TableHead>Status</TableHead>
                    <TableHead>Date</TableHead>
                  </TableRow>
                </TableHeader>
                <TableBody>
                  {invoices.map((invoice) => (
                    <TableRow key={invoice.id}>
                      <TableCell className="font-mono text-sm">{invoice.invoiceNumber}</TableCell>
                      <TableCell className="font-mono text-sm">{invoice.poNumber ?? invoice.contractNumber ?? '-'}</TableCell>
                      <TableCell className="text-sm capitalize">{invoice.invoiceType}</TableCell>
                      <TableCell className="text-right text-sm">{formatCurrency(invoice.totalValue, invoice.currency)}</TableCell>
                      <TableCell><InvoiceStatusBadge status={invoice.status} /></TableCell>
                      <TableCell className="text-sm text-secondary-600">{formatLocaleDate(invoice.invoiceDate)}</TableCell>
                    </TableRow>
                  ))}
                  {invoices.length === 0 && (
                    <TableRow>
                      <TableCell colSpan={6} className="py-8 text-center text-sm text-secondary-500">
                        No invoices submitted yet.
                      </TableCell>
                    </TableRow>
                  )}
                </TableBody>
              </Table>
            </div>
          )}
        </CardContent>
      </Card>
    </div>
  );
}

export function VendorSourcingWorkspace() {
  const { data: notifications, isLoading } = useNotifications();
  const sourcingNotifications = (notifications ?? []).filter((notification) =>
    sourcingEventTypes.has(notification.eventType),
  );

  return (
    <div className="space-y-5">
      <PageHeader
        eyebrow="Vendor Portal"
        title="RFQ Invitations & Bids"
        description="Track sourcing invitations, bid deadlines, clarifications, and procurement follow-up."
      />

      <div className="grid gap-4 lg:grid-cols-3">
        <ProcessCard title="1. Invitation" description="Procurement sends an RFQ invitation to qualified vendors that match the sourcing need." />
        <ProcessCard title="2. Response" description="Vendor reviews scope, asks clarification when needed, then prepares technical and commercial response." />
        <ProcessCard title="3. Award Follow-Up" description="Submitted bids move through evaluation, award, PO, delivery, and invoice workflows." />
      </div>

      <Card>
        <CardHeader>
          <CardTitle>Sourcing Notifications</CardTitle>
        </CardHeader>
        <CardContent>
          {isLoading ? (
            <div className="flex justify-center py-8">
              <div className="h-6 w-6 animate-spin rounded-full border-4 border-primary-600 border-t-transparent" />
            </div>
          ) : sourcingNotifications.length === 0 ? (
            <div className="rounded-md border border-dashed border-secondary-300 p-6 text-center">
              <p className="text-sm text-secondary-500">
                No RFQ or bid notifications are active for this vendor account.
              </p>
            </div>
          ) : (
            <ul className="divide-y divide-secondary-100">
              {sourcingNotifications.map((notification) => (
                <li key={notification.id} className="py-3">
                  <div className="flex flex-col gap-2 sm:flex-row sm:items-start sm:justify-between">
                    <div>
                      <p className="text-sm font-medium text-secondary-900">{notification.title}</p>
                      <p className="mt-1 text-sm text-secondary-600">{notification.message}</p>
                    </div>
                    <Badge variant={notification.isRead ? 'default' : 'info'} size="sm">
                      {notification.isRead ? 'Read' : 'Unread'}
                    </Badge>
                  </div>
                  <p className="mt-1 text-xs text-secondary-400">{formatRelativeDate(notification.createdAt)}</p>
                </li>
              ))}
            </ul>
          )}
        </CardContent>
      </Card>
    </div>
  );
}

export function VendorNotificationsWorkspace() {
  return (
    <div className="space-y-5">
      <PageHeader
        eyebrow="Vendor Portal"
        title="Notifications"
        description="Read procurement updates and configure in-app or email notification preferences."
      />
      <NotificationFullList />
      <NotificationPreferences />
    </div>
  );
}

function VendorInvoiceSubmitForm({ vendorId, onSubmitted, onCancel }: VendorWorkspaceProps & { onSubmitted: () => void; onCancel: () => void }) {
  const createInvoice = useCreateInvoice();
  const { data: purchaseOrdersData, isLoading: isLoadingPurchaseOrders } = usePurchaseOrders({ vendorId, pageSize: 100 });
  const purchaseOrders = purchaseOrdersData?.data ?? [];
  const invoiceableOrders = purchaseOrders.filter((order) => !['draft', 'cancelled'].includes(order.status));

  const {
    register,
    handleSubmit,
    reset,
    setValue,
    formState: { errors },
  } = useForm<CreateInvoiceFormValues>({
    resolver: zodResolver(createInvoiceSchema),
    defaultValues: getDefaultInvoiceValues(vendorId),
  });

  const poField = register('poId');

  const onSubmit = (data: CreateInvoiceFormValues) => {
    createInvoice.mutate(
      {
        invoiceNumber: data.invoiceNumber,
        vendorId,
        invoiceType: 'material',
        poId: data.poId,
        invoiceDate: data.invoiceDate,
        dueDate: data.dueDate,
        subtotal: data.subtotal,
        taxAmount: data.taxAmount,
        totalValue: data.totalValue,
        taxInvoiceNumber: data.taxInvoiceNumber,
      },
      {
        onSuccess: () => {
          reset(getDefaultInvoiceValues(vendorId));
          onSubmitted();
        },
      },
    );
  };

  return (
    <Card>
      <CardHeader>
        <CardTitle>Submit PO Invoice</CardTitle>
      </CardHeader>
      <CardContent>
        <form onSubmit={handleSubmit(onSubmit)} className="space-y-5" noValidate>
          <input type="hidden" {...register('vendorId')} />
          <input type="hidden" {...register('invoiceType')} />

          <div className="grid gap-4 md:grid-cols-2">
            <Input
              label="Invoice Number *"
              placeholder="INV-2026-001"
              error={errors.invoiceNumber?.message}
              {...register('invoiceNumber')}
            />
            <Input
              label="Invoice Date *"
              type="date"
              error={errors.invoiceDate?.message}
              {...register('invoiceDate')}
            />
            <Select
              label="Purchase Order *"
              options={invoiceableOrders.map((order) => ({
                value: order.id,
                label: `${order.poNumber} - ${formatCurrency(order.grandTotal, order.currency)}`,
              }))}
              placeholder={isLoadingPurchaseOrders ? 'Loading purchase orders' : 'Select purchase order'}
              error={errors.poId?.message}
              {...poField}
              onChange={(event) => {
                poField.onChange(event);
                const selectedOrder = invoiceableOrders.find((order) => order.id === event.target.value);
                if (selectedOrder) {
                  setValue('subtotal', selectedOrder.grandTotal, { shouldValidate: true });
                  setValue('taxAmount', 0, { shouldValidate: true });
                  setValue('totalValue', selectedOrder.grandTotal, { shouldValidate: true });
                }
              }}
            />
            <Input
              label="Due Date"
              type="date"
              error={errors.dueDate?.message}
              {...register('dueDate')}
            />
            <Input
              label="Subtotal *"
              type="number"
              step="0.01"
              error={errors.subtotal?.message}
              {...register('subtotal', { valueAsNumber: true })}
            />
            <Input
              label="Tax Amount *"
              type="number"
              step="0.01"
              error={errors.taxAmount?.message}
              {...register('taxAmount', { valueAsNumber: true })}
            />
            <Input
              label="Total Value *"
              type="number"
              step="0.01"
              error={errors.totalValue?.message}
              {...register('totalValue', { valueAsNumber: true })}
            />
            <Input
              label="Tax Invoice Number"
              placeholder="Tax invoice no."
              error={errors.taxInvoiceNumber?.message}
              {...register('taxInvoiceNumber')}
            />
          </div>

          {createInvoice.error && (
            <div className="rounded-md bg-red-50 p-3 text-sm text-red-700" role="alert">
              {getApiErrorMessage(createInvoice.error, 'Failed to submit invoice. Please try again.')}
            </div>
          )}

          {invoiceableOrders.length === 0 && !isLoadingPurchaseOrders && (
            <div className="rounded-md border border-yellow-200 bg-yellow-50 p-3 text-sm text-yellow-800">
              No eligible PO is available for invoicing yet.
            </div>
          )}

          <div className="flex justify-end gap-3">
            <Button type="button" variant="outline" onClick={onCancel}>
              Cancel
            </Button>
            <Button type="submit" isLoading={createInvoice.isPending} disabled={invoiceableOrders.length === 0}>
              Submit Invoice
            </Button>
          </div>
        </form>
      </CardContent>
    </Card>
  );
}

function VendorOrderAction({ order }: { order: PurchaseOrder }) {
  const acknowledgeOrder = useAcknowledgePO(order.id);

  if (order.status !== 'issued') {
    return <span className="text-xs text-secondary-500">No action</span>;
  }

  return (
    <Button
      type="button"
      size="sm"
      variant="outline"
      isLoading={acknowledgeOrder.isPending}
      onClick={() => acknowledgeOrder.mutate({})}
    >
      Acknowledge
    </Button>
  );
}

function ProcessCard({ title, description }: { title: string; description: string }) {
  return (
    <Card>
      <CardContent className="p-5">
        <h3 className="text-sm font-semibold text-secondary-900">{title}</h3>
        <p className="mt-2 text-sm text-secondary-600">{description}</p>
      </CardContent>
    </Card>
  );
}

function getDefaultInvoiceValues(vendorId: string): CreateInvoiceFormValues {
  return {
    invoiceNumber: '',
    vendorId,
    poId: '',
    contractId: '',
    invoiceType: 'material',
    invoiceDate: new Date().toISOString().slice(0, 10),
    dueDate: '',
    subtotal: 0,
    taxAmount: 0,
    totalValue: 0,
    taxInvoiceNumber: '',
  };
}

function formatCurrency(value: number, currency = 'IDR') {
  return new Intl.NumberFormat('id-ID', {
    style: 'currency',
    currency,
    minimumFractionDigits: 0,
    maximumFractionDigits: 0,
  }).format(value);
}
