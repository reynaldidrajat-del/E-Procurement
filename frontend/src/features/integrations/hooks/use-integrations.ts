import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { apiClient } from '@/lib/api';
import type { ApiResponse } from '@/types';
import type {
  IntegrationConnector,
  IntegrationDashboard,
  IntegrationJob,
  IntegrationWebhook,
  MasterDataSyncRun,
  SupplierNetworkMessage,
} from '../types';

const INTEGRATIONS_QUERY_KEY = 'integrations';

export function useIntegrationDashboard() {
  return useQuery({
    queryKey: [INTEGRATIONS_QUERY_KEY, 'dashboard'],
    queryFn: async () => {
      const response = await apiClient.get<ApiResponse<IntegrationDashboard>>('/integrations/dashboard');
      return response.data.data;
    },
  });
}

export function useIntegrationConnectors() {
  return useQuery({
    queryKey: [INTEGRATIONS_QUERY_KEY, 'connectors'],
    queryFn: async () => {
      const response = await apiClient.get<ApiResponse<IntegrationConnector[]>>('/integrations/connectors');
      return response.data.data;
    },
  });
}

export function useIntegrationJobs() {
  return useQuery({
    queryKey: [INTEGRATIONS_QUERY_KEY, 'jobs'],
    queryFn: async () => {
      const response = await apiClient.get<ApiResponse<IntegrationJob[]>>('/integrations/jobs');
      return response.data.data;
    },
  });
}

export function useIntegrationWebhooks() {
  return useQuery({
    queryKey: [INTEGRATIONS_QUERY_KEY, 'webhooks'],
    queryFn: async () => {
      const response = await apiClient.get<ApiResponse<IntegrationWebhook[]>>('/integrations/webhooks');
      return response.data.data;
    },
  });
}

export function useMasterDataSyncRuns() {
  return useQuery({
    queryKey: [INTEGRATIONS_QUERY_KEY, 'sync-runs'],
    queryFn: async () => {
      const response = await apiClient.get<ApiResponse<MasterDataSyncRun[]>>('/integrations/sync-runs');
      return response.data.data;
    },
  });
}

export function useSupplierNetworkMessages() {
  return useQuery({
    queryKey: [INTEGRATIONS_QUERY_KEY, 'supplier-messages'],
    queryFn: async () => {
      const response = await apiClient.get<ApiResponse<SupplierNetworkMessage[]>>('/integrations/supplier-messages');
      return response.data.data;
    },
  });
}

export function useUpsertConnector() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: async (input: { connectorKey: string; displayName: string; connectorType: string }) => {
      const response = await apiClient.post<ApiResponse<IntegrationConnector>>('/integrations/connectors', {
        connector_key: input.connectorKey,
        connector_type: input.connectorType,
        display_name: input.displayName,
        status: 'draft',
        config: { mode: 'manual' },
      });
      return response.data.data;
    },
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: [INTEGRATIONS_QUERY_KEY] });
    },
  });
}

export function useCreateIntegrationJob() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: async (input: { connectorId: string; jobKey: string; jobType: string }) => {
      const response = await apiClient.post<ApiResponse<IntegrationJob>>('/integrations/jobs', {
        connector_id: input.connectorId,
        job_key: input.jobKey,
        job_type: input.jobType,
        object_type: 'manual_test',
        idempotency_key: input.jobKey,
        payload: { job_type: input.jobType },
      });
      return response.data.data;
    },
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: [INTEGRATIONS_QUERY_KEY] });
    },
  });
}

export function useUpsertWebhook() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: async (input: { webhookKey: string; eventType: string; targetUrl: string }) => {
      const response = await apiClient.post<ApiResponse<IntegrationWebhook>>('/integrations/webhooks', {
        webhook_key: input.webhookKey,
        event_type: input.eventType,
        target_url: input.targetUrl,
      });
      return response.data.data;
    },
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: [INTEGRATIONS_QUERY_KEY] });
    },
  });
}

export function useCreateSyncRun() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: async (input: { connectorId: string; syncType: string }) => {
      const response = await apiClient.post<ApiResponse<MasterDataSyncRun>>('/integrations/sync-runs', {
        connector_id: input.connectorId,
        sync_type: input.syncType,
        direction: 'inbound',
      });
      return response.data.data;
    },
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: [INTEGRATIONS_QUERY_KEY] });
    },
  });
}
