# Implementation Plan: Project Budget, WBS & BOQ

## Overview

This implementation plan covers the integrated management of Project Budget, WBS Budget Allocation, BOQ (Bill of Quantities), PR Integration with BOQ, Budget Transfers, Overbudget Detection, and Budget Versioning. The tasks follow the clean architecture pattern (handler → service → repository) and build incrementally from database schema through backend logic to frontend components.

## Tasks

- [x] 1. Database schema and migrations
  - [x] 1.1 Create migration for project_budgets and budget_versions tables
    - Create migration file with `project_budgets` table (id, project_id, total_amount, currency, version, status, created_by, created_at, updated_at) with CHECK constraints and UNIQUE(project_id, version)
    - Create `budget_versions` table (id, project_id, version_number, previous_total, new_total, increase_amount, committed_at_change, spent_at_change, remaining_at_change, change_reason, approved_by, effective_date, created_at) with UNIQUE(project_id, version_number)
    - _Requirements: 2.1, 2.2, 2.5, 9.1, 9.2_

  - [x] 1.2 Create migration for wbs_allocations table
    - Create `wbs_allocations` table (id, project_id, wbs_id, allocated_budget, committed_amount, spent_amount, created_at, updated_at) with UNIQUE(project_id, wbs_id) and CHECK(allocated_budget >= 0)
    - _Requirements: 3.1, 3.4_

  - [x] 1.3 Create migration for boq_lines table
    - Create `boq_lines` table with fields: id, project_id, wbs_id, item_description, category, quantity, unit, unit_price, total_price (GENERATED), procured_quantity, remaining_quantity (GENERATED), status, created_at, updated_at
    - Add indexes: idx_boq_lines_wbs, idx_boq_lines_project
    - _Requirements: 4.1, 4.2, 5.6_

  - [x] 1.4 Create migration for budget_increase_requests table
    - Create `budget_increase_requests` table (id, project_id, requested_amount, justification, supporting_documents JSONB, status, requested_by, approved_by, approved_at, rejected_reason, created_at, updated_at)
    - _Requirements: 8.2, 8.3_

  - [x] 1.5 Create migration for pr_addendum_lines table
    - Create `pr_addendum_lines` table (id, pr_id, boq_line_id, type, item_description, original_quantity, adjusted_quantity, original_unit_price, adjusted_unit_price, original_value, adjusted_value, reason, created_by, created_at)
    - Add index: idx_pr_addendum_pr
    - _Requirements: 6.1, 6.2, 6.3_

- [x] 2. Backend: Budget Version package (internal/budget-version)
  - [x] 2.1 Create budget-version domain types and repository
    - Define Go structs: ProjectBudget, BudgetVersion, BudgetIncreaseRequest, CreateProjectBudgetRequest, BudgetIncreaseRequestInput
    - Implement repository interface with methods: GetProjectBudget, CreateProjectBudget, UpdateBudgetStatus, CreateBudgetVersion, ListBudgetVersions, CreateIncreaseRequest, GetIncreaseRequest, UpdateIncreaseRequest
    - Use pgx with SELECT FOR UPDATE for concurrent safety
    - _Requirements: 2.1, 2.2, 9.1, 9.2_

  - [x] 2.2 Implement budget-version service
    - Implement GetProjectBudget: return current active budget with calculated remaining
    - Implement CreateProjectBudget: validate total_amount > 0, create with status=draft, version=1
    - Implement ActivateProjectBudget: transition draft → active, validate budget exists
    - Implement RequestBudgetIncrease: create pending increase request
    - Implement ApproveBudgetIncrease: increase total, create new version, increment version_number, carry forward usage
    - Implement RejectBudgetIncrease: update status, store rejection reason
    - Implement ListBudgetVersions and GetBudgetTimeline
    - Use transactions for all mutating operations
    - _Requirements: 2.1, 2.2, 2.3, 2.4, 2.5, 8.5, 9.1, 9.2, 9.3, 9.5, 10.4_

  - [ ]* 2.3 Write property tests for budget-version service
    - **Property 2: Budget amount positivity and completeness**
    - **Property 15: Budget increase arithmetic**
    - **Property 16: Budget version increment**
    - **Property 17: Usage carries forward across versions**
    - **Property 18: Latest active version used for queries**
    - **Validates: Requirements 2.1, 2.2, 8.5, 9.1, 9.3, 9.5, 10.4**

  - [x] 2.4 Implement budget-version handler with chi routes
    - POST `/api/v1/projects/{projectID}/budget` → CreateProjectBudget
    - GET `/api/v1/projects/{projectID}/budget` → GetProjectBudget
    - POST `/api/v1/projects/{projectID}/budget/activate` → ActivateProjectBudget
    - GET `/api/v1/projects/{projectID}/budget/versions` → ListBudgetVersions
    - GET `/api/v1/projects/{projectID}/budget/timeline` → GetBudgetTimeline
    - POST `/api/v1/projects/{projectID}/budget/increase-requests` → RequestBudgetIncrease
    - GET `/api/v1/projects/{projectID}/budget/increase-requests` → ListIncreaseRequests
    - POST `/api/v1/projects/{projectID}/budget/increase-requests/{requestID}/approve` → ApproveBudgetIncrease
    - POST `/api/v1/projects/{projectID}/budget/increase-requests/{requestID}/reject` → RejectBudgetIncrease
    - _Requirements: 2.1, 2.3, 8.2, 8.5, 9.4, 9.6_

