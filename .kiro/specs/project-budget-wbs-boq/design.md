# Design Document: Project Budget, WBS & BOQ

## Overview

This design covers the integrated management of Project Budget, Work Breakdown Structure (WBS), and Bill of Quantities (BOQ) within the E-Procurement system. The feature establishes a hierarchical budget control mechanism: **Project → Project_Budget → WBS (with allocated budget) → BOQ (with line items)**, and integrates with Purchase Requests (PR), budget transfers, overbudget detection, and versioned history.

The system enforces that every PR must reference an active project with a defined budget. Budget allocations flow top-down from the project budget through WBS nodes to BOQ line items, with strict invariant validation at every level.

### Key Design Decisions

1. **Separate `project_budgets` table** for versioned budget tracking, independent of the existing `budget_lines` table which handles WBS×CostCode granularity
2. **BOQ as a WBS-level construct** — each WBS can have one BOQ containing multiple line items
3. **Budget Engine as a domain service** — pure business logic for calculations and validations, reused across handlers
4. **Optimistic locking + SELECT FOR UPDATE** for concurrent budget modifications (following existing `budget/validator.go` pattern)
5. **Event-driven audit** — all budget mutations emit audit records through the existing audit middleware

### Relationship to Existing Code

This feature extends the existing `internal/projects` and `internal/budgets` packages:
- `internal/projects` — already provides Project, WBS, and CostCode CRUD
- `internal/budgets` — already provides budget line management and transfers
- `internal/budget` — already provides budget availability validation with row-level locking
- New: `internal/boq` — BOQ line item management
- New: `internal/budget-version` — budget versioning and history
- Enhanced: PR creation flow to integrate with BOQ selection and budget validation

## Architecture

```mermaid
graph TD
    subgraph Frontend
        A[Project Budget Dashboard]
        B[WBS Budget Allocation Form]
        C[BOQ Management Grid]
        D[PR Creation with BOQ Selection]
        E[Budget Transfer Form]
        F[Budget Increase Request Form]
        G[Budget History Timeline]
    end

    subgraph API Layer
        H[Project Handler]
        I[Budget Handler]
        J[BOQ Handler]
        K[PR Handler]
        L[Budget Transfer Handler]
        M[Budget Version Handler]
    end

    subgraph Service Layer
        N[Project Service]
        O[Budget Service]
        P[BOQ Service]
        Q[PR Service]
        R[Budget Transfer Service]
        S[Budget Version Service]
        T[Budget Engine - Validator]
        U[Approval Engine]
    end

    subgraph Repository Layer
        V[(PostgreSQL)]
        W[(Redis Cache)]
    end

    A --> H
    B --> I
    C --> J
    D --> K
    E --> L
    F --> M
    G --> M

    H --> N
    I --> O
    J --> P
    K --> Q
    L --> R
    M --> S

    N --> T
    O --> T
    P --> T
    Q --> T
    R --> T
    S --> U

    N --> V
    O --> V
    P --> V
    Q --> V
    R --> V
    S --> V
    T --> V
    O --> W
```

### Request Flow for Budget-Critical Operations

```mermaid
sequenceDiagram
    participant Client
    participant Handler
    participant Service
    participant BudgetEngine
    participant DB

    Client->>Handler: POST /api/v1/projects/{id}/wbs/{wbsId}/boq/lines
    Handler->>Service: CreateBOQLine(ctx, projectID, wbsID, input)
    Service->>DB: Get WBS allocated budget
    Service->>DB: Get current BOQ total for WBS
    Service->>BudgetEngine: ValidateBOQWithinWBSBudget(allocated, currentTotal + newLine)
    BudgetEngine-->>Service: ValidationResult (ok/warning)
    Service->>DB: INSERT boq_line
    Service->>DB: UPDATE boq total
    Service-->>Handler: BOQLineResponse
    Handler-->>Client: 201 Created
```

## Components and Interfaces

### Backend Package Structure

