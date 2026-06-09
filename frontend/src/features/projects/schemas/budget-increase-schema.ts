import { z } from 'zod';

export const budgetIncreaseSchema = z.object({
  requestedAmount: z
    .number({
      required_error: 'Requested amount is required',
      invalid_type_error: 'Requested amount must be a number',
    })
    .gt(0, 'Requested amount must be greater than zero'),
  justification: z
    .string()
    .min(10, 'Justification must be at least 10 characters')
    .max(2000, 'Justification must not exceed 2000 characters'),
  supportingDocuments: z
    .array(z.string())
    .optional()
    .default([]),
});

export type BudgetIncreaseFormValues = z.infer<typeof budgetIncreaseSchema>;