- [ ] 3. Backend: Extend projects package for budget-gated activation
  - [x] 3.1 Add project activation budget validation
    - Modify project activation logic to check for existing Project_Budget before allowing status change to "active"
    - Return 422 with descriptive error if no budget is defined
    - _Requirements: 1.3, 1.4_

  - [ ]* 3.2 Write property test for project activation requires budget
    - **Property 1: Project activation requires defined budget**
    - **Validates: Requirements 1.3, 1.4**

- [x] 4. Backend: WBS Budget Allocation (extend internal/budgets)
  - [x] 4.1 Implement WBS allocation repository and service methods
    - Add repository methods: GetWBSAllocation, UpsertWBSAllocation, ListWBSAllocations, GetTotalWBSAllocations
    - Implement service method SetWBSAllocation: validate sum of allocations <= project budget total using SELECT FOR UPDATE
    - Implement ListWBSAllocations: return all WBS with allocated, committed, spent, remaining
    - _Requirements: 3.1, 3.2, 3.3, 3.4, 3.5_

  - [ ]* 4.2 Write property tests for WBS allocation
    - **Property 3: Project remaining budget calculation**
    - **Property 4: WBS allocation sum does not exceed project budget**
    - **Property 5: WBS remaining budget calculation**
    - **Property 19: WBS committed amount does not exceed allocation**
    - **Validates: Requirements 2.4, 3.2, 3.3, 3.4, 3.5, 10.1, 10.2**

  - [x] 4.3 Implement WBS allocation handler endpoints
    - PATCH `/api/v1/projects/{projectID}/wbs/{wbsID}/allocation` → SetWBSAllocation
    - GET `/api/v1/projects/{projectID}/wbs/allocations` → ListWBSAllocations
    - _Requirements: 3.1, 3.4_

- [x] 5. Checkpoint - Ensure all tests pass
  - Ensure all tests pass, ask the user if questions arise.

- [x] 6. Backend: BOQ package (internal/boq)
  - [x] 6.1 Create BOQ domain types and repository
    - Define Go structs: BOQLine, BOQLineResponse, BOQSummaryResponse, CreateBOQLineRequest, UpdateBOQLineRequest, BulkImportRequest, BulkImportResult
    - Implement repository: CreateBOQLine, UpdateBOQLine, DeleteBOQLine, ListBOQLines, GetBOQLine, GetBOQTotalForWBS, UpdateProcuredQuantity, ListAvailableForPR
    - _Requirements: 4.1, 4.2, 4.3, 5.6_

  - [x] 6.2 Implement BOQ service with budget validation
    - CreateBOQLine: calculate total, validate BOQ total <= WBS allocation (warn if exceeds), insert
    - UpdateBOQLine: recalculate totals, re-validate budget constraint
    - DeleteBOQLine: remove line, recalculate totals
    - ListBOQLines: return all lines with summary (total, utilization, overbudget flag)
    - BulkImportBOQLines: validate each line independently, process valid lines, collect errors, return summary
    - GetBOQAvailableForPR: return lines with remaining_quantity > 0
    - _Requirements: 4.1, 4.2, 4.3, 4.4, 4.5, 4.6, 4.7, 5.2_

  - [ ]* 6.3 Write property tests for BOQ service
    - **Property 6: BOQ line total and BOQ aggregate calculation**
    - **Property 7: BOQ total within WBS budget constraint**
    - **Property 8: Bulk import validation completeness**
    - **Property 9: BOQ procurement quantity cap**
    - **Validates: Requirements 4.2, 4.3, 4.4, 4.5, 4.6, 4.7, 5.3, 5.6, 10.5**

  - [x] 6.4 Implement BOQ handler with chi routes
    - GET `/api/v1/projects/{projectID}/wbs/{wbsID}/boq` → ListBOQLines
    - POST `/api/v1/projects/{projectID}/wbs/{wbsID}/boq/lines` → CreateBOQLine
    - PUT `/api/v1/projects/{projectID}/wbs/{wbsID}/boq/lines/{lineID}` → UpdateBOQLine
    - DELETE `/api/v1/projects/{projectID}/wbs/{wbsID}/boq/lines/{lineID}` → DeleteBOQLine
    - POST `/api/v1/projects/{projectID}/wbs/{wbsID}/boq/import` → BulkImportBOQLines
    - GET `/api/v1/projects/{projectID}/wbs/{wbsID}/boq/available` → GetBOQAvailableForPR
    - _Requirements: 4.1, 4.7, 5.2_