```
backend/internal/
├── projects/          # Extended: project activation requires budget
├── budgets/           # Extended: WBS allocation validation against project_budget
├── budget/            # Existing: budget availability validator (SELECT FOR UPDATE)
├── boq/               # NEW: BOQ and BOQ_Line management
│   ├── handler.go
│   ├── service.go
│   ├── repository.go
│   └── service_test.go
├── budget-version/    # NEW: Budget versioning and increase requests
│   ├── handler.go
│   ├── service.go
│   ├── repository.go
│   └── service_test.go
└── pr/                # Extended: PR integration with BOQ line selection
```

### Service Interfaces

```go
// boq/service.go
type BOQService interface {
    CreateBOQLine(ctx context.Context, projectID, wbsID uuid.UUID, input CreateBOQLineRequest) (*BOQLineResponse, error)
    UpdateBOQLine(ctx context.Context, projectID, wbsID, lineID uuid.UUID, input UpdateBOQLineRequest) (*BOQLineResponse, error)
    DeleteBOQLine(ctx context.Context, projectID, wbsID, lineID uuid.UUID) error
    ListBOQLines(ctx context.Context, projectID, wbsID uuid.UUID) (*BOQSummaryResponse, error)
    GetBOQLine(ctx context.Context, projectID, wbsID, lineID uuid.UUID) (*BOQLineResponse, error)
    BulkImportBOQLines(ctx context.Context, projectID, wbsID uuid.UUID, input BulkImportRequest) (*BulkImportResult, error)
    GetBOQAvailableForPR(ctx context.Context, projectID, wbsID uuid.UUID) ([]BOQLineAvailableResponse, error)
}

// budget-version/service.go
type BudgetVersionService interface {
    GetProjectBudget(ctx context.Context, projectID uuid.UUID) (*ProjectBudgetResponse, error)
    CreateProjectBudget(ctx context.Context, projectID uuid.UUID, input CreateProjectBudgetRequest) (*ProjectBudgetResponse, error)
    ActivateProjectBudget(ctx context.Context, projectID uuid.UUID) (*ProjectBudgetResponse, error)
    RequestBudgetIncrease(ctx context.Context, projectID uuid.UUID, input BudgetIncreaseRequest) (*BudgetIncreaseResponse, error)
    ApproveBudgetIncrease(ctx context.Context, projectID, requestID uuid.UUID, approverID uuid.UUID) (*ProjectBudgetResponse, error)
    RejectBudgetIncrease(ctx context.Context, projectID, requestID uuid.UUID, input RejectRequest) error
    ListBudgetVersions(ctx context.Context, projectID uuid.UUID) ([]BudgetVersionResponse, error)
    GetBudgetTimeline(ctx context.Context, projectID uuid.UUID) (*BudgetTimelineResponse, error)
}
```

### API Endpoints

#### Project Budget Management
| Method | Path | Description |
|--------|------|-------------|
| POST | `/api/v1/projects/{projectID}/budget` | Create project budget (draft) |
| GET | `/api/v1/projects/{projectID}/budget` | Get current project budget |
| POST | `/api/v1/projects/{projectID}/budget/activate` | Activate project budget (v1) |
| GET | `/api/v1/projects/{projectID}/budget/versions` | List budget versions |
| GET | `/api/v1/projects/{projectID}/budget/timeline` | Get budget timeline view |

#### WBS Budget Allocation (extends existing)
| Method | Path | Description |
|--------|------|-------------|
| PATCH | `/api/v1/projects/{projectID}/wbs/{wbsID}/allocation` | Set/update WBS budget allocation |
| GET | `/api/v1/projects/{projectID}/wbs/allocations` | Get all WBS allocations with summaries |

#### BOQ Management
| Method | Path | Description |
|--------|------|-------------|
| GET | `/api/v1/projects/{projectID}/wbs/{wbsID}/boq` | List BOQ lines with totals |
| POST | `/api/v1/projects/{projectID}/wbs/{wbsID}/boq/lines` | Create BOQ line |
| PUT | `/api/v1/projects/{projectID}/wbs/{wbsID}/boq/lines/{lineID}` | Update BOQ line |
| DELETE | `/api/v1/projects/{projectID}/wbs/{wbsID}/boq/lines/{lineID}` | Delete BOQ line |
| POST | `/api/v1/projects/{projectID}/wbs/{wbsID}/boq/import` | Bulk import BOQ lines (JSON) |
| GET | `/api/v1/projects/{projectID}/wbs/{wbsID}/boq/available` | Get BOQ lines available for PR |

