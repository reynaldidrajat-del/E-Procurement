# Design Document: E-Procurement System

## Overview

The E-Procurement System is a Project Procurement Control System designed for property developers and construction companies. It manages the full procurement lifecycle — from planning and vendor registration through RFQ/tender, evaluation, PO/contract, delivery, invoicing, payment, and vendor performance review.

The system consists of two web applications (Internal Dashboard and Vendor Portal) backed by a shared Golang REST API, PostgreSQL database, Redis cache/queue, and S3-compatible file storage. The architecture follows Clean Architecture principles with strict separation between HTTP handlers, business logic services, and data repositories.

### Key Design Decisions

1. **Monorepo with separate frontend/backend** — Single repository with `frontend/` (React+Vite) and `backend/` (Golang) directories for simplified CI/CD and shared type contracts.
2. **Feature-oriented package structure** — Both frontend and backend organize code by business domain (vendors, rfq, evaluation, etc.) rather than technical layer.
3. **Server-side domain logic** — All critical business rules (budget validation, three-way matching, sealed bidding, approval workflows, fraud detection) execute server-side only.
4. **Event-driven audit logging** — Cross-cutting audit trail via middleware and service-layer hooks, not UI-driven.
5. **Configurable workflow engine** — Approval workflows driven by a Delegation of Authority matrix stored in the database, not hardcoded.
6. **Sealed bidding as first-class concern** — Bid price data encrypted at rest and access-controlled until bid opening time.

## Architecture

### High-Level System Architecture

```mermaid
graph TB
    subgraph "Client Layer"
        ID[Internal Dashboard<br/>React + Vite + TS]
        VP[Vendor Portal<br/>React + Vite + TS]
    end

    subgraph "API Gateway Layer"
        NG[Nginx / Reverse Proxy<br/>TLS Termination, Rate Limiting]
    end

    subgraph "Application Layer - Golang"
        API[REST API Server<br/>chi router]
        MW[Middleware Stack<br/>Auth, CORS, Logging, RateLimit]
        subgraph "Domain Services"
            AUTH[Auth Service]
            USR[User Service]
            PRJ[Project Service]
            VND[Vendor Service]
            CAT[Catalog Service]
            PP[Procurement Plan Service]
            PR[PR Service]
            RFQ[RFQ Service]
            BID[Bid Service]
            EVAL[Evaluation Service]
            NORM[Normalization Service]
            APR[Approval Service]
            PO[PO Service]
            CTR[Contract Service]
            DLV[Delivery Service]
            INV[Invoice Service]
            PERF[Performance Service]
            RPT[Report Service]
            FRD[Fraud Service]
        end
        WKR[Background Workers<br/>asynq]
    end

    subgraph "Data Layer"
        PG[(PostgreSQL<br/>Port 5433)]
        RD[(Redis<br/>Cache + Queue)]
        S3[(S3-Compatible<br/>Object Storage)]
    end

    ID --> NG
    VP --> NG
    NG --> API
    API --> MW
    MW --> AUTH & USR & PRJ & VND & CAT & PP & PR & RFQ & BID & EVAL & NORM & APR & PO & CTR & DLV & INV & PERF & RPT & FRD
    AUTH & USR & PRJ & VND & CAT & PP & PR & RFQ & BID & EVAL & NORM & APR & PO & CTR & DLV & INV & PERF & RPT & FRD --> PG
    AUTH --> RD
    WKR --> RD
    WKR --> PG
    VND & BID & DLV & INV --> S3
```

### Backend Architecture (Clean Architecture)

```mermaid
graph LR
    subgraph "Transport Layer"
        H[HTTP Handlers<br/>Request/Response]
    end
    subgraph "Business Layer"
        S[Services<br/>Domain Logic]
        V[Validators<br/>Business Rules]
    end
    subgraph "Data Layer"
        R[Repositories<br/>Database Access]
        C[Cache<br/>Redis]
        FS[File Store<br/>S3]
    end

    H --> S
    S --> V
    S --> R
    S --> C
    S --> FS
```

### Backend Package Structure

```
backend/
├── cmd/
│   └── server/
│       └── main.go                 # Application entry point
├── internal/
│   ├── auth/                       # Authentication & JWT
│   │   ├── handler.go
│   │   ├── service.go
│   │   ├── repository.go
│   │   └── middleware.go
│   ├── users/                      # User & role management
│   ├── projects/                   # Project, WBS, cost code, budget
│   ├── vendors/                    # Vendor registration & lifecycle
│   ├── catalog/                    # Vendor material/service catalog
│   ├── procurement-plan/           # Procurement planning
│   ├── purchase-requests/          # PR/MR management
│   ├── rfq/                        # RFQ & tender management
│   ├── bids/                       # Bid submission & sealed bidding
│   ├── evaluation/                 # Technical & commercial evaluation
│   ├── normalization/              # Quotation normalization
│   ├── approval/                   # Approval workflow engine
│   ├── orders/                     # PO management
│   ├── contracts/                  # Contract & variation orders
│   ├── delivery/                   # GRN & work progress
│   ├── invoices/                   # Invoice & payment
│   ├── performance/                # Vendor performance review
│   ├── reports/                    # Dashboards & analytics
│   ├── fraud/                      # Fraud detection engine
│   ├── audit/                      # Audit logging
│   ├── notifications/              # Notification service
│   ├── files/                      # File management & virus scan
│   ├── budget/                     # Budget validation service
│   └── matching/                   # Three-way matching service
├── pkg/
│   ├── middleware/                  # Shared middleware
│   ├── pagination/                 # Pagination helpers
│   ├── response/                   # Standard API responses
│   ├── validator/                  # Shared validation utilities
│   └── config/                     # Configuration loading
├── migrations/                     # SQL migration files
├── sqlc/                           # sqlc generated code
│   ├── queries/                    # SQL query files
│   └── generated/                  # Generated Go code
└── go.mod
```

### Frontend Architecture

```
frontend/
├── src/
│   ├── app/                        # Route definitions
│   │   ├── dashboard/              # Internal dashboard routes
│   │   └── vendor-portal/          # Vendor portal routes
│   ├── components/
│   │   ├── ui/                     # Generic reusable UI components
│   │   └── shared/                 # App-wide shared components
│   ├── features/
│   │   ├── auth/                   # Authentication
│   │   ├── users/                  # User management
│   │   ├── projects/               # Project/WBS/Budget
│   │   ├── vendors/                # Vendor management
│   │   ├── catalog/                # Vendor catalog
│   │   ├── procurement-plan/       # Procurement planning
│   │   ├── purchase-requests/      # PR/MR
│   │   ├── rfq/                    # RFQ/Tender
│   │   ├── evaluation/             # Evaluation
│   │   ├── approval/               # Approval workflows
│   │   ├── orders/                 # PO management
│   │   ├── contracts/              # Contracts/VO
│   │   ├── delivery/               # GRN/Progress
│   │   ├── invoices/               # Invoice/Payment
│   │   ├── vendor-performance/     # Performance review
│   │   ├── reports/                # Dashboards
│   │   ├── audit/                  # Audit log viewer
│   │   └── notifications/          # Notification center
│   ├── lib/
│   │   ├── api/                    # API client (axios/fetch wrapper)
│   │   ├── auth/                   # Auth helpers, token management
│   │   └── utils/                  # Cross-feature utilities
│   ├── hooks/                      # Shared custom hooks
│   ├── providers/                  # React context providers
│   ├── types/                      # Global shared types
│   └── styles/                     # Global styles
├── index.html
├── vite.config.ts
├── tailwind.config.ts
└── tsconfig.json
```

### Security Architecture

```mermaid
graph TB
    subgraph "Authentication Flow"
        LOGIN[Login Request] --> VALIDATE[Validate Credentials]
        VALIDATE --> MFA{MFA Enabled?}
        MFA -->|Yes| TOTP[Verify TOTP/OTP]
        MFA -->|No| TOKEN[Issue JWT + Refresh Token]
        TOTP --> TOKEN
        TOKEN --> SESSION[Store Session in Redis]
    end

    subgraph "Authorization Flow"
        REQ[API Request] --> JWT_CHECK[Verify JWT]
        JWT_CHECK --> RBAC[Check Role Permissions]
        RBAC --> SOD[Check Segregation of Duties]
        SOD --> RESOURCE[Resource Access Check]
        RESOURCE --> VENDOR_ISO[Vendor Data Isolation]
    end

    subgraph "Data Protection"
        ENCRYPT[Encrypt at Rest<br/>Bank accounts, NPWP, API keys]
        HASH[Argon2id Password Hashing]
        SIGNED[Signed URLs for S3 files]
        SEALED[Encrypted Sealed Bids]
    end
```

