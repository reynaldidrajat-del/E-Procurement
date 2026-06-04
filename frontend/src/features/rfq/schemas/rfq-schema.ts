import { z } from 'zod';

export const procurementRouteOptions = [
  { value: 'simple_rfq', label: 'Simple RFQ' },
  { value: 'competitive_rfq', label: 'Competitive RFQ' },
  { value: 'technical_commercial_rfq', label: 'Technical & Commercial RFQ' },
  { value: 'formal_tender', label: 'Formal Tender' },
  { value: 'two_envelope_tender', label: 'Two-Envelope Tender' },
  { value: 'direct_appointment', label: 'Direct Appointment' },
  { value: 'emergency_purchase', label: 'Emergency Purchase' },
] as const;

export const createRfqSchema = z
  .object({
    projectId: z.string().min(1, 'Project is required'),
    wbsId: z.string().min(1, 'WBS is required'),
    costCodeId: z.string().min(1, 'Cost code is required'),
    packageId: z.string().optional(),
    prId: z.string().optional(),
    title: z
      .string()
      .min(1, 'Title is required')
      .max(200, 'Title must not exceed 200 characters'),
    level: z.coerce
      .number()
      .int()
      .min(0, 'Level must be between 0 and 5')
      .max(5, 'Level must be between 0 and 5'),
    procurementRoute: z.enum([
      'simple_rfq',
      'competitive_rfq',
      'technical_commercial_rfq',
      'formal_tender',
      'two_envelope_tender',
      'direct_appointment',
      'emergency_purchase',
    ]),
    scopeOfWork: z
      .string()
      .min(1, 'Scope of work is required'),
    submissionDeadline: z
      .string()
      .min(1, 'Submission deadline is required'),
    bidValidityDays: z.coerce
      .number({ required_error: 'Bid validity is required', invalid_type_error: 'Must be a number' })
      .int('Must be a whole number')
      .min(14, 'Bid validity must be at least 14 days'),
    paymentTerms: z.string().optional(),
    evaluationMethod: z
      .string()
      .min(1, 'Evaluation method is required'),
    technicalWeight: z.coerce
      .number({ required_error: 'Technical weight is required', invalid_type_error: 'Must be a number' })
      .int('Must be a whole number')
      .min(0, 'Must be between 0 and 100')
      .max(100, 'Must be between 0 and 100'),
    commercialWeight: z.coerce
      .number({ required_error: 'Commercial weight is required', invalid_type_error: 'Must be a number' })
      .int('Must be a whole number')
      .min(0, 'Must be between 0 and 100')
      .max(100, 'Must be between 0 and 100'),
    clarificationDeadline: z.string().optional(),
    sealedBidding: z.boolean(),
    bidOpeningTime: z.string().optional(),
    directAppointmentJustification: z.string().optional(),
  })
  .refine(
    (data) => data.technicalWeight + data.commercialWeight === 100,
    {
      message: 'Technical weight + Commercial weight must equal 100',
      path: ['commercialWeight'],
    },
  )
  .refine(
    (data) => {
      if (data.procurementRoute === 'direct_appointment') {
        return (
          data.directAppointmentJustification !== undefined &&
          data.directAppointmentJustification.length >= 50
        );
      }
      return true;
    },
    {
      message: 'Direct appointment requires justification of at least 50 characters',
      path: ['directAppointmentJustification'],
    },
  );

export type CreateRfqFormValues = z.infer<typeof createRfqSchema>;

export const answerClarificationSchema = z.object({
  clarificationId: z.string().min(1, 'Clarification ID is required'),
  answer: z
    .string()
    .min(1, 'Answer is required')
    .max(5000, 'Answer must not exceed 5000 characters'),
  visibility: z.enum(['private', 'shared']),
});

export type AnswerClarificationFormValues = z.infer<typeof answerClarificationSchema>;

export const createAddendumSchema = z.object({
  title: z
    .string()
    .min(1, 'Title is required')
    .max(200, 'Title must not exceed 200 characters'),
  description: z
    .string()
    .min(1, 'Description is required')
    .max(5000, 'Description must not exceed 5000 characters'),
  deadlineExtension: z.string().optional(),
});

export type CreateAddendumFormValues = z.infer<typeof createAddendumSchema>;

export const fewerVendorsOverrideSchema = z.object({
  justification: z
    .string()
    .min(10, 'Justification must be at least 10 characters')
    .max(1000, 'Justification must not exceed 1000 characters'),
});

export type FewerVendorsOverrideFormValues = z.infer<typeof fewerVendorsOverrideSchema>;

export const routeOverrideSchema = z.object({
  justification: z
    .string()
    .min(10, 'Justification must be at least 10 characters')
    .max(1000, 'Justification must not exceed 1000 characters'),
});

export type RouteOverrideFormValues = z.infer<typeof routeOverrideSchema>;
