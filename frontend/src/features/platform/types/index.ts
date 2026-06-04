export interface HardeningDashboard {
  organizationCount: number;
  activeIdentityProviders: number;
  pendingSiemEvents: number;
  verifiedRunbooks: number;
  auditAnchors: number;
  securitySettings: number;
}

export interface EnterpriseOrganization {
  id: string;
  parentId?: string;
  code: string;
  name: string;
  orgType: string;
  taxIdentifier?: string;
  countryCode: string;
  isActive: boolean;
  createdAt: string;
  updatedAt: string;
}

export interface PlatformSetting {
  id: string;
  settingKey: string;
  settingScope: string;
  settingValue: Record<string, unknown>;
  isSensitive: boolean;
  updatedBy?: string;
  updatedAt: string;
}

export interface IdentityProvider {
  id: string;
  providerKey: string;
  displayName: string;
  protocol: 'oidc' | 'saml';
  issuerUrl: string;
  clientId?: string;
  metadataUrl?: string;
  jitProvisioningEnabled: boolean;
  defaultRoleId?: string;
  status: 'draft' | 'active' | 'disabled';
  createdAt: string;
  updatedAt: string;
}

export interface SIEMEvent {
  id: string;
  eventType: string;
  severity: 'info' | 'warning' | 'critical';
  source: string;
  payload: Record<string, unknown>;
  deliveryStatus: 'pending' | 'sent' | 'failed';
  attempts: number;
  lastError?: string;
  createdAt: string;
  deliveredAt?: string;
}

export interface BackupRunbook {
  id: string;
  runbookKey: string;
  title: string;
  environment: 'development' | 'staging' | 'production';
  rpoMinutes: number;
  rtoMinutes: number;
  storageLocation: string;
  verificationStatus: 'not_verified' | 'scheduled' | 'verified' | 'failed';
  lastVerifiedAt?: string;
  ownerUserId?: string;
  updatedAt: string;
}
