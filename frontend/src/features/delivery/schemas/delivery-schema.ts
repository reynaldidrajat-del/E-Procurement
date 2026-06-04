import { z } from 'zod';

const qualityStatusEnum = z.enum([
  'accepted',
  'accepted_with_deviation',
  'rejected',
  'pending_inspection',
]);

export const grnLineItemSchema = z.object({
  poLineItemId: z.string().min(1, 'PO line item reference is required'),
  receivedQuantity: z
    .number({ required_error: 'Received quantity is required', invalid_type_error: 'Must be a number' })
    .min(0, 'Received quantity cannot be negative')
    .max(999_999_999.99, 'Received quantity must not exceed 999,999,999.99'),
  acceptedQuantity: z
    .number({ required_error: 'Accepted quantity is required', invalid_type_error: 'Must be a number' })
    .min(0, 'Accepted quantity cannot be negative')
    .max(999_999_999.99, 'Accepted quantity must not exceed 999,999,999.99'),
  rejectedQuantity: z
    .number({ required_error: 'Rejected quantity is required', invalid_type_error: 'Must be a number' })
    .min(0, 'Rejected quantity cannot be negative')
    .max(999_999_999.99, 'Rejected quantity must not exceed 999,999,999.99'),
  qualityStatus: qualityStatusEnum,
});

export const rejectionNoteSchema = z.object({
  itemReference: z.string().min(1, 'Item reference is required'),
  rejectedQuantity: z
    .number({ required_error: 'Rejected quantity is required', invalid_type_error: 'Must be a number' })
    .min(0.01, 'Rejected quantity must be greater than zero'),
  reason: z
    .string()
    .min(10, 'Rejection reason must be at least 10 characters')
    .max(1000, 'Rejection reason must not exceed 1000 characters'),
});

export const createGRNSchema = z.object({
  poId: z.string().min(1, 'PO reference is required'),
  receivedDate: z.string().min(1, 'Received date is required'),
  lineItems: z
    .array(grnLineItemSchema)
    .min(1, 'At least one line item is required'),
  rejectionNotes: z.array(rejectionNoteSchema).optional(),
}).superRefine((data, ctx) => {
  // Validate that accepted + rejected = received for each line item
  data.lineItems.forEach((item, index) => {
    if (item.acceptedQuantity + item.rejectedQuantity !== item.receivedQuantity) {
      ctx.addIssue({
        code: z.ZodIssueCode.custom,
        message: 'Accepted + Rejected must equal Received quantity',
        path: ['lineItems', index, 'receivedQuantity'],
      });
    }
  });

  // Validate rejection notes are provided for items with rejected quantity > 0
  const itemsWithRejections = data.lineItems.filter((item) => item.rejectedQuantity > 0);
  if (itemsWithRejections.length > 0) {
    const rejectionNotes = data.rejectionNotes ?? [];
    if (rejectionNotes.length < itemsWithRejections.length) {
      ctx.addIssue({
        code: z.ZodIssueCode.custom,
        message: 'Rejection notes are required for all items with rejected quantity',
        path: ['rejectionNotes'],
      });
    }
  }
});

export type CreateGRNFormValues = z.infer<typeof createGRNSchema>;

export const progressClaimDeductionSchema = z.object({
  description: z
    .string()
    .min(1, 'Description is required')
    .max(500, 'Description must not exceed 500 characters'),
  amount: z
    .number({ required_error: 'Amount is required', invalid_type_error: 'Must be a number' })
    .min(0.01, 'Amount must be greater than zero')
    .max(999_999_999_999.99, 'Amount must not exceed 999,999,999,999.99'),
});

export const createProgressClaimSchema = z.object({
  contractId: z.string().min(1, 'Contract reference is required'),
  periodStart: z.string().min(1, 'Period start date is required'),
  periodEnd: z.string().min(1, 'Period end date is required'),
  claimedProgressPercentage: z
    .number({ required_error: 'Claimed progress is required', invalid_type_error: 'Must be a number' })
    .min(0, 'Progress cannot be negative')
    .max(100, 'Progress cannot exceed 100%'),
  previousCumulativeProgress: z
    .number({ required_error: 'Previous progress is required', invalid_type_error: 'Must be a number' })
    .min(0, 'Previous progress cannot be negative')
    .max(100, 'Previous progress cannot exceed 100%'),
  currentProgress: z
    .number({ required_error: 'Current progress is required', invalid_type_error: 'Must be a number' })
    .min(0, 'Current progress cannot be negative')
    .max(100, 'Current progress cannot exceed 100%'),
  deductions: z.array(progressClaimDeductionSchema).optional(),
}).superRefine((data, ctx) => {
  // Validate cumulative progress does not exceed 100%
  const cumulative = data.previousCumulativeProgress + data.currentProgress;
  if (cumulative > 100) {
    ctx.addIssue({
      code: z.ZodIssueCode.custom,
      message: `Cumulative progress (${cumulative.toFixed(2)}%) cannot exceed 100%`,
      path: ['currentProgress'],
    });
  }

  // Validate period end is after period start
  if (data.periodStart && data.periodEnd && data.periodEnd < data.periodStart) {
    ctx.addIssue({
      code: z.ZodIssueCode.custom,
      message: 'Period end must be after period start',
      path: ['periodEnd'],
    });
  }
});

export type CreateProgressClaimFormValues = z.infer<typeof createProgressClaimSchema>;

export const qsVerifySchema = z.object({
  measuredVolume: z
    .number({ required_error: 'Measured volume is required', invalid_type_error: 'Must be a number' })
    .min(0, 'Measured volume cannot be negative'),
  calculatedValue: z
    .number({ required_error: 'Calculated value is required', invalid_type_error: 'Must be a number' })
    .min(0, 'Calculated value cannot be negative'),
  notes: z
    .string()
    .max(2000, 'Notes must not exceed 2000 characters')
    .optional(),
});

export type QSVerifyFormValues = z.infer<typeof qsVerifySchema>;

export const pmApproveSchema = z.object({
  notes: z
    .string()
    .max(2000, 'Notes must not exceed 2000 characters')
    .optional(),
});

export type PMApproveFormValues = z.infer<typeof pmApproveSchema>;
