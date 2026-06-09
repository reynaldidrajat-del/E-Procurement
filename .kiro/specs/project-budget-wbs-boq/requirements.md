# Requirements Document

## Introduction

Sistem manajemen Project Budget, WBS (Work Breakdown Structure), dan BOQ (Bill of Quantities) yang terintegrasi untuk aplikasi E-Procurement. Fitur ini mewajibkan setiap Purchase Request (PR) dilandasi oleh project yang memiliki rencana anggaran terstruktur melalui hierarki Project → WBS → BOQ. Sistem ini mengelola alokasi budget per WBS, kontrol agar total budget WBS tidak melebihi budget project, pembuatan BOQ detail per WBS, integrasi dengan PR, mekanisme addendum, transfer budget antar WBS, dan permintaan budget tambahan (overbudget) dengan approval workflow serta versioning history.

## Glossary

- **Project**: Entitas induk yang merepresentasikan sebuah proyek konstruksi/pengadaan dengan rencana anggaran keseluruhan
- **Project_Budget**: Total anggaran yang dialokasikan untuk sebuah project, memiliki versioning untuk melacak perubahan
- **WBS**: Work Breakdown Structure, sub-pembagian pekerjaan di dalam sebuah project yang masing-masing memiliki alokasi budget
- **BOQ**: Bill of Quantities, daftar rincian item pekerjaan/material beserta volume, satuan, dan harga satuan di dalam sebuah WBS
- **BOQ_Line**: Satu baris item dalam BOQ yang berisi deskripsi item, quantity, unit, unit price, dan total price
- **PR**: Purchase Request, permintaan pembelian yang mengacu pada project dan WBS tertentu serta menarik data dari BOQ
- **Addendum**: Perubahan (penambahan atau pengurangan) terhadap biaya maupun material pada saat pembuatan PR
- **Budget_Transfer**: Pemindahan alokasi budget dari satu WBS ke WBS lain dalam satu project
- **Budget_Increase_Request**: Permintaan penambahan budget project ketika terjadi overbudget yang memerlukan approval
- **Budget_Version**: Versi pencatatan budget project yang menyimpan history perubahan budget beserta sisa pemakaian
- **System**: Aplikasi E-Procurement secara keseluruhan
- **Budget_Engine**: Komponen backend yang menangani kalkulasi dan validasi budget
- **Approval_Engine**: Komponen yang mengelola workflow persetujuan untuk perubahan budget

## Requirements

### Requirement 1: Project Creation as PR Prerequisite

**User Story:** As a Project User, I want to create a project before making a Purchase Request, so that all procurement activities are tied to a structured project with planned budget.

#### Acceptance Criteria

1. WHEN a user attempts to create a Purchase Request, THE System SHALL verify that a valid project with status "active" exists and is selected
2. IF a user attempts to create a Purchase Request without selecting a project, THEN THE System SHALL reject the request and display an error message indicating that a project must be selected
3. WHEN a project is created, THE System SHALL require the user to define a total budget plan (Project_Budget) before the project can be activated
4. IF a project has no defined Project_Budget, THEN THE System SHALL prevent the project status from changing to "active"

### Requirement 2: Project Budget Planning

**User Story:** As a Project Manager, I want to define a total budget for my project, so that all sub-allocations and procurement activities are controlled within the approved budget ceiling.

#### Acceptance Criteria

1. WHEN a user creates a Project_Budget, THE System SHALL require a total budget amount greater than zero and a currency denomination
2. THE System SHALL store the Project_Budget with fields: total_amount, currency, version, status (draft/active/revised), created_by, and created_at
3. WHEN a Project_Budget is activated, THE Budget_Engine SHALL set the initial version to 1 and record the original budget amount
4. THE System SHALL calculate and display the remaining budget as: total_budget minus sum of all WBS allocated budgets
5. WHEN the Project_Budget version changes, THE System SHALL retain the complete history of all previous versions including original amount, usage at time of change, and remaining balance

