import { z } from 'zod';

export const budgetTransferSchema = z.object({
  sourceWbsId: z
    .string()
    .min(1, 'Source WBS is required')
    .uuid('Source WBS must be a valid UUID'),
  destinationWbsId: z
    .string()
    .min(1, 'Destination WBS is required')
    .uuid('Destination WBS must be a valid UUID'),
  amount: z
    .number({
      required_error: 'Transfer amount is required',
      invalid_type_error: 'Transfer amount must be a number',
    })
    .gt(0, 'Transfer amount must be greater than zero'),
  reason: z
    .string()
    .min(10, 'Reason must be at least 10 characters')
    .max(1000, 'Reason must not exceed 1000 characters'),
});

export type BudgetTransferFormValues = z.infer<typeof budgetTransferSchema>;
