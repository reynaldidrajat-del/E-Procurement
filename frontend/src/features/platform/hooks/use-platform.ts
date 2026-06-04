import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { apiClient } from '@/lib/api';
import type { ApiResponse } from '@/types';
import type {
  BackupRunbook,
  EnterpriseOrganization,
  HardeningDashboard,
  IdentityProvider,
  PlatformSetting,
  SIEMEvent,
} from '../types';

const PLATFORM_QUERY_KEY = 'platform';

export function useHardeningDashboard() {
  return useQuery({
    queryKey: [PLATFORM_QUERY_KEY, 'dashboard'],
    queryFn: async () => {
      const response = await apiClient.get<ApiResponse<HardeningDashboard>>('/platform/dashboard');
      return response.data.data;
    },
  });
}

export function useEnterpriseOrganizations() {
  return useQuery({
    queryKey: [PLATFORM_QUERY_KEY, 'organizations'],
    queryFn: async () => {
      const response = await apiClient.get<ApiResponse<EnterpriseOrganization[]>>('/platform/organizations');
      return response.data.data;
    },
  });
}

export function usePlatformSettings() {
  return useQuery({
    queryKey: [PLATFORM_QUERY_KEY, 'settings'],
    queryFn: async () => {
      const response = await apiClient.get<ApiResponse<PlatformSetting[]>>('/platform/settings');
      return response.data.data;
    },
  });
}

export function useIdentityProviders() {
  return useQuery({
    queryKey: [PLATFORM_QUERY_KEY, 'identity-providers'],
    queryFn: async () => {
      const response = await apiClient.get<ApiResponse<IdentityProvider[]>>('/platform/identity-providers');
      return response.data.data;
    },
  });
}

export function useSIEMEvents() {
  return useQuery({
    queryKey: [PLATFORM_QUERY_KEY, 'siem-events'],
    queryFn: async () => {
      const response = await apiClient.get<ApiResponse<SIEMEvent[]>>('/platform/siem-events');
      return response.data.data;
    },
  });
}

export function useBackupRunbooks() {
  return useQuery({
    queryKey: [PLATFORM_QUERY_KEY, 'runbooks'],
    queryFn: async () => {
      const response = await apiClient.get<ApiResponse<BackupRunbook[]>>('/platform/runbooks');
      return response.data.data;
    },
  });
}

export function useCreateOrganization() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: async (input: { code: string; name: string; orgType: string; countryCode: string }) => {
      const response = await apiClient.post<ApiResponse<EnterpriseOrganization>>('/platform/organizations', {
        code: input.code,
        name: input.name,
        org_type: input.orgType,
        country_code: input.countryCode,
      });
      return response.data.data;
    },
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: [PLATFORM_QUERY_KEY, 'organizations'] });
      void queryClient.invalidateQueries({ queryKey: [PLATFORM_QUERY_KEY, 'dashboard'] });
    },
  });
}

export function useUpsertSetting() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: async (input: { settingKey: string; settingScope: string; settingValue: Record<string, unknown> }) => {
      const response = await apiClient.post<ApiResponse<PlatformSetting>>('/platform/settings', {
        setting_key: input.settingKey,
        setting_scope: input.settingScope,
        setting_value: input.settingValue,
        is_sensitive: false,
      });
      return response.data.data;
    },
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: [PLATFORM_QUERY_KEY, 'settings'] });
      void queryClient.invalidateQueries({ queryKey: [PLATFORM_QUERY_KEY, 'dashboard'] });
    },
  });
}

export function useUpsertIdentityProvider() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: async (input: {
      providerKey: string;
      displayName: string;
      protocol: 'oidc' | 'saml';
      issuerUrl: string;
      status: 'draft' | 'active' | 'disabled';
    }) => {
      const response = await apiClient.post<ApiResponse<IdentityProvider>>('/platform/identity-providers', {
        provider_key: input.providerKey,
        display_name: input.displayName,
        protocol: input.protocol,
        issuer_url: input.issuerUrl,
        jit_provisioning_enabled: false,
        status: input.status,
      });
      return response.data.data;
    },
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: [PLATFORM_QUERY_KEY, 'identity-providers'] });
      void queryClient.invalidateQueries({ queryKey: [PLATFORM_QUERY_KEY, 'dashboard'] });
    },
  });
}

export function useCreateSIEMEvent() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: async (input: { eventType: string; severity: 'info' | 'warning' | 'critical'; source: string }) => {
      const response = await apiClient.post<ApiResponse<SIEMEvent>>('/platform/siem-events', {
        event_type: input.eventType,
        severity: input.severity,
        source: input.source,
        payload: { source: input.source, event_type: input.eventType },
      });
      return response.data.data;
    },
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: [PLATFORM_QUERY_KEY, 'siem-events'] });
      void queryClient.invalidateQueries({ queryKey: [PLATFORM_QUERY_KEY, 'dashboard'] });
    },
  });
}

export function useUpsertRunbook() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: async (input: {
      runbookKey: string;
      title: string;
      environment: 'development' | 'staging' | 'production';
      rpoMinutes: number;
      rtoMinutes: number;
      storageLocation: string;
      verificationStatus: 'not_verified' | 'scheduled' | 'verified' | 'failed';
    }) => {
      const response = await apiClient.post<ApiResponse<BackupRunbook>>('/platform/runbooks', {
        runbook_key: input.runbookKey,
        title: input.title,
        environment: input.environment,
        rpo_minutes: input.rpoMinutes,
        rto_minutes: input.rtoMinutes,
        storage_location: input.storageLocation,
        verification_status: input.verificationStatus,
      });
      return response.data.data;
    },
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: [PLATFORM_QUERY_KEY, 'runbooks'] });
      void queryClient.invalidateQueries({ queryKey: [PLATFORM_QUERY_KEY, 'dashboard'] });
    },
  });
}
