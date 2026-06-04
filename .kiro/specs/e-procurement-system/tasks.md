# Implementation Plan: E-Procurement System

## Overview

This implementation plan breaks down the E-Procurement System into incremental coding tasks organized by module. The system uses Golang (chi router, sqlc, PostgreSQL) for the backend and React (Vite + TypeScript, Tailwind CSS, TanStack Query) for the frontend, following Clean Architecture principles with feature-oriented packages.

## Tasks

- [x] 1. Project Foundation and Infrastructure Setup
  - [x] 1.1 Initialize backend project structure with Go modules, chi router, and configuration
    - Create `backend/cmd/server/main.go` entry point with chi router setup
    - Create `backend/pkg/config/` with viper-based configuration loading (DB, Redis, S3, JWT secrets)
    - Create `backend/pkg/response/` with standard JSON response helpers (success, error, paginated)
    - Create `backend/pkg/middleware/` with CORS, request logging, recovery, and request ID middleware
    - Create `backend/pkg/validator/` with go-playground/validator setup and custom validators
    - Create `backend/pkg/pagination/` with cursor-based and offset pagination helpers
    - Set up `go.mod` with dependencies: chi, pgx, go-redis, viper, zerolog, validator, golang-jwt
    - _Requirements: 22.1, 22.5, 22.8, 23.6, 28.2, 28.5, 28.7_

  - [x] 1.2 Initialize frontend project structure with Vite, TypeScript, and core libraries
    - Create `frontend/` with Vite + React + TypeScript template (strict mode)
    - Configure `tailwind.config.ts`, `tsconfig.json` (strict), `vite.config.ts`
    - Install and configure: TanStack Query, React Router v6, React Hook Form, Zod, Zustand, date-fns, clsx, tailwind-merge
    - Create `src/lib/api/` with axios/fetch wrapper and interceptors for JWT auth
    - Create `src/providers/` with QueryClientProvider and AuthProvider shells
    - Create `src/components/ui/` with base components: Button, Input, Select, Modal, Table, Badge, Card
    - Create `src/types/` with global shared types (ApiResponse, PaginatedResponse, etc.)
    - _Requirements: 22.1, 23.1, 28.1, 28.4_

  - [x] 1.3 Set up database migrations and initial schema
    - Create `backend/migrations/` directory with golang-migrate structure
    - Create migration 001: users, roles, permissions, user_roles, role_permissions, login_history tables
    - Create migration 002: projects, wbs, cost_codes, budget_lines tables
    - Create migration 003: vendors, vendor_contacts, vendor_bank_accounts, vendor_documents tables
    - Create migration 004: files table
    - Create migration 005: procurement_plans, procurement_packages tables
    - Create migration 006: purchase_requests, pr_line_items tables
    - Create migration 007: rfqs, rfq_items, rfq_vendors tables
    - Create migration 008: bids, bid_items, bid_revisions tables
    - Create migration 009: evaluations, eval_scores, normalization_adjustments tables
    - Create migration 010: approval_matrix, approval_matrix_steps, approval_requests, approval_steps tables
    - Create migration 011: purchase_orders, po_line_items tables
    - Create migration 012: contracts, contract_milestones, variation_orders tables
    - Create migration 013: grns, grn_line_items, progress_claims tables
    - Create migration 014: invoices tables
    - Create migration 015: audit_logs (partitioned by month), notifications, notification_preferences tables
    - Create migration 016: fraud_flags, performance_reviews, sod_actions tables
    - Add indexes for foreign keys, search columns, and audit log partitioning
    - _Requirements: 1.1–1.10, 2.1–2.9, 3.1–3.13, 19.1–19.9, 28.3, 28.8_

  - [x] 1.4 Set up sqlc configuration and generate initial query stubs
    - Create `backend/sqlc/sqlc.yaml` configuration pointing to migrations and query files
    - Create `backend/sqlc/queries/` directory with initial query files per domain
    - Generate Go code from sqlc for type-safe database access
    - _Requirements: 28.2, 28.5_

  - [x] 1.5 Set up Redis connection and S3 client
    - Create `backend/pkg/redis/` with go-redis client initialization and health check
    - Create `backend/pkg/storage/` with S3-compatible client (aws-sdk-go-v2) for file operations
    - Create signed URL generation helper with configurable expiration
    - _Requirements: 21.5, 21.8, 22.9, 28.9, 28.10_

- [x] 2. Authentication and User Management Module
  - [x] 2.1 Implement Auth service backend (login, JWT, refresh, session, MFA, lockout)
    - Create `backend/internal/auth/` package with handler, service, repository layers
    - Implement `POST /api/v1/auth/login` with Argon2id password verification
    - Implement JWT access token (15min) and refresh token (7d) generation with golang-jwt
    - Implement `POST /api/v1/auth/refresh` for token refresh
    - Implement `POST /api/v1/auth/logout` with Redis session invalidation
    - Implement account lockout after 5 failed attempts (15-minute lockout window)
    - Implement MFA verification flow with TOTP
    - Implement login history recording (timestamp, IP, user agent, outcome)
    - Implement session storage in Redis with configurable inactivity timeout (default 30min)
    - Create auth middleware for JWT validation and session checking
    - _Requirements: 1.5, 1.6, 1.7, 1.8, 1.9, 1.10, 22.2, 22.3, 22.4_

  - [ ]* 2.2 Write property test for account lockout threshold
    - **Property 23: Account Lockout Threshold**
    - Verify account locks after exactly 5 consecutive failures within 15-min window
    - Verify fewer than 5 failures do NOT trigger lockout
    - Verify successful login resets failure counter
    - **Validates: Requirements 1.9, 1.10, 22.4**

  - [x] 2.3 Implement User and Role management backend
    - Create `backend/internal/users/` package with handler, service, repository layers
    - Implement `POST /api/v1/users` — create internal/vendor users with validation
    - Implement `PUT /api/v1/users/:id` — update user with duplicate email check
    - Implement `PATCH /api/v1/users/:id/status` — activate/deactivate with session revocation
    - Implement `GET /api/v1/users` — list users with pagination and filtering
    - Implement `POST /api/v1/roles` — create role with permission assignment
    - Implement `PUT /api/v1/roles/:id/permissions` — update role permissions
    - Implement `GET /api/v1/roles` — list roles
    - Implement RBAC middleware checking role permissions per endpoint
    - _Requirements: 1.1, 1.2, 1.3, 1.4, 1.5, 1.7_

  - [ ]* 2.4 Write property test for duplicate email rejection
    - **Property 15: Duplicate Email Rejection**
    - Verify creating a user with an existing email is rejected
    - Verify updating a user to an existing email is rejected
    - **Validates: Requirements 1.3**

  - [x] 2.5 Implement Auth and User Management frontend
    - Create `frontend/src/features/auth/` with login page, MFA verification, session management
    - Create `frontend/src/lib/auth/` with token storage, refresh interceptor, auth context
    - Create `frontend/src/features/users/` with user list, create/edit forms, role management
    - Implement React Hook Form + Zod validation for all auth and user forms
    - Implement protected route wrapper with RBAC checks
    - _Requirements: 1.1, 1.2, 1.3, 1.4, 1.5, 1.6, 22.3_