### Deployment Architecture (MVP)

```mermaid
graph TB
    subgraph "Production"
        LB[Load Balancer / Nginx]
        APP1[Golang API Instance]
        APP2[Golang API Instance]
        WORKER[Background Worker]
        PG_PRIMARY[(PostgreSQL Primary)]
        PG_REPLICA[(PostgreSQL Replica)]
        REDIS_CLUSTER[(Redis)]
        MINIO[(MinIO / S3)]
        CDN[CDN - Static Assets]
    end

    LB --> APP1 & APP2
    APP1 & APP2 --> PG_PRIMARY
    APP1 & APP2 --> REDIS_CLUSTER
    APP1 & APP2 --> MINIO
    WORKER --> PG_PRIMARY
    WORKER --> REDIS_CLUSTER
    PG_PRIMARY --> PG_REPLICA
    CDN --> LB
```

## Components and Interfaces

### Core Domain Services

#### 1. Auth Service
- **Responsibility:** Authentication, session management, MFA, account lockout
- **Interface:**
  - `POST /api/v1/auth/login` — Authenticate user
  - `POST /api/v1/auth/logout` — Invalidate session
  - `POST /api/v1/auth/refresh` — Refresh JWT token
  - `POST /api/v1/auth/mfa/verify` — Verify MFA code
  - `GET /api/v1/auth/sessions` — List active sessions

#### 2. User Service
- **Responsibility:** User CRUD, role assignment, permission management
- **Interface:**
  - `GET /api/v1/users` — List users (paginated, filterable)
  - `POST /api/v1/users` — Create user
  - `PUT /api/v1/users/:id` — Update user
  - `PATCH /api/v1/users/:id/status` — Activate/deactivate
  - `GET /api/v1/roles` — List roles
  - `POST /api/v1/roles` — Create role with permissions
  - `PUT /api/v1/roles/:id/permissions` — Update role permissions

#### 3. Project Service
- **Responsibility:** Project, WBS, cost code, and budget management
- **Interface:**
  - `POST /api/v1/projects` — Create project
  - `GET /api/v1/projects/:id/wbs` — Get WBS tree
  - `POST /api/v1/projects/:id/wbs` — Create WBS node
  - `POST /api/v1/projects/:id/cost-codes` — Create cost code
  - `POST /api/v1/projects/:id/budgets/upload` — Upload budget
  - `POST /api/v1/projects/:id/budgets/lock` — Lock baseline
  - `GET /api/v1/projects/:id/budgets/summary` — Budget summary

#### 4. Vendor Service
- **Responsibility:** Vendor registration, lifecycle, qualification
- **Interface:**
  - `POST /api/v1/vendors/register` — Self-registration
  - `POST /api/v1/vendors/:id/verify-email` — Email verification
  - `PUT /api/v1/vendors/:id/profile` — Update profile
  - `POST /api/v1/vendors/:id/contacts` — Add contact
  - `POST /api/v1/vendors/:id/bank-accounts` — Add bank account
  - `POST /api/v1/vendors/:id/documents` — Upload document
  - `POST /api/v1/vendors/:id/submit` — Submit for review
  - `PATCH /api/v1/vendors/:id/status` — Change vendor status

#### 5. Catalog Service
- **Responsibility:** Material and service catalog management
- **Interface:**
  - `POST /api/v1/vendors/:id/catalog/materials` — Add material
  - `POST /api/v1/vendors/:id/catalog/materials/bulk` — Bulk upload
  - `POST /api/v1/vendors/:id/catalog/services` — Add service
  - `PATCH /api/v1/catalog/:itemId/approve` — Approve item
  - `PATCH /api/v1/catalog/:itemId/reject` — Reject item
  - `GET /api/v1/catalog/search` — Search catalog

#### 6. Budget Validator Service
- **Responsibility:** Budget availability checks at PR, RFQ, and PO stages
- **Interface (internal service, not HTTP):**
  - `CheckBudgetAvailability(projectID, wbsID, costCodeID, amount) → (available bool, shortfall decimal)`
  - `AddCommittedCost(budgetLineID, amount) → error`
  - `ReleaseCommittedCost(budgetLineID, amount) → error`
  - Uses row-level locking for concurrent budget checks on same budget line

#### 7. Procurement Plan Service
- **Responsibility:** Procurement planning, package management, baseline locking
- **Interface:**
  - `POST /api/v1/procurement-plans` — Create plan
  - `GET /api/v1/procurement-plans/:id/packages` — List packages
  - `POST /api/v1/procurement-plans/:id/packages` — Add package
  - `POST /api/v1/procurement-plans/:id/approve` — Approve & lock baseline
  - `GET /api/v1/procurement-plans/:id/roadmap` — Generate roadmap

#### 8. Purchase Request Service
- **Responsibility:** PR/MR creation, budget check, approval routing
- **Interface:**
  - `POST /api/v1/purchase-requests` — Create PR
  - `POST /api/v1/purchase-requests/:id/items` — Add line items
  - `POST /api/v1/purchase-requests/:id/submit` — Submit (triggers budget check)
  - `GET /api/v1/purchase-requests/queue` — Procurement queue

#### 9. RFQ Service
- **Responsibility:** RFQ creation, vendor invitation, clarification, addendum
- **Interface:**
  - `POST /api/v1/rfqs` — Create RFQ from PR or plan
  - `POST /api/v1/rfqs/:id/vendors` — Invite vendors
  - `POST /api/v1/rfqs/:id/publish` — Publish RFQ
  - `POST /api/v1/rfqs/:id/clarifications` — Submit clarification
  - `POST /api/v1/rfqs/:id/addendums` — Issue addendum
  - `GET /api/v1/rfqs/:id/items` — Get RFQ items

#### 10. Bid Service
- **Responsibility:** Bid submission, sealed bidding, bid locking
- **Interface:**
  - `POST /api/v1/rfqs/:rfqId/bids` — Submit bid
  - `PUT /api/v1/rfqs/:rfqId/bids/:bidId` — Update draft bid
  - `POST /api/v1/rfqs/:rfqId/bids/:bidId/withdraw` — Withdraw bid
  - `GET /api/v1/rfqs/:rfqId/bids` — List bids (respects sealed bidding)
  - `POST /api/v1/rfqs/:rfqId/bids/:bidId/clarification` — Post-bid clarification

#### 11. Evaluation Service
- **Responsibility:** Technical/commercial scoring, weighted calculation, ranking
- **Interface:**
  - `POST /api/v1/rfqs/:rfqId/evaluations/technical` — Submit technical scores
  - `POST /api/v1/rfqs/:rfqId/evaluations/commercial` — Submit commercial scores
  - `GET /api/v1/rfqs/:rfqId/evaluations/ranking` — Get vendor ranking
  - `GET /api/v1/rfqs/:rfqId/evaluations/comparative` — Comparative statement

#### 12. Normalization Service
- **Responsibility:** Quotation normalization, scope adjustment
- **Interface:**
  - `GET /api/v1/rfqs/:rfqId/normalization/checklist` — Scope checklist
  - `POST /api/v1/rfqs/:rfqId/normalization/adjustments` — Add adjustment
  - `GET /api/v1/rfqs/:rfqId/normalization/summary` — Normalized prices

#### 13. Approval Engine Service
- **Responsibility:** Configurable approval workflows, DoA matrix, escalation
- **Interface:**
  - `POST /api/v1/approvals/submit` — Submit for approval
  - `POST /api/v1/approvals/:id/approve` — Approve
  - `POST /api/v1/approvals/:id/reject` — Reject
  - `POST /api/v1/approvals/:id/revise` — Request revision
  - `GET /api/v1/approvals/pending` — My pending approvals
  - `GET /api/v1/approval-matrix` — Get DoA matrix
  - `PUT /api/v1/approval-matrix` — Configure DoA matrix

#### 14. PO Service
- **Responsibility:** PO generation, lifecycle tracking, vendor acknowledgment
- **Interface:**
  - `POST /api/v1/purchase-orders` — Generate PO from award
  - `PATCH /api/v1/purchase-orders/:id/issue` — Issue PO
  - `POST /api/v1/purchase-orders/:id/acknowledge` — Vendor acknowledge
  - `PATCH /api/v1/purchase-orders/:id/cancel` — Cancel PO

