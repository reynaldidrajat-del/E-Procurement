import { apiClient, normalizeApiArray } from '@/lib/api';
import type { ApiResponse } from '@/types';
import type { ProjectBudget } from '../types/project-budget';
import type {
  BudgetIncreaseRequest,
  BudgetVersion,
} from '../types/budget-version';

// --- Request types ---

export interface CreateBudgetIncreaseRequest {
  requestedAmount: number;
  justification: string;
  supportingDocuments?: string[];
}

export interface RejectIncreaseRequest {
  reason: string;
}

// --- Budget Increase Requests ---

export async function createBudgetIncreaseRequest(
  projectId: string,
  data: CreateBudgetIncreaseRequest,
): Promise<BudgetIncreaseRequest> {
  const response = await apiClient.post<ApiResponse<BudgetIncreaseRequest>>(
    `/projects/${projectId}/budget/increase-requests`,
    {
      requested_amount: data.requestedAmount,
      justification: data.justification,
      supporting_documents: data.supportingDocuments ?? [],
    },
  );
  return response.data.data;
}

export async function listBudgetIncreaseRequests(
  projectId: string,
): Promise<BudgetIncreaseRequest[]> {
  const response = await apiClient.get<ApiResponse<BudgetIncreaseRequest[] | null>>(
    `/projects/${projectId}/budget/increase-requests`,
  );
  return normalizeApiArray(response.data.data);
}

export async function approveBudgetIncrease(
  projectId: string,
  requestId: string,
): Promise<ProjectBudget> {
  const response = await apiClient.post<ApiResponse<ProjectBudget>>(
    `/projects/${projectId}/budget/increase-requests/${requestId}/approve`,
  );
  return response.data.data;
}

export async function rejectBudgetIncrease(
  projectId: string,
  requestId: string,
  data: RejectIncreaseRequest,
): Promise<void> {
  await apiClient.post(
    `/projects/${projectId}/budget/increase-requests/${requestId}/reject`,
    { reason: data.reason },
  );
}

// --- Re-export version queries from project-budget-api for convenience ---

export async function listBudgetVersions(projectId: string): Promise<BudgetVersion[]> {
  const response = await apiClient.get<ApiResponse<BudgetVersion[] | null>>(
    `/projects/${projectId}/budget/versions`,
  );
  return normalizeApiArray(response.data.data);
}
