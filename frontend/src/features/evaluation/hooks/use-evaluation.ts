import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query';
import { apiClient } from '@/lib/api';
import type { ApiResponse } from '@/types';
import type {
  Evaluation,
  VendorRankEntry,
  ComparativeStatement,
  ScopeChecklistItem,
  NormalizationAdjustment,
  NormalizationSummary,
  SubmitTechnicalEvaluationRequest,
  SubmitCommercialEvaluationRequest,
  AddNormalizationAdjustmentRequest,
} from '../types';

const EVALUATION_KEY = 'evaluations';
const RANKING_KEY = 'evaluation-ranking';
const COMPARATIVE_KEY = 'evaluation-comparative';
const NORMALIZATION_CHECKLIST_KEY = 'normalization-checklist';
const NORMALIZATION_ADJUSTMENTS_KEY = 'normalization-adjustments';
const NORMALIZATION_SUMMARY_KEY = 'normalization-summary';

type RankingApiResponse = {
  rfqId: string;
  technicalWeight: number;
  commercialWeight: number;
  rankings: Array<{
    rank: number;
    vendorId: string;
    vendorName: string;
    bidId: string;
    technicalAvg?: number | undefined;
    commercialAvg?: number | undefined;
    technicalScore?: number | undefined;
    commercialScore?: number | undefined;
    weightedTechnical?: number | undefined;
    weightedCommercial?: number | undefined;
    technicalWeighted?: number | undefined;
    commercialWeighted?: number | undefined;
    finalScore?: number | undefined;
    totalWeightedScore?: number | undefined;
  }>;
};

type ComparativeApiResponse = Omit<ComparativeStatement, 'vendors'> & {
  vendors: Array<ComparativeStatement['vendors'][number] & {
    technicalAvg?: number | undefined;
    commercialAvg?: number | undefined;
    finalScore?: number | undefined;
    weightedTechnical?: number | undefined;
    weightedCommercial?: number | undefined;
  }>;
};

type NormalizationSummaryApiResponse = Omit<NormalizationSummary, 'vendors'> & {
  vendors: Array<NormalizationSummary['vendors'][number] & {
    adjustmentsSum?: number | undefined;
    adjustmentCount?: number | undefined;
  }>;
};

function normalizeRankingEntry(entry: RankingApiResponse['rankings'][number]): VendorRankEntry {
  return {
    vendorId: entry.vendorId,
    vendorName: entry.vendorName,
    bidId: entry.bidId,
    technicalScore: entry.technicalScore ?? entry.technicalAvg ?? 0,
    commercialScore: entry.commercialScore ?? entry.commercialAvg ?? 0,
    technicalWeighted: entry.technicalWeighted ?? entry.weightedTechnical ?? 0,
    commercialWeighted: entry.commercialWeighted ?? entry.weightedCommercial ?? 0,
    totalWeightedScore: entry.totalWeightedScore ?? entry.finalScore ?? 0,
    rank: entry.rank,
  };
}

// --- Technical Evaluation ---

export function useSubmitTechnicalEvaluation(rfqId: string) {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: async (data: SubmitTechnicalEvaluationRequest) => {
      const response = await apiClient.post<ApiResponse<Evaluation>>(
        `/rfqs/${rfqId}/evaluations/technical`,
        {
          bid_id: data.bidId,
          scores: data.scores.map((s) => ({
            parameter: s.parameter,
            score: s.score,
            remarks: s.remarks,
          })),
        },
      );
      return response.data.data;
    },
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: [EVALUATION_KEY, rfqId] });
      void queryClient.invalidateQueries({ queryKey: [RANKING_KEY, rfqId] });
      void queryClient.invalidateQueries({ queryKey: [COMPARATIVE_KEY, rfqId] });
    },
  });
}

// --- Commercial Evaluation ---

