import { apiClient, isApiNotFoundError, normalizeApiArray } from '@/lib/api';
import type { ApiResponse } from '@/types';
import type {
  ProjectBudget,
  WBSAllocation,
} from '../types/project-budget';
import type { BudgetVersion } from '../types/budget-version';

// --- Request types ---

export interface CreateProjectBudgetRequest {
  totalAmount: number;
  currency?: string;
}

export interface UpdateWBSAllocationRequest {
  allocatedBudget: number;
}

export interface BudgetTimelineEntry {
  eventType: string;
  versionNumber: number;
  previousTotal: number;
  newTotal: number;
  increaseAmount: number;
  committed: number;
  spent: number;
  remaining: number;
  reason: string;
  approvedBy: string | null;
  eventDate: string;
}

export interface BudgetTimelineResponse {
  projectId: string;
  currentTotal: number;
  currency: string;
  entries: BudgetTimelineEntry[];
}

type BudgetTimelineApiData =
  | (Partial<Omit<BudgetTimelineResponse, 'entries'>> & {
      entries?: BudgetTimelineEntry[] | null;
    })
  | BudgetTimelineEntry[]
  | null;

export interface WBSAllocationListResponse {
  projectId: string;
  projectBudgetTotal: number;
  totalAllocated: number;
  remainingToAllocate: number;
  allocations: WBSAllocation[];
}

export interface WBSBudgetTransfer {
  id: string;
  projectId: string;
  transferNumber: string;
  sourceWbsId: string;
  sourceWbsCode: string;
  sourceWbsName: string;
  destWbsId: string;
  destWbsCode: string;
  destWbsName: string;
  amount: number;
  reason: string;
  status: string;
  requestedBy: string;
  approvedBy?: string | undefined;
  createdAt: string;
}

export interface CreateWBSBudgetTransferRequest {
  sourceWbsId: string;
  destinationWbsId: string;
  amount: number;
  reason: string;
}

// --- Project Budget CRUD ---

export async function createProjectBudget(
  projectId: string,
  data: CreateProjectBudgetRequest,
): Promise<ProjectBudget> {
  const response = await apiClient.post<ApiResponse<ProjectBudget>>(
    `/projects/${projectId}/budget`,
    { total_amount: data.totalAmount, currency: data.currency },
  );
  return response.data.data;
}

export async function getProjectBudget(projectId: string): Promise<ProjectBudget | null> {
  try {
    const response = await apiClient.get<ApiResponse<ProjectBudget>>(
      `/projects/${projectId}/budget`,
    );
    return response.data.data;
  } catch (error) {
    if (isApiNotFoundError(error)) {
      return null;
    }
    throw error;
  }
}

// --- Activation ---

export async function activateProjectBudget(projectId: string): Promise<ProjectBudget> {
  const response = await apiClient.post<ApiResponse<ProjectBudget>>(
    `/projects/${projectId}/budget/activate`,
  );
  return response.data.data;
}

// --- Versions ---

export async function listBudgetVersions(projectId: string): Promise<BudgetVersion[]> {
  const response = await apiClient.get<ApiResponse<BudgetVersion[] | null>>(
    `/projects/${projectId}/budget/versions`,
  );
  return normalizeApiArray(response.data.data);
}

// --- Timeline ---

export async function getBudgetTimeline(projectId: string): Promise<BudgetTimelineResponse> {
  const emptyTimeline: BudgetTimelineResponse = {
    projectId,
    currentTotal: 0,
    currency: 'IDR',
    entries: [],
  };

  try {
    const response = await apiClient.get<ApiResponse<BudgetTimelineApiData>>(
      `/projects/${projectId}/budget/timeline`,
    );
    const timeline = response.data.data;
    if (!timeline || Array.isArray(timeline)) {
      return emptyTimeline;
    }

    return {
      projectId: timeline.projectId ?? projectId,
      currentTotal: timeline.currentTotal ?? 0,
      currency: timeline.currency ?? 'IDR',
      entries: normalizeApiArray(timeline.entries),
    };
  } catch (error) {
    if (isApiNotFoundError(error)) {
      return emptyTimeline;
    }
    throw error;
  }
}

// --- WBS Allocations ---

export async function updateWBSAllocation(
  projectId: string,
  wbsId: string,
  data: UpdateWBSAllocationRequest,
): Promise<WBSAllocation> {
  const response = await apiClient.patch<ApiResponse<WBSAllocation>>(
    `/projects/${projectId}/wbs/${wbsId}/allocation`,
    { allocated_budget: data.allocatedBudget },
  );
  return response.data.data;
}

export async function listWBSAllocations(projectId: string): Promise<WBSAllocation[]> {
  try {
    const response = await apiClient.get<ApiResponse<WBSAllocationListResponse | null>>(
      `/projects/${projectId}/wbs/allocations`,
    );
    return normalizeApiArray(response.data.data?.allocations);
  } catch (error) {
    if (isApiNotFoundError(error)) {
      return [];
    }
    throw error;
  }
}

// --- Budget Transfers ---

export async function createWBSBudgetTransfer(
  projectId: string,
  data: CreateWBSBudgetTransferRequest,
): Promise<WBSBudgetTransfer> {
  const response = await apiClient.post<ApiResponse<WBSBudgetTransfer>>(
    `/projects/${projectId}/budget/transfers`,
    {
      source_wbs_id: data.sourceWbsId,
      dest_wbs_id: data.destinationWbsId,
      amount: data.amount,
      reason: data.reason,
    },
  );
  return response.data.data;
}

export async function listWBSBudgetTransfers(projectId: string): Promise<WBSBudgetTransfer[]> {
  const response = await apiClient.get<ApiResponse<WBSBudgetTransfer[] | null>>(
    `/projects/${projectId}/budget/transfers`,
  );
  return normalizeApiArray(response.data.data);
}