- [ ] 3. Checkpoint - Foundation and Auth
  - Ensure all tests pass, ask the user if questions arise.

- [x] 4. Project, WBS, Cost Code, and Budget Module
  - [x] 4.1 Implement Project service backend
    - Create `backend/internal/projects/` package with handler, service, repository layers
    - Implement `POST /api/v1/projects` — create project with validation
    - Implement `GET /api/v1/projects` — list projects with pagination and filtering
    - Implement `GET /api/v1/projects/:id` — get project details
    - Implement `PUT /api/v1/projects/:id` — update project
    - Implement `POST /api/v1/projects/:id/wbs` — create hierarchical WBS (max 5 levels)
    - Implement `GET /api/v1/projects/:id/wbs` — get WBS tree
    - Implement `POST /api/v1/projects/:id/cost-codes` — create cost codes with category
    - Implement `GET /api/v1/projects/:id/cost-codes` — list cost codes
    - _Requirements: 2.1, 2.2, 2.3_

  - [x] 4.2 Implement Budget management backend
    - Implement `POST /api/v1/projects/:id/budgets/upload` — bulk budget upload with validation
    - Implement per-line validation (valid project/WBS/cost code references), skip invalid lines with error reporting
    - Implement `POST /api/v1/projects/:id/budgets/lock` — lock baseline budget
    - Implement `GET /api/v1/projects/:id/budgets/summary` — budget summary with calculated fields
    - Track original, approved, revised, committed, actual, and forecast final cost per budget line
    - Calculate available budget as approved budget minus committed cost
    - Implement budget revision workflow integration with Approval Engine
    - _Requirements: 2.4, 2.5, 2.6, 2.7, 2.8, 2.9_

  - [x] 4.3 Implement Budget Validator service
    - Create `backend/internal/budget/` package with budget validation service
    - Implement `CheckBudgetAvailability(projectID, wbsID, costCodeID, amount)` with row-level locking (SELECT FOR UPDATE)
    - Implement `AddCommittedCost(budgetLineID, amount)` for PO issuance
    - Implement `ReleaseCommittedCost(budgetLineID, amount)` for PO cancellation
    - Implement sequential processing for concurrent budget checks on same budget line
    - _Requirements: 6.4, 6.5, 12.2, 12.7, 12.8, 24.1–24.8_

  - [ ]* 4.4 Write property tests for Budget Availability Invariant
    - **Property 1: Budget Availability Invariant**
    - Verify available = approved - committed after any combination of PO issuances, cancellations, PR approvals
    - **Validates: Requirements 2.6, 6.4, 6.5, 12.2, 12.7, 12.8, 24.5, 24.6, 24.7**

  - [ ]* 4.5 Write property tests for Budget Control Enforcement
    - **Property 2: Budget Control Enforcement**
    - Verify action blocked if and only if V > A (value exceeds available budget)
    - **Validates: Requirements 6.4, 6.5, 12.7, 24.1, 24.2, 24.3, 24.4**

  - [ ]* 4.6 Write property tests for Committed Cost Round-Trip
    - **Property 3: Committed Cost Round-Trip**
    - Verify committed cost increases by V on PO issuance and decreases by V on cancellation
    - Verify net effect of issue-then-cancel is zero
    - **Validates: Requirements 12.2, 12.8, 24.6, 24.7**

  - [x] 4.7 Implement Project and Budget frontend
    - Create `frontend/src/features/projects/` with project list, create/edit forms
    - Implement WBS tree view with hierarchical display and create/edit
    - Implement cost code management UI
    - Implement budget upload form with Excel/CSV parsing and error display
    - Implement budget summary dashboard with calculated fields
    - Implement budget lock/revision workflow UI
    - _Requirements: 2.1–2.9_