### Requirement 3: WBS Budget Allocation

**User Story:** As a Project Manager, I want to allocate budget to each WBS within my project, so that each work package has a defined spending limit.

#### Acceptance Criteria

1. WHEN a user creates a WBS under a project, THE System SHALL allow the user to assign a budget allocation amount to that WBS
2. THE Budget_Engine SHALL validate that the sum of all WBS budget allocations within a project does not exceed the Project_Budget total amount
3. IF a user attempts to allocate a WBS budget that would cause the total WBS allocations to exceed the Project_Budget, THEN THE System SHALL reject the allocation and display the remaining available budget
4. THE System SHALL calculate and display for each WBS: allocated_budget, committed_amount (from approved PRs), spent_amount (from actual costs), and remaining_budget
5. WHEN a WBS budget allocation is updated, THE Budget_Engine SHALL re-validate the project-level budget constraint

### Requirement 4: BOQ Management within WBS

**User Story:** As a Quantity Surveyor, I want to create a Bill of Quantities for each WBS, so that all required items, quantities, and costs are documented and can be referenced during procurement.

#### Acceptance Criteria

1. WHEN a user creates a BOQ under a WBS, THE System SHALL allow adding multiple BOQ_Lines with fields: item_description, category (labor/material/equipment/subcontract/other), quantity, unit, unit_price, and total_price
2. THE System SHALL automatically calculate BOQ_Line total_price as quantity multiplied by unit_price
3. THE System SHALL calculate and display the BOQ total as the sum of all BOQ_Line total_prices within that WBS
4. THE Budget_Engine SHALL validate that the BOQ total for a WBS does not exceed the allocated budget for that WBS
5. IF the BOQ total exceeds the WBS allocated budget, THEN THE System SHALL display a warning indicating the overbudget amount but allow saving as draft
6. WHEN a BOQ_Line is modified, THE System SHALL recalculate the BOQ total and re-validate against the WBS budget allocation
7. THE System SHALL support bulk import of BOQ_Lines from structured data (JSON upload) with per-line validation

### Requirement 5: Purchase Request Integration with BOQ

**User Story:** As a Project User, I want to create a Purchase Request that references specific project WBS and pulls data from the BOQ, so that procurement is aligned with the planned quantities and costs.

#### Acceptance Criteria

1. WHEN a user creates a PR, THE System SHALL require selection of a project and one or more WBS within that project
2. WHEN a WBS is selected for a PR, THE System SHALL present the BOQ_Lines from that WBS as available items to include in the PR
3. THE System SHALL allow the user to select specific BOQ_Lines and specify the quantity to procure (up to remaining BOQ quantity)
4. THE Budget_Engine SHALL validate that the PR total value does not exceed the remaining budget of the referenced WBS
5. WHEN a PR references multiple WBS, THE System SHALL validate budget availability for each WBS independently
6. THE System SHALL track BOQ_Line consumption: original_quantity, procured_quantity (from approved PRs), and remaining_quantity

### Requirement 6: PR Addendum for Cost and Material Changes

**User Story:** As a Project User, I want to add or reduce items and costs during PR creation through addendum, so that I can accommodate changes in project requirements without creating a new BOQ.

#### Acceptance Criteria

1. WHEN creating a PR, THE System SHALL allow the user to add addendum lines that are not in the original BOQ
2. WHEN creating a PR, THE System SHALL allow the user to modify quantities or unit prices of BOQ-sourced lines as addendum adjustments
3. THE System SHALL record each addendum line with fields: type (addition/reduction), original_value, adjusted_value, reason, and created_by
4. THE Budget_Engine SHALL include addendum adjustments in the PR total value calculation
5. IF an addendum causes the PR total to exceed the WBS remaining budget, THEN THE System SHALL flag the PR as requiring budget approval before submission
6. THE System SHALL maintain an audit trail of all addendum changes within a PR

