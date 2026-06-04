import { z } from 'zod';

export const bidItemSchema = z.object({
  rfqItemId: z.string().min(1, 'RFQ item is required'),
  unitPrice: z
    .number({ required_error: 'Unit price is required', invalid_type_error: 'Must be a number' })
    .min(0.01, 'Unit price must be at least 0.01'),
  quantity: z
    .number({ required_error: 'Quantity is required', invalid_type_error: 'Must be a number' })
    .min(0.01, 'Quantity must be at least 0.01'),
});

export type BidItemFormValues = z.infer<typeof bidItemSchema>;

export const bidFormSchema = z.object({
  technicalResponse: z
    .string()
    .min(1, 'Technical response is required')
    .max(10000, 'Technical response must not exceed 10,000 characters'),
  items: z
    .array(bidItemSchema)
    .min(1, 'At least one item is required'),
  totalPrice: z
    .number({ required_error: 'Total price is required', invalid_type_error: 'Must be a number' })
    .min(0.01, 'Total price must be at least 0.01'),
  discountPercentage: z
    .number({ invalid_type_error: 'Must be a number' })
    .min(0, 'Discount cannot be negative')
    .max(100, 'Discount cannot exceed 100%')
    .optional(),
  taxAmount: z
    .number({ invalid_type_error: 'Must be a number' })
    .min(0, 'Tax amount cannot be negative')
    .optional(),
  deliveryDays: z
    .number({ required_error: 'Delivery days is required', invalid_type_error: 'Must be a number' })
    .int('Delivery days must be a whole number')
    .min(1, 'Delivery days must be at least 1'),
  paymentTerms: z
    .string()
    .max(500, 'Payment terms must not exceed 500 characters')
    .optional(),
  warrantyMonths: z
    .number({ invalid_type_error: 'Must be a number' })
    .int('Warranty months must be a whole number')
    .min(0, 'Warranty months cannot be negative')
    .optional(),
  validityDays: z
    .number({ required_error: 'Validity period is required', invalid_type_error: 'Must be a number' })
    .int('Validity days must be a whole number')
    .min(30, 'Validity period must be at least 30 days'),
  deviationStatement: z
    .string()
    .max(5000, 'Deviation statement must not exceed 5,000 characters')
    .optional(),
});

export type BidFormValues = z.infer<typeof bidFormSchema>;