#### 15. Contract Service
- **Responsibility:** Contract management, variation orders, milestones
- **Interface:**
  - `POST /api/v1/contracts` — Create contract
  - `POST /api/v1/contracts/:id/variations` — Create VO
  - `GET /api/v1/contracts/:id/milestones` — List milestones
  - `GET /api/v1/contracts/:id/audit-trail` — Contract history

#### 16. Delivery Service
- **Responsibility:** GRN creation, work progress claims, quantity validation
- **Interface:**
  - `POST /api/v1/grn` — Create GRN
  - `POST /api/v1/progress-claims` — Submit progress claim
  - `POST /api/v1/progress-claims/:id/verify` — QS verification
  - `POST /api/v1/progress-claims/:id/approve` — PM approval

#### 17. Invoice & Three-Way Matching Service
- **Responsibility:** Invoice submission, three-way matching, payment tracking
- **Interface:**
  - `POST /api/v1/invoices` — Submit invoice
  - `POST /api/v1/invoices/:id/match` — Trigger three-way match
  - `POST /api/v1/invoices/:id/verify` — Finance verification
  - `PATCH /api/v1/invoices/:id/payment-status` — Update payment status

#### 18. Performance Service
- **Responsibility:** Vendor performance scoring, cumulative tracking
- **Interface:**
  - `POST /api/v1/performance-reviews` — Submit review
  - `GET /api/v1/vendors/:id/performance` — Get vendor performance
  - `GET /api/v1/vendors/:id/performance/history` — Engagement history

#### 19. Report Engine
- **Responsibility:** Dashboards, analytics, export
- **Interface:**
  - `GET /api/v1/reports/operational` — Operational dashboard
  - `GET /api/v1/reports/project-control/:projectId` — Project control
  - `GET /api/v1/reports/executive` — Executive dashboard
  - `GET /api/v1/reports/exceptions` — Exception reports
  - `POST /api/v1/reports/export` — Export to Excel/PDF

#### 20. Fraud Detection Engine
- **Responsibility:** Red flag detection, vendor risk scoring, alerts
- **Interface (primarily background worker + internal):**
  - `GET /api/v1/fraud/flags` — List active fraud flags
  - `GET /api/v1/vendors/:id/risk-score` — Vendor risk score
  - Background job: `DetectFraudPatterns()` — Runs on schedule and on events

#### 21. Audit Logger
- **Responsibility:** Immutable audit trail for all system activities
- **Interface:**
  - `GET /api/v1/audit-logs` — Search audit logs (paginated)
  - `POST /api/v1/audit-logs/export` — Export audit logs
  - Internal: `Log(actor, action, objectType, objectID, before, after)` — Called by all services

#### 22. Notification Service
- **Responsibility:** In-app and email notifications, preferences
- **Interface:**
  - `GET /api/v1/notifications` — List user notifications
  - `PATCH /api/v1/notifications/:id/read` — Mark as read
  - `GET /api/v1/notifications/preferences` — Get preferences
  - `PUT /api/v1/notifications/preferences` — Update preferences
  - Internal: `Send(userID, eventType, payload)` — Called by services

#### 23. File Manager
- **Responsibility:** Upload, virus scan, versioning, signed URLs
- **Interface:**
  - `POST /api/v1/files/upload` — Upload file
  - `GET /api/v1/files/:id/download` — Get signed download URL
  - `GET /api/v1/files/:id/versions` — List versions
  - `GET /api/v1/files/:id/versions/:version` — Get specific version

### Cross-Cutting Concerns

| Concern | Implementation |
|---------|---------------|
| Authentication | JWT access token (15min) + refresh token (7d) in Redis |
| Authorization | RBAC middleware checking role permissions per endpoint |
| Segregation of Duties | Service-layer check before approval/action |
| Audit Logging | Middleware + service hooks recording all state changes |
| Rate Limiting | Token bucket per IP/user via Redis |
| Input Validation | go-playground/validator + custom domain validators |
| Error Handling | Structured error responses with error codes |
| Pagination | Cursor-based for large datasets, offset for small |
| Caching | Redis with TTL for dashboard aggregates, vendor lists |
| Background Jobs | asynq workers for notifications, fraud detection, exports |

## Data Models

### Entity Relationship Overview

```mermaid
erDiagram
    USERS ||--o{ USER_ROLES : has
    ROLES ||--o{ USER_ROLES : assigned_to
    ROLES ||--o{ ROLE_PERMISSIONS : has
    PERMISSIONS ||--o{ ROLE_PERMISSIONS : granted_in

    PROJECTS ||--o{ WBS : contains
    PROJECTS ||--o{ COST_CODES : has
    PROJECTS ||--o{ BUDGET_LINES : has
    WBS ||--o{ BUDGET_LINES : linked
    COST_CODES ||--o{ BUDGET_LINES : linked

    VENDORS ||--o{ VENDOR_CONTACTS : has
    VENDORS ||--o{ VENDOR_BANK_ACCOUNTS : has
    VENDORS ||--o{ VENDOR_DOCUMENTS : has
    VENDORS ||--o{ CATALOG_MATERIALS : offers
    VENDORS ||--o{ CATALOG_SERVICES : offers
    VENDORS ||--o{ PERFORMANCE_REVIEWS : reviewed_in

    PROCUREMENT_PLANS ||--o{ PROCUREMENT_PACKAGES : contains
    PROJECTS ||--o{ PROCUREMENT_PLANS : has

    PURCHASE_REQUESTS ||--o{ PR_LINE_ITEMS : contains
    PURCHASE_REQUESTS }o--|| PROJECTS : belongs_to
    PURCHASE_REQUESTS }o--|| BUDGET_LINES : checked_against

    RFQS ||--o{ RFQ_ITEMS : contains
    RFQS ||--o{ RFQ_VENDORS : invites
    RFQS ||--o{ BIDS : receives
    RFQS ||--o{ CLARIFICATIONS : has
    RFQS ||--o{ ADDENDUMS : has

    BIDS ||--o{ BID_ITEMS : contains
    BIDS ||--o{ BID_REVISIONS : versioned_as
    BIDS }o--|| VENDORS : submitted_by

    RFQS ||--o{ EVALUATIONS : evaluated_in
    EVALUATIONS ||--o{ EVAL_SCORES : contains
    RFQS ||--o{ NORMALIZATIONS : normalized_in
    NORMALIZATIONS ||--o{ NORM_ADJUSTMENTS : adjusted_by

    PURCHASE_ORDERS ||--o{ PO_LINE_ITEMS : contains
    PURCHASE_ORDERS }o--|| VENDORS : issued_to
    PURCHASE_ORDERS }o--|| RFQS : sourced_from

    CONTRACTS ||--o{ VARIATION_ORDERS : modified_by
    CONTRACTS ||--o{ CONTRACT_MILESTONES : has
    CONTRACTS }o--|| VENDORS : with

    GRNS ||--o{ GRN_LINE_ITEMS : contains
    GRNS }o--|| PURCHASE_ORDERS : against
    PROGRESS_CLAIMS }o--|| CONTRACTS : against

    INVOICES }o--|| PURCHASE_ORDERS : references
    INVOICES }o--|| CONTRACTS : references
    INVOICES ||--o{ THREE_WAY_MATCHES : matched_in

    APPROVAL_REQUESTS ||--o{ APPROVAL_STEPS : has
    APPROVAL_MATRIX ||--o{ APPROVAL_MATRIX_STEPS : defines
```

### Core Tables

#### Users & Authentication

```sql
-- Users table
CREATE TABLE users (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    email VARCHAR(255) NOT NULL UNIQUE,
    password_hash VARCHAR(255) NOT NULL,
    first_name VARCHAR(100) NOT NULL,
    last_name VARCHAR(100) NOT NULL,
    user_type VARCHAR(20) NOT NULL CHECK (user_type IN ('internal', 'vendor')),
    vendor_id UUID REFERENCES vendors(id),
    status VARCHAR(20) NOT NULL DEFAULT 'active'
        CHECK (status IN ('active', 'inactive', 'suspended')),
    mfa_enabled BOOLEAN NOT NULL DEFAULT false,
    mfa_secret VARCHAR(255),
    failed_login_attempts INT NOT NULL DEFAULT 0,
    locked_until TIMESTAMPTZ,
    last_login_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Roles table
CREATE TABLE roles (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name VARCHAR(100) NOT NULL UNIQUE,
    description TEXT,
    role_type VARCHAR(20) NOT NULL CHECK (role_type IN ('internal', 'vendor')),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Permissions table
CREATE TABLE permissions (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    resource VARCHAR(100) NOT NULL,
    action VARCHAR(50) NOT NULL,
    description TEXT,
    UNIQUE(resource, action)
);

-- User-Role junction
CREATE TABLE user_roles (
    user_id UUID NOT NULL REFERENCES users(id),
    role_id UUID NOT NULL REFERENCES roles(id),
    PRIMARY KEY (user_id, role_id)
);

-- Role-Permission junction
CREATE TABLE role_permissions (
    role_id UUID NOT NULL REFERENCES roles(id),
    permission_id UUID NOT NULL REFERENCES permissions(id),
    PRIMARY KEY (role_id, permission_id)
);

-- Login history
CREATE TABLE login_history (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID NOT NULL REFERENCES users(id),
    ip_address INET NOT NULL,
    user_agent TEXT,
    outcome VARCHAR(20) NOT NULL CHECK (outcome IN ('success', 'failed', 'locked')),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
```