- [ ] 7. Backend: PR Integration with BOQ and Budget Validation
  - [x] 7.1 Extend PR creation to require project + WBS + BOQ selection
    - Modify PR creation handler to require project_id and wbs selections
    - Validate project status is "active" before allowing PR creation
    - Allow user to select BOQ lines with quantities (up to remaining)
    - Update BOQ procured_quantity on PR approval
    - _Requirements: 1.1, 1.2, 5.1, 5.2, 5.3, 5.6_

  - [-] 7.2 Implement per-WBS budget validation for PR
    - Validate each WBS independently: PR value per WBS <= WBS remaining budget
    - Return 409 with shortfall details if budget exceeded
    - Use SELECT FOR UPDATE on wbs_allocations for concurrent safety
    - _Requirements: 5.4, 5.5, 10.2_

  - [ ]* 7.3 Write property tests for PR budget validation
    - **Property 10: PR budget validation per WBS**
    - **Validates: Requirements 5.4, 5.5**

  - [-] 7.4 Implement PR addendum lines
    - POST `/api/v1/purchase-requests/{prID}/addendum` → CreateAddendumLine
    - GET `/api/v1/purchase-requests/{prID}/addendum` → ListAddendumLines
    - Include addendum adjustments in PR total calculation
    - Flag PR as requiring budget approval if addendum causes overbudget
    - Record audit trail for all addendum changes
    - _Requirements: 6.1, 6.2, 6.3, 6.4, 6.5, 6.6_

  - [ ]* 7.5 Write property test for addendum adjustments
    - **Property 11: Addendum adjustments included in PR total**
    - **Validates: Requirements 6.4**

- [ ] 8. Backend: Budget Transfer (extend internal/budgets)
  - [x] 8.1 Implement budget transfer service
    - Validate source and destination WBS belong to same project
    - Validate source has sufficient remaining budget (allocated - committed)
    - Validate transfer preserves total allocation sum (no new money created)
    - Execute atomic transfer: decrease source, increase destination
    - Record transfer history with all required fields
    - _Requirements: 7.1, 7.2, 7.3, 7.4, 7.5, 7.6, 10.3_

  - [ ]* 8.2 Write property tests for budget transfer
    - **Property 12: Budget transfer source sufficiency**
    - **Property 13: Budget transfer preserves total allocation sum**
    - **Validates: Requirements 7.2, 7.4, 7.5, 10.3**

  - [-] 8.3 Implement budget transfer handler endpoint
    - Add transfer endpoint to existing budgets handler or create dedicated handler
    - POST `/api/v1/projects/{projectID}/budget/transfers` → CreateBudgetTransfer
    - GET `/api/v1/projects/{projectID}/budget/transfers` → ListBudgetTransfers
    - _Requirements: 7.1, 7.6_

- [ ] 9. Backend: Overbudget Detection
  - [-] 9.1 Implement overbudget detection in Budget Engine
    - Calculate: sum of WBS committed + pending PR values vs Project_Budget remaining
    - Flag project as overbudget when threshold exceeded
    - Integrate detection into budget status queries
    - _Requirements: 8.1_

  - [ ]* 9.2 Write property test for overbudget detection
    - **Property 14: Overbudget detection**
    - **Validates: Requirements 8.1**

- [~] 10. Checkpoint - Ensure all backend tests pass
  - Ensure all tests pass, ask the user if questions arise.

