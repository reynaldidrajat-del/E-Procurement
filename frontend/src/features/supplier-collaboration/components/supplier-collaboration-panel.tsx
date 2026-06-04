import { useState } from 'react';
import { Button, Card, CardContent, Input, Select } from '@/components/ui';
import { InvoiceStatusBadge } from '@/features/invoices/components/invoice-status-badge';
import { useInvoices } from '@/features/invoices/hooks/use-invoices';
import { formatLocaleDate, formatLocaleDateTime } from '@/lib/utils';
import type { PurchaseOrder, POLineItem } from '@/features/orders/types';
import {
  useAcknowledgePOLines,
  useCreateSupplierMessage,
  useCreateSupplierServiceNotice,
  usePOLineAcknowledgements,
  useSupplierMessages,
  useSupplierServiceNotices,
  useSupplierTimeline,
} from '../hooks/use-supplier-collaboration';
import type {
  LineAcknowledgementInput,
  LineAcknowledgementStatus,
  SupplierNoticeType,
  SupplierServiceNoticeInput,
} from '../types';

interface SupplierCollaborationPanelProps {
  po: PurchaseOrder;
  lineItems: POLineItem[];
}

interface LineResponseForm {
  status: LineAcknowledgementStatus;
  proposedQuantity: string;
  proposedUnitPrice: string;
  confirmedDeliveryDate: string;
  notes: string;
}

const lineStatusOptions = [
  { value: 'accepted', label: 'Accept' },
  { value: 'rejected', label: 'Reject' },
  { value: 'propose_change', label: 'Propose change' },
];

const noticeTypeOptions = [
  { value: 'delivery_notice', label: 'Delivery notice' },
  { value: 'service_entry', label: 'Service entry' },
];

function createInitialLineForm(lineItem: POLineItem): LineResponseForm {
  return {
    status: 'accepted',
    proposedQuantity: '',
    proposedUnitPrice: '',
    confirmedDeliveryDate: lineItem.deliveryDate ?? '',
    notes: '',
  };
}

function createEmptyLineForm(): LineResponseForm {
  return {
    status: 'accepted',
    proposedQuantity: '',
    proposedUnitPrice: '',
    confirmedDeliveryDate: '',
    notes: '',
  };
}

function parseOptionalNumber(value: string): number | undefined {
  if (value.trim() === '') {
    return undefined;
  }
  const parsed = Number(value);
  return Number.isFinite(parsed) ? parsed : undefined;
}

function labelForNoticeType(value: SupplierNoticeType): string {
  return value === 'service_entry' ? 'Service entry' : 'Delivery notice';
}