#### Budget Increase Request
| Method | Path | Description |
|--------|------|-------------|
| POST | `/api/v1/projects/{projectID}/budget/increase-requests` | Submit budget increase request |
| GET | `/api/v1/projects/{projectID}/budget/increase-requests` | List increase requests |
| POST | `/api/v1/projects/{projectID}/budget/increase-requests/{requestID}/approve` | Approve increase |
| POST | `/api/v1/projects/{projectID}/budget/increase-requests/{requestID}/reject` | Reject increase |

#### PR Integration (extends existing PR endpoints)
| Method | Path | Description |
|--------|------|-------------|
| POST | `/api/v1/purchase-requests` | Create PR (enhanced: requires project + WBS + BOQ selection) |
| POST | `/api/v1/purchase-requests/{prID}/addendum` | Add addendum line to PR |
| GET | `/api/v1/purchase-requests/{prID}/addendum` | List addendum lines |

### Frontend Components

```
src/features/projects/
├── components/
│   ├── project-budget-form.tsx          # Create/edit project budget
│   ├── project-budget-dashboard.tsx     # Budget overview with charts
│   ├── wbs-budget-allocation-table.tsx  # WBS allocation grid with validation
│   ├── boq-management-table.tsx         # BOQ line CRUD with TanStack Table
│   ├── boq-import-dialog.tsx            # Bulk JSON import modal
│   ├── budget-transfer-form.tsx         # Transfer between WBS
│   ├── budget-increase-request-form.tsx # Overbudget increase request
│   ├── budget-version-history.tsx       # Version history list
│   ├── budget-timeline-chart.tsx        # Recharts timeline visualization
│   └── pr-boq-selector.tsx             # BOQ line selector for PR creation
├── hooks/
│   ├── use-project-budget.ts
│   ├── use-wbs-allocations.ts
│   ├── use-boq-lines.ts
│   ├── use-budget-versions.ts
│   └── use-budget-transfer.ts
├── schemas/
│   ├── project-budget-schema.ts         # Zod schemas
│   ├── boq-line-schema.ts
│   ├── budget-transfer-schema.ts
│   └── budget-increase-schema.ts
├── services/
│   ├── project-budget-api.ts
│   ├── boq-api.ts
│   └── budget-version-api.ts
└── types/
    ├── project-budget.ts
    ├── boq.ts
    └── budget-version.ts
```

## Data Models

### Database Schema

