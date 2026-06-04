import { z } from 'zod';

export const procurementRouteOptions = [
  { value: 'simple_rfq', label: 'Simple RFQ' },
  { value: 'competitive_rfq', label: 'Competitive RFQ' },
  { value: 'technical_commercial_rfq', label: 'Technical and Commercial RFQ' },
  { value: 'formal_tender', label: 'Formal Tender' },
  { value: 'two_envelope_tender', label: 'Two-Envelope Tender' },
  { value: 'direct_appointment', label: 'Direct Appointment' },
  { value: 'emergency_purchase', label: 'Emergency Purchase' },
] as const;

export const riskLevelOptions = [
  { value: 'low', label: 'Low' },
  { value: 'medium', label: 'Medium' },
  { value: 'high', label: 'High' },
  { value: 'restricted', label: 'Restricted' },
] as const;

export const createPlanSchema = z.object({
  projectId: z.string().min(1, 'Project is required'),
  planName: z.string().min(1, 'Plan name is required').max(200, 'Plan name must not exceed 200 characters'),
  fiscalYear: z
    .number({ required_error: 'Fiscal year is required', invalid_type_error: 'Fiscal year must be a number' })
    .int('Fiscal year must be a whole number')
    .min(2000, 'Fiscal year must be 2000 or later')
    .max(2100, 'Fiscal year must be 2100 or earlier'),
});

export type CreatePlanFormValues = z.infer<typeof createPlanSchema>;

export const packageSchema = z
  .object({
    packageCode: z
      .string()
      .min(1, 'Package code is required')
      .max(50, 'Package code must not exceed 50 characters'),
    packageName: z
      .string()
      .min(1, 'Package name is required')
      .max(200, 'Package name must not exceed 200 characters'),
    wbsId: z.string().min(1, 'WBS is required'),
    costCodeId: z.string().min(1, 'Cost code is required'),
    estimatedBudget: z
      .number({ required_error: 'Estimated budget is required', invalid_type_error: 'Must be a number' })
      .min(0.01, 'Estimated budget must be at least 0.01')
      .max(999_999_999_999.99, 'Estimated budget must not exceed 999,999,999,999.99'),
    procurementRoute: z.enum(
      [
        'simple_rfq',
        'competitive_rfq',
        'technical_commercial_rfq',
        'formal_tender',
        'two_envelope_tender',
        'direct_appointment',
        'emergency_purchase',
      ],
      { required_error: 'Procurement route is required' },
    ),
    rfqLevel: z
      .number({ required_error: 'RFQ level is required', invalid_type_error: 'Must be a number' })
      .int('RFQ level must be an integer')
      .min(0, 'RFQ level must be between 0 and 5')
      .max(5, 'RFQ level must be between 0 and 5'),
    riskLevel: z.enum(['low', 'medium', 'high', 'restricted'], {
      required_error: 'Risk level is required',
    }),
    plannedRfqDate: z.string().min(1, 'Planned RFQ date is required'),
    plannedPoDate: z.string().min(1, 'Planned PO date is required'),
    plannedDeliveryDate: z.string().min(1, 'Planned delivery date is required'),
  })
  .refine(
    (data) => {
      if (!data.plannedRfqDate || !data.plannedPoDate) return true;
      return new Date(data.plannedRfqDate) < new Date(data.plannedPoDate);
    },
    {
      message: 'Planned RFQ date must be earlier than planned PO date',
      path: ['plannedRfqDate'],
    },
  )
  .refine(
    (data) => {
      if (!data.plannedPoDate || !data.plannedDeliveryDate) return true;
      return new Date(data.plannedPoDate) < new Date(data.plannedDeliveryDate);
    },
    {
      message: 'Planned PO date must be earlier than planned delivery date',
      path: ['plannedPoDate'],
    },
  );

export type PackageFormValues = z.infer<typeof packageSchema>;
