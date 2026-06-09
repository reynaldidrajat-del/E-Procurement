import { z } from 'zod';

export const createProjectBudgetSchema = z.object({
  totalAmount: z
    .number({
      required_error: 'Total amount is required',
      invalid_type_error: 'Total amount must be a number',
    })
    .gt(0, 'Total amount must be greater than zero'),
  currency: z
    .string()
    .min(1, 'Currency is required')
    .length(3, 'Currency must be exactly 3 characters')
    .regex(/^[A-Z]{3}$/, 'Currency must be a valid 3-letter ISO code'),
});

export type CreateProjectBudgetFormValues = z.infer<typeof createProjectBudgetSchema>;
