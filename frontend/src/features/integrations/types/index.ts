export interface IntegrationDashboard {
  activeConnectors: number;
  queuedJobs: number;
  failedJobs: number;
  activeWebhooks: number;
  recentSyncRuns: number;
  queuedSupplierMessages: number;
}

export interface IntegrationConnector {
  id: string;
  connectorKey: string;
  connectorType: string;
  displayName: string;
  status: string;
  baseUrl?: string;
  config: Record<string, unknown>;
  lastHealthStatus: string;
  createdAt: string;
}

export interface IntegrationJob {
  id: string;
  jobKey: string;
  connectorId: string;
  jobType: string;
  objectType: string;
  objectId?: string;
  status: string;
  attempts: number;
  lastError?: string;
  createdAt: string;
}

export interface IntegrationWebhook {
  id: string;
  webhookKey: string;
  eventType: string;
  targetUrl: string;
  isActive: boolean;
  createdAt: string;
}

export interface MasterDataSyncRun {
  id: string;
  connectorId: string;
  syncType: string;
  direction: string;
  status: string;
  recordsProcessed: number;
  recordsFailed: number;
  createdAt: string;
}

export interface SupplierNetworkMessage {
  id: string;
  messageType: string;
  direction: string;
  objectType: string;
  externalReference?: string;
  status: string;
  createdAt: string;
}
