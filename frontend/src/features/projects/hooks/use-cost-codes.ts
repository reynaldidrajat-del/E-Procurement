import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query';
import { apiClient, normalizeApiArray } from '@/lib/api';
import type { ApiResponse } from '@/types';
import type { CostCode, CreateCostCodeRequest } from '../types';

const COST_CODES_QUERY_KEY = 'cost-codes';

export function useCostCodes(projectId: string, category?: string) {
  return useQuery({
    queryKey: [COST_CODES_QUERY_KEY, projectId, category],
    queryFn: async () => {
      const params = category ? { category } : undefined;
      const response = await apiClient.get<ApiResponse<CostCode[] | null>>(
        `/projects/${projectId}/cost-codes`,
        { params },
      );
      return normalizeApiArray(response.data.data);
    },
    enabled: !!projectId,
  });
}

export function useCreateCostCode(projectId: string) {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: async (data: CreateCostCodeRequest) => {
      const response = await apiClient.post<ApiResponse<CostCode>>(
        `/projects/${projectId}/cost-codes`,
        data,
      );
      return response.data.data;
    },
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: [COST_CODES_QUERY_KEY, projectId] });
    },
  });
}
