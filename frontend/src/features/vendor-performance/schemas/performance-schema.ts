import { z } from 'zod';

/** Schema for a single dimension score (1-5) */
const dimensionScoreSchema = z.coerce
  .number({ required_error: 'Score is required', invalid_type_error: 'Must be a number' })
  .int('Score must be a whole number')
  .min(1, 'Score must be at least 1')
  .max(5, 'Score must be at most 5');

/** Schema for submitting a performance review (Req 16.3) */
export const performanceReviewSchema = z.object({
  vendorId: z.string().min(1, 'Vendor is required'),
  poId: z.string().optional(),
  contractId: z.string().optional(),
  deliveryTimeliness: dimensionScoreSchema,
  qualityCompliance: dimensionScoreSchema,
  documentCompleteness: dimensionScoreSchema,
  communication: dimensionScoreSchema,
  hseCompliance: dimensionScoreSchema,
  claimDisputeHistory: dimensionScoreSchema,
  remarks: z
    .string()
    .max(2000, 'Remarks must not exceed 2000 characters')
    .optional(),
});

export type PerformanceReviewFormValues = z.infer<typeof performanceReviewSchema>;

/** Schema for override approval when selecting a restricted vendor (Req 16.8) */
export const restrictedVendorOverrideSchema = z.object({
  vendorId: z.string().min(1, 'Vendor is required'),
  justification: z
    .string()
    .min(10, 'Justification must be at least 10 characters')
    .max(1000, 'Justification must not exceed 1000 characters'),
});

export type RestrictedVendorOverrideFormValues = z.infer<typeof restrictedVendorOverrideSchema>;
