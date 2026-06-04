import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query';
import { apiClient } from '@/lib/api';
import type { ApiResponse } from '@/types';
import type {
  Bid,
  BidSubmitRequest,
  BidUpdateRequest,
  BidSubmitResponse,
  BidWithdrawResponse,
  RfqDetail,
} from '../types';

const BIDS_QUERY_KEY = 'bids';
const RFQ_DETAIL_KEY = 'rfq-detail';

export function useRfqDetail(rfqId: string) {
  return useQuery({
    queryKey: [RFQ_DETAIL_KEY, rfqId],
    queryFn: async () => {
      const response = await apiClient.get<ApiResponse<RfqDetail>>(
        `/rfqs/${rfqId}`,
      );
      return response.data.data;
    },
    enabled: !!rfqId,
  });
}

export function useVendorBids(rfqId: string) {
  return useQuery({
    queryKey: [BIDS_QUERY_KEY, rfqId],
    queryFn: async () => {
      const response = await apiClient.get<ApiResponse<Bid[]>>(
        `/rfqs/${rfqId}/bids`,
      );
      return response.data.data;
    },
    enabled: !!rfqId,
  });
}

export function useVendorBid(rfqId: string, bidId: string) {
  return useQuery({
    queryKey: [BIDS_QUERY_KEY, rfqId, bidId],
    queryFn: async () => {
      const response = await apiClient.get<ApiResponse<Bid>>(
        `/rfqs/${rfqId}/bids/${bidId}`,
      );
      return response.data.data;
    },
    enabled: !!rfqId && !!bidId,
  });
}

export function useSubmitBid(rfqId: string) {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: async (data: BidSubmitRequest) => {
      const response = await apiClient.post<ApiResponse<BidSubmitResponse>>(
        `/rfqs/${rfqId}/bids`,
        data,
      );
      return response.data.data;
    },
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: [BIDS_QUERY_KEY, rfqId] });
    },
  });
}

export function useUpdateBid(rfqId: string, bidId: string) {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: async (data: BidUpdateRequest) => {
      const response = await apiClient.put<ApiResponse<Bid>>(
        `/rfqs/${rfqId}/bids/${bidId}`,
        data,
      );
      return response.data.data;
    },
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: [BIDS_QUERY_KEY, rfqId] });
      void queryClient.invalidateQueries({ queryKey: [BIDS_QUERY_KEY, rfqId, bidId] });
    },
  });
}

export function useWithdrawBid(rfqId: string, bidId: string) {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: async () => {
      const response = await apiClient.post<ApiResponse<BidWithdrawResponse>>(
        `/rfqs/${rfqId}/bids/${bidId}/withdraw`,
      );
      return response.data.data;
    },
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: [BIDS_QUERY_KEY, rfqId] });
      void queryClient.invalidateQueries({ queryKey: [BIDS_QUERY_KEY, rfqId, bidId] });
    },
  });
}
