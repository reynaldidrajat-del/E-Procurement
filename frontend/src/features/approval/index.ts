// Pages
export { ApprovalPage } from './pages/approval-page';

// Components
export { PendingApprovalsList } from './components/pending-approvals-list';
export { ApprovalActions } from './components/approval-actions';
export { ApprovalHistoryTimeline } from './components/approval-history-timeline';
export { DoaMatrixTable } from './components/doa-matrix-table';
export { DelegateManagement } from './components/delegate-management';
export { SlaCountdown } from './components/sla-countdown';

// Hooks
export {
  useApprovalMatrix,
  useConfigureMatrix,
  useSubmitForApproval,
  usePendingApprovals,
  useApprove,
  useReject,
  useRevise,
  useApprovalHistory,
  useDelegates,
  useCreateDelegate,
  useRemoveDelegate,
} from './hooks/use-approval';

// Types
export type {
  ApprovalStatus,
  ApprovalObjectType,
  StepDecision,
  ApprovalMatrix,
  ApprovalMatrixStep,
  ApprovalStep,
  ApprovalRequest,
  SubmitApprovalRequest,
  ApproveRequest,
  RejectRequest,
  ReviseRequest,
  ConfigureMatrixRequest,
  MatrixStepInput,
  Delegate,
  CreateDelegateRequest,
} from './types';

export {
  APPROVAL_OBJECT_TYPE_OPTIONS,
  APPROVAL_STATUS_OPTIONS,
  DEFAULT_SLA_HOURS,
  MIN_SLA_HOURS,
  MAX_SLA_HOURS,
  MIN_STEPS,
  MAX_STEPS,
  MIN_REJECT_REASON_LENGTH,
} from './types';
