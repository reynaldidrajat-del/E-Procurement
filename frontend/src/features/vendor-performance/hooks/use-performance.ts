import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query';
import { apiClient } from '@/lib/api';
import type { ApiResponse } from '@/types';
import type {
  PerformanceReview,
  VendorPerformanceSummary,
  EngagementHistoryItem,
  SubmitPerformanceReviewRequest,
} from '../types';

const PERFORMANCE_KEY = 'vendor-performance';
const PERFORMANCE_HISTORY_KEY = 'vendor-performance-history';

// --- Submit Performance Review (Req 16.3) ---

export function useSubmitPerformanceReview() {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: async (data: SubmitPerformanceReviewRequest) => {
      const response = await apiClient.post<ApiResponse<PerformanceReview>>(
        '/performance-reviews',
        {
          vendor_id: data.vendorId,
          po_id: data.poId,
          contract_id: data.contractId,
          delivery_timeliness: data.deliveryTimeliness,
          quality_compliance: data.qualityCompliance,
          document_completeness: data.documentCompleteness,
          communication: data.communication,
          hse_compliance: data.hseCompliance,
          claim_dispute_history: data.claimDisputeHistory,
          remarks: data.remarks,
        },
      );
      return response.data.data;
    },
    onSuccess: (_data, variables) => {
      void queryClient.invalidateQueries({ queryKey: [PERFORMANCE_KEY, variables.vendorId] });
      void queryClient.invalidateQueries({ queryKey: [PERFORMANCE_HISTORY_KEY, variables.vendorId] });
    },
  });
}

// --- Get Vendor Performance Summary (Req 16.7) ---

export function useVendorPerformance(vendorId: string) {
  return useQuery({
    queryKey: [PERFORMANCE_KEY, vendorId],
    queryFn: async () => {
      const response = await apiClient.get<ApiResponse<VendorPerformanceSummary>>(
        `/vendors/${vendorId}/performance`,
      );
      return response.data.data;
    },
    enabled: !!vendorId,
  });
}

// --- Get Engagement History (Req 16.8) ---

export function useEngagementHistory(vendorId: string) {
  return useQuery({
    queryKey: [PERFORMANCE_HISTORY_KEY, vendorId],
    queryFn: async () => {
      const response = await apiClient.get<ApiResponse<EngagementHistoryItem[]>>(
        `/vendors/${vendorId}/performance/history`,
      );
      return response.data.data;
    },
    enabled: !!vendorId,
  });
}

// --- Request Override for Restricted Vendor (Req 16.8) ---

export function useRequestRestrictedVendorOverride() {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: async (data: { vendorId: string; rfqId: string; justification: string }) => {
      const response = await apiClient.post<ApiResponse<{ approvalId: string }>>(
        '/approvals/submit',
        {
          object_type: 'rfq_vendor_override',
          object_id: data.rfqId,
          metadata: {
            vendor_id: data.vendorId,
            justification: data.justification,
          },
        },
      );
      return response.data.data;
    },
    onSuccess: (_data, variables) => {
      void queryClient.invalidateQueries({ queryKey: [PERFORMANCE_KEY, variables.vendorId] });
    },
  });
}
