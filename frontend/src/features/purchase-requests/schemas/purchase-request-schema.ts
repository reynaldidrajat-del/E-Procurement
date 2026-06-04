import { z } from 'zod';

export const priorityOptions = [
  { value: 'low', label: 'Low' },
  { value: 'normal', label: 'Normal' },
  { value: 'high', label: 'High' },
  { value: 'urgent', label: 'Urgent' },
] as const;

export const createPRSchema = z.object({
  projectId: z.string().min(1, 'Project is required'),
  wbsId: z.string().min(1, 'WBS is required'),
  costCodeId: z.string().min(1, 'Cost code is required'),
  title: z
    .string()
    .min(1, 'Title is required')
    .max(200, 'Title must not exceed 200 characters'),
  description: z
    .string()
    .max(2000, 'Description must not exceed 2000 characters')
    .optional(),
  priority: z.enum(['low', 'normal', 'high', 'urgent']).optional(),
  requiredDate: z.string().optional(),
});

export type CreatePRFormValues = z.infer<typeof createPRSchema>;

export const lineItemSchema = z.object({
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
  estimatedUnitPrice: z
    .number({ required_error: 'Unit price is required', invalid_type_error: 'Must be a number' })
    .min(0.01, 'Unit price must be at least 0.01')
    .max(999_999_999_999.99, 'Unit price must not exceed 999,999,999,999.99'),
});

export type LineItemFormValues = z.infer<typeof lineItemSchema>;

export const rejectPRSchema = z.object({
  remarks: z
    .string()
    .min(10, 'Rejection remarks must be at least 10 characters')
    .max(1000, 'Rejection remarks must not exceed 1000 characters'),
});

export type RejectPRFormValues = z.infer<typeof rejectPRSchema>;
