import { z } from 'zod';

export const procurementRouteOptions = [
  { value: 'simple_rfq', label: 'Simple RFQ' },
  { value: 'competitive_rfq', label: 'Competitive RFQ' },
  { value: 'formal_tender', label: 'Formal Tender' },
] as const;

export const criticalityOptions = [
  { value: 'low', label: 'Low' },
  { value: 'normal', label: 'Normal' },
  { value: 'high', label: 'High' },
  { value: 'critical', label: 'Critical' },
] as const;

export const masterMaterialSchema = z.object({
  materialCode: z
    .string()
    .min(1, 'Material code is required')
    .max(50, 'Material code must not exceed 50 characters'),
  category: z
    .string()
    .min(1, 'Category is required')
    .max(120, 'Category must not exceed 120 characters'),
  subcategory: z
    .string()
    .max(120, 'Subcategory must not exceed 120 characters')
    .optional(),
  materialName: z
    .string()
    .min(1, 'Material name is required')
    .max(200, 'Material name must not exceed 200 characters'),
  specification: z
    .string()
    .max(1000, 'Specification must not exceed 1000 characters')
    .optional(),
  unit: z
    .string()
    .min(1, 'Unit is required')
    .max(50, 'Unit must not exceed 50 characters'),
  defaultProcurementRoute: z.enum(['simple_rfq', 'competitive_rfq', 'formal_tender']),
  leadTimeDays: z.coerce
    .number({ invalid_type_error: 'Lead time must be a number' })
    .int('Lead time must be a whole number')
    .min(0, 'Lead time must be at least 0 days')
    .max(365, 'Lead time must not exceed 365 days'),
  criticality: z.enum(['low', 'normal', 'high', 'critical']),
  isActive: z.boolean(),
  notes: z
    .string()
    .max(2000, 'Notes must not exceed 2000 characters')
    .optional(),
});

export type MasterMaterialFormValues = z.infer<typeof masterMaterialSchema>;
