import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query';
import { apiClient } from '@/lib/api';
import type { ApiResponse, ListQueryParams } from '@/types';
import type {
  PurchaseOrder,
  POLineItem,
  CreatePORequest,
  IssuePORequest,
  AcknowledgePORequest,
  CancelPORequest,
  POListFilters,
} from '../types';

const PO_QUERY_KEY = 'purchase-orders';

/** Backend response shape for purchase orders list */
interface ListPOApiResponse {
  purchase_orders: PurchaseOrder[];
  total: number;
}

function toPurchaseOrderListParams(params?: ListQueryParams & POListFilters) {
  if (!params) {
    return undefined;
  }

  const { page, pageSize, projectId, vendorId, ...rest } = params;
  const limit = pageSize;
  const offset = page && pageSize ? (page - 1) * pageSize : undefined;

  return {
    ...rest,
    limit,
    offset,
    project_id: projectId,
    vendor_id: vendorId,
  };
}

function normalizePOLineItem(item: POLineItem): POLineItem {
  const quantity = item.quantity ?? 0;
  const unitPrice = item.unitPrice ?? 0;
  const taxRate = item.taxRate ?? 0;
  const baseAmount = quantity * unitPrice;
  const taxAmount = item.taxAmount ?? baseAmount * (taxRate / 100);
  const totalAmount = item.totalAmount ?? item.totalPrice ?? baseAmount + taxAmount;

  return {
    ...item,
    taxAmount,
    totalPrice: item.totalPrice ?? totalAmount,
    totalAmount,
  };
}

function normalizePurchaseOrder<T extends PurchaseOrder & { lineItems?: POLineItem[] }>(po: T): T {
  return {
    ...po,
    currency: po.currency ?? 'IDR',
    grandTotal: po.grandTotal ?? po.totalValue ?? 0,
    lineItems: po.lineItems?.map(normalizePOLineItem),
  };
}

export function usePurchaseOrders(params?: ListQueryParams & POListFilters) {
  return useQuery({
    queryKey: [PO_QUERY_KEY, params],
    queryFn: async () => {
      const response = await apiClient.get<ApiResponse<ListPOApiResponse>>(
        '/purchase-orders',
        { params: toPurchaseOrderListParams(params) },
      );
      return {
        data: (response.data.data?.purchase_orders ?? []).map(normalizePurchaseOrder),
        total: response.data.data?.total ?? 0,
      };
    },
  });
}

export function usePurchaseOrder(id: string) {
  return useQuery({
    queryKey: [PO_QUERY_KEY, id],
    queryFn: async () => {
      const response = await apiClient.get<ApiResponse<PurchaseOrder>>(
        `/purchase-orders/${id}`,
      );
      return normalizePurchaseOrder(response.data.data);
    },
    enabled: !!id,
  });
}

export function usePOLineItems(poId: string) {
  return useQuery({
    queryKey: [PO_QUERY_KEY, poId, 'line-items'],
    queryFn: async () => {
      const response = await apiClient.get<
        ApiResponse<PurchaseOrder & { lineItems?: POLineItem[] }>
      >(`/purchase-orders/${poId}`);
      return (response.data.data.lineItems ?? []).map(normalizePOLineItem);
    },
    enabled: !!poId,
  });
}

export function useCreatePO() {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: async (data: CreatePORequest) => {
      const response = await apiClient.post<ApiResponse<PurchaseOrder>>(
        '/purchase-orders',
        {
          award_reference: data.awardReference ?? '',
          rfq_id: data.rfqId ?? '',
          vendor_id: data.vendorId,
          project_id: data.projectId,
          budget_line_id: data.budgetLineId,
          payment_terms: data.paymentTerms ?? '',
          warranty_months: data.warrantyMonths ?? undefined,
          retention_percentage: data.retentionPercentage ?? 0,
          delivery_schedule: data.deliverySchedule ?? '',
          line_items: data.lineItems.map((item) => ({
            item_code: item.itemCode ?? '',
            description: item.description,
            specification: item.specification ?? '',
            quantity: item.quantity,
            unit: item.unit,
            unit_price: item.unitPrice,
            tax_rate: item.taxRate ?? 0,
            delivery_date: item.deliveryDate ?? '',
            delivery_location: item.deliveryLocation ?? '',
          })),
        },
      );
      return response.data.data;
    },
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: [PO_QUERY_KEY] });
    },
  });
}

export function useIssuePO(poId: string) {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: async (data?: IssuePORequest) => {
      const response = await apiClient.patch<ApiResponse<PurchaseOrder>>(
        `/purchase-orders/${poId}/issue`,
        { notes: data?.notes ?? '' },
      );
      return response.data.data;
    },
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: [PO_QUERY_KEY] });
    },
  });
}

export function useAcknowledgePO(poId: string) {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: async (data?: AcknowledgePORequest) => {
      const response = await apiClient.post<ApiResponse<PurchaseOrder>>(
        `/purchase-orders/${poId}/acknowledge`,
        { notes: data?.notes ?? '' },
      );
      return response.data.data;
    },
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: [PO_QUERY_KEY] });
    },
  });
}

export function useCancelPO(poId: string) {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: async (data: CancelPORequest) => {
      const response = await apiClient.patch<ApiResponse<PurchaseOrder>>(
        `/purchase-orders/${poId}/cancel`,
        { reason: data.reason },
      );
      return response.data.data;
    },
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: [PO_QUERY_KEY] });
    },
  });
}