- [x] 5. Vendor Registration and Lifecycle Module
  - [x] 5.1 Implement Vendor service backend
    - Create `backend/internal/vendors/` package with handler, service, repository layers
    - Implement `POST /api/v1/vendors/register` — self-registration with email verification token (24h expiry)
    - Implement `POST /api/v1/vendors/:id/verify-email` — email verification
    - Implement `PUT /api/v1/vendors/:id/profile` — update vendor profile with field validation
    - Implement `POST /api/v1/vendors/:id/contacts` — add contacts (max 20, type classification)
    - Implement `POST /api/v1/vendors/:id/bank-accounts` — add bank accounts (max 5, encrypted storage)
    - Implement `POST /api/v1/vendors/:id/documents` — upload documents with file validation (10MB, PDF/JPG/PNG)
    - Implement `POST /api/v1/vendors/:id/submit` — submit for review with completeness validation
    - Implement `PATCH /api/v1/vendors/:id/status` — vendor status transitions (Draft→Blacklisted lifecycle)
    - Implement vendor data isolation (vendor can only access own data)
    - _Requirements: 3.1–3.13, 22.10_

  - [x] 5.2 Implement Catalog service backend
    - Create `backend/internal/catalog/` package with handler, service, repository layers
    - Implement `POST /api/v1/vendors/:id/catalog/materials` — add material with validation
    - Implement `POST /api/v1/vendors/:id/catalog/materials/bulk` — bulk upload (max 500 rows, 5MB)
    - Implement `POST /api/v1/vendors/:id/catalog/services` — add service catalog entry
    - Implement `PATCH /api/v1/catalog/:itemId/approve` — procurement approval
    - Implement `PATCH /api/v1/catalog/:itemId/reject` — rejection with mandatory reason
    - Implement `GET /api/v1/catalog/search` — search by category, subcategory, brand, keyword
    - Implement UNSPSC code mapping during approval review
    - _Requirements: 4.1–4.9_

  - [x] 5.3 Implement Vendor Portal frontend
    - Create `frontend/src/app/vendor-portal/` route group
    - Create `frontend/src/features/vendors/` with registration wizard (multi-step form)
    - Implement email verification flow UI
    - Implement vendor profile form with all fields and validation
    - Implement contacts management (add/edit/remove, max 20)
    - Implement bank accounts management (add/edit/remove, max 5)
    - Implement document upload with file type/size validation
    - Implement catalog management (materials and services CRUD, bulk upload)
    - Implement submission flow with completeness check
    - _Requirements: 3.1–3.13, 4.1–4.9_

  - [x] 5.4 Implement Vendor management internal dashboard
    - Create vendor list with filtering, search, and status indicators
    - Implement vendor review workflow (approve/reject documents, bank accounts)
    - Implement vendor status management (qualification, restriction, suspension)
    - Implement catalog approval/rejection workflow
    - _Requirements: 3.6, 3.7, 3.9, 3.10, 3.11, 4.5, 4.6, 4.7_

- [ ] 6. Checkpoint - Core Modules Complete
  - Ensure all tests pass, ask the user if questions arise.

- [x] 7. Procurement Planning Module
  - [x] 7.1 Implement Procurement Plan service backend
    - Create `backend/internal/procurement-plan/` package with handler, service, repository layers
    - Implement `POST /api/v1/procurement-plans` — create plan with project/WBS/cost code validation
    - Implement `POST /api/v1/procurement-plans/:id/packages` — add packages with all required fields
    - Implement date ordering validation (RFQ date < PO date < delivery date)
    - Implement `POST /api/v1/procurement-plans/:id/approve` — approve and lock baseline
    - Implement read-only enforcement on baselined fields
    - Implement change approval workflow for baselined plan modifications
    - Implement `GET /api/v1/procurement-plans/:id/roadmap` — generate roadmap with long-lead items
    - Implement budget overrun warning when total packages exceed available budget
    - _Requirements: 5.1–5.7_

  - [ ]* 7.2 Write property test for Procurement Date Ordering
    - **Property 19: Procurement Date Ordering**
    - Verify planned RFQ date < planned PO date < planned delivery date
    - Verify any date triple violating this ordering is rejected
    - **Validates: Requirements 5.3**

  - [x] 7.3 Implement Procurement Planning frontend
    - Create `frontend/src/features/procurement-plan/` with plan list, create/edit forms
    - Implement package management UI with all required fields
    - Implement date picker with ordering validation
    - Implement roadmap visualization (timeline/Gantt-style)
    - Implement long-lead item highlighting
    - Implement budget allocation display with overrun warnings
    - _Requirements: 5.1–5.7_

- [x] 8. Purchase Request Module
  - [x] 8.1 Implement Purchase Request service backend
    - Create `backend/internal/purchase-requests/` package with handler, service, repository layers
    - Implement `POST /api/v1/purchase-requests` — create PR with project/WBS/cost code/package
    - Implement `POST /api/v1/purchase-requests/:id/items` — add line items (1–200 items)
    - Implement `POST /api/v1/purchase-requests/:id/submit` — submit with budget check integration
    - Implement budget shortfall blocking with error message
    - Implement procurement plan linkage check with warning indicator
    - Implement approval workflow routing based on value and risk level
    - Implement `GET /api/v1/purchase-requests/queue` — procurement queue for approved PRs
    - Implement PR status lifecycle (Draft, Submitted, Approved, Need Revision)
    - Implement rejection with mandatory remarks (10–1000 chars)
    - _Requirements: 6.1–6.9_

  - [x] 8.2 Implement Purchase Request frontend
    - Create `frontend/src/features/purchase-requests/` with PR list, create/edit forms
    - Implement line item management with validation (quantity, unit price ranges)
    - Implement file attachment upload (PDF, DOCX, XLSX, JPG, PNG; max 25MB, max 20 files)
    - Implement budget availability indicator and shortfall display
    - Implement procurement plan linkage warnings
    - Implement PR queue view for procurement staff
    - _Requirements: 6.1–6.9_

- [x] 9. RFQ and Tender Management Module
  - [x] 9.1 Implement RFQ service backend
    - Create `backend/internal/rfq/` package with handler, service, repository layers
    - Implement `POST /api/v1/rfqs` — create RFQ from approved PR or plan package
    - Implement procurement route enforcement based on value-and-risk matrix
    - Implement minimum vendor invitation validation per route (Simple≥2, Competitive≥3, Tender≥3)
    - Implement `POST /api/v1/rfqs/:id/vendors` — invite vendors with status check (exclude Suspended/Blacklisted)
    - Implement `POST /api/v1/rfqs/:id/publish` — publish RFQ with all mandatory field validation
    - Implement weight validation (technical + commercial = 100)
    - Implement `POST /api/v1/rfqs/:id/clarifications` — submit/answer clarifications with deadline check
    - Implement `POST /api/v1/rfqs/:id/addendums` — issue addendums to all invited vendors
    - Implement `GET /api/v1/rfqs/:id/items` — get RFQ items
    - Implement Direct Appointment justification requirement and exception flagging
    - Implement fewer-vendors override approval workflow
    - Implement route override with justification and Procurement Manager approval
    - _Requirements: 7.1–7.17, 25.1–25.10_

  - [ ]* 9.2 Write property test for Procurement Route Determination
    - **Property 11: Procurement Route Determination**
    - Verify same (value, risk) input always produces same route output
    - Verify deterministic selection according to configured matrix
    - **Validates: Requirements 7.3, 25.1**

  - [ ]* 9.3 Write property test for Minimum Vendor Enforcement Per Route
    - **Property 12: Minimum Vendor Enforcement Per Route**
    - Verify RFQ not publishable if fewer than minimum vendors invited
    - Verify Simple RFQ ≥2, Competitive ≥3, Formal Tender/Two-Envelope ≥3
    - **Validates: Requirements 7.4, 7.5, 7.6, 25.2, 25.3**

  - [ ]* 9.4 Write property test for Evaluation Weight Constraint
    - **Property 4: Evaluation Weight Constraint**
    - Verify technical and commercial weights each between 0–100 and sum to exactly 100
    - Verify any weight pair not satisfying constraint is rejected
    - **Validates: Requirements 7.8, 9.3**

