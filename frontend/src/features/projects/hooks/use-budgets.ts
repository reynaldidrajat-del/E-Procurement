import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query';
import { apiClient, normalizeApiArray } from '@/lib/api';
import type { ApiResponse } from '@/types';
import type {
  BudgetTransfer,
  BudgetSummary,
  CreateBudgetLineRequest,
  CreateBudgetTransferRequest,
  BudgetUploadRequest,
  BudgetUploadResult,
  BudgetLockRequest,
  BudgetRevisionRequest,
  BudgetLine,
} from '../types';

const BUDGETS_QUERY_KEY = 'budgets';

type BudgetSummaryResponse = Omit<BudgetSummary, 'lines'> & {
  lines?: BudgetLine[] | null;
};

export function useBudgetSummary(projectId: string) {
  return useQuery({
    queryKey: [BUDGETS_QUERY_KEY, 'summary', projectId],
    queryFn: async () => {
      const response = await apiClient.get<ApiResponse<BudgetSummaryResponse | null>>(
        `/projects/${projectId}/budgets/summary`,
      );
      const summary = response.data.data;
      if (!summary) {
        return null;
      }

      return {
        ...summary,
        lines: normalizeApiArray(summary.lines),
      };
    },
    enabled: !!projectId,
  });
}

export function useUploadBudget(projectId: string) {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: async (data: BudgetUploadRequest) => {
      const response = await apiClient.post<ApiResponse<BudgetUploadResult>>(
        `/projects/${projectId}/budgets/upload`,
        {
          lines: data.lines.map((line) => ({
            wbs_code: line.wbsCode,
            cost_code_code: line.costCodeCode,
            original_budget: line.originalBudget,
            approved_budget: line.approvedBudget,
            revised_budget: line.revisedBudget,
            forecast_final_cost: line.forecastFinalCost,
          })),
        },
      );
      return response.data.data;
    },
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: [BUDGETS_QUERY_KEY, 'summary', projectId] });
    },
  });
}

export function useCreateBudgetLine(projectId: string) {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: async (data: CreateBudgetLineRequest) => {
      const response = await apiClient.post<ApiResponse<BudgetLine>>(
        `/projects/${projectId}/budgets/lines`,
        {
          wbs_id: data.wbsId,
          cost_code_id: data.costCodeId,
          original_budget: data.originalBudget,
          approved_budget: data.approvedBudget,
          revised_budget: data.revisedBudget,
          forecast_final_cost: data.forecastFinalCost,
          is_contingency: data.isContingency,
          is_unbudgeted: data.isUnbudgeted,
          notes: data.notes,
        },
      );
      return response.data.data;
    },
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: [BUDGETS_QUERY_KEY, 'summary', projectId] });
    },
  });
}

export function useLockBudget(projectId: string) {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: async (data: BudgetLockRequest) => {
      const response = await apiClient.post<ApiResponse<{ locked_count: number; message: string }>>(
        `/projects/${projectId}/budgets/lock`,
        {
          budget_line_ids: data.budgetLineIds,
          lock_all: data.lockAll,
        },
      );
      return response.data.data;
    },
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: [BUDGETS_QUERY_KEY, 'summary', projectId] });
    },
  });
}

export function useBudgetTransfers(projectId: string) {
  return useQuery({
    queryKey: [BUDGETS_QUERY_KEY, 'transfers', projectId],
    queryFn: async () => {
      const response = await apiClient.get<ApiResponse<BudgetTransfer[] | null>>(
        `/projects/${projectId}/budgets/transfers`,
      );
      return normalizeApiArray(response.data.data);
    },
    enabled: !!projectId,
  });
}

export function useCreateBudgetTransfer(projectId: string) {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: async (data: CreateBudgetTransferRequest) => {
      const response = await apiClient.post<ApiResponse<BudgetTransfer>>(
        `/projects/${projectId}/budgets/transfers`,
        {
          description: data.description,
          reason: data.reason,
          items: data.items.map((item) => ({
            from_budget_line_id: item.fromBudgetLineId,
            to_budget_line_id: item.toBudgetLineId,
            amount: item.amount,
            notes: item.notes,
          })),
        },
      );
      return response.data.data;
    },
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: [BUDGETS_QUERY_KEY, 'summary', projectId] });
      void queryClient.invalidateQueries({ queryKey: [BUDGETS_QUERY_KEY, 'transfers', projectId] });
    },
  });
}

export function useApproveBudgetTransfer(projectId: string) {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: async (transferId: string) => {
      const response = await apiClient.post<ApiResponse<BudgetTransfer>>(
        `/projects/${projectId}/budgets/transfers/${transferId}/approve`,
      );
      return response.data.data;
    },
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: [BUDGETS_QUERY_KEY, 'summary', projectId] });
      void queryClient.invalidateQueries({ queryKey: [BUDGETS_QUERY_KEY, 'transfers', projectId] });
    },
  });
}

export function useRejectBudgetTransfer(projectId: string) {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: async ({ transferId, reason }: { transferId: string; reason: string }) => {
      const response = await apiClient.post<ApiResponse<BudgetTransfer>>(
        `/projects/${projectId}/budgets/transfers/${transferId}/reject`,
        { reason },
      );
      return response.data.data;
    },
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: [BUDGETS_QUERY_KEY, 'transfers', projectId] });
    },
  });
}

export function useRequestBudgetRevision(projectId: string) {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: async (data: BudgetRevisionRequest) => {
      const response = await apiClient.post<ApiResponse<{ approval_request_id: string; status: string; message: string }>>(
        `/projects/${projectId}/budgets/revision`,
        {
          budget_line_id: data.budgetLineId,
          revised_budget: data.revisedBudget,
          forecast_final_cost: data.forecastFinalCost,
          reason: data.reason,
        },
      );
      return response.data.data;
    },
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: [BUDGETS_QUERY_KEY, 'summary', projectId] });
    },
  });
}
