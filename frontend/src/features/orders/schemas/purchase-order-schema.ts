import { z } from 'zod';

export const createPOLineItemSchema = z.object({
  itemCode: z
    .string()
    .max(50, 'Item code must not exceed 50 characters')
    .optional(),
  description: z
    .string()
    .min(1, 'Description is required')
    .max(500, 'Description must not exceed 500 characters'),
  specification: z
    .string()
    .max(2000, 'Specification must not exceed 2000 characters')
    .optional(),
  quantity: z
    .number({ required_error: 'Quantity is required', invalid_type_error: 'Must be a number' })
    .min(0.01, 'Quantity must be at least 0.01')
    .max(999_999_999.99, 'Quantity must not exceed 999,999,999.99'),
  unit: z
    .string()
    .min(1, 'Unit is required')
    .max(50, 'Unit must not exceed 50 characters'),
  unitPrice: z
    .number({ required_error: 'Unit price is required', invalid_type_error: 'Must be a number' })
    .min(0.01, 'Unit price must be at least 0.01')
    .max(999_999_999_999.99, 'Unit price must not exceed 999,999,999,999.99'),
  taxRate: z
    .number()
    .min(0, 'Tax rate cannot be negative')
    .max(100, 'Tax rate cannot exceed 100%')
    .optional(),
  deliveryDate: z.string().optional(),
  deliveryLocation: z.string().max(500, 'Location must not exceed 500 characters').optional(),
});

export type CreatePOLineItemFormValues = z.infer<typeof createPOLineItemSchema>;

export const createPOSchema = z.object({
  awardReference: z.string().max(100, 'Award reference must not exceed 100 characters').optional(),
  rfqId: z.string().optional(),
  vendorId: z.string().min(1, 'Vendor is required'),
  projectId: z.string().min(1, 'Project is required'),
  budgetLineId: z.string().min(1, 'Budget line is required'),
  paymentTerms: z.string().max(500, 'Payment terms must not exceed 500 characters').optional(),
  warrantyMonths: z
    .number()
    .min(0, 'Warranty period cannot be negative')
    .max(120, 'Warranty period must not exceed 120 months')
    .optional(),
  retentionPercentage: z
    .number()
    .min(0, 'Retention cannot be negative')
    .max(100, 'Retention cannot exceed 100%')
    .optional(),
  deliverySchedule: z.string().max(1000, 'Delivery schedule must not exceed 1000 characters').optional(),
  lineItems: z
    .array(createPOLineItemSchema)
    .min(1, 'At least one line item is required'),
});

export type CreatePOFormValues = z.infer<typeof createPOSchema>;

export const cancelPOSchema = z.object({
  reason: z
    .string()
    .min(10, 'Cancellation reason must be at least 10 characters')
    .max(1000, 'Cancellation reason must not exceed 1000 characters'),
});

export type CancelPOFormValues = z.infer<typeof cancelPOSchema>;

export const acknowledgePOSchema = z.object({
  notes: z
    .string()
    .max(1000, 'Notes must not exceed 1000 characters')
    .optional(),
});

export type AcknowledgePOFormValues = z.infer<typeof acknowledgePOSchema>;