- [x] 10. Bid Submission and Sealed Bidding Module
  - [x] 10.1 Implement Bid service backend
    - Create `backend/internal/bids/` package with handler, service, repository layers
    - Implement `POST /api/v1/rfqs/:rfqId/bids` — submit bid with mandatory field validation
    - Implement `PUT /api/v1/rfqs/:rfqId/bids/:bidId` — update draft bid
    - Implement `POST /api/v1/rfqs/:rfqId/bids/:bidId/withdraw` — withdraw with revision tracking
    - Implement deadline enforcement (lock all bids at submission deadline)
    - Implement sealed bidding: encrypt bid prices (AES-256-GCM) at rest, prevent access before bid opening time
    - Implement bid revision tracking with timestamps, submitter identity, revision sequence
    - Implement `POST /api/v1/rfqs/:rfqId/bids/:bidId/clarification` — post-bid clarification (separate record)
    - Implement submission confirmation with unique reference number
    - Implement `GET /api/v1/rfqs/:rfqId/bids` — list bids (respects sealed bidding rules)
    - _Requirements: 8.1–8.10_

  - [ ]* 10.2 Write property test for Sealed Bidding Price Concealment
    - **Property 13: Sealed Bidding Price Concealment**
    - Verify no user can access bid prices before bid opening time
    - Verify all authorized users can access prices after bid opening time
    - **Validates: Requirements 8.5, 25.4**

  - [ ]* 10.3 Write property test for Bid Deadline Enforcement
    - **Property 14: Bid Deadline Enforcement**
    - Verify all bid operations permitted before deadline D
    - Verify all bid operations rejected after deadline D
    - **Validates: Requirements 8.4, 8.9**

  - [x] 10.4 Implement Bid submission frontend (Vendor Portal)
    - Create bid submission form in vendor portal with all required fields
    - Implement draft save functionality (unlimited saves before deadline)
    - Implement bid withdrawal and resubmission flow
    - Implement deadline countdown display
    - Implement submission confirmation with reference number display
    - _Requirements: 8.1–8.10_

  - [x] 10.5 Implement RFQ and Bid management frontend (Internal Dashboard)
    - Create `frontend/src/features/rfq/` with RFQ list, create/edit forms
    - Implement vendor invitation management with performance score display
    - Implement clarification Q&A management (private/shared visibility)
    - Implement addendum creation and distribution
    - Implement bid opening workflow (sealed bidding reveal)
    - Implement bid list view with sealed/revealed states
    - _Requirements: 7.1–7.17, 8.1–8.10_

- [ ] 11. Checkpoint - Procurement Core Complete
  - Ensure all tests pass, ask the user if questions arise.

- [x] 12. Evaluation and Normalization Module
  - [x] 12.1 Implement Evaluation service backend
    - Create `backend/internal/evaluation/` package with handler, service, repository layers
    - Implement `POST /api/v1/rfqs/:rfqId/evaluations/technical` — submit technical scores (12 parameters, 0–100 scale)
    - Implement `POST /api/v1/rfqs/:rfqId/evaluations/commercial` — submit commercial scores (12 parameters, 0–100 scale)
    - Implement incomplete parameter validation (reject if any parameter unscored)
    - Implement two-envelope enforcement (technical complete before commercial reveal)
    - Implement weighted score calculation: final = (avg(technical) × Wt + avg(commercial) × Wc) / 100
    - Implement `GET /api/v1/rfqs/:rfqId/evaluations/ranking` — vendor ranking (highest to lowest)
    - Implement `GET /api/v1/rfqs/:rfqId/evaluations/comparative` — comparative statement generation
    - _Requirements: 9.1–9.9, 25.5_

  - [ ]* 12.2 Write property test for Weighted Score Calculation
    - **Property 5: Weighted Score Calculation**
    - Verify final score = (avg(T₁..Tₙ) × Wt + avg(C₁..Cₘ) × Wc) / 100
    - Verify ranking sorted from highest to lowest final weighted score
    - **Validates: Requirements 9.7**

  - [x] 12.3 Implement Normalization service backend
    - Create `backend/internal/normalization/` package with handler, service, repository layers
    - Implement `GET /api/v1/rfqs/:rfqId/normalization/checklist` — scope comparison checklist
    - Implement `POST /api/v1/rfqs/:rfqId/normalization/adjustments` — add adjustment with mandatory justification (≥10 chars)
    - Implement `GET /api/v1/rfqs/:rfqId/normalization/summary` — normalized prices per vendor
    - Implement normalized price calculation: original + sum(adjustments), rounded to 2 decimal places
    - Ensure original submitted price is never modified
    - _Requirements: 10.1–10.6_

  - [ ]* 12.4 Write property test for Normalization Price Integrity
    - **Property 6: Normalization Price Integrity**
    - Verify normalized price = P + sum(A₁..Aₙ) rounded to 2 decimal places
    - Verify original submitted price P remains unchanged
    - **Validates: Requirements 10.3, 10.4**

  - [x] 12.5 Implement Evaluation and Normalization frontend
    - Create `frontend/src/features/evaluation/` with scoring forms and comparative views
    - Implement technical evaluation form with all 12 parameters (0–100 slider/input)
    - Implement commercial evaluation form with all 12 parameters
    - Implement two-envelope workflow UI (technical first, then commercial reveal)
    - Implement normalization adjustment form with scope checklist
    - Implement comparative statement view with original and normalized prices
    - Implement vendor ranking display
    - _Requirements: 9.1–9.9, 10.1–10.6_

