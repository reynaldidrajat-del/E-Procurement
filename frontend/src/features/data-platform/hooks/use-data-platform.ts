import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { apiClient } from '@/lib/api';
import type { ApiResponse } from '@/types';
import type {
  BenchmarkMetric,
  DataPlatformDashboard,
  DataQualityFinding,
  QueryPerformanceSample,
  ReportCacheEntry,
  ReportSubscription,
} from '../types';

const DATA_PLATFORM_QUERY_KEY = 'data-platform';

export function useDataPlatformDashboard() {
  return useQuery({
    queryKey: [DATA_PLATFORM_QUERY_KEY, 'dashboard'],
    queryFn: async () => {
      const response = await apiClient.get<ApiResponse<DataPlatformDashboard>>('/data-platform/dashboard');
      return response.data.data;
    },
  });
}

export function useReportCacheEntries() {
  return useQuery({
    queryKey: [DATA_PLATFORM_QUERY_KEY, 'cache'],
    queryFn: async () => {
      const response = await apiClient.get<ApiResponse<ReportCacheEntry[]>>('/data-platform/cache');
      return response.data.data;
    },
  });
}

export function useReportSubscriptions() {
  return useQuery({
    queryKey: [DATA_PLATFORM_QUERY_KEY, 'subscriptions'],
    queryFn: async () => {
      const response = await apiClient.get<ApiResponse<ReportSubscription[]>>('/data-platform/subscriptions');
      return response.data.data;
    },
  });
}

export function useDataQualityFindings() {
  return useQuery({
    queryKey: [DATA_PLATFORM_QUERY_KEY, 'quality-findings'],
    queryFn: async () => {
      const response = await apiClient.get<ApiResponse<DataQualityFinding[]>>('/data-platform/quality-findings');
      return response.data.data;
    },
  });
}

export function useQueryPerformanceSamples() {
  return useQuery({
    queryKey: [DATA_PLATFORM_QUERY_KEY, 'performance-samples'],
    queryFn: async () => {
      const response = await apiClient.get<ApiResponse<QueryPerformanceSample[]>>('/data-platform/performance-samples');
      return response.data.data;
    },
  });
}

export function useBenchmarkMetrics() {
  return useQuery({
    queryKey: [DATA_PLATFORM_QUERY_KEY, 'benchmarks'],
    queryFn: async () => {
      const response = await apiClient.get<ApiResponse<BenchmarkMetric[]>>('/data-platform/benchmarks');
      return response.data.data;
    },
  });
}

export function useCreateQualityFinding() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: async (input: { findingKey: string; entityType: string; ruleName: string; description: string }) => {
      const response = await apiClient.post<ApiResponse<DataQualityFinding>>('/data-platform/quality-findings', {
        finding_key: input.findingKey,
        entity_type: input.entityType,
        rule_name: input.ruleName,
        severity: 'warning',
        description: input.description,
      });
      return response.data.data;
    },
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: [DATA_PLATFORM_QUERY_KEY] });
    },
  });
}

export function useCreatePerformanceSample() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: async (input: { queryKey: string; routePath: string; durationMs: number }) => {
      const response = await apiClient.post<ApiResponse<QueryPerformanceSample>>('/data-platform/performance-samples', {
        query_key: input.queryKey,
        route_path: input.routePath,
        duration_ms: input.durationMs,
        row_count: 0,
        cache_hit: false,
      });
      return response.data.data;
    },
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: [DATA_PLATFORM_QUERY_KEY] });
    },
  });
}

export function useUpsertReportSubscription() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: async (input: { subscriptionKey: string; reportType: string; scheduleCron: string }) => {
      const response = await apiClient.post<ApiResponse<ReportSubscription>>('/data-platform/subscriptions', {
        subscription_key: input.subscriptionKey,
        report_type: input.reportType,
        delivery_channel: 'email',
        recipients: [],
        filter_json: {},
        schedule_cron: input.scheduleCron,
      });
      return response.data.data;
    },
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: [DATA_PLATFORM_QUERY_KEY] });
    },
  });
}

export function useUpsertBenchmark() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: async (input: { benchmarkKey: string; metricName: string; benchmarkValue: number }) => {
      const response = await apiClient.post<ApiResponse<BenchmarkMetric>>('/data-platform/benchmarks', {
        benchmark_key: input.benchmarkKey,
        metric_name: input.metricName,
        benchmark_value: input.benchmarkValue,
        source: 'internal_target',
        effective_from: '2026-01-01',
      });
      return response.data.data;
    },
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: [DATA_PLATFORM_QUERY_KEY] });
    },
  });
}
