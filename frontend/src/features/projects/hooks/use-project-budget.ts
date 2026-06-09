import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query';
import {
  getProjectBudget,
  createProjectBudget,
  activateProjectBudget,
  type CreateProjectBudgetRequest,
} from '../services/project-budget-api';

const PROJECT_BUDGET_KEY = 'project-budget';

export function useProjectBudget(projectId: string) {
  return useQuery({
    queryKey: [PROJECT_BUDGET_KEY, projectId],
    queryFn: () => getProjectBudget(projectId),
    enabled: !!projectId,
  });
}

export function useCreateProjectBudget(projectId: string) {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: (data: CreateProjectBudgetRequest) =>
      createProjectBudget(projectId, data),
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: [PROJECT_BUDGET_KEY, projectId] });
    },
  });
}

export function useActivateProjectBudget(projectId: string) {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: () => activateProjectBudget(projectId),
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: [PROJECT_BUDGET_KEY, projectId] });
      void queryClient.invalidateQueries({ queryKey: ['budget-versions', projectId] });
    },
  });
}