- [x] 13. Approval Workflow Engine Module
  - [x] 13.1 Implement Approval Engine service backend
    - Create `backend/internal/approval/` package with handler, service, repository layers
    - Implement `GET /api/v1/approval-matrix` — get DoA matrix configuration
    - Implement `PUT /api/v1/approval-matrix` — configure DoA matrix (value bands, risk, route, steps 1–10)
    - Implement `POST /api/v1/approvals/submit` — submit for approval with matrix matching
    - Implement `POST /api/v1/approvals/:id/approve` — approve current step
    - Implement `POST /api/v1/approvals/:id/reject` — reject with mandatory reason
    - Implement `POST /api/v1/approvals/:id/revise` — request revision (restarts from step 1)
    - Implement `GET /api/v1/approvals/pending` — list pending approvals for current user
    - Implement SLA tracking with configurable timeout (1–168 hours, default 48)
    - Implement escalation on SLA breach (status → Escalated, notify next-level)
    - Implement delegate approval (pre-configured delegate acts on behalf)
    - Implement Direct Appointment special routing (PM → Legal → Director)
    - Implement Emergency Purchase routing (PM → Director + post-review task)
    - Implement Segregation of Duties check before approval actions
    - Apply to: PR, RFQ, Award, PO, Contract, VO, Invoice objects
    - _Requirements: 11.1–11.10, 26.1–26.7_

  - [ ]* 13.2 Write property test for Approval SLA Escalation
    - **Property 21: Approval SLA Escalation**
    - Verify status changes to Escalated after H hours with no decision
    - Verify next-level approver is notified on escalation
    - **Validates: Requirements 11.5**

  - [ ]* 13.3 Write property test for Segregation of Duties Enforcement
    - **Property 17: Segregation of Duties Enforcement**
    - Verify user blocked from conflicting action on same transaction
    - Verify conflicting pairs: (create PR, approve PR), (evaluate bids, approve award), (issue PO, verify invoice), (register vendor, approve qualification)
    - **Validates: Requirements 26.1, 26.2, 26.3, 26.4, 26.5**

  - [x] 13.4 Implement Approval workflow frontend
    - Create `frontend/src/features/approval/` with pending approvals list
    - Implement approval action buttons (approve, reject, request revision)
    - Implement DoA matrix configuration UI
    - Implement approval history timeline view
    - Implement delegate management UI
    - _Requirements: 11.1–11.10_

- [x] 14. Purchase Order Management Module
  - [x] 14.1 Implement PO service backend
    - Create `backend/internal/orders/` package with handler, service, repository layers
    - Implement `POST /api/v1/purchase-orders` — generate PO from award (auto-number, all commercial terms)
    - Implement budget committed cost addition on PO generation
    - Implement `PATCH /api/v1/purchase-orders/:id/issue` — issue PO with budget validation
    - Implement `POST /api/v1/purchase-orders/:id/acknowledge` — vendor acknowledgment
    - Implement `PATCH /api/v1/purchase-orders/:id/cancel` — cancel with committed cost release
    - Implement PO lifecycle tracking (Draft→Issued→Acknowledged→Delivered→Closed→Cancelled)
    - Implement 5-business-day acknowledgment reminder
    - _Requirements: 12.1–12.8_

  - [x] 14.2 Implement PO management frontend
    - Create `frontend/src/features/orders/` with PO list, detail view, and generation form
    - Implement PO generation from award with pre-filled data
    - Implement PO lifecycle status display and transitions
    - Implement vendor acknowledgment view in Vendor Portal
    - _Requirements: 12.1–12.8_

- [ ] 15. Contract Management and Variation Orders Module
  - [x] 15.1 Implement Contract service backend
    - Create `backend/internal/contracts/` package with handler, service, repository layers
    - Implement `POST /api/v1/contracts` — create contract with all commercial terms and milestones
    - Implement legal review routing before issuance
    - Implement `POST /api/v1/contracts/:id/variations` — create VO with approval workflow
    - Implement VO approval: add price change to current contract value, update revised end date
    - Implement VO rejection: retain record with status Rejected, leave contract value unchanged
    - Implement `GET /api/v1/contracts/:id/milestones` — list milestones with status
    - Implement milestone due date notification (14 days before)
    - Implement VO threshold fraud flag (>15% of original value)
    - Implement `GET /api/v1/contracts/:id/audit-trail` — contract history
    - _Requirements: 13.1–13.9_

  - [ ]* 15.2 Write property test for Variation Order Contract Value Update
    - **Property 22: Variation Order Contract Value Update**
    - Verify current value = original + sum(approved VO price changes)
    - Verify rejected VOs do NOT affect contract value
    - **Validates: Requirements 13.5, 13.6**

  - [x] 15.3 Implement Contract management frontend
    - Create `frontend/src/features/contracts/` with contract list, create/edit forms
    - Implement milestone tracking view
    - Implement VO creation and approval workflow UI
    - Implement contract audit trail timeline
    - _Requirements: 13.1–13.9_

- [ ] 16. Delivery, GRN, and Work Progress Module
  - [x] 16.1 Implement Delivery service backend
    - Create `backend/internal/delivery/` package with handler, service, repository layers
    - Implement `POST /api/v1/grn` — create GRN with line items matching PO
    - Implement cumulative quantity validation (reject if would exceed PO ordered quantity)
    - Implement rejection note requirement when rejected quantity > 0
    - Implement `POST /api/v1/progress-claims` — submit progress claim
    - Implement cumulative progress validation (reject if would exceed 100%)
    - Implement `POST /api/v1/progress-claims/:id/verify` — QS verification
    - Implement `POST /api/v1/progress-claims/:id/approve` — PM approval
    - Implement multiple partial deliveries and partial progress claims support
    - _Requirements: 14.1–14.7_

  - [ ]* 16.2 Write property test for GRN Quantity Constraint
    - **Property 9: GRN Quantity Constraint**
    - Verify sum of all GRN accepted quantities never exceeds PO ordered quantity
    - Verify GRN submission rejected when cumulative would exceed Q
    - **Validates: Requirements 14.3, 14.7**

  - [ ]* 16.3 Write property test for Progress Claim Cumulative Constraint
    - **Property 10: Progress Claim Cumulative Constraint**
    - Verify cumulative progress never exceeds 100.00%
    - Verify progress claim rejected when cumulative would exceed 100%
    - **Validates: Requirements 14.6, 14.7**

  - [x] 16.4 Implement Delivery and GRN frontend
    - Create `frontend/src/features/delivery/` with GRN creation form and progress claim forms
    - Implement GRN line item entry with quantity validation against PO
    - Implement quality status selection and rejection note form
    - Implement progress claim form with cumulative calculation display
    - Implement QS verification and PM approval workflow UI
    - _Requirements: 14.1–14.7_

