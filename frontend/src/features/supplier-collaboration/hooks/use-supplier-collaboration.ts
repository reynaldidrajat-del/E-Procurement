import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { apiClient } from '@/lib/api';
import type { ApiResponse } from '@/types';
import type {
  LineAcknowledgement,
  LineAcknowledgementInput,
  SupplierActivityEvent,
  SupplierMessage,
  SupplierMessageInput,
  SupplierObjectType,
  SupplierServiceNotice,
  SupplierServiceNoticeInput,
} from '../types';

const SUPPLIER_COLLABORATION_QUERY_KEY = 'supplier-collaboration';

interface LineAcknowledgementPayload {
  po_line_item_id: string;
  status: string;
  proposed_quantity?: number;
  proposed_unit_price?: number;
  confirmed_delivery_date?: string;
  notes?: string;
}

interface ServiceNoticePayload {
  notice_type: string;
  planned_date: string;
  reference_number?: string;
  notes?: string;
  payload?: Record<string, unknown>;
}

interface SupplierMessagePayload {
  vendor_id: string;
  object_type: SupplierObjectType;
  object_id: string;
  message: string;
}

function toLineAcknowledgementPayload(input: LineAcknowledgementInput): LineAcknowledgementPayload {
  const payload: LineAcknowledgementPayload = {
    po_line_item_id: input.poLineItemId,
    status: input.status,
  };

  if (input.proposedQuantity !== undefined) {
    payload.proposed_quantity = input.proposedQuantity;
  }
  if (input.proposedUnitPrice !== undefined) {
    payload.proposed_unit_price = input.proposedUnitPrice;
  }
  if (input.confirmedDeliveryDate) {
    payload.confirmed_delivery_date = input.confirmedDeliveryDate;
  }
  if (input.notes) {
    payload.notes = input.notes;
  }

  return payload;
}

function toServiceNoticePayload(input: SupplierServiceNoticeInput): ServiceNoticePayload {
  const payload: ServiceNoticePayload = {
    notice_type: input.noticeType,
    planned_date: input.plannedDate,
  };

  if (input.referenceNumber) {
    payload.reference_number = input.referenceNumber;
  }
  if (input.notes) {
    payload.notes = input.notes;
  }
  if (input.payload) {
    payload.payload = input.payload;
  }

  return payload;
}

function toSupplierMessagePayload(input: SupplierMessageInput): SupplierMessagePayload {
  return {
    vendor_id: input.vendorId,
    object_type: input.objectType,
    object_id: input.objectId,
    message: input.message,
  };
}

export function usePOLineAcknowledgements(poId: string) {
  return useQuery({
    queryKey: [SUPPLIER_COLLABORATION_QUERY_KEY, 'line-acknowledgements', poId],
    queryFn: async () => {
      const response = await apiClient.get<ApiResponse<LineAcknowledgement[]>>(
        `/purchase-orders/${poId}/line-acknowledgements`,
      );
      return response.data.data;
    },
    enabled: !!poId,
  });
}

export function useAcknowledgePOLines(poId: string) {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: async (items: LineAcknowledgementInput[]) => {
      const response = await apiClient.post<ApiResponse<LineAcknowledgement[]>>(
        `/purchase-orders/${poId}/line-acknowledgements`,
        { items: items.map(toLineAcknowledgementPayload) },
      );
      return response.data.data;
    },
    onSuccess: () => {
      void queryClient.invalidateQueries({
        queryKey: [SUPPLIER_COLLABORATION_QUERY_KEY, 'line-acknowledgements', poId],
      });
      void queryClient.invalidateQueries({
        queryKey: [SUPPLIER_COLLABORATION_QUERY_KEY, 'timeline'],
      });
    },
  });
}

export function useSupplierServiceNotices(poId: string) {
  return useQuery({
    queryKey: [SUPPLIER_COLLABORATION_QUERY_KEY, 'service-notices', poId],
    queryFn: async () => {
      const response = await apiClient.get<ApiResponse<SupplierServiceNotice[]>>(
        `/purchase-orders/${poId}/service-notices`,
      );
      return response.data.data;
    },
    enabled: !!poId,
  });
}

export function useCreateSupplierServiceNotice(poId: string) {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: async (input: SupplierServiceNoticeInput) => {
      const response = await apiClient.post<ApiResponse<SupplierServiceNotice>>(
        `/purchase-orders/${poId}/service-notices`,
        toServiceNoticePayload(input),
      );
      return response.data.data;
    },
    onSuccess: () => {
      void queryClient.invalidateQueries({
        queryKey: [SUPPLIER_COLLABORATION_QUERY_KEY, 'service-notices', poId],
      });
      void queryClient.invalidateQueries({
        queryKey: [SUPPLIER_COLLABORATION_QUERY_KEY, 'timeline'],
      });
    },
  });
}

export function useSupplierMessages(objectType: SupplierObjectType, objectId: string) {
  return useQuery({
    queryKey: [SUPPLIER_COLLABORATION_QUERY_KEY, 'messages', objectType, objectId],
    queryFn: async () => {
      const response = await apiClient.get<ApiResponse<SupplierMessage[]>>(
        '/supplier-collaboration/messages',
        { params: { object_type: objectType, object_id: objectId } },
      );
      return response.data.data;
    },
    enabled: !!objectId,
  });
}

export function useCreateSupplierMessage() {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: async (input: SupplierMessageInput) => {
      const response = await apiClient.post<ApiResponse<SupplierMessage>>(
        '/supplier-collaboration/messages',
        toSupplierMessagePayload(input),
      );
      return response.data.data;
    },
    onSuccess: (_result, input) => {
      void queryClient.invalidateQueries({
        queryKey: [SUPPLIER_COLLABORATION_QUERY_KEY, 'messages', input.objectType, input.objectId],
      });
      void queryClient.invalidateQueries({
        queryKey: [SUPPLIER_COLLABORATION_QUERY_KEY, 'timeline'],
      });
    },
  });
}

export function useSupplierTimeline(params: {
  vendorId?: string | undefined;
  objectType?: SupplierObjectType | undefined;
  objectId?: string | undefined;
}) {
  return useQuery({
    queryKey: [SUPPLIER_COLLABORATION_QUERY_KEY, 'timeline', params],
    queryFn: async () => {
      const response = await apiClient.get<ApiResponse<SupplierActivityEvent[]>>(
        '/supplier-collaboration/timeline',
        {
          params: {
            vendor_id: params.vendorId,
            object_type: params.objectType,
            object_id: params.objectId,
          },
        },
      );
      return response.data.data;
    },
  });
}