#### Projects, WBS, Budget

```sql
-- Projects
CREATE TABLE projects (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    project_code VARCHAR(20) NOT NULL UNIQUE,
    name VARCHAR(100) NOT NULL,
    location TEXT,
    start_date DATE,
    end_date DATE,
    status VARCHAR(20) NOT NULL DEFAULT 'draft'
        CHECK (status IN ('draft', 'active', 'on_hold', 'completed', 'cancelled')),
    created_by UUID NOT NULL REFERENCES users(id),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- WBS (hierarchical)
CREATE TABLE wbs (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    project_id UUID NOT NULL REFERENCES projects(id),
    parent_id UUID REFERENCES wbs(id),
    code VARCHAR(50) NOT NULL,
    name VARCHAR(200) NOT NULL,
    level INT NOT NULL CHECK (level BETWEEN 1 AND 5),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE(project_id, code)
);

-- Cost codes
CREATE TABLE cost_codes (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    project_id UUID NOT NULL REFERENCES projects(id),
    code VARCHAR(50) NOT NULL,
    name VARCHAR(200) NOT NULL,
    category VARCHAR(100) NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE(project_id, code)
);

-- Budget lines
CREATE TABLE budget_lines (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    project_id UUID NOT NULL REFERENCES projects(id),
    wbs_id UUID NOT NULL REFERENCES wbs(id),
    cost_code_id UUID NOT NULL REFERENCES cost_codes(id),
    original_budget NUMERIC(15,2) NOT NULL DEFAULT 0,
    approved_budget NUMERIC(15,2) NOT NULL DEFAULT 0,
    revised_budget NUMERIC(15,2) NOT NULL DEFAULT 0,
    committed_cost NUMERIC(15,2) NOT NULL DEFAULT 0,
    actual_cost NUMERIC(15,2) NOT NULL DEFAULT 0,
    forecast_final_cost NUMERIC(15,2) NOT NULL DEFAULT 0,
    is_locked BOOLEAN NOT NULL DEFAULT false,
    locked_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE(project_id, wbs_id, cost_code_id)
);
```

#### Vendors

```sql
-- Vendors
CREATE TABLE vendors (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    vendor_name VARCHAR(200) NOT NULL,
    entity_type VARCHAR(50),
    nib VARCHAR(50),
    npwp VARCHAR(50),
    registered_address TEXT,
    operational_address TEXT,
    website VARCHAR(255),
    company_email VARCHAR(255) NOT NULL,
    company_phone VARCHAR(50),
    year_established INT CHECK (year_established BETWEEN 1800 AND 2100),
    employee_count INT CHECK (employee_count BETWEEN 1 AND 999999),
    service_coverage_area TEXT,
    status VARCHAR(20) NOT NULL DEFAULT 'draft'
        CHECK (status IN ('draft', 'submitted', 'under_review', 'registered',
            'qualified', 'preferred', 'restricted', 'suspended', 'blacklisted')),
    email_verified BOOLEAN NOT NULL DEFAULT false,
    email_verification_token VARCHAR(255),
    email_verification_expires_at TIMESTAMPTZ,
    cumulative_performance_score NUMERIC(3,2),
    risk_score INT CHECK (risk_score BETWEEN 0 AND 100),
    risk_level VARCHAR(20) CHECK (risk_level IN ('low', 'medium', 'high', 'restricted')),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Vendor contacts
CREATE TABLE vendor_contacts (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    vendor_id UUID NOT NULL REFERENCES vendors(id),
    name VARCHAR(200) NOT NULL,
    position VARCHAR(100),
    email VARCHAR(255),
    phone VARCHAR(50),
    contact_type VARCHAR(20) NOT NULL
        CHECK (contact_type IN ('sales', 'finance', 'technical', 'legal')),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Vendor bank accounts
CREATE TABLE vendor_bank_accounts (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    vendor_id UUID NOT NULL REFERENCES vendors(id),
    bank_name VARCHAR(200) NOT NULL,
    account_number_encrypted BYTEA NOT NULL,
    holder_name VARCHAR(200) NOT NULL,
    currency VARCHAR(10) NOT NULL DEFAULT 'IDR',
    branch VARCHAR(200),
    verification_status VARCHAR(20) NOT NULL DEFAULT 'pending'
        CHECK (verification_status IN ('pending', 'verified', 'rejected')),
    rejection_reason TEXT,
    verified_by UUID REFERENCES users(id),
    verified_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Vendor documents
CREATE TABLE vendor_documents (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    vendor_id UUID NOT NULL REFERENCES vendors(id),
    document_type VARCHAR(50) NOT NULL,
    file_id UUID NOT NULL REFERENCES files(id),
    issue_date DATE,
    expiry_date DATE,
    verification_status VARCHAR(20) NOT NULL DEFAULT 'pending'
        CHECK (verification_status IN ('pending', 'verified', 'rejected')),
    rejection_reason TEXT,
    verified_by UUID REFERENCES users(id),
    verified_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
```

#### RFQ, Bids, Evaluation

