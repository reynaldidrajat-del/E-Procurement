import { z } from 'zod';

const optionalPositiveNumber = z.preprocess((value) => {
  if (value === '' || value === null || value === undefined) {
    return undefined;
  }
  if (typeof value === 'number' && Number.isNaN(value)) {
    return undefined;
  }
  return value;
}, z.number({
  invalid_type_error: 'Initial budget must be a number',
}).gt(0, 'Initial budget must be greater than zero').optional());

export const createProjectSchema = z.object({
  projectCode: z
    .string()
    .min(1, 'Project code is required')
    .max(20, 'Project code must not exceed 20 characters')
    .regex(/^[a-zA-Z0-9]+$/, 'Project code must be alphanumeric'),
  name: z
    .string()
    .min(1, 'Project name is required')
    .max(100, 'Project name must not exceed 100 characters'),
  location: z.string().max(500, 'Location must not exceed 500 characters').optional(),
  startDate: z.string().optional(),
  endDate: z.string().optional(),
  status: z.literal('draft'),
  initialBudgetAmount: optionalPositiveNumber,
  budgetCurrency: z
    .string()
    .length(3, 'Budget currency must be exactly 3 characters')
    .regex(/^[A-Z]{3}$/, 'Budget currency must be a valid 3-letter ISO code'),
});

export type CreateProjectFormValues = z.infer<typeof createProjectSchema>;

export const editProjectSchema = z.object({
  name: z
    .string()
    .min(1, 'Project name is required')
    .max(100, 'Project name must not exceed 100 characters'),
  location: z.string().max(500, 'Location must not exceed 500 characters').optional(),
  startDate: z.string().optional(),
  endDate: z.string().optional(),
  status: z.enum(['draft', 'active', 'on_hold', 'completed', 'cancelled'], {
    required_error: 'Status is required',
  }),
});

export type EditProjectFormValues = z.infer<typeof editProjectSchema>;

export const createWBSSchema = z.object({
  parentId: z.string().optional(),
  code: z
    .string()
    .min(1, 'WBS code is required')
    .max(50, 'WBS code must not exceed 50 characters'),
  name: z
    .string()
    .min(1, 'WBS name is required')
    .max(200, 'WBS name must not exceed 200 characters'),
});

export type CreateWBSFormValues = z.infer<typeof createWBSSchema>;

export const createCostCodeSchema = z.object({
  code: z
    .string()
    .min(1, 'Cost code is required')
    .max(50, 'Cost code must not exceed 50 characters'),
  name: z
    .string()
    .min(1, 'Cost code name is required')
    .max(200, 'Cost code name must not exceed 200 characters'),
  category: z
    .string()
    .min(1, 'Category is required')
    .max(100, 'Category must not exceed 100 characters'),
});

export type CreateCostCodeFormValues = z.infer<typeof createCostCodeSchema>;

export const budgetUploadLineSchema = z.object({
  wbsCode: z.string().min(1, 'WBS code is required'),
  costCodeCode: z.string().min(1, 'Cost code is required'),
  originalBudget: z.number().min(0, 'Original budget must be >= 0'),
  approvedBudget: z.number().min(0, 'Approved budget must be >= 0'),
  revisedBudget: z.number().min(0, 'Revised budget must be >= 0'),
  forecastFinalCost: z.number().min(0, 'Forecast final cost must be >= 0'),
});

export const budgetUploadSchema = z.object({
  lines: z
    .array(budgetUploadLineSchema)
    .min(1, 'At least one budget line is required'),
});

export type BudgetUploadFormValues = z.infer<typeof budgetUploadSchema>;

export const budgetRevisionSchema = z.object({
  budgetLineId: z.string().min(1, 'Budget line is required'),
  revisedBudget: z.number().min(0, 'Revised budget must be >= 0'),
  forecastFinalCost: z.number().min(0, 'Forecast final cost must be >= 0'),
  reason: z
    .string()
    .min(10, 'Reason must be at least 10 characters')
    .max(1000, 'Reason must not exceed 1000 characters'),
});

export type BudgetRevisionFormValues = z.infer<typeof budgetRevisionSchema>;
