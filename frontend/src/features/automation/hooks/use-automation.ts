import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { apiClient } from '@/lib/api';
import type { ApiResponse } from '@/types';
import type {
  AutomationDashboard,
  DomainEvent,
  EventSubscription,
  WorkflowRule,
  WorkflowRuleSet,
} from '../types';

const AUTOMATION_QUERY_KEY = 'automation';

export function useAutomationDashboard() {
  return useQuery({
    queryKey: [AUTOMATION_QUERY_KEY, 'dashboard'],
    queryFn: async () => {
      const response = await apiClient.get<ApiResponse<AutomationDashboard>>('/automation/dashboard');
      return response.data.data;
    },
  });
}

export function useWorkflowRuleSets() {
  return useQuery({
    queryKey: [AUTOMATION_QUERY_KEY, 'rule-sets'],
    queryFn: async () => {
      const response = await apiClient.get<ApiResponse<WorkflowRuleSet[]>>('/automation/rule-sets');
      return response.data.data;
    },
  });
}

export function useWorkflowRules() {
  return useQuery({
    queryKey: [AUTOMATION_QUERY_KEY, 'rules'],
    queryFn: async () => {
      const response = await apiClient.get<ApiResponse<WorkflowRule[]>>('/automation/rules');
      return response.data.data;
    },
  });
}

export function useDomainEvents() {
  return useQuery({
    queryKey: [AUTOMATION_QUERY_KEY, 'domain-events'],
    queryFn: async () => {
      const response = await apiClient.get<ApiResponse<DomainEvent[]>>('/automation/domain-events');
      return response.data.data;
    },
  });
}

export function useEventSubscriptions() {
  return useQuery({
    queryKey: [AUTOMATION_QUERY_KEY, 'subscriptions'],
    queryFn: async () => {
      const response = await apiClient.get<ApiResponse<EventSubscription[]>>('/automation/subscriptions');
      return response.data.data;
    },
  });
}

export function useUpsertRuleSet() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: async (input: { ruleSetKey: string; name: string; objectType: string; description?: string }) => {
      const response = await apiClient.post<ApiResponse<WorkflowRuleSet>>('/automation/rule-sets', {
        rule_set_key: input.ruleSetKey,
        name: input.name,
        object_type: input.objectType,
        description: input.description,
      });
      return response.data.data;
    },
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: [AUTOMATION_QUERY_KEY] });
    },
  });
}

export function useUpsertRule() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: async (input: { ruleSetId: string; ruleName: string; priority: number }) => {
      const response = await apiClient.post<ApiResponse<WorkflowRule>>('/automation/rules', {
        rule_set_id: input.ruleSetId,
        priority: input.priority,
        rule_name: input.ruleName,
        condition_json: { estimated_value_gte: 100000000 },
        action_json: { route_to_role: 'procurement_manager', sla_hours: 24 },
        is_active: true,
      });
      return response.data.data;
    },
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: [AUTOMATION_QUERY_KEY] });
    },
  });
}

export function useCreateDomainEvent() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: async (input: { eventType: string; aggregateType: string; aggregateId: string }) => {
      const response = await apiClient.post<ApiResponse<DomainEvent>>('/automation/domain-events', {
        event_type: input.eventType,
        aggregate_type: input.aggregateType,
        aggregate_id: input.aggregateId,
        payload: {
          event_type: input.eventType,
          aggregate_type: input.aggregateType,
        },
      });
      return response.data.data;
    },
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: [AUTOMATION_QUERY_KEY] });
    },
  });
}

export function useUpsertSubscription() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: async (input: { subscriptionKey: string; eventType: string; handlerName: string }) => {
      const response = await apiClient.post<ApiResponse<EventSubscription>>('/automation/subscriptions', {
        subscription_key: input.subscriptionKey,
        event_type: input.eventType,
        handler_name: input.handlerName,
        max_attempts: 5,
        retry_backoff_seconds: 300,
      });
      return response.data.data;
    },
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: [AUTOMATION_QUERY_KEY] });
    },
  });
}
