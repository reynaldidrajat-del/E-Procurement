import { apiClient, normalizeApiArray } from '@/lib/api';
import type { ApiResponse } from '@/types';
import type { BOQLine, BOQSummary } from '../types/boq';

// --- Request types ---

export interface CreateBOQLineRequest {
  masterMaterialId?: string | undefined;
  itemDescription: string;
  category: 'labor' | 'material' | 'equipment' | 'subcontract' | 'other';
  quantity: number;
  unit: string;
  unitPrice: number;
}

export interface UpdateBOQLineRequest {
  itemDescription?: string;
  category?: 'labor' | 'material' | 'equipment' | 'subcontract' | 'other';
  quantity?: number;
  unit?: string;
  unitPrice?: number;
}

export interface BulkImportBOQLine {
  itemDescription: string;
  category: 'labor' | 'material' | 'equipment' | 'subcontract' | 'other';
  quantity: number;
  unit: string;
  unitPrice: number;
}

export interface BulkImportBOQRequest {
  lines: BulkImportBOQLine[];
}

export interface BulkImportError {
  lineIndex: number;
  error: string;
}

export interface BulkImportResult {
  totalLines: number;
  successCount: number;
  errorCount: number;
  createdLines: BOQLine[];
  errors: BulkImportError[];
}

export interface BOQLineAvailable {
  id: string;
  masterMaterialId?: string | null | undefined;
  itemDescription: string;
  category: string;
  quantity: number;
  unit: string;
  unitPrice: number;
  totalPrice: number;
  procuredQuantity: number;
  remainingQuantity: number;
}

type BOQSummaryResponse = Partial<Omit<BOQSummary, 'lines'>> & {
  totalBoqValue?: number | undefined;
  budgetUtilization?: number | undefined;
  lines?: BOQLine[] | null;
};

function calculateActiveBOQTotal(lines: BOQLine[]): number {
  return lines.reduce((total, line) => (
    line.status === 'active' ? total + line.totalPrice : total
  ), 0);
}

// --- BOQ Line CRUD ---

export async function listBOQLines(
  projectId: string,
  wbsId: string,
): Promise<BOQSummary> {
  const response = await apiClient.get<ApiResponse<BOQSummaryResponse>>(
    `/projects/${projectId}/wbs/${wbsId}/boq`,
  );
  const data = response.data.data;
  const lines = normalizeApiArray(data.lines);
  const totalBOQValue = data.totalBOQValue ?? data.totalBoqValue ?? calculateActiveBOQTotal(lines);
  const allocatedBudget = data.allocatedBudget ?? 0;
  const overBudgetAmount = data.overBudgetAmount ?? Math.max(totalBOQValue - allocatedBudget, 0);

  return {
    wbsId: data.wbsId ?? wbsId,
    totalBOQValue,
    allocatedBudget,
    budgetUtilizationPercent: data.budgetUtilizationPercent ?? data.budgetUtilization ?? 0,
    isOverBudget: data.isOverBudget ?? overBudgetAmount > 0,
    overBudgetAmount,
    lines,
  };
}

export async function createBOQLine(
  projectId: string,
  wbsId: string,
  data: CreateBOQLineRequest,
): Promise<BOQLine> {
  const response = await apiClient.post<ApiResponse<BOQLine>>(
    `/projects/${projectId}/wbs/${wbsId}/boq/lines`,
    {
      master_material_id: data.masterMaterialId,
      item_description: data.itemDescription,
      category: data.category,
      quantity: data.quantity,
      unit: data.unit,
      unit_price: data.unitPrice,
    },
  );
  return response.data.data;
}

export async function updateBOQLine(
  projectId: string,
  wbsId: string,
  lineId: string,
  data: UpdateBOQLineRequest,
): Promise<BOQLine> {
  const payload: Record<string, unknown> = {};
  if (data.itemDescription !== undefined) payload.item_description = data.itemDescription;
  if (data.category !== undefined) payload.category = data.category;
  if (data.quantity !== undefined) payload.quantity = data.quantity;
  if (data.unit !== undefined) payload.unit = data.unit;
  if (data.unitPrice !== undefined) payload.unit_price = data.unitPrice;

  const response = await apiClient.put<ApiResponse<BOQLine>>(
    `/projects/${projectId}/wbs/${wbsId}/boq/lines/${lineId}`,
    payload,
  );
  return response.data.data;
}

export async function deleteBOQLine(
  projectId: string,
  wbsId: string,
  lineId: string,
): Promise<void> {
  await apiClient.delete(
    `/projects/${projectId}/wbs/${wbsId}/boq/lines/${lineId}`,
  );
}

// --- Bulk Import ---

export async function bulkImportBOQLines(
  projectId: string,
  wbsId: string,
  data: BulkImportBOQRequest,
): Promise<BulkImportResult> {
  const response = await apiClient.post<ApiResponse<BulkImportResult>>(
    `/projects/${projectId}/wbs/${wbsId}/boq/import`,
    {
      lines: data.lines.map((line) => ({
        item_description: line.itemDescription,
        category: line.category,
        quantity: line.quantity,
        unit: line.unit,
        unit_price: line.unitPrice,
      })),
    },
  );
  return response.data.data;
}

// --- Available for PR ---

export async function getBOQAvailableForPR(
  projectId: string,
  wbsId: string,
): Promise<BOQLineAvailable[]> {
  const response = await apiClient.get<ApiResponse<BOQLineAvailable[] | null>>(
    `/projects/${projectId}/wbs/${wbsId}/boq/available`,
  );
  return normalizeApiArray(response.data.data);
}