```sql
-- Project Budget (versioned top-level budget for a project)
CREATE TABLE project_budgets (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    project_id UUID NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
    total_amount NUMERIC(18,2) NOT NULL CHECK (total_amount > 0),
    currency VARCHAR(3) NOT NULL DEFAULT 'IDR',
    version INT NOT NULL DEFAULT 1,
    status VARCHAR(20) NOT NULL DEFAULT 'draft' CHECK (status IN ('draft', 'active', 'revised')),
    created_by UUID NOT NULL REFERENCES users(id),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (project_id, version)
);

-- Budget Version History
CREATE TABLE budget_versions (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    project_id UUID NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
    version_number INT NOT NULL,
    previous_total NUMERIC(18,2) NOT NULL,
    new_total NUMERIC(18,2) NOT NULL,
    increase_amount NUMERIC(18,2) NOT NULL,
    committed_at_change NUMERIC(18,2) NOT NULL DEFAULT 0,
    spent_at_change NUMERIC(18,2) NOT NULL DEFAULT 0,
    remaining_at_change NUMERIC(18,2) NOT NULL,
    change_reason TEXT NOT NULL,
    approved_by UUID REFERENCES users(id),
    effective_date TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (project_id, version_number)
);

-- WBS Budget Allocation (extends existing wbs table or separate)
CREATE TABLE wbs_allocations (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    project_id UUID NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
    wbs_id UUID NOT NULL REFERENCES wbs(id) ON DELETE CASCADE,
    allocated_budget NUMERIC(18,2) NOT NULL DEFAULT 0 CHECK (allocated_budget >= 0),
    committed_amount NUMERIC(18,2) NOT NULL DEFAULT 0,
    spent_amount NUMERIC(18,2) NOT NULL DEFAULT 0,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (project_id, wbs_id)
);

-- BOQ Lines
CREATE TABLE boq_lines (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    project_id UUID NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
    wbs_id UUID NOT NULL REFERENCES wbs(id) ON DELETE CASCADE,
    item_description TEXT NOT NULL,
    category VARCHAR(50) NOT NULL CHECK (category IN ('labor', 'material', 'equipment', 'subcontract', 'other')),
    quantity NUMERIC(18,4) NOT NULL CHECK (quantity > 0),
    unit VARCHAR(20) NOT NULL,
    unit_price NUMERIC(18,2) NOT NULL CHECK (unit_price >= 0),
    total_price NUMERIC(18,2) GENERATED ALWAYS AS (quantity * unit_price) STORED,
    procured_quantity NUMERIC(18,4) NOT NULL DEFAULT 0,
    remaining_quantity NUMERIC(18,4) GENERATED ALWAYS AS (quantity - procured_quantity) STORED,
    status VARCHAR(20) NOT NULL DEFAULT 'active' CHECK (status IN ('active', 'consumed', 'cancelled')),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_boq_lines_wbs ON boq_lines(wbs_id);
CREATE INDEX idx_boq_lines_project ON boq_lines(project_id);

-- Budget Increase Requests
CREATE TABLE budget_increase_requests (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    project_id UUID NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
    requested_amount NUMERIC(18,2) NOT NULL CHECK (requested_amount > 0),
    justification TEXT NOT NULL,
    supporting_documents JSONB DEFAULT '[]',
    status VARCHAR(20) NOT NULL DEFAULT 'pending' CHECK (status IN ('pending', 'approved', 'rejected')),
    requested_by UUID NOT NULL REFERENCES users(id),
    approved_by UUID REFERENCES users(id),
    approved_at TIMESTAMPTZ,
    rejected_reason TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- PR Addendum Lines
CREATE TABLE pr_addendum_lines (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    pr_id UUID NOT NULL REFERENCES purchase_requests(id) ON DELETE CASCADE,
    boq_line_id UUID REFERENCES boq_lines(id),
    type VARCHAR(20) NOT NULL CHECK (type IN ('addition', 'reduction')),
    item_description TEXT NOT NULL,
    original_quantity NUMERIC(18,4),
    adjusted_quantity NUMERIC(18,4) NOT NULL,
    original_unit_price NUMERIC(18,2),
    adjusted_unit_price NUMERIC(18,2) NOT NULL,
    original_value NUMERIC(18,2),
    adjusted_value NUMERIC(18,2) NOT NULL,
    reason TEXT NOT NULL,
    created_by UUID NOT NULL REFERENCES users(id),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_pr_addendum_pr ON pr_addendum_lines(pr_id);
```

### Go Domain Types

```go
// boq/types.go
type CreateBOQLineRequest struct {
    ItemDescription string  `json:"item_description" validate:"required,max=500"`
    Category        string  `json:"category" validate:"required,oneof=labor material equipment subcontract other"`
    Quantity        float64 `json:"quantity" validate:"required,gt=0"`
    Unit            string  `json:"unit" validate:"required,max=20"`
    UnitPrice       float64 `json:"unit_price" validate:"required,gte=0"`
}

type BOQLineResponse struct {
    ID                uuid.UUID `json:"id"`
    ProjectID         uuid.UUID `json:"project_id"`
    WbsID             uuid.UUID `json:"wbs_id"`
    ItemDescription   string    `json:"item_description"`
    Category          string    `json:"category"`
    Quantity          float64   `json:"quantity"`
    Unit              string    `json:"unit"`
    UnitPrice         float64   `json:"unit_price"`
    TotalPrice        float64   `json:"total_price"`
    ProcuredQuantity  float64   `json:"procured_quantity"`
    RemainingQuantity float64   `json:"remaining_quantity"`
    Status            string    `json:"status"`
    CreatedAt         time.Time `json:"created_at"`
    UpdatedAt         time.Time `json:"updated_at"`
}

type BOQSummaryResponse struct {
    WbsID            uuid.UUID         `json:"wbs_id"`
    TotalBOQValue    float64           `json:"total_boq_value"`
    AllocatedBudget  float64           `json:"allocated_budget"`
    BudgetUtilization float64          `json:"budget_utilization_percent"`
    IsOverBudget     bool              `json:"is_over_budget"`
    OverBudgetAmount float64           `json:"over_budget_amount"`
    Lines            []BOQLineResponse `json:"lines"`
}
```

