import { z } from 'zod';

export const requestTypeOptions = [
  { value: 'material_purchase', label: 'Material Purchase' },
  { value: 'service_subcontract', label: 'Service / Subcontract' },
  { value: 'consultant_professional_service', label: 'Consultant / Professional Service' },
  { value: 'emergency_procurement', label: 'Emergency Procurement' },
  { value: 'variation_related_purchase', label: 'Variation-Related Purchase' },
  { value: 'contract_call_off', label: 'Contract Call-Off' },
  { value: 'non_catalog_request', label: 'Non-Catalog Request' },
] as const;

export const urgencyOptions = [
  { value: 'low', label: 'Low' },
  { value: 'normal', label: 'Normal' },
  { value: 'high', label: 'High' },
  { value: 'urgent', label: 'Urgent' },
] as const;

export const createIntakeSchema = z.object({
  requestType: z.enum([
    'material_purchase',
    'service_subcontract',
    'consultant_professional_service',
    'emergency_procurement',
    'variation_related_purchase',
    'contract_call_off',
    'non_catalog_request',
  ]),
  projectId: z.string().optional(),
  wbsId: z.string().optional(),
  costCodeId: z.string().optional(),
  category: z.string().max(200, 'Category must not exceed 200 characters').optional(),
  title: z
    .string()
    .min(1, 'Title is required')
    .max(200, 'Title must not exceed 200 characters'),
  description: z
    .string()
    .max(2000, 'Description must not exceed 2000 characters')
    .optional(),
  requiredDate: z.string().optional(),
  estimatedAmount: z.coerce
    .number({ invalid_type_error: 'Estimated amount must be a number' })
    .min(0, 'Estimated amount cannot be negative')
    .max(999_999_999_999.99, 'Estimated amount is too high')
    .optional(),
  urgency: z.enum(['low', 'normal', 'high', 'urgent']),
  answers: z.record(z.string()).optional(),
});

export type CreateIntakeFormValues = z.infer<typeof createIntakeSchema>;