export function SupplierCollaborationPanel({ po, lineItems }: SupplierCollaborationPanelProps) {
  const [lineForms, setLineForms] = useState<Record<string, LineResponseForm>>(() =>
    Object.fromEntries(lineItems.map((lineItem) => [lineItem.id, createInitialLineForm(lineItem)])),
  );
  const [noticeType, setNoticeType] = useState<SupplierNoticeType>('delivery_notice');
  const [plannedDate, setPlannedDate] = useState('');
  const [referenceNumber, setReferenceNumber] = useState('');
  const [noticeNotes, setNoticeNotes] = useState('');
  const [message, setMessage] = useState('');

  const acknowledgements = usePOLineAcknowledgements(po.id);
  const acknowledgeLines = useAcknowledgePOLines(po.id);
  const serviceNotices = useSupplierServiceNotices(po.id);
  const createServiceNotice = useCreateSupplierServiceNotice(po.id);
  const messages = useSupplierMessages('po', po.id);
  const createMessage = useCreateSupplierMessage();
  const timeline = useSupplierTimeline({ vendorId: po.vendorId, objectType: 'po', objectId: po.id });
  const invoices = useInvoices({ vendorId: po.vendorId });
  const poInvoices = (invoices.data?.data ?? []).filter((invoice) => invoice.poId === po.id);

  const acknowledgementByLine = new Map(
    (acknowledgements.data ?? []).map((acknowledgement) => [
      acknowledgement.poLineItemId,
      acknowledgement,
    ]),
  );

  const updateLineForm = (lineItemID: string, patch: Partial<LineResponseForm>) => {
    setLineForms((current) => {
      const lineItem = lineItems.find((item) => item.id === lineItemID);
      return {
        ...current,
        [lineItemID]: {
          ...(current[lineItemID] ?? (lineItem ? createInitialLineForm(lineItem) : createEmptyLineForm())),
          ...patch,
        },
      };
    });
  };

  const submitLineResponse = (lineItem: POLineItem) => {
    const form = lineForms[lineItem.id] ?? createInitialLineForm(lineItem);
    const input: LineAcknowledgementInput = {
      poLineItemId: lineItem.id,
      status: form.status,
    };
    const proposedQuantity = parseOptionalNumber(form.proposedQuantity);
    const proposedUnitPrice = parseOptionalNumber(form.proposedUnitPrice);

    if (proposedQuantity !== undefined) {
      input.proposedQuantity = proposedQuantity;
    }
    if (proposedUnitPrice !== undefined) {
      input.proposedUnitPrice = proposedUnitPrice;
    }
    if (form.confirmedDeliveryDate) {
      input.confirmedDeliveryDate = form.confirmedDeliveryDate;
    }
    if (form.notes) {
      input.notes = form.notes;
    }

    acknowledgeLines.mutate([input]);
  };

  const submitServiceNotice = () => {
    if (!plannedDate) {
      return;
    }

    const input: SupplierServiceNoticeInput = {
      noticeType,
      plannedDate,
    };
    if (referenceNumber) {
      input.referenceNumber = referenceNumber;
    }
    if (noticeNotes) {
      input.notes = noticeNotes;
    }

    createServiceNotice.mutate(
      input,
      {
        onSuccess: () => {
          setReferenceNumber('');
          setNoticeNotes('');
        },
      },
    );
  };

  const submitMessage = () => {
    const trimmedMessage = message.trim();
    if (!trimmedMessage) {
      return;
    }

    createMessage.mutate(
      {
        vendorId: po.vendorId,
        objectType: 'po',
        objectId: po.id,
        message: trimmedMessage,
      },
      {
        onSuccess: () => setMessage(''),
      },
    );
  };

  return (
    <div className="space-y-6">
      <Card>
        <CardContent className="p-6">
          <h3 className="text-base font-semibold text-secondary-900">Line-Level Responses</h3>
          <div className="mt-4 space-y-4">
            {lineItems.map((lineItem) => {
              const form = lineForms[lineItem.id] ?? createInitialLineForm(lineItem);
              const existingAcknowledgement = acknowledgementByLine.get(lineItem.id);

              return (
                <div key={lineItem.id} className="rounded-md border border-secondary-200 p-4">
                  <div className="flex flex-col gap-1 sm:flex-row sm:items-start sm:justify-between">
                    <div>
                      <p className="text-sm font-medium text-secondary-900">{lineItem.description}</p>
                      <p className="text-xs text-secondary-500">
                        {lineItem.quantity} {lineItem.unit}
                        {lineItem.deliveryDate ? `, due ${formatLocaleDate(lineItem.deliveryDate)}` : ''}
                      </p>
                    </div>
                    {existingAcknowledgement && (
                      <span className="text-xs font-medium text-secondary-600">
                        Current: {existingAcknowledgement.status.replace('_', ' ')}
                      </span>
                    )}
                  </div>

                  <div className="mt-3 grid gap-3 lg:grid-cols-5">
                    <Select
                      label="Response"
                      options={lineStatusOptions}
                      value={form.status}
                      onChange={(event) =>
                        updateLineForm(lineItem.id, {
                          status: event.target.value as LineAcknowledgementStatus,
                        })
                      }
                    />
                    <Input
                      label="Qty"
                      type="number"
                      min="0"
                      step="0.01"
                      value={form.proposedQuantity}
                      onChange={(event) =>
                        updateLineForm(lineItem.id, { proposedQuantity: event.target.value })
                      }
                    />
                    <Input
                      label="Unit price"
                      type="number"
                      min="0"
                      step="0.01"
                      value={form.proposedUnitPrice}
                      onChange={(event) =>
                        updateLineForm(lineItem.id, { proposedUnitPrice: event.target.value })
                      }
                    />
                    <Input
                      label="Confirm date"
                      type="date"
                      value={form.confirmedDeliveryDate}
                      onChange={(event) =>
                        updateLineForm(lineItem.id, { confirmedDeliveryDate: event.target.value })
                      }
                    />
                    <div className="flex items-end">
                      <Button
                        type="button"
                        className="w-full"
                        isLoading={acknowledgeLines.isPending}
                        onClick={() => submitLineResponse(lineItem)}
                      >
                        Save
                      </Button>
                    </div>
                  </div>

                  <label className="mt-3 block text-sm font-medium text-secondary-700">
                    Notes
                    <textarea
                      className="mt-1 block w-full rounded-md border border-secondary-300 px-3 py-2 text-sm shadow-sm focus:border-primary-500 focus:outline-none focus:ring-2 focus:ring-primary-500"
                      rows={2}
                      value={form.notes}
                      onChange={(event) =>
                        updateLineForm(lineItem.id, { notes: event.target.value })
                      }
                    />
                  </label>
                </div>
              );
            })}
          </div>
          {acknowledgeLines.isError && (
            <p className="mt-3 text-sm text-red-600">Unable to save the line response.</p>
          )}
        </CardContent>
      </Card>

      <div className="grid gap-6 xl:grid-cols-2">
        <Card>
          <CardContent className="p-6">
            <h3 className="text-base font-semibold text-secondary-900">Delivery and Service Notices</h3>
            <div className="mt-4 grid gap-3 sm:grid-cols-2">
              <Select
                label="Notice type"
                options={noticeTypeOptions}
                value={noticeType}
                onChange={(event) => setNoticeType(event.target.value as SupplierNoticeType)}
              />
              <Input
                label="Planned date"
                type="date"
                value={plannedDate}
                onChange={(event) => setPlannedDate(event.target.value)}
              />
              <Input
                label="Reference"
                value={referenceNumber}
                onChange={(event) => setReferenceNumber(event.target.value)}
              />
              <div className="flex items-end">
                <Button
                  type="button"
                  className="w-full"
                  disabled={!plannedDate}
                  isLoading={createServiceNotice.isPending}
                  onClick={submitServiceNotice}
                >
                  Submit Notice
                </Button>
              </div>
            </div>
            <label className="mt-3 block text-sm font-medium text-secondary-700">
              Notes
              <textarea
                className="mt-1 block w-full rounded-md border border-secondary-300 px-3 py-2 text-sm shadow-sm focus:border-primary-500 focus:outline-none focus:ring-2 focus:ring-primary-500"
                rows={3}
                value={noticeNotes}
                onChange={(event) => setNoticeNotes(event.target.value)}
              />
            </label>

            <div className="mt-5 space-y-3">
              {(serviceNotices.data ?? []).map((notice) => (
                <div key={notice.id} className="border-t border-secondary-200 pt-3 text-sm">
                  <p className="font-medium text-secondary-900">
                    {labelForNoticeType(notice.noticeType)} for {formatLocaleDate(notice.plannedDate)}
                  </p>
                  <p className="text-secondary-500">{notice.referenceNumber ?? 'No reference'}</p>
                  {notice.notes && <p className="mt-1 text-secondary-600">{notice.notes}</p>}
                </div>
              ))}
              {serviceNotices.data?.length === 0 && (
                <p className="text-sm text-secondary-500">No notices submitted.</p>
              )}
            </div>
          </CardContent>
        </Card>

        <Card>
          <CardContent className="p-6">
            <h3 className="text-base font-semibold text-secondary-900">Collaboration Messages</h3>
            <div className="mt-4 space-y-3">
              {(messages.data ?? []).map((item) => (
                <div key={item.id} className="border-t border-secondary-200 pt-3 text-sm">
                  <p className="text-secondary-900">{item.message}</p>
                  <p className="mt-1 text-xs text-secondary-500">
                    {formatLocaleDateTime(item.createdAt)}
                  </p>
                </div>
              ))}
              {messages.data?.length === 0 && (
                <p className="text-sm text-secondary-500">No messages yet.</p>
              )}
            </div>
            <textarea
              className="mt-4 block w-full rounded-md border border-secondary-300 px-3 py-2 text-sm shadow-sm focus:border-primary-500 focus:outline-none focus:ring-2 focus:ring-primary-500"
              rows={3}
              value={message}
              onChange={(event) => setMessage(event.target.value)}
            />
            <Button
              type="button"
              className="mt-3"
              disabled={!message.trim()}
              isLoading={createMessage.isPending}
              onClick={submitMessage}
            >
              Send Message
            </Button>
          </CardContent>
        </Card>
      </div>

      <Card>
        <CardContent className="p-6">
          <h3 className="text-base font-semibold text-secondary-900">Supplier Invoice Status</h3>
          <div className="mt-4 space-y-3">
            {poInvoices.map((invoice) => (
              <div
                key={invoice.id}
                className="flex flex-col gap-2 border-t border-secondary-200 pt-3 text-sm sm:flex-row sm:items-center sm:justify-between"
              >
                <div>
                  <p className="font-mono font-medium text-secondary-900">{invoice.invoiceNumber}</p>
                  <p className="text-secondary-500">
                    {formatLocaleDate(invoice.invoiceDate)} - {invoice.currency} {invoice.totalValue.toLocaleString('id-ID')}
                  </p>
                </div>
                <InvoiceStatusBadge status={invoice.status} />
              </div>
            ))}
            {poInvoices.length === 0 && (
              <p className="text-sm text-secondary-500">No supplier invoices submitted for this PO.</p>
            )}
          </div>
        </CardContent>
      </Card>

      <Card>
        <CardContent className="p-6">
          <h3 className="text-base font-semibold text-secondary-900">Supplier Activity Timeline</h3>
          <div className="mt-4 space-y-3">
            {(timeline.data ?? []).map((event) => (
              <div key={event.id} className="border-t border-secondary-200 pt-3 text-sm">
                <p className="font-medium text-secondary-900">{event.eventSummary}</p>
                <p className="text-xs text-secondary-500">
                  {event.eventType.replace(/_/g, ' ')} - {formatLocaleDateTime(event.createdAt)}
                </p>
              </div>
            ))}
            {timeline.data?.length === 0 && (
              <p className="text-sm text-secondary-500">No supplier activity recorded.</p>
            )}
          </div>
        </CardContent>
      </Card>
    </div>
  );
}
