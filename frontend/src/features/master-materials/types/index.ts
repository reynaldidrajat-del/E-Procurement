import type { BaseEntity, ListQueryParams } from '@/types';

export type MaterialCriticality = 'low' | 'normal' | 'high' | 'critical';

export interface MasterMaterial extends BaseEntity {
  materialCode: string;
  category: string;
  subcategory: string;
  materialName: string;
  specification: string;
  unit: string;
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
  defaultProcurementRoute?: string | undefined;
  leadTimeDays?: number | undefined;
  criticality?: MaterialCriticality | undefined;
  isActive?: boolean | undefined;
  notes?: string | undefined;
}
