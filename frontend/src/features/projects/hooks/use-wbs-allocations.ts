import { useQuery } from '@tanstack/react-query';
import { listWBSAllocations } from '../services/project-budget-api';

const WBS_ALLOCATIONS_KEY = 'wbs-allocations';

export function useWBSAllocations(projectId: string) {
  return useQuery({
    queryKey: [WBS_ALLOCATIONS_KEY, projectId],
    queryFn: () => listWBSAllocations(projectId),
    enabled: !!projectId,
  });
}
