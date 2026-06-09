import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query';
import {
  listBudgetVersions,
  getBudgetTimeline,
} from '../services/project-budget-api';
import {
  createBudgetIncreaseRequest,
  listBudgetIncreaseRequests,
  approveBudgetIncrease,
  rejectBudgetIncrease,
  type CreateBudgetIncreaseRequest,
  type RejectIncreaseRequest,
} from '../services/budget-version-api';

const BUDGET_VERSIONS_KEY = 'budget-versions';
const BUDGET_TIMELINE_KEY = 'budget-timeline';
const BUDGET_INCREASE_REQUESTS_KEY = 'budget-increase-requests';

export function useBudgetVersions(projectId: string) {
  return useQuery({
    queryKey: [BUDGET_VERSIONS_KEY, projectId],
    queryFn: () => listBudgetVersions(projectId),
    enabled: !!projectId,
  });
}

export function useBudgetTimeline(projectId: string) {
  return useQuery({
    queryKey: [BUDGET_TIMELINE_KEY, projectId],
    queryFn: () => getBudgetTimeline(projectId),
    enabled: !!projectId,
  });
}

export function useBudgetIncreaseRequests(projectId: string) {
  return useQuery({
    queryKey: [BUDGET_INCREASE_REQUESTS_KEY, projectId],
    queryFn: () => listBudgetIncreaseRequests(projectId),
    enabled: !!projectId,
  });
}

export function useRequestBudgetIncrease(projectId: string) {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: (data: CreateBudgetIncreaseRequest) =>
      createBudgetIncreaseRequest(projectId, data),
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: [BUDGET_VERSIONS_KEY, projectId] });
      void queryClient.invalidateQueries({ queryKey: [BUDGET_INCREASE_REQUESTS_KEY, projectId] });
      void queryClient.invalidateQueries({ queryKey: ['project-budget', projectId] });
    },
  });
}

export function useApproveIncrease(projectId: string) {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: (requestId: string) => approveBudgetIncrease(projectId, requestId),
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: [BUDGET_VERSIONS_KEY, projectId] });
      void queryClient.invalidateQueries({ queryKey: [BUDGET_TIMELINE_KEY, projectId] });
      void queryClient.invalidateQueries({ queryKey: [BUDGET_INCREASE_REQUESTS_KEY, projectId] });
      void queryClient.invalidateQueries({ queryKey: ['project-budget', projectId] });
      void queryClient.invalidateQueries({ queryKey: ['wbs-allocations', projectId] });
    },
  });
}

export function useRejectIncrease(projectId: string) {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: ({ requestId, data }: { requestId: string; data: RejectIncreaseRequest }) =>
      rejectBudgetIncrease(projectId, requestId, data),
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: [BUDGET_VERSIONS_KEY, projectId] });
      void queryClient.invalidateQueries({ queryKey: [BUDGET_INCREASE_REQUESTS_KEY, projectId] });
      void queryClient.invalidateQueries({ queryKey: ['project-budget', projectId] });
    },
  });
}
