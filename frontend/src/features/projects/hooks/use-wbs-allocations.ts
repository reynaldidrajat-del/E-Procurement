import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query';
import {
  listWBSAllocations,
  updateWBSAllocation,
  type UpdateWBSAllocationRequest,
} from '../services/project-budget-api';

const WBS_ALLOCATIONS_KEY = 'wbs-allocations';

export function useWBSAllocations(projectId: string) {
  return useQuery({
    queryKey: [WBS_ALLOCATIONS_KEY, projectId],
    queryFn: () => listWBSAllocations(projectId),
    enabled: !!projectId,
  });
}

export function useUpdateWBSAllocation(projectId: string) {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: ({ wbsId, data }: { wbsId: string; data: UpdateWBSAllocationRequest }) =>
      updateWBSAllocation(projectId, wbsId, data),
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: [WBS_ALLOCATIONS_KEY, projectId] });
      void queryClient.invalidateQueries({ queryKey: ['project-budget', projectId] });
    },
  });
}
