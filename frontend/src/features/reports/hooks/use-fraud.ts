import { useQuery } from '@tanstack/react-query';
import { apiClient } from '@/lib/api';
import type { ApiResponse, PaginatedResponse } from '@/types';
import type {
  FraudFlag,
  FraudFlagsFilter,
  VendorRiskScore,
  ExceptionReport,
  ExceptionsFilter,
} from '../types';

const FRAUD_FLAGS_KEY = 'fraud-flags';
const VENDOR_RISK_SCORE_KEY = 'vendor-risk-score';
const EXCEPTIONS_KEY = 'exception-reports';

// --- Fraud Flags (Req 18.1) ---

export function useFraudFlags(filter?: FraudFlagsFilter) {
  return useQuery({
    queryKey: [FRAUD_FLAGS_KEY, filter],
    queryFn: async () => {
      const params = new URLSearchParams();
      if (filter?.limit !== undefined) params.set('limit', String(filter.limit));
      if (filter?.offset !== undefined) params.set('offset', String(filter.offset));

      const response = await apiClient.get<ApiResponse<FraudFlag[]>>(
        `/fraud/flags${params.toString() ? `?${params.toString()}` : ''}`,
      );
      return response.data.data;
    },
  });
}

// --- Vendor Risk Score (Req 18.4, 18.5) ---

export function useVendorRiskScore(vendorId: string) {
  return useQuery({
    queryKey: [VENDOR_RISK_SCORE_KEY, vendorId],
    queryFn: async () => {
      const response = await apiClient.get<ApiResponse<VendorRiskScore>>(
        `/vendors/${vendorId}/risk-score`,
      );
      return response.data.data;
    },
    enabled: !!vendorId,
  });
}

// --- Exception Reports (Req 18.2, 18.6) ---

export function useExceptionReports(filter?: ExceptionsFilter) {
  return useQuery({
    queryKey: [EXCEPTIONS_KEY, filter],
    queryFn: async () => {
      const params = new URLSearchParams();
      if (filter?.type !== undefined) params.set('type', filter.type);
      if (filter?.severity !== undefined) params.set('severity', filter.severity);
      if (filter?.entityType !== undefined) params.set('entity_type', filter.entityType);
      if (filter?.status !== undefined) params.set('status', filter.status);
      if (filter?.page !== undefined) params.set('page', String(filter.page));
      if (filter?.perPage !== undefined) params.set('per_page', String(filter.perPage));

      const response = await apiClient.get<PaginatedResponse<ExceptionReport>>(
        `/fraud/exceptions${params.toString() ? `?${params.toString()}` : ''}`,
      );
      return response.data;
    },
  });
}

// --- Single Exception Detail ---

export function useExceptionDetail(exceptionId: string) {
  return useQuery({
    queryKey: [EXCEPTIONS_KEY, 'detail', exceptionId],
    queryFn: async () => {
      const response = await apiClient.get<ApiResponse<ExceptionReport>>(
        `/fraud/exceptions/${exceptionId}`,
      );
      return response.data.data;
    },
    enabled: !!exceptionId,
  });
}
