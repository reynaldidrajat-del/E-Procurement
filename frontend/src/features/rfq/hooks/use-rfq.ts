import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query';
import { apiClient } from '@/lib/api';
import type { ApiResponse, ListQueryParams } from '@/types';
import type {
  Rfq,
  RfqItem,
  RfqVendor,
  Clarification,
  Addendum,
  Bid,
  CreateRfqRequest,
  InviteVendorsRequest,
  AnswerClarificationRequest,
  CreateAddendumRequest,
  RouteOverrideRequest,
  FewerVendorsOverrideRequest,
  VendorSearchResult,
} from '../types';

const RFQ_QUERY_KEY = 'rfqs';
const RFQ_VENDORS_KEY = 'rfq-vendors';
const RFQ_CLARIFICATIONS_KEY = 'rfq-clarifications';
const RFQ_ADDENDUMS_KEY = 'rfq-addendums';
const RFQ_BIDS_KEY = 'rfq-bids';
const RFQ_ITEMS_KEY = 'rfq-items';

function normalizeAddendum(addendum: Addendum & { createdAt?: string }): Addendum {
  return {
    ...addendum,
    description: addendum.description ?? addendum.content ?? '',
    deadlineExtension: addendum.deadlineExtension ?? addendum.extendDeadline,
    issuedAt: addendum.issuedAt ?? addendum.createdAt ?? '',
  };
}

// --- RFQ CRUD ---

export function useRfqs(params?: ListQueryParams) {
  return useQuery({
    queryKey: [RFQ_QUERY_KEY, params],
    queryFn: async () => {
      const response = await apiClient.get<ApiResponse<Rfq[]>>('/rfqs', { params });
      return response.data;
    },
  });
}

export function useRfq(id: string) {
  return useQuery({
    queryKey: [RFQ_QUERY_KEY, id],
    queryFn: async () => {
      const response = await apiClient.get<ApiResponse<Rfq>>(`/rfqs/${id}`);
      return response.data.data;
    },
    enabled: !!id,
  });
}

export function useCreateRfq() {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: async (data: CreateRfqRequest) => {
      const response = await apiClient.post<ApiResponse<Rfq>>('/rfqs', {
        project_id: data.projectId,
        wbs_id: data.wbsId,
        cost_code_id: data.costCodeId,
        package_id: data.packageId,
        pr_id: data.prId,
        title: data.title,
        level: data.level,
        procurement_route: data.procurementRoute,
        scope_of_work: data.scopeOfWork,
        submission_deadline: data.submissionDeadline,
        bid_validity_days: data.bidValidityDays,
        payment_terms: data.paymentTerms,
        evaluation_method: data.evaluationMethod,
        technical_weight: data.technicalWeight,
        commercial_weight: data.commercialWeight,
        clarification_deadline: data.clarificationDeadline,
        sealed_bidding: data.sealedBidding,
        bid_opening_time: data.bidOpeningTime,
        direct_appointment_justification: data.directAppointmentJustification,
      });
      return response.data.data;
    },
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: [RFQ_QUERY_KEY] });
    },
  });
}

export function usePublishRfq(rfqId: string) {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: async () => {
      const response = await apiClient.post<ApiResponse<Rfq>>(`/rfqs/${rfqId}/publish`);
      return response.data.data;
    },
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: [RFQ_QUERY_KEY] });
    },
  });
}

// --- RFQ Items ---

export function useRfqItems(rfqId: string) {
  return useQuery({
    queryKey: [RFQ_ITEMS_KEY, rfqId],
    queryFn: async () => {
      const response = await apiClient.get<ApiResponse<RfqItem[]>>(`/rfqs/${rfqId}/items`);
      return response.data.data;
    },
    enabled: !!rfqId,
  });
}

// --- Vendor Invitation ---

export function useRfqVendors(rfqId: string) {
  return useQuery({
    queryKey: [RFQ_VENDORS_KEY, rfqId],
    queryFn: async () => {
      const response = await apiClient.get<ApiResponse<RfqVendor[]>>(`/rfqs/${rfqId}/vendors`);
      return response.data.data;
    },
    enabled: !!rfqId,
  });
}

