import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query';
import { apiClient, normalizeApiArray } from '@/lib/api';
import type { ApiResponse, PaginatedResponse, ListQueryParams } from '@/types';
import type {
  Project,
  ProjectBudgetPortfolioOverview,
  CreateProjectRequest,
  UpdateProjectRequest,
  ProjectApprovalSubmission,
} from '../types';

const PROJECTS_QUERY_KEY = 'projects';
const PROJECT_BUDGET_OVERVIEW_QUERY_KEY = 'project-budget-overview';

export function useProjects(params?: ListQueryParams) {
  return useQuery({
    queryKey: [PROJECTS_QUERY_KEY, params],
    queryFn: async () => {
      const response = await apiClient.get<PaginatedResponse<Project>>('/projects', {
        params,
      });
      return {
        ...response.data,
        data: normalizeApiArray(response.data.data),
      };
    },
  });
}

export function useProject(id: string) {
  return useQuery({
    queryKey: [PROJECTS_QUERY_KEY, id],
    queryFn: async () => {
      const response = await apiClient.get<ApiResponse<Project>>(`/projects/${id}`);
      return response.data.data;
    },
    enabled: !!id,
  });
}

export function useProjectBudgetOverview() {
  return useQuery({
    queryKey: [PROJECT_BUDGET_OVERVIEW_QUERY_KEY],
    queryFn: async () => {
      const response = await apiClient.get<ApiResponse<ProjectBudgetPortfolioOverview>>(
        '/projects/budget-overview',
      );
      return response.data.data;
    },
  });
}

export function useCreateProject() {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: async (data: CreateProjectRequest) => {
      const response = await apiClient.post<ApiResponse<Project>>('/projects', {
        project_code: data.projectCode,
        name: data.name,
        location: data.location ?? '',
        start_date: data.startDate ?? '',
        end_date: data.endDate ?? '',
        status: data.status,
      });
      return response.data.data;
    },
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: [PROJECTS_QUERY_KEY] });
    },
  });
}

export function useUpdateProject(id: string) {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: async (data: UpdateProjectRequest) => {
      const response = await apiClient.put<ApiResponse<Project>>(`/projects/${id}`, {
        name: data.name,
        location: data.location ?? '',
        start_date: data.startDate ?? '',
        end_date: data.endDate ?? '',
      });
      return response.data.data;
    },
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: [PROJECTS_QUERY_KEY] });
    },
  });
}

export function useSubmitProject(id: string) {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: async () => {
      const response = await apiClient.post<ApiResponse<ProjectApprovalSubmission>>(
        `/projects/${id}/submit`,
      );
      return response.data.data;
    },
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: [PROJECTS_QUERY_KEY] });
      void queryClient.invalidateQueries({ queryKey: [PROJECTS_QUERY_KEY, id] });
      void queryClient.invalidateQueries({ queryKey: [PROJECT_BUDGET_OVERVIEW_QUERY_KEY] });
      void queryClient.invalidateQueries({ queryKey: ['pending-approvals'] });
    },
  });
}
