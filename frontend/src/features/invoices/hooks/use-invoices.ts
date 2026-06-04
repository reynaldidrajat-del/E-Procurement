import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query';
import { apiClient } from '@/lib/api';
import type { ApiResponse, ListQueryParams } from '@/types';
import type {
  Invoice,
  MatchResult,
  InvoiceListFilters,
  VerifyInvoiceRequest,
  UpdatePaymentStatusRequest,
  InvoiceNotification,
  CreateInvoiceRequest,
} from '../types';

const INVOICE_QUERY_KEY = 'invoices';
const INVOICE_NOTIFICATIONS_KEY = 'invoice-notifications';

function toInvoiceListParams(params?: ListQueryParams & InvoiceListFilters) {
  if (!params) {
    return undefined;
  }

  const { page, pageSize, vendorId, poId, invoiceType, ...rest } = params;
  const limit = pageSize;
  const offset = page && pageSize ? (page - 1) * pageSize : undefined;

  return {
    ...rest,
    limit,
    offset,
    vendor_id: vendorId,
    po_id: poId,
    invoice_type: invoiceType,
  };
}

function normalizeInvoice(invoice: Invoice): Invoice {
  const isMaterial = !!invoice.poId;
  const totalValue = invoice.totalValue ?? invoice.value ?? 0;

  return {
    ...invoice,
    invoiceType: invoice.invoiceType ?? (isMaterial ? 'material' : 'service'),
    currency: invoice.currency ?? 'IDR',
    value: invoice.value ?? totalValue,
    subtotal: invoice.subtotal ?? totalValue,
    taxAmount: invoice.taxAmount ?? 0,
    totalValue,
    attachments: invoice.attachments ?? [],
  };
}

export function useInvoices(params?: ListQueryParams & InvoiceListFilters) {
  return useQuery({
    queryKey: [INVOICE_QUERY_KEY, params],
    queryFn: async () => {
      const response = await apiClient.get<ApiResponse<Invoice[]>>(
        '/invoices',
        { params: toInvoiceListParams(params) },
      );
      return {
        ...response.data,
        data: response.data.data.map(normalizeInvoice),
      };
    },
  });
}

export function useInvoice(id: string) {
  return useQuery({
    queryKey: [INVOICE_QUERY_KEY, id],
    queryFn: async () => {
      const response = await apiClient.get<ApiResponse<Invoice>>(
        `/invoices/${id}`,
      );
      return normalizeInvoice(response.data.data);
    },
    enabled: !!id,
  });
}

export function useCreateInvoice() {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: async (data: CreateInvoiceRequest) => {
      const response = await apiClient.post<ApiResponse<Invoice>>(
        '/invoices',
        {
          invoice_number: data.invoiceNumber,
          vendor_id: data.vendorId,
          po_id: data.invoiceType === 'material' ? data.poId ?? '' : '',
          contract_id: data.invoiceType === 'service' ? data.contractId ?? '' : '',
          invoice_date: data.invoiceDate,
          value: data.totalValue,
          tax_invoice_number: data.taxInvoiceNumber ?? '',
          grn_ids: [],
        },
      );
      return normalizeInvoice(response.data.data);
    },
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: [INVOICE_QUERY_KEY] });
    },
  });
}

export function useThreeWayMatch(invoiceId: string) {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: async () => {
      const response = await apiClient.post<ApiResponse<MatchResult>>(
        `/invoices/${invoiceId}/match`,
      );
      return response.data.data;
    },
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: [INVOICE_QUERY_KEY, invoiceId] });
      void queryClient.invalidateQueries({ queryKey: [INVOICE_QUERY_KEY] });
    },
  });
}

export function useVerifyInvoice(invoiceId: string) {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: async (data: VerifyInvoiceRequest) => {
      const response = await apiClient.post<ApiResponse<Invoice>>(
        `/invoices/${invoiceId}/verify`,
        {
          approved: data.approved,
          notes: data.notes ?? '',
          rejection_reason: data.rejectionReason ?? '',
        },
      );
      return response.data.data;
    },
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: [INVOICE_QUERY_KEY, invoiceId] });
      void queryClient.invalidateQueries({ queryKey: [INVOICE_QUERY_KEY] });
    },
  });
}

export function useUpdatePaymentStatus(invoiceId: string) {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: async (data: UpdatePaymentStatusRequest) => {
      const response = await apiClient.patch<ApiResponse<Invoice>>(
        `/invoices/${invoiceId}/payment-status`,
        {
          status: data.status,
          notes: data.notes ?? '',
          payment_reference: data.paymentReference ?? '',
          payment_date: data.paymentDate ?? '',
        },
      );
      return response.data.data;
    },
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: [INVOICE_QUERY_KEY, invoiceId] });
      void queryClient.invalidateQueries({ queryKey: [INVOICE_QUERY_KEY] });
    },
  });
}

export function useInvoiceNotifications() {
  return useQuery({
    queryKey: [INVOICE_NOTIFICATIONS_KEY],
    queryFn: async () => {
      const response = await apiClient.get<ApiResponse<InvoiceNotification[]>>(
        '/notifications',
        { params: { category: 'invoice' } },
      );
      return response.data.data;
    },
  });
}