```sql
-- RFQs
CREATE TABLE rfqs (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    rfq_number VARCHAR(50) NOT NULL UNIQUE,
    project_id UUID NOT NULL REFERENCES projects(id),
    wbs_id UUID NOT NULL REFERENCES wbs(id),
    cost_code_id UUID NOT NULL REFERENCES cost_codes(id),
    package_id UUID REFERENCES procurement_packages(id),
    pr_id UUID REFERENCES purchase_requests(id),
    title VARCHAR(200) NOT NULL,
    level INT NOT NULL CHECK (level BETWEEN 0 AND 5),
    procurement_route VARCHAR(50) NOT NULL
        CHECK (procurement_route IN ('simple_rfq', 'competitive_rfq',
            'technical_commercial_rfq', 'formal_tender',
            'two_envelope_tender', 'direct_appointment', 'emergency_purchase')),
    scope_of_work TEXT NOT NULL,
    submission_deadline TIMESTAMPTZ NOT NULL,
    bid_validity_days INT NOT NULL CHECK (bid_validity_days >= 14),
    payment_terms TEXT,
    evaluation_method VARCHAR(50) NOT NULL,
    technical_weight INT NOT NULL CHECK (technical_weight BETWEEN 0 AND 100),
    commercial_weight INT NOT NULL CHECK (commercial_weight BETWEEN 0 AND 100),
    clarification_deadline TIMESTAMPTZ,
    sealed_bidding BOOLEAN NOT NULL DEFAULT false,
    bid_opening_time TIMESTAMPTZ,
    status VARCHAR(30) NOT NULL DEFAULT 'draft'
        CHECK (status IN ('draft', 'published', 'clarification', 'closed',
            'evaluation', 'awarded', 'cancelled')),
    direct_appointment_justification TEXT,
    min_vendors_required INT NOT NULL DEFAULT 2,
    created_by UUID NOT NULL REFERENCES users(id),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT chk_weights_sum CHECK (technical_weight + commercial_weight = 100)
);

-- RFQ Items
CREATE TABLE rfq_items (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    rfq_id UUID NOT NULL REFERENCES rfqs(id),
    item_code VARCHAR(50) NOT NULL,
    description TEXT NOT NULL,
    category VARCHAR(100),
    specification TEXT,
    drawing_reference VARCHAR(200),
    quantity NUMERIC(12,2) NOT NULL,
    unit VARCHAR(50) NOT NULL,
    required_delivery_date DATE,
    location TEXT,
    inclusions TEXT,
    exclusions TEXT,
    sort_order INT NOT NULL DEFAULT 0,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- RFQ Vendor invitations
CREATE TABLE rfq_vendors (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    rfq_id UUID NOT NULL REFERENCES rfqs(id),
    vendor_id UUID NOT NULL REFERENCES vendors(id),
    invited_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    acknowledged_at TIMESTAMPTZ,
    status VARCHAR(20) NOT NULL DEFAULT 'invited'
        CHECK (status IN ('invited', 'acknowledged', 'declined', 'submitted')),
    UNIQUE(rfq_id, vendor_id)
);

-- Bids
CREATE TABLE bids (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    rfq_id UUID NOT NULL REFERENCES rfqs(id),
    vendor_id UUID NOT NULL REFERENCES vendors(id),
    submission_reference VARCHAR(50) NOT NULL UNIQUE,
    revision_number INT NOT NULL DEFAULT 1,
    technical_response TEXT,
    commercial_response TEXT,
    total_price_encrypted BYTEA,  -- encrypted for sealed bidding
    total_price NUMERIC(15,2),    -- populated after bid opening
    discount_percentage NUMERIC(5,2),
    tax_amount NUMERIC(15,2),
    delivery_days INT,
    payment_terms TEXT,
    warranty_months INT,
    validity_days INT NOT NULL CHECK (validity_days >= 30),
    deviation_statement TEXT,
    status VARCHAR(20) NOT NULL DEFAULT 'draft'
        CHECK (status IN ('draft', 'submitted', 'withdrawn', 'locked')),
    submitted_by UUID REFERENCES users(id),
    submitted_at TIMESTAMPTZ,
    locked_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Bid items (unit prices)
CREATE TABLE bid_items (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    bid_id UUID NOT NULL REFERENCES bids(id),
    rfq_item_id UUID NOT NULL REFERENCES rfq_items(id),
    unit_price_encrypted BYTEA,   -- encrypted for sealed bidding
    unit_price NUMERIC(15,2),     -- populated after bid opening
    quantity NUMERIC(12,2) NOT NULL,
    total_price NUMERIC(15,2),
    notes TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Bid revisions (audit trail)
CREATE TABLE bid_revisions (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    bid_id UUID NOT NULL REFERENCES bids(id),
    revision_number INT NOT NULL,
    action VARCHAR(20) NOT NULL CHECK (action IN ('submitted', 'withdrawn', 'resubmitted')),
    submitted_by UUID NOT NULL REFERENCES users(id),
    submitted_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    snapshot JSONB NOT NULL  -- full bid state at this revision
);

-- Evaluations
CREATE TABLE evaluations (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    rfq_id UUID NOT NULL REFERENCES rfqs(id),
    bid_id UUID NOT NULL REFERENCES bids(id),
    evaluator_id UUID NOT NULL REFERENCES users(id),
    eval_type VARCHAR(20) NOT NULL CHECK (eval_type IN ('technical', 'commercial')),
    status VARCHAR(20) NOT NULL DEFAULT 'in_progress'
        CHECK (status IN ('in_progress', 'submitted')),
    submitted_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE(rfq_id, bid_id, evaluator_id, eval_type)
);

-- Evaluation scores
CREATE TABLE eval_scores (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    evaluation_id UUID NOT NULL REFERENCES evaluations(id),
    parameter VARCHAR(100) NOT NULL,
    score INT NOT NULL CHECK (score BETWEEN 0 AND 100),
    remarks TEXT,
    UNIQUE(evaluation_id, parameter)
);

-- Normalization adjustments
CREATE TABLE normalization_adjustments (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    rfq_id UUID NOT NULL REFERENCES rfqs(id),
    bid_id UUID NOT NULL REFERENCES bids(id),
    category VARCHAR(50) NOT NULL,
    description TEXT NOT NULL,
    amount NUMERIC(15,2) NOT NULL,
    justification TEXT NOT NULL CHECK (char_length(justification) >= 10),
    created_by UUID NOT NULL REFERENCES users(id),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
```

#### Purchase Orders, Contracts, Delivery, Invoices

```sql
-- Purchase Orders
CREATE TABLE purchase_orders (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    po_number VARCHAR(50) NOT NULL UNIQUE,
    project_id UUID NOT NULL REFERENCES projects(id),
    vendor_id UUID NOT NULL REFERENCES vendors(id),
    rfq_id UUID REFERENCES rfqs(id),
    award_reference VARCHAR(100),
    total_value NUMERIC(15,2) NOT NULL,
    tax_amount NUMERIC(15,2) NOT NULL DEFAULT 0,
    payment_terms TEXT,
    warranty_months INT,
    retention_percentage NUMERIC(5,2) DEFAULT 0,
    status VARCHAR(30) NOT NULL DEFAULT 'draft'
        CHECK (status IN ('draft', 'issued', 'acknowledged',
            'partially_delivered', 'fully_delivered', 'closed', 'cancelled')),
    issued_at TIMESTAMPTZ,
    acknowledged_at TIMESTAMPTZ,
    cancellation_reason TEXT,
    budget_line_id UUID NOT NULL REFERENCES budget_lines(id),
    created_by UUID NOT NULL REFERENCES users(id),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- PO Line Items
CREATE TABLE po_line_items (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    po_id UUID NOT NULL REFERENCES purchase_orders(id),
    description TEXT NOT NULL,
    quantity NUMERIC(12,2) NOT NULL,
    unit VARCHAR(50) NOT NULL,
    unit_price NUMERIC(15,2) NOT NULL,
    tax_rate NUMERIC(5,2) DEFAULT 0,
    total_price NUMERIC(15,2) NOT NULL,
    delivery_date DATE,
    delivery_location TEXT,
    sort_order INT NOT NULL DEFAULT 0,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Contracts
CREATE TABLE contracts (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    contract_number VARCHAR(50) NOT NULL UNIQUE,
    title VARCHAR(200) NOT NULL,
    vendor_id UUID NOT NULL REFERENCES vendors(id),
    project_id UUID NOT NULL REFERENCES projects(id),
    scope TEXT NOT NULL,
    original_value NUMERIC(15,2) NOT NULL,
    current_value NUMERIC(15,2) NOT NULL,
    contract_type VARCHAR(50) NOT NULL,
    start_date DATE NOT NULL,
    end_date DATE NOT NULL,
    revised_end_date DATE,
    payment_terms TEXT,
    retention_percentage NUMERIC(5,2) DEFAULT 0,
    liquidated_damages_rate NUMERIC(5,2),
    defect_liability_days INT,
    insurance_requirements TEXT,
    performance_bond_percentage NUMERIC(5,2),
    advance_payment_bond_percentage NUMERIC(5,2),
    change_order_rules TEXT,
    termination_clause TEXT,
    status VARCHAR(30) NOT NULL DEFAULT 'draft'
        CHECK (status IN ('draft', 'pending_legal', 'issued', 'active',
            'completed', 'terminated', 'suspended')),
    legal_reviewer_id UUID REFERENCES users(id),
    created_by UUID NOT NULL REFERENCES users(id),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Contract Milestones
CREATE TABLE contract_milestones (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    contract_id UUID NOT NULL REFERENCES contracts(id),
    description TEXT NOT NULL,
    due_date DATE NOT NULL,
    deliverable TEXT,
    status VARCHAR(20) NOT NULL DEFAULT 'pending'
        CHECK (status IN ('pending', 'in_progress', 'completed', 'overdue')),
    completed_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Variation Orders
CREATE TABLE variation_orders (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    vo_number VARCHAR(50) NOT NULL UNIQUE,
    contract_id UUID NOT NULL REFERENCES contracts(id),
    reason TEXT NOT NULL,
    scope_change TEXT NOT NULL,
    quantity_change NUMERIC(12,2),
    price_change NUMERIC(15,2) NOT NULL,
    schedule_impact_days INT DEFAULT 0,
    status VARCHAR(20) NOT NULL DEFAULT 'draft'
        CHECK (status IN ('draft', 'submitted', 'approved', 'rejected')),
    rejection_reason TEXT,
    created_by UUID NOT NULL REFERENCES users(id),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Goods Receipt Notes
CREATE TABLE grns (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    grn_number VARCHAR(50) NOT NULL,
    po_id UUID NOT NULL REFERENCES purchase_orders(id),
    vendor_id UUID NOT NULL REFERENCES vendors(id),
    project_id UUID NOT NULL REFERENCES projects(id),
    received_date DATE NOT NULL,
    receiver_id UUID NOT NULL REFERENCES users(id),
    notes TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE(project_id, grn_number)
);

-- GRN Line Items
CREATE TABLE grn_line_items (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    grn_id UUID NOT NULL REFERENCES grns(id),
    po_line_item_id UUID NOT NULL REFERENCES po_line_items(id),
    ordered_quantity NUMERIC(12,2) NOT NULL,
    received_quantity NUMERIC(12,2) NOT NULL,
    accepted_quantity NUMERIC(12,2) NOT NULL,
    rejected_quantity NUMERIC(12,2) NOT NULL DEFAULT 0,
    quality_status VARCHAR(30) NOT NULL
        CHECK (quality_status IN ('accepted', 'accepted_with_deviation',
            'rejected', 'pending_inspection')),
    rejection_note TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Progress Claims
CREATE TABLE progress_claims (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    claim_number VARCHAR(50) NOT NULL,
    contract_id UUID NOT NULL REFERENCES contracts(id),
    period_start DATE NOT NULL,
    period_end DATE NOT NULL,
    claimed_progress NUMERIC(5,2) NOT NULL CHECK (claimed_progress BETWEEN 0 AND 100),
    previous_cumulative NUMERIC(5,2) NOT NULL DEFAULT 0,
    current_progress NUMERIC(5,2) NOT NULL,
    cumulative_progress NUMERIC(5,2) NOT NULL CHECK (cumulative_progress <= 100),
    retention_percentage NUMERIC(5,2) NOT NULL,
    deductions JSONB DEFAULT '[]',
    status VARCHAR(30) NOT NULL DEFAULT 'submitted'
        CHECK (status IN ('submitted', 'qs_verified', 'approved', 'rejected')),
    qs_verified_by UUID REFERENCES users(id),
    approved_by UUID REFERENCES users(id),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE(contract_id, claim_number)
);

-- Invoices
CREATE TABLE invoices (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    invoice_number VARCHAR(100) NOT NULL,
    vendor_id UUID NOT NULL REFERENCES vendors(id),
    po_id UUID REFERENCES purchase_orders(id),
    contract_id UUID REFERENCES contracts(id),
    invoice_date DATE NOT NULL,
    value NUMERIC(15,2) NOT NULL,
    tax_invoice_number VARCHAR(100),
    status VARCHAR(30) NOT NULL DEFAULT 'submitted'
        CHECK (status IN ('submitted', 'pending_verification', 'verified',
            'approved_for_payment', 'paid', 'rejected', 'on_hold')),
    match_status VARCHAR(20) DEFAULT 'pending'
        CHECK (match_status IN ('pending', 'matched', 'discrepancy')),
    discrepancy_details JSONB,
    verified_by UUID REFERENCES users(id),
    verified_at TIMESTAMPTZ,
    paid_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE(vendor_id, invoice_number, po_id),
    UNIQUE(vendor_id, invoice_number, contract_id)
);
```