export function useSubmitCommercialEvaluation(rfqId: string) {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: async (data: SubmitCommercialEvaluationRequest) => {
      const response = await apiClient.post<ApiResponse<Evaluation>>(
        `/rfqs/${rfqId}/evaluations/commercial`,
        {
          bid_id: data.bidId,
          scores: data.scores.map((s) => ({
            parameter: s.parameter,
            score: s.score,
            remarks: s.remarks,
          })),
        },
      );
      return response.data.data;
    },
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: [EVALUATION_KEY, rfqId] });
      void queryClient.invalidateQueries({ queryKey: [RANKING_KEY, rfqId] });
      void queryClient.invalidateQueries({ queryKey: [COMPARATIVE_KEY, rfqId] });
    },
  });
}

// --- Ranking ---

export function useEvaluationRanking(rfqId: string) {
  return useQuery({
    queryKey: [RANKING_KEY, rfqId],
    queryFn: async () => {
      const response = await apiClient.get<ApiResponse<RankingApiResponse>>(
        `/rfqs/${rfqId}/evaluations/ranking`,
      );
      return response.data.data.rankings.map(normalizeRankingEntry);
    },
    enabled: !!rfqId,
  });
}

// --- Comparative Statement ---

export function useComparativeStatement(rfqId: string) {
  return useQuery({
    queryKey: [COMPARATIVE_KEY, rfqId],
    queryFn: async () => {
      const response = await apiClient.get<ApiResponse<ComparativeApiResponse>>(
        `/rfqs/${rfqId}/evaluations/comparative`,
      );
      const data = response.data.data;
      return {
        ...data,
        vendors: data.vendors.map((vendor) => ({
          ...vendor,
          technicalSubtotal: vendor.technicalSubtotal ?? vendor.technicalAvg ?? 0,
          commercialSubtotal: vendor.commercialSubtotal ?? vendor.commercialAvg ?? 0,
          technicalWeighted: vendor.technicalWeighted ?? vendor.weightedTechnical ?? 0,
          commercialWeighted: vendor.commercialWeighted ?? vendor.weightedCommercial ?? 0,
          totalWeightedScore: vendor.totalWeightedScore ?? vendor.finalScore ?? 0,
          originalPrice: vendor.originalPrice ?? 0,
          normalizedPrice: vendor.normalizedPrice ?? 0,
          adjustmentCount: vendor.adjustmentCount ?? 0,
        })),
      } satisfies ComparativeStatement;
    },
    enabled: !!rfqId,
  });
}

// --- Normalization Checklist ---

export function useNormalizationChecklist(rfqId: string) {
  return useQuery({
    queryKey: [NORMALIZATION_CHECKLIST_KEY, rfqId],
    queryFn: async () => {
      const response = await apiClient.get<ApiResponse<ScopeChecklistItem[]>>(
        `/rfqs/${rfqId}/normalization/checklist`,
      );
      return response.data.data;
    },
    enabled: !!rfqId,
  });
}

// --- Normalization Adjustments ---

export function useAddNormalizationAdjustment(rfqId: string) {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: async (data: AddNormalizationAdjustmentRequest) => {
      const response = await apiClient.post<ApiResponse<NormalizationAdjustment>>(
        `/rfqs/${rfqId}/normalization/adjustments`,
        {
          bid_id: data.bidId,
          category: data.category,
          description: data.description,
          amount: data.amount,
          justification: data.justification,
        },
      );
      return response.data.data;
    },
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: [NORMALIZATION_ADJUSTMENTS_KEY, rfqId] });
      void queryClient.invalidateQueries({ queryKey: [NORMALIZATION_SUMMARY_KEY, rfqId] });
      void queryClient.invalidateQueries({ queryKey: [COMPARATIVE_KEY, rfqId] });
    },
  });
}

// --- Normalization Summary ---

export function useNormalizationSummary(rfqId: string) {
  return useQuery({
    queryKey: [NORMALIZATION_SUMMARY_KEY, rfqId],
    queryFn: async () => {
      const response = await apiClient.get<ApiResponse<NormalizationSummaryApiResponse>>(
        `/rfqs/${rfqId}/normalization/summary`,
      );
      const data = response.data.data;
      return {
        ...data,
        vendors: data.vendors.map((vendor) => ({
          ...vendor,
          totalAdjustment: vendor.totalAdjustment ?? vendor.adjustmentsSum ?? 0,
        })),
      } satisfies NormalizationSummary;
    },
    enabled: !!rfqId,
  });
}
