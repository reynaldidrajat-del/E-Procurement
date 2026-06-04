import { z } from 'zod';
import { FRAUD_SEVERITIES, FRAUD_FLAG_TYPES, EXCEPTION_TYPES } from '../types';

/** Schema for fraud flags filter */
export const fraudFlagsFilterSchema = z.object({
  severity: z.enum(FRAUD_SEVERITIES).optional(),
  flagType: z.enum(FRAUD_FLAG_TYPES).optional(),
  limit: z.coerce.number().int().min(1).max(100).optional(),
  offset: z.coerce.number().int().min(0).optional(),
});

export type FraudFlagsFilterValues = z.infer<typeof fraudFlagsFilterSchema>;

/** Schema for exception reports filter */
export const exceptionsFilterSchema = z.object({
  type: z.enum(EXCEPTION_TYPES).optional(),
  severity: z.enum(FRAUD_SEVERITIES).optional(),
  entityType: z.string().optional(),
  status: z.string().optional(),
  page: z.coerce.number().int().min(1).optional(),
  perPage: z.coerce.number().int().min(1).max(100).optional(),
});

export type ExceptionsFilterValues = z.infer<typeof exceptionsFilterSchema>;