#### Approval Workflow, Audit, Notifications, Files

```sql
-- Approval Matrix (Delegation of Authority)
CREATE TABLE approval_matrix (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    object_type VARCHAR(50) NOT NULL,  -- 'pr', 'rfq', 'award', 'po', 'contract', 'vo', 'invoice'
    min_value NUMERIC(15,2),
    max_value NUMERIC(15,2),
    risk_level VARCHAR(20),
    procurement_route VARCHAR(50),
    project_id UUID REFERENCES projects(id),  -- NULL = all projects
    is_active BOOLEAN NOT NULL DEFAULT true,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Approval Matrix Steps
CREATE TABLE approval_matrix_steps (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    matrix_id UUID NOT NULL REFERENCES approval_matrix(id),
    step_order INT NOT NULL CHECK (step_order BETWEEN 1 AND 10),
    approver_role_id UUID NOT NULL REFERENCES roles(id),
    sla_hours INT NOT NULL DEFAULT 48 CHECK (sla_hours BETWEEN 1 AND 168),
    UNIQUE(matrix_id, step_order)
);

-- Approval Requests
CREATE TABLE approval_requests (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    object_type VARCHAR(50) NOT NULL,
    object_id UUID NOT NULL,
    matrix_id UUID NOT NULL REFERENCES approval_matrix(id),
    status VARCHAR(20) NOT NULL DEFAULT 'submitted'
        CHECK (status IN ('submitted', 'in_review', 'need_revision',
            'approved', 'rejected', 'cancelled', 'expired', 'escalated')),
    submitted_by UUID NOT NULL REFERENCES users(id),
    submitted_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    completed_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Approval Steps (actual execution)
CREATE TABLE approval_steps (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    request_id UUID NOT NULL REFERENCES approval_requests(id),
    step_order INT NOT NULL,
    approver_role_id UUID NOT NULL REFERENCES roles(id),
    approver_id UUID REFERENCES users(id),
    delegate_id UUID REFERENCES users(id),  -- if acting as delegate
    decision VARCHAR(20) CHECK (decision IN ('approved', 'rejected', 'revision_requested')),
    remarks TEXT,
    sla_deadline TIMESTAMPTZ NOT NULL,
    decided_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Audit Logs (append-only, immutable)
CREATE TABLE audit_logs (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    actor_id UUID NOT NULL,
    actor_type VARCHAR(20) NOT NULL,  -- 'user', 'system', 'worker'
    action VARCHAR(100) NOT NULL,
    object_type VARCHAR(100) NOT NULL,
    object_id UUID NOT NULL,
    before_state JSONB,
    after_state JSONB,
    ip_address INET,
    user_agent TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
-- Partition audit_logs by month for performance
-- CREATE INDEX idx_audit_logs_actor ON audit_logs(actor_id, created_at);
-- CREATE INDEX idx_audit_logs_object ON audit_logs(object_type, object_id, created_at);

-- Notifications
CREATE TABLE notifications (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID NOT NULL REFERENCES users(id),
    event_type VARCHAR(100) NOT NULL,
    title VARCHAR(200) NOT NULL,
    body TEXT NOT NULL,
    payload JSONB,
    is_read BOOLEAN NOT NULL DEFAULT false,
    read_at TIMESTAMPTZ,
    email_sent BOOLEAN NOT NULL DEFAULT false,
    email_retry_count INT NOT NULL DEFAULT 0,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Notification Preferences
CREATE TABLE notification_preferences (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID NOT NULL REFERENCES users(id),
    event_type VARCHAR(100) NOT NULL,
    in_app_enabled BOOLEAN NOT NULL DEFAULT true,
    email_enabled BOOLEAN NOT NULL DEFAULT true,
    UNIQUE(user_id, event_type)
);

-- Files
CREATE TABLE files (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    original_name VARCHAR(500) NOT NULL,
    stored_name VARCHAR(500) NOT NULL,
    storage_path VARCHAR(1000) NOT NULL,
    mime_type VARCHAR(100) NOT NULL,
    size_bytes BIGINT NOT NULL,
    checksum VARCHAR(128) NOT NULL,
    version INT NOT NULL DEFAULT 1,
    parent_file_id UUID REFERENCES files(id),  -- for versioning
    scan_status VARCHAR(20) NOT NULL DEFAULT 'pending_scan'
        CHECK (scan_status IN ('pending_scan', 'clean', 'infected', 'scan_failed')),
    uploaded_by UUID NOT NULL REFERENCES users(id),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Fraud Flags
CREATE TABLE fraud_flags (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    flag_type VARCHAR(100) NOT NULL,
    severity VARCHAR(20) NOT NULL CHECK (severity IN ('low', 'medium', 'high', 'critical')),
    object_type VARCHAR(100) NOT NULL,
    object_id UUID NOT NULL,
    vendor_id UUID REFERENCES vendors(id),
    description TEXT NOT NULL,
    evidence JSONB NOT NULL,
    status VARCHAR(20) NOT NULL DEFAULT 'open'
        CHECK (status IN ('open', 'investigating', 'resolved', 'dismissed')),
    detected_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    resolved_at TIMESTAMPTZ,
    resolved_by UUID REFERENCES users(id)
);

-- Performance Reviews
CREATE TABLE performance_reviews (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    vendor_id UUID NOT NULL REFERENCES vendors(id),
    po_id UUID REFERENCES purchase_orders(id),
    contract_id UUID REFERENCES contracts(id),
    reviewer_id UUID NOT NULL REFERENCES users(id),
    delivery_timeliness INT NOT NULL CHECK (delivery_timeliness BETWEEN 1 AND 5),
    quality_compliance INT NOT NULL CHECK (quality_compliance BETWEEN 1 AND 5),
    document_completeness INT NOT NULL CHECK (document_completeness BETWEEN 1 AND 5),
    communication INT NOT NULL CHECK (communication BETWEEN 1 AND 5),
    hse_compliance INT NOT NULL CHECK (hse_compliance BETWEEN 1 AND 5),
    claim_dispute_history INT NOT NULL CHECK (claim_dispute_history BETWEEN 1 AND 5),
    overall_score NUMERIC(3,2) NOT NULL,
    remarks TEXT,
    status VARCHAR(20) NOT NULL DEFAULT 'pending'
        CHECK (status IN ('pending', 'submitted', 'overdue')),
    triggered_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    submitted_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Segregation of Duties tracking
CREATE TABLE sod_actions (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID NOT NULL REFERENCES users(id),
    action_type VARCHAR(100) NOT NULL,
    object_type VARCHAR(100) NOT NULL,
    object_id UUID NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE(user_id, action_type, object_type, object_id)
);
```