### TypeScript Types (Frontend)

```typescript
// types/project-budget.ts
export interface ProjectBudget {
  id: string;
  projectId: string;
  totalAmount: number;
  currency: string;
  version: number;
  status: 'draft' | 'active' | 'revised';
  remainingBudget: number;
  totalWbsAllocated: number;
  createdBy: string;
  createdAt: string;
}

// types/boq.ts
export interface BOQLine {
  id: string;
  projectId: string;
  wbsId: string;
  itemDescription: string;
  category: 'labor' | 'material' | 'equipment' | 'subcontract' | 'other';
  quantity: number;
  unit: string;
  unitPrice: number;
  totalPrice: number;
  procuredQuantity: number;
  remainingQuantity: number;
  status: 'active' | 'consumed' | 'cancelled';
}

export interface WBSAllocation {
  id: string;
  projectId: string;
  wbsId: string;
  wbsCode: string;
  wbsName: string;
  allocatedBudget: number;
  committedAmount: number;
  spentAmount: number;
  remainingBudget: number;
  boqTotal: number;
}

// types/budget-version.ts
export interface BudgetVersion {
  id: string;
  projectId: string;
  versionNumber: number;
  previousTotal: number;
  newTotal: number;
  increaseAmount: number;
  committedAtChange: number;
  spentAtChange: number;
  remainingAtChange: number;
  changeReason: string;
  approvedBy: string | null;
  effectiveDate: string;
}

export interface BudgetIncreaseRequest {
  id: string;
  projectId: string;
  requestedAmount: number;
  justification: string;
  supportingDocuments: string[];
  status: 'pending' | 'approved' | 'rejected';
  requestedBy: string;
  approvedBy: string | null;
  createdAt: string;
}
```



## Correctness Properties

*A property is a characteristic or behavior that should hold true across all valid executions of a system — essentially, a formal statement about what the system should do. Properties serve as the bridge between human-readable specifications and machine-verifiable correctness guarantees.*

### Property 1: Project activation requires defined budget

*For any* project without a defined Project_Budget, attempting to change the project status to "active" SHALL be rejected and the project status SHALL remain unchanged.

**Validates: Requirements 1.3, 1.4**

### Property 2: Budget amount positivity and completeness

*For any* Project_Budget creation request, the system SHALL accept the budget only when total_amount > 0, and the stored budget record SHALL contain all required fields (total_amount, currency, version, status, created_by, created_at) with non-null values.

**Validates: Requirements 2.1, 2.2**

### Property 3: Project remaining budget calculation

*For any* project with an active budget and zero or more WBS allocations, the remaining budget SHALL equal total_budget minus the sum of all WBS allocated budgets.

**Validates: Requirements 2.4**

### Property 4: WBS allocation sum does not exceed project budget

*For any* project, the sum of all WBS allocated budgets SHALL be less than or equal to the active Project_Budget total amount. Any allocation that would violate this constraint SHALL be rejected.

**Validates: Requirements 3.2, 3.3, 3.5, 10.1**

### Property 5: WBS remaining budget calculation

*For any* WBS with an allocated budget, the remaining budget SHALL equal allocated_budget minus committed_amount minus spent_amount.

**Validates: Requirements 3.4**

### Property 6: BOQ line total and BOQ aggregate calculation

*For any* BOQ line, total_price SHALL equal quantity × unit_price. *For any* WBS with BOQ lines, the BOQ total SHALL equal the sum of all BOQ_Line total_prices within that WBS.

**Validates: Requirements 4.2, 4.3**

### Property 7: BOQ total within WBS budget constraint