- [x] 11. Frontend: Types, schemas, and API services
  - [x] 11.1 Create TypeScript types for project budget, BOQ, and budget versions
    - Create `src/features/projects/types/project-budget.ts` with ProjectBudget, WBSAllocation interfaces
    - Create `src/features/projects/types/boq.ts` with BOQLine, BOQSummary interfaces
    - Create `src/features/projects/types/budget-version.ts` with BudgetVersion, BudgetIncreaseRequest interfaces
    - _Requirements: 2.2, 4.1, 9.2_

  - [x] 11.2 Create Zod validation schemas
    - Create `src/features/projects/schemas/project-budget-schema.ts` with createProjectBudgetSchema (total_amount > 0, currency required)
    - Create `src/features/projects/schemas/boq-line-schema.ts` with createBOQLineSchema, updateBOQLineSchema
    - Create `src/features/projects/schemas/budget-transfer-schema.ts` with budgetTransferSchema
    - Create `src/features/projects/schemas/budget-increase-schema.ts` with budgetIncreaseSchema
    - _Requirements: 2.1, 4.1, 7.1, 8.2_

  - [x] 11.3 Create API service functions
    - Create `src/features/projects/services/project-budget-api.ts` with functions for budget CRUD, activation, versions, timeline
    - Create `src/features/projects/services/boq-api.ts` with functions for BOQ CRUD, bulk import, available for PR
    - Create `src/features/projects/services/budget-version-api.ts` with functions for increase requests, approve/reject
    - _Requirements: 2.1, 4.1, 8.2, 9.4_

- [x] 12. Frontend: TanStack Query hooks
  - [x] 12.1 Create budget and BOQ query hooks
    - Create `src/features/projects/hooks/use-project-budget.ts` with useProjectBudget, useCreateProjectBudget, useActivateProjectBudget
    - Create `src/features/projects/hooks/use-wbs-allocations.ts` with useWBSAllocations, useUpdateWBSAllocation
    - Create `src/features/projects/hooks/use-boq-lines.ts` with useBOQLines, useCreateBOQLine, useUpdateBOQLine, useDeleteBOQLine, useBulkImportBOQ, useBOQAvailableForPR
    - Create `src/features/projects/hooks/use-budget-versions.ts` with useBudgetVersions, useBudgetTimeline, useRequestBudgetIncrease, useApproveIncrease, useRejectIncrease
    - Create `src/features/projects/hooks/use-budget-transfer.ts` with useCreateBudgetTransfer, useBudgetTransfers
    - Configure proper cache invalidation on mutations
    - _Requirements: 2.4, 3.4, 4.3, 9.4, 9.6_

- [ ] 13. Frontend: Project Budget Dashboard and Forms
  - [-] 13.1 Implement project budget form component
    - Create `src/features/projects/components/project-budget-form.tsx`
    - Use React Hook Form + Zod resolver for validation
    - Fields: total_amount (numeric, > 0), currency (select)
    - Submit creates project budget via mutation hook
    - Display inline validation errors for budget constraints
    - _Requirements: 2.1, 2.2_

  - [-] 13.2 Implement project budget dashboard component
    - Create `src/features/projects/components/project-budget-dashboard.tsx`
    - Display: total budget, total allocated to WBS, remaining budget, overbudget status
    - Show budget utilization percentage with visual indicator
    - Include link/button to activate budget, request increase
    - _Requirements: 2.4, 8.1_

- [ ] 14. Frontend: WBS Budget Allocation
  - [~] 14.1 Implement WBS budget allocation table
    - Create `src/features/projects/components/wbs-budget-allocation-table.tsx`
    - Use TanStack Table for data grid with columns: WBS code, name, allocated, committed, spent, remaining
    - Inline editing for allocated_budget field with validation (sum <= project budget)
    - Show project remaining budget dynamically as allocations change
    - Display error when allocation would exceed project budget
    - _Requirements: 3.1, 3.2, 3.3, 3.4, 3.5_

- [ ] 15. Frontend: BOQ Management
  - [~] 15.1 Implement BOQ management table
    - Create `src/features/projects/components/boq-management-table.tsx`
    - TanStack Table with columns: item_description, category, quantity, unit, unit_price, total_price, procured_qty, remaining_qty, status
    - Inline CRUD operations with row-level editing
    - Show BOQ total vs WBS allocation with overbudget warning
    - Category filter and search functionality
    - _Requirements: 4.1, 4.2, 4.3, 4.4, 4.5, 4.6_

  - [~] 15.2 Implement BOQ bulk import dialog
    - Create `src/features/projects/components/boq-import-dialog.tsx`
    - JSON file upload with preview of parsed lines
    - Display per-line validation results (success/error)
    - Show summary: total lines, valid, invalid
    - Submit valid lines, display error report for invalid
    - _Requirements: 4.7_

