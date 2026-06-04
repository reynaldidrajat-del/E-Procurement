import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query';
import { apiClient } from '@/lib/api';
import type { ApiResponse, ListQueryParams } from '@/types';
import type {
  GRN,
  ProgressClaim,
  CreateGRNRequest,
  CreateProgressClaimRequest,
  QSVerifyRequest,
  PMApproveRequest,
  GRNListFilters,
  ProgressClaimListFilters,
  GRNLineItem,
  GRNStatus,
  ProgressClaimDeduction,
  ProgressClaimStatus,
  QualityStatus,
} from '../types';

const GRN_QUERY_KEY = 'grns';
const PROGRESS_CLAIM_QUERY_KEY = 'progress-claims';

type RawBaseEntity = {
  id: string;
  createdAt?: string;
  created_at?: string;
  updatedAt?: string;
  updated_at?: string;
};

type RawGRNLineItem = {
  id: string;
  grnId?: string;
  grn_id?: string;
  poLineItemId?: string;
  po_line_item_id?: string;
  itemCode?: string;
  item_code?: string;
  description?: string;
  unit?: string;
  orderedQuantity?: number;
  ordered_quantity?: number;
  previousReceivedQuantity?: number;
  previous_received_quantity?: number;
  receivedQuantity?: number;
  received_quantity?: number;
  acceptedQuantity?: number;
  accepted_quantity?: number;
  rejectedQuantity?: number;
  rejected_quantity?: number;
  qualityStatus?: QualityStatus;
  quality_status?: QualityStatus;
  rejectionNote?: string;
  rejection_note?: string;
  sortOrder?: number;
  sort_order?: number;
};

type RawGRN = RawBaseEntity & {
  grnNumber?: string;
  grn_number?: string;
  poId?: string;
  po_id?: string;
  poNumber?: string;
  po_number?: string;
  vendorId?: string;
  vendor_id?: string;
  vendorName?: string;
  vendor_name?: string;
  projectId?: string;
  project_id?: string;
  projectCode?: string;
  project_code?: string;
  receivedDate?: string;
  received_date?: string;
  receiver?: string;
  receiverId?: string;
  receiver_id?: string;
  receiverName?: string;
  receiver_name?: string;
  status?: GRNStatus;
  lineItems?: RawGRNLineItem[];
  line_items?: RawGRNLineItem[];
};

type RawDeduction = {
  id?: string;
  claimId?: string;
  claim_id?: string;
  description: string;
  amount: number;
};

type RawProgressClaim = RawBaseEntity & {
  claimNumber?: string;
  claim_number?: string;
  contractId?: string;
  contract_id?: string;
  contractNumber?: string;
  contract_number?: string;
  vendorId?: string;
  vendor_id?: string;
  vendorName?: string;
  vendor_name?: string;
  projectId?: string;
  project_id?: string;
  projectCode?: string;
  project_code?: string;
  periodStart?: string;
  period_start?: string;
  periodEnd?: string;
  period_end?: string;
  claimedProgressPercentage?: number;
  claimed_progress_percentage?: number;
  claimedProgress?: number;
  claimed_progress?: number;
  previousCumulativeProgress?: number;
  previous_cumulative_progress?: number;
  previousCumulative?: number;
  previous_cumulative?: number;
  currentProgress?: number;
  current_progress?: number;
  cumulativeProgress?: number;
  cumulative_progress?: number;
  retentionPercentage?: number;
  retention_percentage?: number;
  claimedValue?: number;
  claimed_value?: number;
  retentionAmount?: number;
  retention_amount?: number;
  netClaimValue?: number;
  net_claim_value?: number;
  deductions?: RawDeduction[];
  status?: ProgressClaimStatus;
  qsVerifiedAt?: string;
  qs_verified_at?: string;
  qsVerifiedBy?: string;
  qs_verified_by?: string;
  qsNotes?: string;
  qs_notes?: string;
  pmApprovedAt?: string;
  pm_approved_at?: string;
  pmApprovedBy?: string;
  pm_approved_by?: string;
  approvedBy?: string;
  approved_by?: string;
  pmNotes?: string;
  pm_notes?: string;
};

function getLimitOffset(params?: ListQueryParams): { limit: number; offset: number } {
  const limit = params?.pageSize ?? 20;
  const page = params?.page ?? 1;
  return { limit, offset: Math.max(page - 1, 0) * limit };
}

function toGRNListParams(params?: ListQueryParams & GRNListFilters) {
  const { limit, offset } = getLimitOffset(params);
  return {
    limit,
    offset,
    po_id: params?.poId,
    project_id: params?.projectId,
    vendor_id: params?.vendorId,
    status: params?.status,
  };
}

function toProgressClaimListParams(params?: ListQueryParams & ProgressClaimListFilters) {
  const { limit, offset } = getLimitOffset(params);
  return {
    limit,
    offset,
    contract_id: params?.contractId,
    project_id: params?.projectId,
    vendor_id: params?.vendorId,
    status: params?.status,
  };
}

