export interface AutomationDashboard {
  activeRuleSets: number;
  activeRules: number;
  pendingEvents: number;
  failedEvents: number;
  deadLetterEvents: number;
  activeSubscriptions: number;
}

export interface WorkflowRuleSet {
  id: string;
  ruleSetKey: string;
  name: string;
  objectType: string;
  description?: string;
  isActive: boolean;
  createdBy?: string;
  createdAt: string;
  updatedAt: string;
}

export interface WorkflowRule {
  id: string;
  ruleSetId: string;
  priority: number;
  ruleName: string;
  conditionJson: Record<string, unknown>;
  actionJson: Record<string, unknown>;
  isActive: boolean;
  createdAt: string;
  updatedAt: string;
}

export interface DomainEvent {
  id: string;
  eventType: string;
  aggregateType: string;
  aggregateId: string;
  correlationId?: string;
  causationId?: string;
  payload: Record<string, unknown>;
  status: 'pending' | 'processing' | 'processed' | 'failed' | 'dead_letter';
  attempts: number;
  nextAttemptAt: string;
  lastError?: string;
  occurredAt: string;
  processedAt?: string;
}

export interface EventSubscription {
  id: string;
  subscriptionKey: string;
  eventType: string;
  handlerName: string;
  maxAttempts: number;
  retryBackoffSeconds: number;
  isActive: boolean;
  createdAt: string;
}
