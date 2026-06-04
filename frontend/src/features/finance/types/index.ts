export interface FinanceDashboard {
  touchlessInvoiceRate: number;
  matchExceptionRate: number;
  paymentOnTimeRate: number;
  apPending: number;
  apPostingFailures: number;
  openInvoiceExceptions: number;
  pendingPaymentProposals: number;
}

export interface FinanceTolerance {
  id: string;
  toleranceType: string;
  percentTolerance: number;
  amountTolerance: number;
  isActive: boolean;
  updatedAt: string;
}

export interface InvoiceException {
  invoiceId: string;
  invoiceNumber: string;
  vendorId: string;
  status: string;
  matchStatus: string;
  issue: string;
  amount: number;
  createdAt: string;
}

export interface PaymentProposal {
  id: string;
  proposalNumber: string;
  vendorId?: string;
  dueOnOrBefore: string;
  status: string;
  totalAmount: number;
  createdBy: string;
  createdAt: string;
}

export interface PaymentRun {
  id: string;
  runNumber: string;
  proposalId?: string;
  status: string;
  bankReference?: string;
  totalAmount: number;
  createdBy: string;
  createdAt: string;
  completedAt?: string;
}

export interface IntegrationEvent {
  id: string;
  eventType: string;
  objectType: string;
  objectId: string;
  idempotencyKey: string;
  status: string;
  attempts: number;
  lastError?: string;
  createdAt: string;
  updatedAt: string;
}

export interface APPosting {
  id: string;
  invoiceId: string;
  idempotencyKey: string;
  erpDocumentNumber?: string;
  postingStatus: string;
  errorMessage?: string;
  postedAt?: string;
  createdAt: string;
}