- [ ] 17. Invoice and Three-Way Matching Module
  - [x] 17.1 Implement Invoice and Three-Way Matching service backend
    - Create `backend/internal/invoices/` package with handler, service, repository layers
    - Create `backend/internal/matching/` package with three-way matching domain service
    - Implement `POST /api/v1/invoices` — vendor invoice submission with duplicate check
    - Implement `POST /api/v1/invoices/:id/match` — trigger three-way match
    - Implement material matching: invoiced qty ≤ GRN accepted qty, invoiced price ≤ PO price (configurable tolerance)
    - Implement service matching: invoiced value ≤ cumulative approved progress - previously invoiced
    - Implement partial delivery invoice matching (per GRN line items referenced)
    - Implement discrepancy reporting (field name, expected value, invoiced value)
    - Implement `POST /api/v1/invoices/:id/verify` — finance verification
    - Implement `PATCH /api/v1/invoices/:id/payment-status` — payment status updates
    - Implement invoice status lifecycle (Submitted→Pending Verification→Verified→Approved→Paid/Rejected/On Hold)
    - _Requirements: 15.1–15.9_

  - [ ]* 17.2 Write property test for Three-Way Matching (Materials)
    - **Property 7: Three-Way Matching for Materials**
    - Verify match passes iff invoiced qty ≤ GRN accepted qty AND invoiced price ≤ PO price
    - Verify any violation results in discrepancy status
    - **Validates: Requirements 15.2, 15.9**

  - [ ]* 17.3 Write property test for Three-Way Matching (Services)
    - **Property 8: Three-Way Matching for Services**
    - Verify match passes iff invoiced value ≤ cumulative approved progress - previously paid
    - **Validates: Requirements 15.3**

  - [ ]* 17.4 Write property test for Duplicate Invoice Rejection
    - **Property 20: Duplicate Invoice Rejection**
    - Verify invoice with existing number for same (vendor, PO/contract) is rejected
    - **Validates: Requirements 15.8**

  - [x] 17.5 Implement Invoice and Payment frontend
    - Create `frontend/src/features/invoices/` with invoice list, submission form, verification workflow
    - Implement invoice submission form in Vendor Portal (with file uploads, max 10 files, 20MB each)
    - Implement three-way match result display with discrepancy details
    - Implement finance verification workflow UI
    - Implement payment status tracking and notification display
    - _Requirements: 15.1–15.9_

- [ ] 18. Checkpoint - Transactional Modules Complete
  - Ensure all tests pass, ask the user if questions arise.

- [ ] 19. Vendor Performance Review Module
  - [x] 19.1 Implement Performance service backend
    - Create `backend/internal/performance/` package with handler, service, repository layers
    - Implement `POST /api/v1/performance-reviews` — submit review with 6 dimensions (1–5 scale)
    - Implement auto-trigger on PO goods received or contract work completed
    - Implement 14-day reminder and 21-day escalation for overdue reviews
    - Implement weighted average calculation per engagement (configurable weights, default equal 16.67%)
    - Implement cumulative score calculation (arithmetic mean of all engagement scores)
    - Implement auto-restriction when cumulative score falls below threshold (default 2.5)
    - Implement `GET /api/v1/vendors/:id/performance` — vendor performance summary
    - Implement `GET /api/v1/vendors/:id/performance/history` — engagement history
    - _Requirements: 16.1–16.8_

  - [ ]* 19.2 Write property test for Vendor Performance Score Calculation
    - **Property 16: Vendor Performance Score Calculation**
    - Verify overall engagement score = weighted average of 6 dimensions
    - Verify cumulative score = arithmetic mean of all engagement overall scores
    - **Validates: Requirements 16.4, 16.5**

  - [x] 19.3 Implement Performance review frontend
    - Create `frontend/src/features/vendor-performance/` with review form and history views
    - Implement performance scoring form with 6 dimensions (1–5 rating)
    - Implement vendor performance dashboard with cumulative score and history
    - Implement performance score display in RFQ vendor selection
    - Implement restricted vendor indicator and override approval flow
    - _Requirements: 16.1–16.8_

- [ ] 20. Fraud Detection and Exception Reports Module
  - [x] 20.1 Implement Fraud Detection Engine backend
    - Create `backend/internal/fraud/` package with detection service and background workers
    - Implement fraud red flag detection rules:
      - Vendor winning ≥3 awards on same project within 12 months
      - Single vendor >30% of total procurement value on project
      - Bid prices from ≥3 vendors varying <2% from each other
      - Same bank account among different vendors
      - Same phone/email among different vendors
      - Vendor registered within 7 days before bid deadline
      - Winning price within 5% below approval threshold
      - Combined PR/PO value exceeding threshold within 30 days (split order detection)
      - Vendor receiving ≥3 direct appointments within 12 months
      - Scope revision after bid deadline without retender
    - Implement vendor risk score calculation (0–100, weighted parameters)
    - Implement risk level classification (Low 75–100, Medium 50–74, High 25–49, Restricted 0–24)
    - Implement `GET /api/v1/fraud/flags` — list active fraud flags
    - Implement `GET /api/v1/vendors/:id/risk-score` — vendor risk score
    - Implement background job `DetectFraudPatterns()` with asynq
    - _Requirements: 18.1–18.6, 25.8_

  - [ ]* 20.2 Write property test for Vendor Risk Level Classification
    - **Property 18: Vendor Risk Level Classification**
    - Verify classification is total (every score 0–100 maps to exactly one level)
    - Verify classification is monotonic (higher scores never map to higher risk)
    - **Validates: Requirements 18.5**

  - [x] 20.3 Implement Exception Reports backend
    - Implement exception report generation for all defined exception types
    - Implement `GET /api/v1/reports/exceptions` — list exceptions with type, entity, severity, evidence
    - _Requirements: 18.2, 18.6_

  - [x] 20.4 Implement Fraud and Exception Reports frontend
    - Create fraud flags dashboard with severity indicators
    - Implement vendor risk score display
    - Implement exception report list with filtering and drill-down
    - _Requirements: 18.1–18.6_

