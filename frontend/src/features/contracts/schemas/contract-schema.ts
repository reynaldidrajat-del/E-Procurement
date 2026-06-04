import { z } from 'zod';

export const milestoneInputSchema = z.object({
  description: z
    .string()
    .min(1, 'Description is required')
    .max(2000, 'Description must not exceed 2000 characters'),
  dueDate: z.string().min(1, 'Due date is required'),
  deliverable: z
    .string()
    .max(2000, 'Deliverable must not exceed 2000 characters')
    .optional(),
});

export type MilestoneInputFormValues = z.infer<typeof milestoneInputSchema>;

export const createContractSchema = z.object({
  title: z
    .string()
    .min(1, 'Title is required')
    .max(200, 'Title must not exceed 200 characters'),
  vendorId: z.string().min(1, 'Vendor is required'),
  projectId: z.string().min(1, 'Project is required'),
  scope: z.string().min(1, 'Scope is required'),
  originalValue: z
    .number({ required_error: 'Value is required', invalid_type_error: 'Must be a number' })
    .min(0.01, 'Value must be greater than 0')
    .max(999_999_999_999.99, 'Value must not exceed 999,999,999,999.99'),
  contractType: z
    .string()
    .min(1, 'Contract type is required')
    .max(50, 'Contract type must not exceed 50 characters'),
  startDate: z.string().min(1, 'Start date is required'),
  endDate: z.string().min(1, 'End date is required'),
  paymentTerms: z
    .string()
    .max(500, 'Payment terms must not exceed 500 characters')
    .optional(),
  retentionPercentage: z
    .number()
    .min(0, 'Retention cannot be negative')
    .max(100, 'Retention cannot exceed 100%')
    .optional(),
  liquidatedDamagesRate: z
    .number()
    .min(0, 'Rate cannot be negative')
    .max(100, 'Rate cannot exceed 100%')
    .optional(),
  defectLiabilityDays: z
    .number()
    .int('Must be a whole number')
    .min(0, 'Days cannot be negative')
    .optional(),
  insuranceRequirements: z.string().optional(),
  performanceBondPercentage: z
    .number()
    .min(0, 'Percentage cannot be negative')
    .max(100, 'Percentage cannot exceed 100%')
    .optional(),
  advancePaymentBondPercentage: z
    .number()
    .min(0, 'Percentage cannot be negative')
    .max(100, 'Percentage cannot exceed 100%')
    .optional(),
  changeOrderRules: z.string().optional(),
  terminationClause: z.string().optional(),
  milestones: z.array(milestoneInputSchema).optional(),
}).refine(
  (data) => {
    if (data.startDate && data.endDate) {
      return new Date(data.endDate) > new Date(data.startDate);
    }
    return true;
  },
  { message: 'End date must be after start date', path: ['endDate'] },
);

export type CreateContractFormValues = z.infer<typeof createContractSchema>;

export const createVOSchema = z.object({
  reason: z
    .string()
    .min(1, 'Reason is required')
    .max(2000, 'Reason must not exceed 2000 characters'),
  scopeChange: z
    .string()
    .min(1, 'Scope change description is required')
    .max(2000, 'Scope change must not exceed 2000 characters'),
  quantityChange: z.number().optional(),
  priceChange: z
    .number({ required_error: 'Price change is required', invalid_type_error: 'Must be a number' }),
  scheduleImpactDays: z
    .number()
    .int('Must be a whole number')
    .min(0, 'Days cannot be negative')
    .optional(),
});

export type CreateVOFormValues = z.infer<typeof createVOSchema>;

export const rejectVOSchema = z.object({
  reason: z
    .string()
    .min(10, 'Rejection reason must be at least 10 characters')
    .max(2000, 'Rejection reason must not exceed 2000 characters'),
});

export type RejectVOFormValues = z.infer<typeof rejectVOSchema>;