*For any* WBS, the Budget_Engine SHALL validate that the BOQ total does not exceed the allocated budget. If the BOQ total exceeds the allocation, the system SHALL produce a warning (soft validation) but SHALL NOT allow activation of non-draft BOQs exceeding budget.

**Validates: Requirements 4.4, 4.5, 4.6**

### Property 8: Bulk import validation completeness

*For any* JSON bulk import payload containing a mix of valid and invalid BOQ lines, all valid lines SHALL be created successfully, all invalid lines SHALL produce error reports, and the total (success + errors) SHALL equal the input line count.

**Validates: Requirements 4.7**

### Property 9: BOQ procurement quantity cap

*For any* non-addendum BOQ line, procured_quantity SHALL be less than or equal to original_quantity, and remaining_quantity SHALL equal original_quantity minus procured_quantity.

**Validates: Requirements 5.3, 5.6, 10.5**

### Property 10: PR budget validation per WBS

*For any* Purchase Request referencing one or more WBS, the PR value attributed to each WBS SHALL not exceed the remaining budget of that WBS. Each WBS budget SHALL be validated independently.

**Validates: Requirements 5.4, 5.5**

### Property 11: Addendum adjustments included in PR total

*For any* PR with addendum lines, the PR total value SHALL equal the sum of original BOQ line values plus all addendum adjustments (additions increase, reductions decrease).

**Validates: Requirements 6.4**

### Property 12: Budget transfer source sufficiency

*For any* budget transfer request, the transfer amount SHALL not exceed the source WBS remaining budget (allocated minus committed). Transfers exceeding available budget SHALL be rejected.

**Validates: Requirements 7.2**

### Property 13: Budget transfer preserves total allocation sum

*For any* approved budget transfer between two WBS in the same project, the total sum of all WBS allocations before the transfer SHALL equal the total sum after the transfer. The source decreases and destination increases by exactly the transfer amount.

**Validates: Requirements 7.4, 7.5, 10.3**

### Property 14: Overbudget detection

*For any* project where the sum of all WBS committed amounts plus pending PR values exceeds the Project_Budget remaining balance, the system SHALL flag the project as overbudget.

**Validates: Requirements 8.1**

### Property 15: Budget increase arithmetic

*For any* approved Budget_Increase_Request, the new Project_Budget total SHALL equal the previous total plus the approved increase amount.

**Validates: Requirements 8.5, 10.4**

### Property 16: Budget version increment

*For any* budget increase approval, the system SHALL create a new Budget_Version with version_number equal to the previous version_number plus one.

**Validates: Requirements 9.1**

### Property 17: Usage carries forward across versions

*For any* budget version transition, the committed and spent amounts from the previous state SHALL carry forward into the new version unchanged (no reset).

**Validates: Requirements 9.3**

### Property 18: Latest active version used for queries

*For any* budget status query, the Budget_Engine SHALL use the latest active Budget_Version (highest version_number) as the reference for all calculations.

**Validates: Requirements 9.5**

### Property 19: WBS committed amount does not exceed allocation

*For any* WBS, the committed amount (sum of approved PR values) SHALL be less than or equal to the WBS allocated budget. Any operation that would violate this SHALL be rejected.

**Validates: Requirements 10.2**

## Error Handling

### Backend Error Strategy

| Error Type | HTTP Status | Handling |
|------------|-------------|----------|
| Project not found | 404 | Return descriptive message |
| Project not active (PR creation) | 422 | Return validation error with project status |
| Budget not defined (activation) | 422 | Return message indicating budget required |
| WBS allocation exceeds project budget | 409 | Return available remaining amount |
| BOQ total exceeds WBS budget | 200 (warning) | Return response with `is_over_budget: true` and `over_budget_amount` |
| PR exceeds WBS remaining budget | 409 | Return shortfall amount per WBS |
| Transfer insufficient source budget | 409 | Return available amount in source |
| Budget increase request rejected | 200 | Return rejection reason |
| Concurrent modification conflict | 409 | Retry with SELECT FOR UPDATE pattern |
| Validation failure in transaction | 500 (rollback) | Full rollback, return descriptive error |
| Invalid BOQ import line | 200 (partial) | Per-line error in result, valid lines processed |

### Transaction Rollback Pattern