- [ ] 21. Cross-Cutting Services Module (Audit, Notifications, Files)
  - [x] 21.1 Implement Audit Logger service backend
    - Create `backend/internal/audit/` package with logger service and middleware
    - Implement audit log recording: actor, action, object type/ID, before/after state, IP, user agent, timestamp (UTC ms)
    - Implement immutability enforcement (reject modify/delete attempts, log unauthorized attempts)
    - Implement `GET /api/v1/audit-logs` — search with filters (actor, action, object, date range), paginated (100/page)
    - Implement `POST /api/v1/audit-logs/export` — export to Excel/PDF (max 50,000 records, 60s timeout)
    - Implement audit log partitioning by month for performance
    - Implement 7-year retention policy
    - _Requirements: 19.1–19.9_

  - [ ]* 21.2 Write property test for Audit Log Immutability
    - **Property 24: Audit Log Immutability**
    - Verify no non-system actor can modify or delete audit log entries
    - Verify unauthorized attempts are recorded as separate audit events
    - **Validates: Requirements 19.6, 22.11**

  - [x] 21.3 Implement Notification service backend
    - Create `backend/internal/notifications/` package with service and background workers
    - Implement `Send(userID, eventType, payload)` internal service method
    - Implement in-app notification persistence (reverse chronological, max 500 per user)
    - Implement email notification with retry (3 attempts, exponential backoff)
    - Implement `GET /api/v1/notifications` — list notifications with unread count
    - Implement `PATCH /api/v1/notifications/:id/read` — mark as read
    - Implement `GET /api/v1/notifications/preferences` — get user preferences
    - Implement `PUT /api/v1/notifications/preferences` — update preferences per event type
    - Implement fallback: always persist in-app even if all channels disabled
    - Implement notification triggers for: approvals, RFQ invitations, bid deadlines, document expiry, payment status
    - _Requirements: 20.1–20.10_

  - [x] 21.4 Implement File Manager service backend
    - Create `backend/internal/files/` package with handler, service, repository layers
    - Implement `POST /api/v1/files/upload` — upload with size/type validation and virus scanning
    - Implement virus scan integration (quarantine infected files, hold pending_scan if scanner unavailable)
    - Implement `GET /api/v1/files/:id/download` — generate signed URL (configurable expiry, default 15min)
    - Implement `GET /api/v1/files/:id/versions` — list all versions
    - Implement `GET /api/v1/files/:id/versions/:version` — get specific version
    - Implement document versioning (sequential integer version numbers)
    - Store metadata: original name, stored name, path, MIME type, size, checksum, uploader, timestamp, scan status
    - _Requirements: 21.1–21.9_

  - [x] 21.5 Implement Notification center and Audit log viewer frontend
    - Create `frontend/src/features/notifications/` with notification list, preferences management
    - Implement notification bell with unread count badge
    - Implement notification preferences per event type (in-app/email toggles)
    - Create `frontend/src/features/audit/` with audit log search and export
    - Implement audit log table with filtering (actor, action, object, date range)
    - _Requirements: 19.7, 19.8, 20.6, 20.7, 20.9_

- [ ] 22. Reporting and Dashboards Module
  - [x] 22.1 Implement Report Engine backend
    - Create `backend/internal/reports/` package with handler, service, repository layers
    - Implement `GET /api/v1/reports/operational` — operational dashboard (PR pending, RFQ active/overdue, vendor response rate, PO pending, invoice pending, document expiry)
    - Implement `GET /api/v1/reports/project-control/:projectId` — project control dashboard (budget, committed, actual, forecast, variance, overrun risk, schedule variance, contract balance, VO value, retention, invoice aging brackets)
    - Implement `GET /api/v1/reports/executive` — executive dashboard (procurement value by project/category, cost savings, direct appointment ratio, single bidder ratio, vendor concentration, top 10 vendors, cycle time, fraud flags)
    - Implement budget variance calculation (Approved Budget - Committed Cost)
    - Implement cost overrun risk calculation (Forecast Final Cost - Approved Budget)
    - Implement filtering by project, category, vendor, date range (max 24 months), status
    - Implement `POST /api/v1/reports/export` — export to Excel/PDF (max 10,000 rows, 30s timeout)
    - Implement Redis caching for dashboard aggregates (max 5-minute staleness)
    - Implement "data unavailable" indicator for missing source data
    - _Requirements: 17.1–17.10, 27.1, 27.2_

  - [x] 22.2 Implement Dashboards frontend
    - Create `frontend/src/features/reports/` with operational, project control, and executive dashboards
    - Implement operational dashboard with KPI cards and status indicators
    - Implement project control dashboard with budget charts and invoice aging
    - Implement executive dashboard with procurement analytics and charts (Recharts)
    - Implement filter panel (project, category, vendor, date range, status)
    - Implement export buttons (Excel/PDF) with loading states
    - _Requirements: 17.1–17.10_