### Requirement 7: Budget Transfer Between WBS

**User Story:** As a Project Manager, I want to transfer surplus budget from one WBS to another WBS within the same project, so that I can reallocate resources without requesting additional project budget.

#### Acceptance Criteria

1. WHEN a user initiates a budget transfer, THE System SHALL require: source WBS, destination WBS, transfer amount, and reason
2. THE Budget_Engine SHALL validate that the source WBS has sufficient remaining budget (allocated minus committed) to cover the transfer amount
3. THE Budget_Engine SHALL validate that both source and destination WBS belong to the same project
4. THE Budget_Engine SHALL validate that the transfer does not cause the total WBS allocations to exceed the Project_Budget
5. WHEN a budget transfer is approved, THE System SHALL decrease the source WBS allocated budget and increase the destination WBS allocated budget by the transfer amount
6. THE System SHALL record budget transfer history with: transfer_number, source_wbs, destination_wbs, amount, reason, status, requested_by, approved_by, and timestamps

### Requirement 8: Overbudget Detection and Additional Budget Request

**User Story:** As a Project Manager, I want the system to detect when total costs exceed the project budget and allow me to request additional budget with approval, so that the project can continue with proper authorization.

#### Acceptance Criteria

1. WHEN the sum of all WBS committed amounts plus pending PR values exceeds the Project_Budget remaining balance, THE Budget_Engine SHALL flag the project as overbudget
2. WHEN overbudget is detected, THE System SHALL allow the user to submit a Budget_Increase_Request with fields: requested_amount, justification, and supporting_documents
3. THE Approval_Engine SHALL route the Budget_Increase_Request through the configured approval workflow based on the Delegation of Authority matrix
4. IF a Budget_Increase_Request is rejected, THEN THE System SHALL notify the requester and prevent new PRs that would exceed the current budget
5. WHEN a Budget_Increase_Request is approved, THE Budget_Engine SHALL increase the Project_Budget total by the approved amount

### Requirement 9: Budget Versioning and History

**User Story:** As a Cost Control officer, I want the system to maintain versioned budget records with complete history, so that I can track all budget changes and audit the spending trail.

#### Acceptance Criteria

1. WHEN a Budget_Increase_Request is approved, THE System SHALL create a new Budget_Version with an incremented version number
2. THE System SHALL store each Budget_Version with: version_number, previous_total, new_total, increase_amount, usage_at_change (total committed and spent), remaining_at_change, change_reason, approved_by, and effective_date
3. THE System SHALL carry forward the existing usage (committed and spent amounts) into the new version without resetting
4. THE System SHALL display budget history showing all versions with their respective totals, usage, and remaining balances
5. WHEN querying current budget status, THE Budget_Engine SHALL use the latest active Budget_Version as the reference for all calculations
6. THE System SHALL provide a budget timeline view showing: original budget, each version change, cumulative usage over time, and current remaining balance

### Requirement 10: Budget Validation Invariants

**User Story:** As a System Administrator, I want the system to enforce budget integrity rules at all times, so that no financial inconsistency can occur in the procurement process.

#### Acceptance Criteria

1. THE Budget_Engine SHALL enforce that: sum of all WBS allocated budgets is less than or equal to the active Project_Budget total
2. THE Budget_Engine SHALL enforce that: for each WBS, the committed amount (sum of approved PR values) is less than or equal to the WBS allocated budget
3. THE Budget_Engine SHALL enforce that: budget transfers preserve the total WBS allocation sum (source decrease equals destination increase)
4. THE Budget_Engine SHALL enforce that: Budget_Version new_total equals previous_total plus approved increase_amount
5. THE Budget_Engine SHALL enforce that: BOQ_Line procured_quantity is less than or equal to original_quantity for non-addendum items
6. IF any budget validation fails during a transaction, THEN THE System SHALL rollback the entire operation and return a descriptive error

