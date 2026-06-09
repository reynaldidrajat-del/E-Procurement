import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query';
import {
  createWBSBudgetTransfer,
  listWBSBudgetTransfers,
  type CreateWBSBudgetTransferRequest,
} from '../services/project-budget-api';

const BUDGET_TRANSFERS_KEY = 'budget-transfers';

export function useBudgetTransfers(projectId: string) {
  return useQuery({
    queryKey: [BUDGET_TRANSFERS_KEY, projectId],
    queryFn: () => listWBSBudgetTransfers(projectId),
    enabled: !!projectId,
  });
}

export function useCreateBudgetTransfer(projectId: string) {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: (data: CreateWBSBudgetTransferRequest) =>
      createWBSBudgetTransfer(projectId, data),
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: [BUDGET_TRANSFERS_KEY, projectId] });
      void queryClient.invalidateQueries({ queryKey: ['wbs-allocations', projectId] });
      void queryClient.invalidateQueries({ queryKey: ['project-budget', projectId] });
    },
  });
}
