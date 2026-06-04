import { useRef, useState } from 'react';
import { useForm } from 'react-hook-form';
import { zodResolver } from '@hookform/resolvers/zod';
import { Button, Input, Select } from '@/components/ui';
import { useContracts } from '@/features/contracts/hooks/use-contracts';
import { usePurchaseOrders } from '@/features/orders/hooks/use-purchase-orders';
import { useVendors } from '@/features/vendors/hooks/use-vendors';
import { useCreateInvoice } from '../hooks/use-invoices';
import {
  createInvoiceSchema,
  validateAttachments,
  ATTACHMENT_CONSTRAINTS,
  type CreateInvoiceFormValues,
} from '../schemas/invoice-schema';

interface InvoiceSubmitFormProps {
  onSuccess: (invoiceId: string) => void;
  onCancel: () => void;
}

const invoiceTypeOptions = [
  { value: '', label: 'Select type...' },
  { value: 'material', label: 'Material (PO-based)' },
  { value: 'service', label: 'Service (Contract-based)' },
];

export function InvoiceSubmitForm({ onSuccess, onCancel }: InvoiceSubmitFormProps) {
  const createInvoice = useCreateInvoice();
  const fileInputRef = useRef<HTMLInputElement>(null);
  const [attachments, setAttachments] = useState<File[]>([]);
  const [fileError, setFileError] = useState<string | null>(null);

  const {
    register,
    handleSubmit,
    watch,
    setValue,
    formState: { errors },
  } = useForm<CreateInvoiceFormValues>({
    resolver: zodResolver(createInvoiceSchema),
    defaultValues: {
      invoiceNumber: '',
      vendorId: '',
      poId: '',
      contractId: '',
      invoiceType: 'material',
      invoiceDate: '',
      dueDate: '',
      subtotal: 0,
      taxAmount: 0,
      totalValue: 0,
      taxInvoiceNumber: '',
    },
  });

  const invoiceType = watch('invoiceType');
  const { data: purchaseOrders } = usePurchaseOrders({ pageSize: 100 });
  const { data: contracts } = useContracts({ pageSize: 100 });
  const { data: vendors } = useVendors({ pageSize: 100 });

  const invoiceTypeField = register('invoiceType');
  const poField = register('poId');
  const contractField = register('contractId');
  const vendorField = register('vendorId');

  const purchaseOrderOptions =
    purchaseOrders?.data.map((po) => ({
      value: po.id,
      label: `${po.poNumber} - ${formatCurrency(po.grandTotal)}`,
    })) ?? [];

  const contractOptions =
    contracts?.data.contracts.map((contract) => ({
      value: contract.id,
      label: `${contract.contractNumber} - ${contract.title}`,
    })) ?? [];

  const vendorOptions =
    vendors?.data
      .filter((vendor) => !['suspended', 'blacklisted'].includes(vendor.status))
      .map((vendor) => ({
        value: vendor.id,
        label: `${vendor.vendorName} (${vendor.status})`,
      })) ?? [];

  const handleFileChange = (e: React.ChangeEvent<HTMLInputElement>) => {
    const files = e.target.files;
    if (!files) return;

    const newFiles = [...attachments, ...Array.from(files)];
    const error = validateAttachments(newFiles);

    if (error) {
      setFileError(error);
      return;
    }

    setFileError(null);
    setAttachments(newFiles);

    // Reset input so same file can be re-selected
    if (fileInputRef.current) {
      fileInputRef.current.value = '';
    }
  };

  const removeFile = (index: number) => {
    setAttachments((prev) => prev.filter((_, i) => i !== index));
    setFileError(null);
  };

  const formatFileSize = (bytes: number): string => {
    if (bytes < 1024) return `${bytes} B`;
    if (bytes < 1024 * 1024) return `${(bytes / 1024).toFixed(1)} KB`;
    return `${(bytes / (1024 * 1024)).toFixed(1)} MB`;
  };

  const onSubmit = (data: CreateInvoiceFormValues) => {
    createInvoice.mutate({
      invoiceNumber: data.invoiceNumber,
      vendorId: data.vendorId,
      invoiceType: data.invoiceType,
      poId: data.invoiceType === 'material' ? data.poId : undefined,
      contractId: data.invoiceType === 'service' ? data.contractId : undefined,
      invoiceDate: data.invoiceDate,
      dueDate: data.dueDate,
      subtotal: data.subtotal,
      taxAmount: data.taxAmount,
      totalValue: data.totalValue,
      taxInvoiceNumber: data.taxInvoiceNumber,
      attachments,
    }, {
      onSuccess: (invoice) => {
        onSuccess(invoice.id);
      },
    });
  };

  function formatCurrency(value: number) {
    return new Intl.NumberFormat('id-ID', {
      style: 'currency',
      currency: 'IDR',
      minimumFractionDigits: 0,
      maximumFractionDigits: 0,
    }).format(value);
  }

  return (
    <form onSubmit={handleSubmit(onSubmit)} className="space-y-6" noValidate>
      {/* Invoice Details */}
      <div className="space-y-3">
        <h4 className="text-sm font-medium text-secondary-700">Invoice Details</h4>
        <div className="grid grid-cols-2 gap-4">
          <div>
            <label className="mb-1 block text-sm font-medium text-secondary-700">
              Invoice Number *
            </label>
            <Input {...register('invoiceNumber')} placeholder="INV-2026-001" />
            {errors.invoiceNumber && (
              <p className="mt-1 text-sm text-red-600">{errors.invoiceNumber.message}</p>
            )}
          </div>
          <div>
            <label className="mb-1 block text-sm font-medium text-secondary-700">
              Invoice Type *
            </label>
            <Select
              options={invoiceTypeOptions}
              {...invoiceTypeField}
              onChange={(event) => {
                invoiceTypeField.onChange(event);
                setValue('poId', '', { shouldValidate: true });
                setValue('contractId', '', { shouldValidate: true });
              }}
            />
            {errors.invoiceType && (
              <p className="mt-1 text-sm text-red-600">{errors.invoiceType.message}</p>
            )}
          </div>
          <div>
            <label className="mb-1 block text-sm font-medium text-secondary-700">
              Invoice Date *
            </label>
            <Input type="date" {...register('invoiceDate')} />
            {errors.invoiceDate && (
              <p className="mt-1 text-sm text-red-600">{errors.invoiceDate.message}</p>
            )}
          </div>
          <div>
            <label className="mb-1 block text-sm font-medium text-secondary-700">
              Due Date
            </label>
            <Input type="date" {...register('dueDate')} />
          </div>
        </div>
      </div>

      {/* Reference */}
      <div className="space-y-3">
        <h4 className="text-sm font-medium text-secondary-700">Reference</h4>
        <div className="grid grid-cols-2 gap-4">
          {invoiceType === 'material' ? (
            <div className="col-span-2">
              <label className="mb-1 block text-sm font-medium text-secondary-700">
                Purchase Order Reference *
              </label>
              <Select
                {...poField}
                options={purchaseOrderOptions}
                placeholder="Select purchase order"
                onChange={(event) => {
                  poField.onChange(event);
                  const selectedPO = purchaseOrders?.data.find((po) => po.id === event.target.value);
                  if (selectedPO) {
                    setValue('vendorId', selectedPO.vendorId, { shouldValidate: true });
                  }
                }}
              />
              {errors.poId && (
                <p className="mt-1 text-sm text-red-600">{errors.poId.message}</p>
              )}
            </div>
          ) : (
            <div className="col-span-2">
              <label className="mb-1 block text-sm font-medium text-secondary-700">
                Contract Reference *
              </label>
              <Select
                {...contractField}
                options={contractOptions}
                placeholder="Select contract"
                onChange={(event) => {
                  contractField.onChange(event);
                  const selectedContract = contracts?.data.contracts.find(
                    (contract) => contract.id === event.target.value,
                  );
                  if (selectedContract) {
                    setValue('vendorId', selectedContract.vendorId, { shouldValidate: true });
                  }
                }}
              />
              {errors.contractId && (
                <p className="mt-1 text-sm text-red-600">{errors.contractId.message}</p>
              )}
            </div>
          )}
          <div className="col-span-2">
            <label className="mb-1 block text-sm font-medium text-secondary-700">
              Vendor *
            </label>
            <Select
              {...vendorField}
              options={vendorOptions}
              placeholder="Select vendor"
            />
            {errors.vendorId && (
              <p className="mt-1 text-sm text-red-600">{errors.vendorId.message}</p>
            )}
          </div>
        </div>
      </div>

      {/* Financial */}
      <div className="space-y-3">
        <h4 className="text-sm font-medium text-secondary-700">Financial Details</h4>
        <div className="grid grid-cols-2 gap-4">
          <div>
            <label className="mb-1 block text-sm font-medium text-secondary-700">
              Subtotal *
            </label>
            <Input
              type="number"
              step="0.01"
              {...register('subtotal', { valueAsNumber: true })}
              placeholder="0.00"
            />
            {errors.subtotal && (
              <p className="mt-1 text-sm text-red-600">{errors.subtotal.message}</p>
            )}
          </div>
          <div>
            <label className="mb-1 block text-sm font-medium text-secondary-700">
              Tax Amount *
            </label>
            <Input
              type="number"
              step="0.01"
              {...register('taxAmount', { valueAsNumber: true })}
              placeholder="0.00"
            />
            {errors.taxAmount && (
              <p className="mt-1 text-sm text-red-600">{errors.taxAmount.message}</p>
            )}
          </div>
          <div>
            <label className="mb-1 block text-sm font-medium text-secondary-700">
              Total Value *
            </label>
            <Input
              type="number"
              step="0.01"
              {...register('totalValue', { valueAsNumber: true })}
              placeholder="0.00"
            />
            {errors.totalValue && (
              <p className="mt-1 text-sm text-red-600">{errors.totalValue.message}</p>
            )}
          </div>
          <div>
            <label className="mb-1 block text-sm font-medium text-secondary-700">
              Tax Invoice Number
            </label>
            <Input {...register('taxInvoiceNumber')} placeholder="Tax invoice no." />
            {errors.taxInvoiceNumber && (
              <p className="mt-1 text-sm text-red-600">{errors.taxInvoiceNumber.message}</p>
            )}
          </div>
        </div>
      </div>

      {/* File Attachments */}
      <div className="space-y-3">
        <h4 className="text-sm font-medium text-secondary-700">
          Supporting Documents
          <span className="ml-2 text-xs font-normal text-secondary-500">
            (max {ATTACHMENT_CONSTRAINTS.maxFiles} files, {ATTACHMENT_CONSTRAINTS.maxFileSizeMB}MB each — PDF, JPG, PNG)
          </span>
        </h4>

        <div className="rounded-md border border-dashed border-secondary-300 p-4">
          <input
            ref={fileInputRef}
            type="file"
            accept={ATTACHMENT_CONSTRAINTS.allowedExtensions}
            multiple
            onChange={handleFileChange}
            className="hidden"
            aria-label="Upload supporting documents"
          />
          <div className="text-center">
            <Button
              type="button"
              variant="outline"
              size="sm"
              onClick={() => fileInputRef.current?.click()}
              disabled={attachments.length >= ATTACHMENT_CONSTRAINTS.maxFiles}
            >
              Choose Files
            </Button>
            <p className="mt-1 text-xs text-secondary-500">
              {attachments.length}/{ATTACHMENT_CONSTRAINTS.maxFiles} files selected
            </p>
          </div>
        </div>

        {fileError && (
          <p className="text-sm text-red-600">{fileError}</p>
        )}

        {attachments.length > 0 && (
          <ul className="space-y-2">
            {attachments.map((file, index) => (
              <li
                key={`${file.name}-${index}`}
                className="flex items-center justify-between rounded-md border border-secondary-200 px-3 py-2"
              >
                <div className="flex items-center gap-2 overflow-hidden">
                  <span className="truncate text-sm text-secondary-700">{file.name}</span>
                  <span className="shrink-0 text-xs text-secondary-500">
                    ({formatFileSize(file.size)})
                  </span>
                </div>
                <Button
                  type="button"
                  variant="ghost"
                  size="sm"
                  onClick={() => removeFile(index)}
                >
                  Remove
                </Button>
              </li>
            ))}
          </ul>
        )}
      </div>

      {/* Actions */}
      <div className="flex justify-end gap-3 border-t border-secondary-200 pt-4">
        <Button type="button" variant="outline" onClick={onCancel}>
          Cancel
        </Button>
        <Button type="submit" isLoading={createInvoice.isPending}>
          Submit Invoice
        </Button>
      </div>

      {createInvoice.isError && (
        <p className="text-sm text-red-600">
          Failed to submit invoice. Please try again.
        </p>
      )}
    </form>
  );
}
