import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { apiClient } from '@/lib/api';
import type { ApiResponse } from '@/types';
import type {
  AwardRecommendation,
  AwardScenario,
  CreateSourcingCriteriaRequest,
  CreateSourcingEventRequest,
  SourcingCriteria,
  SourcingDashboard,
  SourcingEvent,
  SourcingStage,
  SourcingTemplate,
} from '../types';

const SOURCING_QUERY_KEY = 'sourcing';

export function useSourcingTemplates() {
  return useQuery({
    queryKey: [SOURCING_QUERY_KEY, 'templates'],
    queryFn: async () => {
      const response = await apiClient.get<ApiResponse<SourcingTemplate[]>>('/sourcing/templates');
      return response.data.data;
    },
  });
}

export function useSourcingDashboard() {
  return useQuery({
    queryKey: [SOURCING_QUERY_KEY, 'dashboard'],
    queryFn: async () => {
      const response = await apiClient.get<ApiResponse<SourcingDashboard>>('/sourcing/dashboard');
      return response.data.data;
    },
  });
}

export function useSourcingEvents(stage?: SourcingStage | undefined) {
  return useQuery({
    queryKey: [SOURCING_QUERY_KEY, 'events', stage],
    queryFn: async () => {
      const response = await apiClient.get<ApiResponse<SourcingEvent[]>>('/sourcing/events', {
        params: { stage },
      });
      return response.data.data;
    },
  });
}

export function useCreateSourcingEvent() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: async (input: CreateSourcingEventRequest) => {
      const response = await apiClient.post<ApiResponse<SourcingEvent>>('/sourcing/events', {
        rfq_id: input.rfqId,
        template_id: input.templateId,
        title: input.title,
        opportunity_summary: input.opportunitySummary,
        event_type: input.eventType,
        sealed_bidding: input.sealedBidding,
        late_bid_policy: input.lateBidPolicy,
      });
      return response.data.data;
    },
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: [SOURCING_QUERY_KEY] });
    },
  });
}

export function useUpdateSourcingStage(eventId: string) {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: async (stage: SourcingStage) => {
      const response = await apiClient.patch<ApiResponse<SourcingEvent>>(
        `/sourcing/events/${eventId}/stage`,
        { stage },
      );
      return response.data.data;
    },
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: [SOURCING_QUERY_KEY] });
    },
  });
}

export function useSourcingCriteria(eventId: string) {
  return useQuery({
    queryKey: [SOURCING_QUERY_KEY, 'criteria', eventId],
    queryFn: async () => {
      const response = await apiClient.get<ApiResponse<SourcingCriteria[]>>(
        `/sourcing/events/${eventId}/criteria`,
      );
      return response.data.data;
    },
    enabled: !!eventId,
  });
}

export function useCreateSourcingCriteria(eventId: string) {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: async (input: CreateSourcingCriteriaRequest) => {
      const response = await apiClient.post<ApiResponse<SourcingCriteria>>(
        `/sourcing/events/${eventId}/criteria`,
        {
          criteria_type: input.criteriaType,
          name: input.name,
          weight: input.weight,
          pass_fail: input.passFail,
          minimum_score: input.minimumScore,
          sort_order: input.sortOrder,
        },
      );
      return response.data.data;
    },
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: [SOURCING_QUERY_KEY, 'criteria', eventId] });
    },
  });
}

export function useOpenSourcingBids(eventId: string) {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: async (minutes: string) => {
      const response = await apiClient.post<ApiResponse<unknown>>(
        `/sourcing/events/${eventId}/bid-opening`,
        { minutes },
      );
      return response.data.data;
    },
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: [SOURCING_QUERY_KEY] });
    },
  });
}

export function useCreateNegotiationRound(eventId: string) {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: async (input: { roundType: 'clarification' | 'negotiation' | 'bafo'; instructions: string; dueAt?: string | undefined }) => {
      const response = await apiClient.post<ApiResponse<unknown>>(
        `/sourcing/events/${eventId}/negotiation-rounds`,
        {
          round_type: input.roundType,
          instructions: input.instructions,
          due_at: input.dueAt,
        },
      );
      return response.data.data;
    },
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: [SOURCING_QUERY_KEY] });
    },
  });
}

export function useComputeAwardScenario(eventId: string) {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: async (input: { scenario: AwardScenario; budget?: number | undefined }) => {
      const response = await apiClient.post<ApiResponse<AwardRecommendation>>(
        `/sourcing/events/${eventId}/award-scenarios`,
        input,
      );
      return response.data.data;
    },
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: [SOURCING_QUERY_KEY] });
    },
  });
}
