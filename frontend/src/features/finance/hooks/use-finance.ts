import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { apiClient } from '@/lib/api';
import type { ApiResponse } from '@/types';
import type {
  APPosting,
  FinanceDashboard,
  FinanceTolerance,
  IntegrationEvent,
  InvoiceException,
  PaymentProposal,
  PaymentRun,
} from '../types';

const FINANCE_QUERY_KEY = 'finance';

export function useFinanceDashboard() {
  return useQuery({
    queryKey: [FINANCE_QUERY_KEY, 'dashboard'],
    queryFn: async () => {
      const response = await apiClient.get<ApiResponse<FinanceDashboard>>('/finance/dashboard');
      return response.data.data;
    },
  });
}

export function useFinanceTolerances() {
  return useQuery({
    queryKey: [FINANCE_QUERY_KEY, 'tolerances'],
    queryFn: async () => {
      const response = await apiClient.get<ApiResponse<FinanceTolerance[]>>('/finance/tolerances');
      return response.data.data;
    },
  });
}

export function useUpsertFinanceTolerance() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: async (input: { toleranceType: string; percentTolerance: number; amountTolerance: number }) => {
      const response = await apiClient.post<ApiResponse<FinanceTolerance>>('/finance/tolerances', {
        tolerance_type: input.toleranceType,
        percent_tolerance: input.percentTolerance,
        amount_tolerance: input.amountTolerance,
      });
      return response.data.data;
    },
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: [FINANCE_QUERY_KEY, 'tolerances'] });
    },
  });
}

export function useInvoiceExceptions() {
  return useQuery({
    queryKey: [FINANCE_QUERY_KEY, 'invoice-exceptions'],
    queryFn: async () => {
      const response = await apiClient.get<ApiResponse<InvoiceException[]>>('/finance/invoice-exceptions');
      return response.data.data;
    },
  });
}

export function usePaymentProposals() {
  return useQuery({
    queryKey: [FINANCE_QUERY_KEY, 'payment-proposals'],
    queryFn: async () => {
      const response = await apiClient.get<ApiResponse<PaymentProposal[]>>('/finance/payment-proposals');
      return response.data.data;
    },
  });
}

export function useCreatePaymentProposal() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: async (input: { vendorId?: string; dueOnOrBefore: string }) => {
      const payload: Record<string, unknown> = {
        due_on_or_before: input.dueOnOrBefore,
      };
      if (input.vendorId) {
        payload.vendor_id = input.vendorId;
      }
      const response = await apiClient.post<ApiResponse<PaymentProposal>>('/finance/payment-proposals', payload);
      return response.data.data;
    },
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: [FINANCE_QUERY_KEY] });
    },
  });
}

export function usePaymentRuns() {
  return useQuery({
    queryKey: [FINANCE_QUERY_KEY, 'payment-runs'],
    queryFn: async () => {
      const response = await apiClient.get<ApiResponse<PaymentRun[]>>('/finance/payment-runs');
      return response.data.data;
    },
  });
}

export function useCreatePaymentRun() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: async (input: { proposalId: string; bankReference?: string }) => {
      const payload: Record<string, unknown> = {
        proposal_id: input.proposalId,
      };
      if (input.bankReference) {
        payload.bank_reference = input.bankReference;
      }
      const response = await apiClient.post<ApiResponse<PaymentRun>>('/finance/payment-runs', payload);
      return response.data.data;
    },
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: [FINANCE_QUERY_KEY] });
    },
  });
}

export function useIntegrationEvents() {
  return useQuery({
    queryKey: [FINANCE_QUERY_KEY, 'integration-events'],
    queryFn: async () => {
      const response = await apiClient.get<ApiResponse<IntegrationEvent[]>>('/finance/integration-events');
      return response.data.data;
    },
  });
}

export function usePostInvoiceToAP() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: async (input: { invoiceId: string; idempotencyKey: string }) => {
      const response = await apiClient.post<ApiResponse<APPosting>>(`/finance/invoices/${input.invoiceId}/ap-postings`, {
        idempotency_key: input.idempotencyKey,
      });
      return response.data.data;
    },
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: [FINANCE_QUERY_KEY] });
    },
  });
}
