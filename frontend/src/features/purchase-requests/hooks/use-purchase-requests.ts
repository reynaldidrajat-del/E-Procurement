import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query';
import { apiClient } from '@/lib/api';
import type { ApiResponse, ListQueryParams } from '@/types';
import type {
  PurchaseRequest,
  PRLineItem,
  SubmitResult,
  QueueResponse,
  CreatePRRequest,
  AddLineItemsRequest,
  RejectPRRequest,
} from '../types';

const PR_QUERY_KEY = 'purchase-requests';
const PR_QUEUE_KEY = 'purchase-requests-queue';

export function usePurchaseRequests(params?: ListQueryParams) {
  return useQuery({
    queryKey: [PR_QUERY_KEY, params],
    queryFn: async () => {
      const response = await apiClient.get<ApiResponse<PurchaseRequest[]>>(
        '/purchase-requests',
        { params },
      );
      return response.data;
    },
  });
}

export function usePurchaseRequest(id: string) {
  return useQuery({
    queryKey: [PR_QUERY_KEY, id],
    queryFn: async () => {
      const response = await apiClient.get<ApiResponse<PurchaseRequest>>(
        `/purchase-requests/${id}`,
      );
      return response.data.data;
    },
    enabled: !!id,
  });
}

export function usePRLineItems(prId: string) {
  return useQuery({
    queryKey: [PR_QUERY_KEY, prId, 'items'],
    queryFn: async () => {
      const response = await apiClient.get<ApiResponse<PRLineItem[]>>(
        `/purchase-requests/${prId}/items`,
      );
      return response.data.data;
    },
    enabled: !!prId,
  });
}

export function usePRQueue(params?: { limit?: number; offset?: number }) {
  return useQuery({
    queryKey: [PR_QUEUE_KEY, params],
    queryFn: async () => {
      const response = await apiClient.get<ApiResponse<QueueResponse>>(
        '/purchase-requests/queue',
        { params },
      );
      return response.data.data;
    },
  });
}

export function useCreatePR() {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: async (data: CreatePRRequest) => {
      const response = await apiClient.post<ApiResponse<PurchaseRequest>>(
        '/purchase-requests',
        {
          project_id: data.projectId,
          wbs_id: data.wbsId,
          cost_code_id: data.costCodeId,
          title: data.title,
          description: data.description ?? '',
          priority: data.priority ?? 'normal',
          required_date: data.requiredDate ?? '',
          wbs_items: (data.wbsItems ?? []).map((item) => ({
            wbs_id: item.wbsId,
            boq_line_id: item.boqLineId,
            quantity: item.quantity,
          })),
          addendum_items: (data.addendumItems ?? []).map((item) => ({
            type: item.type,
            boq_line_id: item.boqLineId ?? '',
            item_description: item.itemDescription,
            original_quantity: item.originalQuantity,
            adjusted_quantity: item.adjustedQuantity,
            original_unit_price: item.originalUnitPrice,
            adjusted_unit_price: item.adjustedUnitPrice,
            reason: item.reason,
          })),
        },
      );
      return response.data.data;
    },
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: [PR_QUERY_KEY] });
    },
  });
}

export function useAddLineItems(prId: string) {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: async (data: AddLineItemsRequest) => {
      const response = await apiClient.post<ApiResponse<PRLineItem[]>>(
        `/purchase-requests/${prId}/items`,
        {
          items: data.items.map((item) => ({
            item_code: item.itemCode ?? '',
            description: item.description,
            specification: item.specification ?? '',
            quantity: item.quantity,
            unit: item.unit,
            estimated_unit_price: item.estimatedUnitPrice,
          })),
        },
      );
      return response.data.data;
    },
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: [PR_QUERY_KEY, prId] });
      void queryClient.invalidateQueries({ queryKey: [PR_QUERY_KEY, prId, 'items'] });
    },
  });
}

export function useSubmitPR(prId: string) {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: async () => {
      const response = await apiClient.post<ApiResponse<SubmitResult>>(
        `/purchase-requests/${prId}/submit`,
      );
      return response.data.data;
    },
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: [PR_QUERY_KEY] });
      void queryClient.invalidateQueries({ queryKey: [PR_QUEUE_KEY] });
    },
  });
}

export function useApprovePR(prId: string) {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: async () => {
      const response = await apiClient.post<ApiResponse<PurchaseRequest>>(
        `/purchase-requests/${prId}/approve`,
      );
      return response.data.data;
    },
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: [PR_QUERY_KEY] });
      void queryClient.invalidateQueries({ queryKey: [PR_QUEUE_KEY] });
    },
  });
}

export function useRejectPR(prId: string) {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: async (data: RejectPRRequest) => {
      const response = await apiClient.post<ApiResponse<PurchaseRequest>>(
        `/purchase-requests/${prId}/reject`,
        { remarks: data.remarks },
      );
      return response.data.data;
    },
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: [PR_QUERY_KEY] });
    },
  });
}

export function useUploadPRAttachment(prId: string) {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: async (file: File) => {
      const formData = new FormData();
      formData.append('file', file);
      formData.append('entity_type', 'purchase_request');
      formData.append('entity_id', prId);

      const response = await apiClient.post<ApiResponse<{ id: string; file_name: string }>>(
        '/files/upload',
        formData,
        { headers: { 'Content-Type': 'multipart/form-data' } },
      );
      return response.data.data;
    },
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: [PR_QUERY_KEY, prId, 'attachments'] });
    },
  });
}

export function usePRAttachments(prId: string) {
  return useQuery({
    queryKey: [PR_QUERY_KEY, prId, 'attachments'],
    queryFn: async () => {
      const response = await apiClient.get<ApiResponse<Array<{ id: string; file_name: string; file_size: number; mime_type: string; uploaded_at: string }>>>(
        `/files`,
        { params: { entity_type: 'purchase_request', entity_id: prId } },
      );
      return response.data.data;
    },
    enabled: !!prId,
  });
}