### Key Database Design Decisions

1. **UUID primary keys** — Avoids sequential ID exposure, supports distributed generation.
2. **Encrypted sensitive fields** — Bank account numbers, bid prices (sealed) stored as encrypted BYTEA using application-level AES-256-GCM.
3. **JSONB for flexible data** — Bid snapshots, deductions, discrepancy details, fraud evidence stored as JSONB for schema flexibility.
4. **Partitioned audit logs** — Monthly partitioning on `created_at` for query performance over 7-year retention.
5. **Row-level locking for budget** — `SELECT FOR UPDATE` on budget_lines during concurrent budget checks to prevent double-allocation.
6. **Composite unique constraints** — Prevent duplicate invoices, duplicate evaluations, duplicate vendor invitations.
7. **CHECK constraints** — Database-level enforcement of business rules (score ranges, status enums, weight sums).

## Correctness Properties

*A property is a characteristic or behavior that should hold true across all valid executions of a system — essentially, a formal statement about what the system should do. Properties serve as the bridge between human-readable specifications and machine-verifiable correctness guarantees.*

### Property 1: Budget Availability Invariant

*For any* budget line, the available budget SHALL always equal the approved budget minus the committed cost, where committed cost equals the sum of all issued PO values plus all approved-but-not-yet-issued PR values against that budget line. This invariant must hold after any combination of PO issuances, PO cancellations, PR approvals, and budget revisions.

**Validates: Requirements 2.6, 6.4, 6.5, 12.2, 12.7, 12.8, 24.5, 24.6, 24.7**

### Property 2: Budget Control Enforcement

*For any* procurement action (PR submission, RFQ creation, or PO generation) with a total value V against a budget line with available budget A, the action SHALL be blocked if and only if V > A. No procurement action shall proceed when it would cause committed cost to exceed approved budget.

**Validates: Requirements 6.4, 6.5, 12.7, 24.1, 24.2, 24.3, 24.4**

### Property 3: Committed Cost Round-Trip

*For any* PO with value V issued against a budget line, the committed cost increases by exactly V upon issuance, and decreases by exactly V upon cancellation. The net effect of issuing then cancelling a PO on committed cost is zero.

**Validates: Requirements 12.2, 12.8, 24.6, 24.7**

### Property 4: Evaluation Weight Constraint

*For any* RFQ, the technical weight and commercial weight must each be between 0 and 100 inclusive, and their sum must equal exactly 100. Any weight pair not satisfying this constraint SHALL be rejected.

**Validates: Requirements 7.8, 9.3**

### Property 5: Weighted Score Calculation

*For any* set of technical parameter scores T₁..Tₙ and commercial parameter scores C₁..Cₘ with technical weight Wt and commercial weight Wc (where Wt + Wc = 100), the final weighted score SHALL equal (average(T₁..Tₙ) × Wt + average(C₁..Cₘ) × Wc) / 100, and vendor ranking SHALL be sorted from highest to lowest final weighted score.

**Validates: Requirements 9.7**

### Property 6: Normalization Price Integrity

*For any* bid with original submitted price P and a set of normalization adjustments A₁..Aₙ, the normalized price SHALL equal P + sum(A₁..Aₙ) rounded to 2 decimal places, AND the original submitted price P SHALL remain unchanged regardless of how many adjustments are applied.

**Validates: Requirements 10.3, 10.4**

### Property 7: Three-Way Matching for Materials

*For any* invoice submitted against a PO, the three-way match SHALL pass if and only if: (a) for each invoiced line item, the invoiced quantity does not exceed the cumulative GRN accepted quantity for that PO line item, AND (b) the invoiced unit price does not exceed the PO unit price (within configured tolerance). Any violation SHALL result in a discrepancy status.

**Validates: Requirements 15.2, 15.9**

### Property 8: Three-Way Matching for Services

*For any* invoice submitted against a contract, the three-way match SHALL pass if and only if the invoiced value does not exceed the cumulative approved progress value minus the sum of all previously paid invoice values for that contract.

**Validates: Requirements 15.3**

### Property 9: GRN Quantity Constraint

*For any* PO line item with ordered quantity Q, the sum of all GRN accepted quantities across all GRNs for that line item SHALL never exceed Q. Any GRN submission that would cause the cumulative to exceed Q SHALL be rejected.

**Validates: Requirements 14.3, 14.7**

### Property 10: Progress Claim Cumulative Constraint

*For any* contract, the cumulative progress across all approved progress claims SHALL never exceed 100.00%. Any progress claim submission that would cause cumulative progress to exceed 100% SHALL be rejected.

**Validates: Requirements 14.6, 14.7**

### Property 11: Procurement Route Determination

*For any* combination of procurement value V and risk level R, the system SHALL deterministically select the correct procurement route according to the configured value-and-risk matrix. The same (V, R) input SHALL always produce the same route output.

**Validates: Requirements 7.3, 25.1**

### Property 12: Minimum Vendor Enforcement Per Route

*For any* RFQ with procurement route R requiring minimum M vendors, the RFQ SHALL NOT be publishable if fewer than M vendors are invited (unless override approval is obtained). Simple RFQ requires ≥2, Competitive RFQ requires ≥3, Formal Tender/Two-Envelope requires ≥3.

**Validates: Requirements 7.4, 7.5, 7.6, 25.2, 25.3**

### Property 13: Sealed Bidding Price Concealment

*For any* RFQ with sealed bidding enabled, no user (including procurement staff) SHALL be able to access bid unit prices, total price, discount, or tax values before the configured bid opening time. After bid opening time, all authorized users SHALL be able to access these values.

**Validates: Requirements 8.5**

### Property 14: Bid Deadline Enforcement

*For any* RFQ with submission deadline D, all bid modifications, withdrawals, and new submissions SHALL be permitted before D and SHALL be rejected after D. The transition from open to locked SHALL occur exactly at time D.

**Validates: Requirements 8.4, 8.9**

### Property 15: Duplicate Email Rejection

*For any* email address E that exists in the users table, attempting to create or update another user with email E SHALL be rejected with an appropriate error message.

**Validates: Requirements 1.3**

### Property 16: Vendor Performance Score Calculation

*For any* vendor with N completed engagement reviews, each with dimension scores (delivery, quality, documents, communication, HSE, claims) rated 1-5 and configurable weights summing to 100%, the overall engagement score SHALL equal the weighted average of dimensions, and the cumulative vendor score SHALL equal the arithmetic mean of all N engagement overall scores.

**Validates: Requirements 16.4, 16.5**

### Property 17: Segregation of Duties Enforcement

*For any* user U and transaction T, if U has performed action A₁ on T, then U SHALL be blocked from performing any conflicting action A₂ on the same transaction T, where conflicting pairs include: (create PR, approve PR), (evaluate bids, approve award), (issue PO, verify invoice), (register vendor, approve vendor qualification).

**Validates: Requirements 26.1, 26.2, 26.3, 26.4, 26.5**

### Property 18: Vendor Risk Level Classification

*For any* vendor risk score S (0-100), the risk level SHALL be classified as: Low (75-100), Medium (50-74), High (25-49), Restricted (0-24). The classification function SHALL be total (every valid score maps to exactly one level) and monotonic (higher scores never map to higher risk).

**Validates: Requirements 18.5**

### Property 19: Procurement Date Ordering

*For any* procurement package, the planned RFQ date SHALL be strictly earlier than the planned PO date, and the planned PO date SHALL be strictly earlier than the planned delivery date. Any date triple violating this ordering SHALL be rejected.

**Validates: Requirements 5.3**

### Property 20: Duplicate Invoice Rejection

*For any* vendor V and PO/contract reference R, submitting an invoice with an invoice number that already exists for the same (V, R) combination SHALL be rejected.

**Validates: Requirements 15.8**

### Property 21: Approval SLA Escalation

