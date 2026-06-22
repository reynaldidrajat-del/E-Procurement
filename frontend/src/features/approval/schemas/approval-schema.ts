import { z } from 'zod';

export const rejectSchema = z.object({
  reason: z
    .string()
    .min(10, 'Rejection reason must be at least 10 characters')
    .max(1000, 'Rejection reason must not exceed 1000 characters'),
});

export type RejectFormValues = z.infer<typeof rejectSchema>;

export const reviseSchema = z.object({
  comments: z
    .string()
    .max(1000, 'Comments must not exceed 1000 characters')
    .optional(),
});

export type ReviseFormValues = z.infer<typeof reviseSchema>;

export const approveSchema = z.object({
  remarks: z
    .string()
    .max(1000, 'Remarks must not exceed 1000 characters')
    .optional(),
  delegateOf: z.string().uuid().optional(),
});

export type ApproveFormValues = z.infer<typeof approveSchema>;

export const matrixStepSchema = z.object({
  stepOrder: z.coerce
    .number({ required_error: 'Step order is required' })
    .int('Must be a whole number')
    .min(1, 'Step order must be at least 1')
    .max(10, 'Step order must not exceed 10'),
  approverRoleId: z.string().min(1, 'Approver role is required'),
  slaHours: z.coerce
    .number({ required_error: 'SLA hours is required' })
    .int('Must be a whole number')
    .min(1, 'SLA must be at least 1 hour')
    .max(168, 'SLA must not exceed 168 hours (7 days)'),
});

export const configureMatrixSchema = z.object({
  objectType: z.enum([
    'project',
    'purchase_request',
    'rfq',
    'award',
    'purchase_order',
    'contract',
    'variation_order',
    'invoice',
    'budget_revision',
  ]),
  minValue: z.coerce.number().min(0).optional(),
  maxValue: z.coerce.number().min(0).optional(),
  riskLevel: z.string().optional(),
  procurementRoute: z.string().optional(),
  projectId: z.string().uuid().optional(),
  isActive: z.boolean(),
  steps: z
    .array(matrixStepSchema)
    .min(1, 'At least one approval step is required')
    .max(10, 'Maximum 10 approval steps allowed'),
});

export type ConfigureMatrixFormValues = z.infer<typeof configureMatrixSchema>;

export const submitApprovalSchema = z.object({
  objectType: z.enum([
    'project',
    'purchase_request',
    'rfq',
    'award',
    'purchase_order',
    'contract',
    'variation_order',
    'invoice',
    'budget_revision',
  ]),
  objectId: z.string().uuid('Invalid object ID'),
  value: z.coerce.number().min(0, 'Value must be non-negative'),
  riskLevel: z.string().optional(),
  procurementRoute: z.string().optional(),
});

export type SubmitApprovalFormValues = z.infer<typeof submitApprovalSchema>;

export const createDelegateSchema = z.object({
  delegateUserId: z.string().min(1, 'Delegate user is required'),
  roleId: z.string().min(1, 'Role is required'),
  startDate: z.string().min(1, 'Start date is required'),
  endDate: z.string().optional(),
});

export type CreateDelegateFormValues = z.infer<typeof createDelegateSchema>;
