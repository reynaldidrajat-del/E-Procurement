import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { apiClient } from '@/lib/api';
import type { ApiResponse } from '@/types';
import type {
  AnalyticsDashboard,
  Classification,
  ExportJob,
  FraudBoardItem,
  SavingsPipelineItem,
  SpendCubeRow,
} from '../types';

const ANALYTICS_QUERY_KEY = 'analytics';

export function useAnalyticsDashboard() {
  return useQuery({
    queryKey: [ANALYTICS_QUERY_KEY, 'dashboard'],
    queryFn: async () => {
      const response = await apiClient.get<ApiResponse<AnalyticsDashboard>>('/analytics/dashboard');
      return response.data.data;
    },
  });
}

export function useSpendCube() {
  return useQuery({
    queryKey: [ANALYTICS_QUERY_KEY, 'spend-cube'],
    queryFn: async () => {
      const response = await apiClient.get<ApiResponse<SpendCubeRow[]>>('/analytics/spend-cube');
      return response.data.data;
    },
  });
}

export function useClassifications() {
  return useQuery({
    queryKey: [ANALYTICS_QUERY_KEY, 'classifications'],
    queryFn: async () => {
      const response = await apiClient.get<ApiResponse<Classification[]>>('/analytics/classifications');
      return response.data.data;
    },
  });
}

export function useUpsertClassification() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: async (input: { sourceCategory: string; internalCategory: string; unspscCode?: string; confidenceScore: number; status: string }) => {
      const payload: Record<string, unknown> = {
        source_category: input.sourceCategory,
        internal_category: input.internalCategory,
        confidence_score: input.confidenceScore,
        status: input.status,
      };
      if (input.unspscCode) {
        payload.unspsc_code = input.unspscCode;
      }
      const response = await apiClient.post<ApiResponse<Classification>>('/analytics/classifications', payload);
      return response.data.data;
    },
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: [ANALYTICS_QUERY_KEY] });
    },
  });
}

export function useSavingsPipeline() {
  return useQuery({
    queryKey: [ANALYTICS_QUERY_KEY, 'savings-pipeline'],
    queryFn: async () => {
      const response = await apiClient.get<ApiResponse<SavingsPipelineItem[]>>('/analytics/savings-pipeline');
      return response.data.data;
    },
  });
}

export function useCreateSavingsPipelineItem() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: async (input: { category: string; stage: string; baselineAmount: number; currentAmount: number }) => {
      const response = await apiClient.post<ApiResponse<SavingsPipelineItem>>('/analytics/savings-pipeline', {
        source_object_type: 'contract',
        category: input.category,
        stage: input.stage,
        baseline_amount: input.baselineAmount,
        current_amount: input.currentAmount,
      });
      return response.data.data;
    },
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: [ANALYTICS_QUERY_KEY] });
    },
  });
}

export function useFraudBoard() {
  return useQuery({
    queryKey: [ANALYTICS_QUERY_KEY, 'fraud-board'],
    queryFn: async () => {
      const response = await apiClient.get<ApiResponse<FraudBoardItem[]>>('/analytics/fraud-board');
      return response.data.data;
    },
  });
}

export function useExportJobs() {
  return useQuery({
    queryKey: [ANALYTICS_QUERY_KEY, 'export-jobs'],
    queryFn: async () => {
      const response = await apiClient.get<ApiResponse<ExportJob[]>>('/analytics/export-jobs');
      return response.data.data;
    },
  });
}

export function useCreateExportJob() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: async (exportType: 'ocds' | 'spend_cube' | 'saved_view') => {
      const response = await apiClient.post<ApiResponse<ExportJob>>('/analytics/export-jobs', {
        export_type: exportType,
        filters: {},
      });
      return response.data.data;
    },
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: [ANALYTICS_QUERY_KEY, 'export-jobs'] });
    },
  });
}