*For any* approval step with configured SLA of H hours, if no decision (approve, reject, or request revision) is recorded within H hours of the step becoming active, the request status SHALL change to Escalated and the next-level approver SHALL be notified.

**Validates: Requirements 11.5**

### Property 22: Variation Order Contract Value Update

*For any* contract with original value V and a set of approved variation orders VO₁..VOₙ with price changes P₁..Pₙ, the current contract value SHALL equal V + sum(P₁..Pₙ). Rejected variation orders SHALL NOT affect the contract value.

**Validates: Requirements 13.5, 13.6**

### Property 23: Account Lockout Threshold

*For any* user account, the account SHALL be locked after exactly 5 consecutive failed login attempts within a 15-minute window. Fewer than 5 failures SHALL NOT trigger lockout. A successful login SHALL reset the failure counter.

**Validates: Requirements 1.9, 1.10, 22.4**

### Property 24: Audit Log Immutability

*For any* audit log entry created by the system, no non-system actor SHALL be able to modify or delete that entry. Any attempt to modify or delete SHALL be rejected and the attempt itself SHALL be recorded as a separate audit event.

**Validates: Requirements 19.6, 22.11**

## Error Handling

### Error Response Format

All API errors follow a consistent JSON structure:

```json
{
  "error": {
    "code": "BUDGET_INSUFFICIENT",
    "message": "Budget shortfall of IDR 50,000,000 for cost code MEP-001",
    "details": {
      "available_budget": 100000000,
      "requested_amount": 150000000,
      "shortfall": 50000000,
      "budget_line_id": "uuid-here"
    },
    "request_id": "req-uuid-here",
    "timestamp": "2026-05-28T10:00:00Z"
  }
}
```

### Error Categories

| Category | HTTP Status | Error Code Pattern | Example |
|----------|-------------|-------------------|---------|
| Validation | 400 | `VALIDATION_*` | `VALIDATION_FIELD_REQUIRED` |
| Authentication | 401 | `AUTH_*` | `AUTH_TOKEN_EXPIRED` |
| Authorization | 403 | `FORBIDDEN_*` | `FORBIDDEN_SOD_CONFLICT` |
| Not Found | 404 | `NOT_FOUND_*` | `NOT_FOUND_VENDOR` |
| Conflict | 409 | `CONFLICT_*` | `CONFLICT_DUPLICATE_EMAIL` |
| Business Rule | 422 | `RULE_*` | `RULE_BUDGET_INSUFFICIENT` |
| Rate Limit | 429 | `RATE_LIMIT_*` | `RATE_LIMIT_EXCEEDED` |
| Server Error | 500 | `INTERNAL_*` | `INTERNAL_ERROR` |

### Domain-Specific Error Handling

#### Budget Validation Errors
- `RULE_BUDGET_INSUFFICIENT` — PR/RFQ/PO value exceeds available budget
- `RULE_BUDGET_LOCKED` — Attempt to modify locked baseline budget
- `RULE_BUDGET_CONCURRENT` — Concurrent budget allocation conflict (retry)

#### Bid Submission Errors
- `RULE_BID_DEADLINE_PASSED` — Submission after deadline
- `RULE_BID_SEALED_ACCESS` — Attempt to access sealed bid prices
- `RULE_BID_MANDATORY_FIELDS` — Missing required bid fields

#### Approval Errors
- `FORBIDDEN_SOD_CONFLICT` — Segregation of duties violation
- `RULE_APPROVAL_ESCALATED` — SLA exceeded, escalated to next level
- `RULE_APPROVAL_DELEGATE_CONFLICT` — Delegate has same SoD conflict

#### Three-Way Matching Errors
- `RULE_MATCH_QTY_EXCEEDED` — Invoice quantity exceeds GRN accepted
- `RULE_MATCH_PRICE_EXCEEDED` — Invoice price exceeds PO price
- `RULE_MATCH_VALUE_EXCEEDED` — Invoice value exceeds approved progress

#### File Upload Errors
- `VALIDATION_FILE_TOO_LARGE` — File exceeds size limit
- `VALIDATION_FILE_TYPE_REJECTED` — File type not in whitelist
- `RULE_FILE_INFECTED` — Virus detected in uploaded file
- `RULE_FILE_SCAN_PENDING` — File awaiting virus scan

### Retry and Recovery Strategies

| Scenario | Strategy |
|----------|----------|
| Budget concurrent conflict | Automatic retry with exponential backoff (max 3 attempts) |
| Notification email failure | Retry up to 3 times with exponential backoff |
| File virus scan unavailable | Hold in pending_scan, retry via background worker |
| Database transaction deadlock | Automatic retry (max 2 attempts) |
| S3 upload failure | Retry with exponential backoff, fail after 3 attempts |
| Export timeout | Return partial result indicator, suggest narrower filters |

### Circuit Breaker Pattern

Applied to external service calls:
- **Virus scanning service** — Open after 5 consecutive failures, half-open after 30s
- **Email delivery service** — Open after 10 consecutive failures, half-open after 60s
- **S3 storage** — Open after 5 consecutive failures, half-open after 15s

## Testing Strategy

### Overview

The testing strategy employs a dual approach combining property-based tests for universal correctness guarantees with example-based tests for specific scenarios, edge cases, and integration points.

### Property-Based Testing

**Library:** [rapid](https://github.com/flyingmutant/rapid) for Golang (property-based testing library)

**Configuration:**
- Minimum 100 iterations per property test
- Each property test tagged with design document reference
- Tag format: `// Feature: e-procurement-system, Property {number}: {property_text}`

**Target Domain Services for PBT:**

| Service | Properties Covered |
|---------|-------------------|
| Budget Validator | Properties 1, 2, 3 |
| Evaluation Engine | Properties 4, 5 |
| Normalization Engine | Property 6 |
| Three-Way Matcher | Properties 7, 8 |
| Delivery Service | Properties 9, 10 |
| Procurement Route Engine | Properties 11, 12 |
| Bid Service | Properties 13, 14 |
| User Service | Property 15 |
| Performance Service | Property 16 |
| SoD Checker | Property 17 |
| Fraud Engine (risk scoring) | Property 18 |
| Procurement Plan Validator | Property 19 |
| Invoice Service | Property 20 |
| Approval Engine | Property 21 |
| Contract Service | Property 22 |
| Auth Service | Property 23 |
| Audit Logger | Property 24 |

### Unit Testing (Example-Based)

**Library:** Go standard `testing` package + [testify](https://github.com/stretchr/testify) for assertions

**Focus Areas:**
- Specific business scenarios (e.g., direct appointment requires justification)
- Edge cases (e.g., exactly 5 failed login attempts, boundary values)
- Error conditions (e.g., invalid file types, expired documents)
- Integration points between services (mocked dependencies)

**Coverage Targets:**
- Domain services: ≥80% line coverage
- Handlers: ≥70% line coverage
- Repositories: tested via integration tests

### Integration Testing

**Approach:** Test against real PostgreSQL and Redis instances (Docker-based)

**Focus Areas:**
- Database repository operations with real queries
- Transaction isolation and concurrent budget checks
- Approval workflow end-to-end flows
- Three-way matching with real data
- Notification delivery pipeline
- File upload and virus scan flow (mocked scanner)

**Tools:**
- [testcontainers-go](https://github.com/testcontainers/testcontainers-go) for PostgreSQL/Redis
- Test fixtures with known data states

### Frontend Testing

**Libraries:**
- Vitest for unit tests
- React Testing Library for component tests
- MSW (Mock Service Worker) for API mocking

**Focus Areas:**
- Form validation (Zod schema tests)
- Component rendering with various states
- User interaction flows (bid submission, PR creation)
- Error state handling and display
- Access control (route guards, conditional rendering)

### End-to-End Testing

**Library:** Playwright

**Critical Paths:**
1. Vendor registration → email verification → profile completion → submission
2. PR creation → budget check → approval → RFQ creation
3. RFQ publish → vendor bid submission → deadline lock → evaluation
4. Three-way matching → invoice verification → payment
5. Sealed bidding flow (prices hidden until opening)

### Performance Testing

**Tool:** k6 or vegeta for load testing

**Scenarios:**
- 100 concurrent users accessing dashboards
- Bid submission under load near deadline
- Budget check concurrency (same budget line)
- Report export with large datasets (10,000 rows)
- Vendor search with 5,000 vendor records

### Security Testing

- OWASP ZAP for automated vulnerability scanning
- Manual penetration testing for sealed bidding bypass
- SQL injection testing on all input fields
- CSRF token validation testing
- Session fixation and hijacking tests
- Vendor data isolation verification