- [ ] 16. Frontend: Budget Transfer and Increase Request
  - [~] 16.1 Implement budget transfer form
    - Create `src/features/projects/components/budget-transfer-form.tsx`
    - Fields: source WBS (select), destination WBS (select), amount, reason
    - Validate source has sufficient remaining budget client-side
    - Show available balance in source WBS dynamically
    - _Requirements: 7.1, 7.2, 7.3_

  - [~] 16.2 Implement budget increase request form
    - Create `src/features/projects/components/budget-increase-request-form.tsx`
    - Fields: requested_amount, justification (text area), supporting_documents (file upload)
    - Show current budget status and overbudget amount for context
    - _Requirements: 8.2_

- [ ] 17. Frontend: Budget Version History and Timeline
  - [~] 17.1 Implement budget version history list
    - Create `src/features/projects/components/budget-version-history.tsx`
    - Display all versions with: version_number, previous_total, new_total, increase_amount, committed/spent at change, remaining, change_reason, approved_by, effective_date
    - _Requirements: 9.2, 9.4_

  - [~] 17.2 Implement budget timeline chart
    - Create `src/features/projects/components/budget-timeline-chart.tsx`
    - Use Recharts to show: original budget, version changes over time, cumulative usage, current remaining
    - Interactive tooltips showing version details
    - _Requirements: 9.6_

- [ ] 18. Frontend: PR BOQ Selector Integration
  - [~] 18.1 Implement PR BOQ selector component
    - Create `src/features/projects/components/pr-boq-selector.tsx`
    - Show available BOQ lines for selected WBS with remaining quantities
    - Allow quantity input per line (validated <= remaining_quantity)
    - Calculate and display PR total, validate against WBS remaining budget
    - _Requirements: 5.1, 5.2, 5.3, 5.4_

  - [~] 18.2 Integrate BOQ selector into PR creation flow
    - Modify existing PR creation form to require project + WBS selection first
    - Load BOQ selector after WBS selection
    - Add addendum section for additional/modified lines
    - Include budget validation feedback inline
    - _Requirements: 1.1, 1.2, 5.1, 6.1, 6.2_

- [~] 19. Checkpoint - Ensure all tests pass
  - Ensure all tests pass, ask the user if questions arise.

- [ ] 20. Wire routes and integrate packages
  - [~] 20.1 Register all new routes in main server
    - Register budget-version routes under `/api/v1/projects/{projectID}/budget/...`
    - Register BOQ routes under `/api/v1/projects/{projectID}/wbs/{wbsID}/boq/...`
    - Register budget transfer routes
    - Register PR addendum routes
    - Wire dependencies: repositories → services → handlers
    - Apply auth middleware to all new routes
    - _Requirements: 1.1, 2.1, 4.1, 7.1, 8.2_

  - [~] 20.2 Add frontend routes and navigation
    - Add routes for budget dashboard, BOQ management, version history pages
    - Add navigation links in project detail view
    - Ensure route-level error boundaries and loading states
    - _Requirements: 2.4, 4.3, 9.4, 9.6_

- [~] 21. Final checkpoint - Ensure all tests pass
  - Ensure all tests pass, ask the user if questions arise.

## Notes

- Tasks marked with `*` are optional and can be skipped for faster MVP
- Each task references specific requirements for traceability
- Checkpoints ensure incremental validation
- Property tests validate universal correctness properties from the design document (19 properties across 6 test groups)
- Unit tests validate specific examples and edge cases
- The existing `internal/budget/validator.go` pattern (SELECT FOR UPDATE) is reused for all concurrent budget operations
- Frontend tasks depend on backend API being available; during development use mock data via TanStack Query
- All monetary values use NUMERIC(18,2) for precision; frontend displays use proper currency formatting

## Task Dependency Graph

```json
{
  "waves": [
    { "id": 0, "tasks": ["1.1", "1.2", "1.3", "1.4", "1.5"] },
    { "id": 1, "tasks": ["2.1", "11.1"] },
    { "id": 2, "tasks": ["2.2", "4.1", "6.1", "11.2"] },
    { "id": 3, "tasks": ["2.3", "2.4", "3.1", "4.2", "4.3", "6.2", "11.3"] },
    { "id": 4, "tasks": ["3.2", "6.3", "6.4", "7.1", "8.1", "12.1"] },
    { "id": 5, "tasks": ["7.2", "7.4", "8.2", "8.3", "9.1", "13.1", "13.2"] },
    { "id": 6, "tasks": ["7.3", "7.5", "9.2", "14.1", "15.1", "15.2"] },
    { "id": 7, "tasks": ["16.1", "16.2", "17.1", "17.2"] },
    { "id": 8, "tasks": ["18.1"] },
    { "id": 9, "tasks": ["18.2", "20.1", "20.2"] }
  ]
}
```