export function useInviteVendors(rfqId: string) {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: async (data: InviteVendorsRequest) => {
      const response = await apiClient.post<ApiResponse<RfqVendor[]>>(
        `/rfqs/${rfqId}/vendors`,
        { vendor_ids: data.vendorIds },
      );
      return response.data.data;
    },
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: [RFQ_VENDORS_KEY, rfqId] });
    },
  });
}

export function useSearchVendors(query: string) {
  return useQuery({
    queryKey: ['vendor-search', query],
    queryFn: async () => {
      const response = await apiClient.get<ApiResponse<VendorSearchResult[]>>(
        '/vendors',
        { params: { search: query, status: 'registered,qualified,preferred', page_size: 20 } },
      );
      return response.data.data;
    },
    enabled: query.length >= 2,
  });
}

// --- Clarifications ---

export function useRfqClarifications(rfqId: string) {
  return useQuery({
    queryKey: [RFQ_CLARIFICATIONS_KEY, rfqId],
    queryFn: async () => {
      const response = await apiClient.get<ApiResponse<Clarification[]>>(
        `/rfqs/${rfqId}/clarifications`,
      );
      return response.data.data;
    },
    enabled: !!rfqId,
  });
}

export function useAnswerClarification(rfqId: string) {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: async (data: AnswerClarificationRequest) => {
      const response = await apiClient.post<ApiResponse<Clarification>>(
        `/rfqs/${rfqId}/clarifications/answer`,
        {
          clarification_id: data.clarificationId,
          answer: data.answer,
          visibility: data.visibility,
        },
      );
      return response.data.data;
    },
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: [RFQ_CLARIFICATIONS_KEY, rfqId] });
    },
  });
}

// --- Addendums ---

export function useRfqAddendums(rfqId: string) {
  return useQuery({
    queryKey: [RFQ_ADDENDUMS_KEY, rfqId],
    queryFn: async () => {
      const response = await apiClient.get<ApiResponse<Addendum[]>>(`/rfqs/${rfqId}/addendums`);
      return response.data.data.map(normalizeAddendum);
    },
    enabled: !!rfqId,
  });
}

export function useCreateAddendum(rfqId: string) {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: async (data: CreateAddendumRequest) => {
      const response = await apiClient.post<ApiResponse<Addendum>>(
        `/rfqs/${rfqId}/addendums`,
        {
          title: data.title,
          content: data.description,
          extend_deadline: data.deadlineExtension,
        },
      );
      return normalizeAddendum(response.data.data);
    },
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: [RFQ_ADDENDUMS_KEY, rfqId] });
      void queryClient.invalidateQueries({ queryKey: [RFQ_QUERY_KEY, rfqId] });
    },
  });
}

// --- Bids ---

export function useRfqBids(rfqId: string) {
  return useQuery({
    queryKey: [RFQ_BIDS_KEY, rfqId],
    queryFn: async () => {
      const response = await apiClient.get<ApiResponse<Bid[]>>(`/rfqs/${rfqId}/bids`);
      return response.data.data;
    },
    enabled: !!rfqId,
  });
}

// --- Overrides ---

export function useRouteOverride(rfqId: string) {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: async (data: RouteOverrideRequest) => {
      const response = await apiClient.post<ApiResponse<{ approved: boolean }>>(
        `/rfqs/${rfqId}/route-override`,
        { justification: data.justification },
      );
      return response.data.data;
    },
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: [RFQ_QUERY_KEY, rfqId] });
    },
  });
}

export function useFewerVendorsOverride(rfqId: string) {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: async (data: FewerVendorsOverrideRequest) => {
      const response = await apiClient.post<ApiResponse<{ approved: boolean }>>(
        `/rfqs/${rfqId}/fewer-vendors-override`,
        { justification: data.justification },
      );
      return response.data.data;
    },
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: [RFQ_QUERY_KEY, rfqId] });
      void queryClient.invalidateQueries({ queryKey: [RFQ_VENDORS_KEY, rfqId] });
    },
  });
}
