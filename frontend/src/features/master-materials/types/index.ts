import type { BaseEntity, ListQueryParams } from '@/types';

export type MaterialCriticality = 'low' | 'normal' | 'high' | 'critical';

export type MaterialPriceBasis =
  | 'estimate'
  | 'last_purchase'
  | 'vendor_catalog'
  | 'budgetary_quote'
  | 'contract';

export interface MasterMaterial extends BaseEntity {
  materialCode: string;
  category: string;
  subcategory: string;
  materialName: string;
  specification: string;
  unit: string;
  referencePrice: number;
  currency: string;
  priceBasis: MaterialPriceBasis;
  priceUpdatedAt?: string | null | undefined;
  defaultProcurementRoute: string;
  leadTimeDays: number;
  criticality: MaterialCriticality;
  isActive: boolean;
  notes: string;
}

export interface MasterMaterialStats {
  total: number;
  active: number;
  inactive: number;
  priced: number;
  missingPrice: number;
  categories: Array<{
    category: string;
    count: number;
  }>;
}

export interface MasterMaterialListParams extends ListQueryParams {
  category?: string | undefined;
  subcategory?: string | undefined;
  active?: '' | 'active' | 'inactive' | undefined;
}

export interface SaveMasterMaterialRequest {
  materialCode?: string | undefined;
  category: string;
  subcategory?: string | undefined;
  materialName: string;
  specification?: string | undefined;
  unit: string;
  referencePrice?: number | undefined;
  currency?: string | undefined;
  priceBasis?: MaterialPriceBasis | undefined;
  defaultProcurementRoute?: string | undefined;
  leadTimeDays?: number | undefined;
  criticality?: MaterialCriticality | undefined;
  isActive?: boolean | undefined;
  notes?: string | undefined;
}