All budget-critical operations use the existing pattern from `budget/validator.go`:

```go
tx, err := pool.Begin(ctx)
if err != nil {
    return fmt.Errorf("beginning transaction: %w", err)
}
defer func() {
    if err := tx.Rollback(ctx); err != nil && !errors.Is(err, pgx.ErrTxClosed) {
        log.Error().Err(err).Msg("rollback failed")
    }
}()

// ... operations with SELECT FOR UPDATE ...

if err := tx.Commit(ctx); err != nil {
    return fmt.Errorf("committing: %w", err)
}
```

### Frontend Error Handling

- Budget constraint violations display inline with the form field showing the available amount
- Overbudget warnings use a non-blocking toast/alert with option to save as draft
- Concurrent modification errors trigger automatic refetch via TanStack Query `onError` callback
- Network errors display retry option with exponential backoff

### Validation Error Response Format

```json
{
  "error": {
    "code": "BUDGET_EXCEEDED",
    "message": "WBS allocation exceeds project budget",
    "details": {
      "project_budget_total": 1000000000,
      "current_wbs_allocations": 800000000,
      "requested_allocation": 300000000,
      "available_remaining": 200000000
    }
  }
}
```

## Testing Strategy

### Property-Based Testing

**Library:** [rapid](https://github.com/flyweight-design/rapid) for Go property-based testing (or `testing/quick` from stdlib for simpler cases)

**Configuration:**
- Minimum 100 iterations per property test
- Each property test references its design document property via tag comment
- Tag format: `// Feature: project-budget-wbs-boq, Property {N}: {title}`

**Properties to implement as PBT:**

| Property | Focus | Generator Strategy |
|----------|-------|-------------------|
| P1: Activation requires budget | State machine | Random projects with/without budgets |
| P2: Budget positivity | Input validation | Random float64 including edge cases (0, negative, very large) |
| P3: Remaining budget calc | Arithmetic invariant | Random budget totals + random allocation sets |
| P4: WBS sum constraint | Constraint enforcement | Random allocation sets that may exceed total |
| P5: WBS remaining calc | Arithmetic | Random (allocated, committed, spent) tuples |
| P6: BOQ calculations | Arithmetic chain | Random (quantity, unit_price) pairs |
| P7: BOQ within WBS budget | Constraint | Random BOQ totals vs allocations |
| P8: Bulk import | Partial success | Random JSON with valid/invalid mix |
| P9: Procurement cap | Quantity invariant | Random (original, procured) pairs |
| P10: PR per-WBS validation | Multi-constraint | Random multi-WBS PRs |
| P11: Addendum in total | Calculation | Random PR with addenda |
| P12: Transfer sufficiency | Constraint | Random transfers vs source budget |
| P13: Transfer zero-sum | Invariant | Random transfers, verify sums |
| P14: Overbudget detection | Detection logic | Random financial states |
| P15: Increase arithmetic | Arithmetic | Random (previous, increase) pairs |
| P16: Version increment | Sequence | Random approval sequences |
| P17: Usage carry-forward | Preservation | Random version transitions |
| P18: Latest version query | Selection | Random version histories |
| P19: WBS committed cap | Constraint | Random (committed, allocated) pairs |

### Unit Testing

- Handler layer: HTTP request/response validation, error mapping
- Service layer: business logic with mocked repositories
- BOQ calculation edge cases: zero unit_price, very large quantities, decimal precision
- Budget transfer edge cases: same source/dest, zero amount, cross-project attempt
- Addendum edge cases: reduction greater than original value

### Integration Testing

- Full transaction rollback on validation failure (Requirement 10.6)
- Concurrent budget modifications with multiple goroutines (SELECT FOR UPDATE)
- Approval workflow routing through Delegation of Authority matrix (Requirement 8.3)
- Audit trail completeness for addendum changes (Requirement 6.6)
- PR creation end-to-end: project selection → WBS → BOQ → budget check → create

### Frontend Testing

- Component tests: Zod schema validation matching backend constraints
- Hook tests: TanStack Query cache invalidation on budget mutations
- Integration tests: Form submission flows with mock API responses
- Accessibility: ARIA labels on budget tables, keyboard navigation in BOQ grid