- [ ] 23. Security Hardening and Performance
  - [x] 23.1 Implement security middleware and hardening
    - Implement CSRF protection middleware for session-based interactions
    - Implement secure HTTP headers (CSP, X-Frame-Options, X-Content-Type-Options)
    - Implement rate limiting middleware (token bucket per IP/user via Redis)
    - Implement server-side input validation with go-playground/validator
    - Implement input sanitization to prevent SQL injection and XSS
    - Implement sensitive data encryption at rest (bank accounts, NPWP, API keys, tokens)
    - Implement vendor data isolation middleware
    - Implement security violation audit logging (unauthorized access, auth failures, CSRF mismatch)
    - _Requirements: 22.1–22.13_

  - [x] 23.2 Implement background workers with asynq
    - Create `backend/cmd/worker/main.go` worker entry point
    - Implement notification delivery worker (email sending with retry)
    - Implement fraud detection scheduled job
    - Implement report export background job
    - Implement document expiry check scheduled job
    - Implement approval SLA check scheduled job (escalation trigger)
    - Implement performance review reminder scheduled job
    - _Requirements: 11.5, 16.2, 18.1, 20.3, 20.4, 20.8_

  - [x] 23.3 Implement API pagination, filtering, and versioning
    - Implement server-side pagination (default 25, max 100 per page) on all list endpoints
    - Implement filtering and sorting on all list endpoints
    - Implement URL path versioning (/api/v1) consistently across all routes
    - Implement API key/bearer token authentication for all endpoints
    - Implement export size limits (50,000 rows Excel, 200 pages PDF)
    - _Requirements: 27.3–27.8_

- [ ] 24. Checkpoint - All Modules Complete
  - Ensure all tests pass, ask the user if questions arise.

- [ ] 25. Integration Wiring and End-to-End Flows
  - [x] 25.1 Wire all backend services together with dependency injection
    - Create service container/registry in `cmd/server/main.go` wiring all services
    - Register all route handlers with chi router grouped by API version
    - Wire middleware stack: recovery → logging → CORS → rate limit → auth → RBAC
    - Wire audit logger hooks into all service-layer state changes
    - Wire notification triggers into approval, RFQ, bid, payment, and document expiry events
    - Wire budget validator into PR, RFQ, and PO services
    - Wire fraud detection triggers into award, PO, and invoice events
    - Wire segregation of duties checks into approval service
    - _Requirements: 19.1, 20.1–20.5, 24.1–24.8, 26.1–26.7_

  - [x] 25.2 Wire frontend routing and navigation
    - Configure React Router v6 with internal dashboard and vendor portal route groups
    - Implement navigation sidebar with role-based menu visibility
    - Implement breadcrumb navigation
    - Wire TanStack Query providers with auth token refresh
    - Implement global error boundary and loading states
    - Implement route-level code splitting for performance
    - _Requirements: 22.1, 23.1, 28.1_

  - [ ]* 25.3 Write integration tests for critical end-to-end flows
    - Test PR → Budget Check → Approval → RFQ → Bid → Evaluation → Award → PO → GRN → Invoice → Payment flow
    - Test vendor registration → qualification → RFQ invitation → bid submission flow
    - Test sealed bidding: verify price concealment before opening, reveal after opening
    - Test budget enforcement across PR, RFQ, and PO stages
    - Test three-way matching for materials and services
    - Test segregation of duties enforcement across transaction lifecycle
    - _Requirements: 6.4, 8.5, 12.2, 15.2, 15.3, 24.1–24.8, 26.1–26.5_

- [ ] 26. Final Checkpoint - System Integration Complete
  - Ensure all tests pass, ask the user if questions arise.

## Notes

- Tasks marked with `*` are optional and can be skipped for faster MVP
- Each task references specific requirements for traceability
- Checkpoints ensure incremental validation at logical boundaries
- Property tests validate universal correctness properties from the design document
- Unit tests validate specific examples and edge cases
- Backend uses Golang with chi router, sqlc, PostgreSQL (port 5433), Redis, and S3-compatible storage
- Frontend uses React + Vite + TypeScript (strict), Tailwind CSS, TanStack Query, React Hook Form + Zod
- All services follow Clean Architecture: handler → service → repository
- Sealed bidding uses AES-256-GCM encryption for bid prices at rest
- Budget validation uses row-level locking (SELECT FOR UPDATE) for concurrent safety
- Background workers use asynq for notifications, fraud detection, and scheduled jobs
- Segregation of duties is enforced at the service layer before approval actions
- All requirements (1–28) are covered across the task list

## Task Dependency Graph

```json
{
  "waves": [
    { "id": 0, "tasks": ["1.1", "1.2"] },
    { "id": 1, "tasks": ["1.3", "1.5"] },
    { "id": 2, "tasks": ["1.4"] },
    { "id": 3, "tasks": ["2.1", "4.1", "21.4"] },
    { "id": 4, "tasks": ["2.2", "2.3", "4.2", "21.1"] },
    { "id": 5, "tasks": ["2.4", "2.5", "4.3", "21.2", "21.3"] },
    { "id": 6, "tasks": ["4.4", "4.5", "4.6", "4.7", "5.1"] },
    { "id": 7, "tasks": ["5.2", "5.3", "5.4", "7.1"] },
    { "id": 8, "tasks": ["7.2", "7.3", "8.1"] },
    { "id": 9, "tasks": ["8.2", "9.1", "13.1"] },
    { "id": 10, "tasks": ["9.2", "9.3", "9.4", "10.1", "13.2", "13.3", "13.4"] },
    { "id": 11, "tasks": ["10.2", "10.3", "10.4", "10.5", "12.1"] },
    { "id": 12, "tasks": ["12.2", "12.3", "14.1"] },
    { "id": 13, "tasks": ["12.4", "12.5", "14.2", "15.1"] },
    { "id": 14, "tasks": ["15.2", "15.3", "16.1"] },
    { "id": 15, "tasks": ["16.2", "16.3", "16.4", "17.1"] },
    { "id": 16, "tasks": ["17.2", "17.3", "17.4", "17.5", "19.1"] },
    { "id": 17, "tasks": ["19.2", "19.3", "20.1"] },
    { "id": 18, "tasks": ["20.2", "20.3", "20.4", "22.1"] },
    { "id": 19, "tasks": ["21.5", "22.2", "23.1", "23.2", "23.3"] },
    { "id": 20, "tasks": ["25.1", "25.2"] },
    { "id": 21, "tasks": ["25.3"] }
  ]
}
```