function normalizeGRNLineItem(raw: RawGRNLineItem): GRNLineItem {
  return {
    id: raw.id,
    grnId: raw.grnId ?? raw.grn_id ?? '',
    poLineItemId: raw.poLineItemId ?? raw.po_line_item_id ?? '',
    itemCode: raw.itemCode ?? raw.item_code,
    description: raw.description ?? raw.itemCode ?? raw.item_code ?? '-',
    unit: raw.unit ?? '',
    orderedQuantity: raw.orderedQuantity ?? raw.ordered_quantity ?? 0,
    previousReceivedQuantity: raw.previousReceivedQuantity ?? raw.previous_received_quantity ?? 0,
    receivedQuantity: raw.receivedQuantity ?? raw.received_quantity ?? 0,
    acceptedQuantity: raw.acceptedQuantity ?? raw.accepted_quantity ?? 0,
    rejectedQuantity: raw.rejectedQuantity ?? raw.rejected_quantity ?? 0,
    qualityStatus: raw.qualityStatus ?? raw.quality_status ?? 'pending_inspection',
    sortOrder: raw.sortOrder ?? raw.sort_order ?? 0,
  };
}

function normalizeGRN(raw: RawGRN): GRN {
  const createdAt = raw.createdAt ?? raw.created_at ?? '';
  const lineItems = (raw.lineItems ?? raw.line_items ?? []).map(normalizeGRNLineItem);
  return {
    id: raw.id,
    createdAt,
    updatedAt: raw.updatedAt ?? raw.updated_at ?? createdAt,
    grnNumber: raw.grnNumber ?? raw.grn_number ?? '-',
    poId: raw.poId ?? raw.po_id ?? '',
    poNumber: raw.poNumber ?? raw.po_number,
    vendorId: raw.vendorId ?? raw.vendor_id ?? '',
    vendorName: raw.vendorName ?? raw.vendor_name,
    projectId: raw.projectId ?? raw.project_id ?? '',
    projectCode: raw.projectCode ?? raw.project_code,
    receivedDate: raw.receivedDate ?? raw.received_date ?? '',
    receiver: raw.receiver ?? raw.receiverId ?? raw.receiver_id ?? '',
    receiverName: raw.receiverName ?? raw.receiver_name,
    status: raw.status ?? 'approved',
    lineItems,
    rejectionNotes: lineItems
      .filter((item) => item.rejectedQuantity > 0)
      .map((item) => ({
        id: `${raw.id}-${item.id}-rejection`,
        grnId: raw.id,
        grnLineItemId: item.id,
        itemReference: item.itemCode ?? item.description,
        rejectedQuantity: item.rejectedQuantity,
        reason: '-',
      })),
  };
}

function normalizeProgressClaim(raw: RawProgressClaim): ProgressClaim {
  const createdAt = raw.createdAt ?? raw.created_at ?? '';
  const currentProgress = raw.currentProgress ?? raw.current_progress ?? raw.claimedProgress ?? raw.claimed_progress ?? 0;
  const previousCumulativeProgress =
    raw.previousCumulativeProgress ??
    raw.previous_cumulative_progress ??
    raw.previousCumulative ??
    raw.previous_cumulative ??
    0;
  const cumulativeProgress = raw.cumulativeProgress ?? raw.cumulative_progress ?? previousCumulativeProgress + currentProgress;
  const claimedProgressPercentage =
    raw.claimedProgressPercentage ??
    raw.claimed_progress_percentage ??
    raw.claimedProgress ??
    raw.claimed_progress ??
    currentProgress;
  const deductions = (raw.deductions ?? []).map<ProgressClaimDeduction>((deduction, index) => ({
    id: deduction.id ?? `${raw.id}-deduction-${index}`,
    claimId: deduction.claimId ?? deduction.claim_id ?? raw.id,
    description: deduction.description,
    amount: deduction.amount,
  }));

  return {
    id: raw.id,
    createdAt,
    updatedAt: raw.updatedAt ?? raw.updated_at ?? createdAt,
    claimNumber: raw.claimNumber ?? raw.claim_number ?? '-',
    contractId: raw.contractId ?? raw.contract_id ?? '',
    contractNumber: raw.contractNumber ?? raw.contract_number,
    vendorId: raw.vendorId ?? raw.vendor_id ?? '',
    vendorName: raw.vendorName ?? raw.vendor_name,
    projectId: raw.projectId ?? raw.project_id ?? '',
    projectCode: raw.projectCode ?? raw.project_code,
    periodStart: raw.periodStart ?? raw.period_start ?? '',
    periodEnd: raw.periodEnd ?? raw.period_end ?? '',
    claimedProgressPercentage,
    previousCumulativeProgress,
    currentProgress,
    cumulativeProgress,
    retentionPercentage: raw.retentionPercentage ?? raw.retention_percentage ?? 0,
    claimedValue: raw.claimedValue ?? raw.claimed_value ?? 0,
    retentionAmount: raw.retentionAmount ?? raw.retention_amount ?? 0,
    netClaimValue: raw.netClaimValue ?? raw.net_claim_value ?? 0,
    status: raw.status ?? 'submitted',
    deductions,
    qsVerifiedAt: raw.qsVerifiedAt ?? raw.qs_verified_at,
    qsVerifiedBy: raw.qsVerifiedBy ?? raw.qs_verified_by,
    qsNotes: raw.qsNotes ?? raw.qs_notes,
    pmApprovedAt: raw.pmApprovedAt ?? raw.pm_approved_at,
    pmApprovedBy: raw.pmApprovedBy ?? raw.pm_approved_by ?? raw.approvedBy ?? raw.approved_by,
    pmNotes: raw.pmNotes ?? raw.pm_notes,
  };
}

