import { z } from 'zod';

const MAX_FILES = 10;
const MAX_FILE_SIZE_MB = 20;
const MAX_FILE_SIZE_BYTES = MAX_FILE_SIZE_MB * 1024 * 1024;
const ALLOWED_MIME_TYPES = ['application/pdf', 'image/jpeg', 'image/png'];

export const createInvoiceSchema = z.object({
  invoiceNumber: z
    .string()
    .min(1, 'Invoice number is required')
    .max(50, 'Invoice number must not exceed 50 characters'),
  vendorId: z.string().min(1, 'Vendor is required'),
  poId: z.string().optional(),
  contractId: z.string().optional(),
  invoiceType: z.enum(['material', 'service'], {
    required_error: 'Invoice type is required',
  }),
  invoiceDate: z.string().min(1, 'Invoice date is required'),
  dueDate: z.string().optional(),
  subtotal: z
    .number({ required_error: 'Subtotal is required', invalid_type_error: 'Must be a number' })
    .min(0.01, 'Subtotal must be at least 0.01')
    .max(999_999_999_999.99, 'Subtotal must not exceed 999,999,999,999.99'),
  taxAmount: z
    .number({ required_error: 'Tax amount is required', invalid_type_error: 'Must be a number' })
    .min(0, 'Tax amount cannot be negative')
    .max(999_999_999_999.99, 'Tax amount must not exceed 999,999,999,999.99'),
  totalValue: z
    .number({ required_error: 'Total value is required', invalid_type_error: 'Must be a number' })
    .min(0.01, 'Total value must be at least 0.01')
    .max(999_999_999_999.99, 'Total value must not exceed 999,999,999,999.99'),
  taxInvoiceNumber: z
    .string()
    .max(50, 'Tax invoice number must not exceed 50 characters')
    .optional(),
})
  .refine(
    (data) => (data.invoiceType === 'material' ? !!data.poId : true),
    { message: 'PO reference is required for material invoices', path: ['poId'] },
  )
  .refine(
    (data) => (data.invoiceType === 'service' ? !!data.contractId : true),
    { message: 'Contract reference is required for service invoices', path: ['contractId'] },
  );

export type CreateInvoiceFormValues = z.infer<typeof createInvoiceSchema>;

export const verifyInvoiceSchema = z.object({
  approved: z.boolean(),
  notes: z.string().max(1000, 'Notes must not exceed 1000 characters').optional(),
  rejectionReason: z
    .string()
    .max(1000, 'Rejection reason must not exceed 1000 characters')
    .optional(),
}).refine(
  (data) => data.approved || (data.rejectionReason && data.rejectionReason.length >= 10),
  { message: 'Rejection reason must be at least 10 characters', path: ['rejectionReason'] },
);

export type VerifyInvoiceFormValues = z.infer<typeof verifyInvoiceSchema>;

export const updatePaymentStatusSchema = z.object({
  status: z.enum(['verified', 'approved_for_payment', 'paid', 'rejected', 'on_hold'], {
    required_error: 'Status is required',
  }),
  notes: z.string().max(1000, 'Notes must not exceed 1000 characters').optional(),
  paymentReference: z.string().max(100, 'Payment reference must not exceed 100 characters').optional(),
  paymentDate: z.string().optional(),
});

export type UpdatePaymentStatusFormValues = z.infer<typeof updatePaymentStatusSchema>;

/** Validate file attachments (used outside of zod for File objects) */
export function validateAttachments(files: File[]): string | null {
  if (files.length > MAX_FILES) {
    return `Maximum ${MAX_FILES} files allowed`;
  }

  for (const file of files) {
    if (file.size > MAX_FILE_SIZE_BYTES) {
      return `File "${file.name}" exceeds ${MAX_FILE_SIZE_MB}MB limit`;
    }
    if (!ALLOWED_MIME_TYPES.includes(file.type)) {
      return `File "${file.name}" must be PDF, JPG, or PNG`;
    }
  }

  return null;
}

export const ATTACHMENT_CONSTRAINTS = {
  maxFiles: MAX_FILES,
  maxFileSizeMB: MAX_FILE_SIZE_MB,
  maxFileSizeBytes: MAX_FILE_SIZE_BYTES,
  allowedMimeTypes: ALLOWED_MIME_TYPES,
  allowedExtensions: '.pdf,.jpg,.jpeg,.png',
} as const;
