import { z } from 'zod';

/** Schema for a single score entry */
const scoreEntrySchema = z.object({
  parameter: z.string().min(1, 'Parameter is required'),
  score: z.coerce
    .number({ required_error: 'Score is required', invalid_type_error: 'Must be a number' })
    .int('Score must be a whole number')
    .min(0, 'Score must be between 0 and 100')
    .max(100, 'Score must be between 0 and 100'),
  remarks: z.string().optional(),
});

/** Schema for submitting technical evaluation scores */
export const technicalEvaluationSchema = z.object({
  bidId: z.string().min(1, 'Bid is required'),
  scores: z
    .array(scoreEntrySchema)
    .length(12, 'All 12 technical parameters must be scored'),
});

export type TechnicalEvaluationFormValues = z.infer<typeof technicalEvaluationSchema>;

/** Schema for submitting commercial evaluation scores */
export const commercialEvaluationSchema = z.object({
  bidId: z.string().min(1, 'Bid is required'),
  scores: z
    .array(scoreEntrySchema)
    .length(12, 'All 12 commercial parameters must be scored'),
});

export type CommercialEvaluationFormValues = z.infer<typeof commercialEvaluationSchema>;

/** Schema for normalization adjustment */
export const normalizationAdjustmentSchema = z.object({
  bidId: z.string().min(1, 'Bid/Vendor is required'),
  category: z.enum([
    'missing_delivery_costs',
    'installation',
    'payment_term_differences',
    'lead_time_variations',
    'alternative_specifications',
    'missing_warranty',
  ], { required_error: 'Category is required' }),
  description: z
    .string()
    .min(1, 'Description is required')
    .max(500, 'Description must not exceed 500 characters'),
  amount: z.coerce
    .number({ required_error: 'Amount is required', invalid_type_error: 'Must be a number' })
    .refine((val) => val !== 0, 'Amount cannot be zero'),
  justification: z
    .string()
    .min(10, 'Justification must be at least 10 characters')
    .max(1000, 'Justification must not exceed 1000 characters'),
});

export type NormalizationAdjustmentFormValues = z.infer<typeof normalizationAdjustmentSchema>;