// GRN hooks

export function useGRNs(params?: ListQueryParams & GRNListFilters) {
  return useQuery({
    queryKey: [GRN_QUERY_KEY, params],
    queryFn: async () => {
      const response = await apiClient.get<ApiResponse<RawGRN[]>>('/grn', {
        params: toGRNListParams(params),
      });
      return {
        ...response.data,
        data: (response.data.data ?? []).map(normalizeGRN),
      };
    },
  });
}

export function useGRN(id: string) {
  return useQuery({
    queryKey: [GRN_QUERY_KEY, id],
    queryFn: async () => {
      const response = await apiClient.get<ApiResponse<RawGRN>>(`/grn/${id}`);
      return normalizeGRN(response.data.data);
    },
    enabled: !!id,
  });
}

export function useCreateGRN() {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: async (data: CreateGRNRequest) => {
      const response = await apiClient.post<ApiResponse<RawGRN>>('/grn', {
        po_id: data.poId,
        received_date: data.receivedDate,
        line_items: data.lineItems.map((item) => ({
          po_line_item_id: item.poLineItemId,
          received_quantity: item.receivedQuantity,
          accepted_quantity: item.acceptedQuantity,
          rejected_quantity: item.rejectedQuantity,
          quality_status: item.qualityStatus,
          rejection_note: data.rejectionNotes?.find((note) =>
            note.grnLineItemId === item.poLineItemId ||
            note.itemReference === item.poLineItemId,
          )?.reason,
        })),
      });
      return normalizeGRN(response.data.data);
    },
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: [GRN_QUERY_KEY] });
    },
  });
}

// Progress claim hooks

export function useProgressClaims(params?: ListQueryParams & ProgressClaimListFilters) {
  return useQuery({
    queryKey: [PROGRESS_CLAIM_QUERY_KEY, params],
    queryFn: async () => {
      const response = await apiClient.get<ApiResponse<RawProgressClaim[]>>(
        '/progress-claims',
        { params: toProgressClaimListParams(params) },
      );
      return {
        ...response.data,
        data: (response.data.data ?? []).map(normalizeProgressClaim),
      };
    },
  });
}

export function useProgressClaim(id: string) {
  return useQuery({
    queryKey: [PROGRESS_CLAIM_QUERY_KEY, id],
    queryFn: async () => {
      const response = await apiClient.get<ApiResponse<RawProgressClaim>>(
        `/progress-claims/${id}`,
      );
      return normalizeProgressClaim(response.data.data);
    },
    enabled: !!id,
  });
}

export function useCreateProgressClaim() {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: async (data: CreateProgressClaimRequest) => {
      const response = await apiClient.post<ApiResponse<RawProgressClaim>>(
        '/progress-claims',
        {
          contract_id: data.contractId,
          period_start: data.periodStart,
          period_end: data.periodEnd,
          claimed_progress: data.currentProgress,
          retention_percentage: data.retentionPercentage ?? 0,
          deductions: (data.deductions ?? []).map((d) => ({
            description: d.description,
            amount: d.amount,
          })),
        },
      );
      return normalizeProgressClaim(response.data.data);
    },
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: [PROGRESS_CLAIM_QUERY_KEY] });
    },
  });
}

export function useQSVerifyProgressClaim(claimId: string) {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: async (data: QSVerifyRequest) => {
      const response = await apiClient.post<ApiResponse<RawProgressClaim>>(
        `/progress-claims/${claimId}/verify`,
        {
          measured_volume: data.measuredVolume,
          calculated_value: data.calculatedValue,
          notes: data.notes ?? '',
        },
      );
      return normalizeProgressClaim(response.data.data);
    },
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: [PROGRESS_CLAIM_QUERY_KEY] });
    },
  });
}

export function usePMApproveProgressClaim(claimId: string) {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: async (data?: PMApproveRequest) => {
      const response = await apiClient.post<ApiResponse<RawProgressClaim>>(
        `/progress-claims/${claimId}/approve`,
        { notes: data?.notes ?? '' },
      );
      return normalizeProgressClaim(response.data.data);
    },
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: [PROGRESS_CLAIM_QUERY_KEY] });
    },
  });
}
