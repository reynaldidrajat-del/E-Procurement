# E-Procurement Property Gap Analysis and Enhancement Plan

Last updated: 2026-05-31  
Scope: internal property/project procurement platform in this repository, compared against enterprise source-to-pay practices from SAP Ariba, SAP Business Network, SAP Spend Control Tower, Oracle Fusion Cloud Procurement, Coupa Source-to-Pay, Open Contracting Data Standard (OCDS), and OECD procurement governance principles.

## 1. Executive Summary

This application already covers a broad project/property procurement lifecycle:

- Project setup, WBS, cost codes, budget upload, budget lock, and budget revision approval.
- Vendor onboarding, profile, contacts, bank accounts, document review, catalog item approval, and vendor portal basics.
- Procurement planning, package planning, purchase requests, RFQ, vendor invitation, clarifications, addenda, bidding, technical/commercial evaluation, normalization, approval, purchase order, GRN, contracts, variation orders, progress claims, invoices, matching, payment status, vendor performance, fraud flags, reports, audit logs, notifications, users, roles, and files.

The app is stronger than a simple PR/PO tracker. It already models property-specific controls such as WBS/cost codes, project budgets, budget lock/revision, variation orders, progress claims, and retention-related contract metrics.

The largest gaps versus mature SAP/Oracle/Coupa-style e-procurement suites are:

1. **Guided buying and demand intake**: current PR creation is functional, but not yet a guided request front door with policy-aware recommendations, supplier/catalog suggestions, intake triage, and reusable forms.
2. **Supplier network collaboration**: the vendor portal exists, but it is not yet a full supplier collaboration network for PO confirmations, order changes, ASNs/service entries, invoice routing rules, and negotiated document exchange.
3. **Strategic sourcing maturity**: RFQ and bidding exist, but event templates, sourcing pipeline, scenario analysis, sealed bid controls, e-auction/optimization, and award-to-contract automation are still limited.
4. **Contract lifecycle management (CLM)**: contracts and variation orders exist, but clause libraries, legal redlining, e-signatures, obligation tracking, renewal alerts, contract compliance against buying, and contract authoring workflows are not yet enterprise-grade.
5. **Spend analytics and category intelligence**: dashboards exist and have been improved, but there is no dedicated spend data mart, AI/ML spend classification, supplier enrichment, category opportunity pipeline, savings tracking, or benchmark comparison.
6. **ERP/finance/tax integration**: invoices, matching, payment status, and budgets exist, but there is no integration layer for ERP GL/AP posting, tax/e-invoicing compliance, payment remittance, treasury, or accounting close.
7. **Enterprise platform hardening**: modular code is good, but the app needs OpenAPI contracts, typed generated clients, stronger E2E coverage, observability, SSO, configurable workflow/rule engines, event-driven processing, and production-grade file security.

The recommended roadmap is to evolve this from a project procurement workflow app into a **property source-to-pay control tower**: guided intake, supplier collaboration, strategic sourcing, contract lifecycle, financial integration, analytics, and governance.

## 2. Research Baseline: Enterprise E-Procurement Best Practices

### 2.1 Source-to-Pay Reference Model

Best-practice e-procurement suites no longer stop at purchase requests and purchase orders. SAP, Oracle, and Coupa position procurement as an integrated source-to-pay or source-to-settle process:

1. **Plan and analyze spend**
   - Centralized spend visibility.
   - Category classification.
   - Supplier enrichment.
   - Savings opportunity tracking.
   - Demand and budget visibility.

2. **Manage supplier lifecycle**
   - Supplier registration.
   - Qualification, risk, compliance, and document tracking.
   - Supplier segmentation.
   - Supplier performance and corrective actions.
   - Supplier self-service portal.

3. **Source strategically**
   - Sourcing requests and sourcing pipeline.
   - RFx templates.
   - Supplier invitation and discovery.
   - Bid collaboration and clarification.
   - Evaluation/scoring.
   - Scenario comparison.
   - Award recommendation.

4. **Contract**
   - Contract authoring.
   - Clause/template library.
   - Negotiation/redlining.
   - Approval and signature.
   - Contract repository.
   - Obligation, milestone, and renewal management.
   - Contract compliance in downstream buying.

5. **Buy**
   - Guided buying.
   - Catalog and non-catalog requests.
   - Policy-aware approvals.
   - Budget and commitment control.
   - PO generation.

6. **Collaborate with suppliers**
   - PO transmission.
   - PO confirmation/rejection.
   - Order changes.
   - Service entry and receiving.
   - Shipping/fulfillment notices when relevant.
   - Supplier invoice submission.
   - Supplier status visibility.

7. **Receive, invoice, and pay**
   - Goods receipt / service acceptance.
   - 2-way and 3-way matching.
   - Invoice exception handling.
   - Tax/e-invoice compliance.
   - Approval workflow.
   - Payment scheduling and remittance visibility.

8. **Control, report, and improve**
   - Dashboards and KPIs.
   - Fraud and integrity red flags.
   - Audit trail.
   - Segregation of duties.
   - Data-quality indicators.
   - Process cycle-time analytics.

### 2.2 SAP Ariba / SAP Business Network Practices

Relevant SAP practices identified from official SAP materials:

- **Procure-to-pay** should digitalize buying and invoicing, enforce compliance, centralize invoice views, and give real-time spend visibility.
- **Guided buying** should help users make compliant purchase decisions through a simple buying experience and centralized catalogs.
- **Catalog management** should support enablement, validation, enrichment, classification, approval, rich search/filtering, and APIs.
- **Services procurement** should operationalize contracts and statements of work against terms, milestones, service quality, and budgets.
- **Source-to-contract** should integrate sourcing, supplier management, and contract management on one platform for visibility and consistency.
- **Supplier collaboration through SAP Business Network** should exchange transaction documents such as purchase orders, order changes, order confirmations, service entries/order receipts, and invoices through network rules instead of email or paper.
- **Spend analytics** should merge supplier and payment/spend data into a single source of truth, classify spend, enrich supplier data, and provide preconfigured KPI dashboards.

### 2.3 Oracle Fusion Cloud Procurement Practices

Oracle positions procurement as an integrated **source-to-settle** suite with:

- Process automation for procure-to-pay.
- Strategic sourcing.
- Supplier relationship and qualification management.
- Simplified buying.
- Built-in AI, collaboration, and analytic insights.
- Supplier portal self-service.
- Procurement reporting and analytics.

### 2.4 Coupa Source-to-Pay Practices

Coupa emphasizes:

- Unified source-to-pay spend control.
- Sourcing event templates and guided workflows.
- Supplier participation through a supplier portal.
- Contract terms and supplier data captured as part of sourcing.
- Invoice simplification and early-payment opportunities.
- Intelligent insights, benchmark comparison, and spend optimization.
- Supplier portal participation in sourcing events, POs, and invoices.

### 2.5 OCDS and OECD Governance Practices

OCDS and OECD add important governance principles beyond commercial-suite features:

- Publish or structure procurement data across planning, tender, award, contract, and implementation stages.
- Maintain recommended data fields and documents for transparency and deeper analysis.
- Monitor integrity risks across pre-tender, tendering, and post-award stages.
- Strengthen transparency, accountability, stakeholder participation, e-procurement, oversight, and control.
- Treat procurement as a high-risk area for waste, mismanagement, conflicts of interest, fraud, collusion, and unnecessary contracts.

## 3. Current Application Capability Inventory

### 3.1 Business Domains Implemented

| Domain | Current evidence in app | Coverage assessment |
|---|---|---|
| Authentication and session | Login, token refresh, logout, MFA verify route, auth middleware | Partial to strong. MFA route exists, but full enterprise SSO/MFA policy is not evident. |
| Users, roles, permissions | User CRUD, role CRUD, permission assignment, RBAC middleware, role-based sidebar | Strong foundation. Needs enterprise-grade identity integration and ABAC/SoD policy expansion. |
| Project controls | Projects, WBS tree, cost codes, budget upload, budget summary, budget lock, budget revision approval | Strong and property-specific. This is a differentiator versus generic procurement apps. |
| Vendor lifecycle | Registration, email verification, profile, contacts, bank accounts, documents, review, status, risk score, performance | Good foundation. Needs richer supplier qualification questionnaires, automated risk data, and supplier collaboration maturity. |
| Vendor catalog | Materials/services, bulk upload, approval/reject, catalog search | Partial to good. Needs richer catalog enrichment, classification governance, price validity, contract/currency/UOM controls. |
| Procurement planning | Procurement plans, packages, roadmap, budget check, approval | Good. Needs stronger category strategy, demand aggregation, sourcing pipeline, and baseline vs actual planning analytics. |
| Purchase requests | PR create/list/detail, line items, file attachments, queue, submit/approve/reject, budget indicator | Good. Needs guided buying, policy recommendations, intake management, recurring/service request patterns. |
| RFQ/tender | RFQ create/list/detail, vendor invitation, publish, items, clarifications, answers, addenda, route overrides, fewer-vendor overrides | Good operational RFQ coverage. Needs stronger sourcing templates, sealed bid opening, scenario analysis, e-auction, and award optimization. |
| Bidding | Vendor bid submission, update, withdraw, bid clarification | Good base. Needs more controls for encryption/sealed bids, bid opening committees, bid bonds, compliance checklists. |
| Evaluation | Technical evaluation, commercial evaluation, ranking, comparative statement, normalization | Good. Needs configurable criteria libraries, weighted scorecards, audit-controlled scoring changes, evaluation committee workflows. |
| Approval workflow | Approval matrix, object types, submit, pending, approve/reject/revise, delegates, SLA countdown | Good. Needs configurable no-code workflow, escalation rules, SoD policy library, delegation calendar, out-of-office, and workflow simulation. |
| Purchase orders | PO create/list/detail, issue, acknowledge, cancel | Good base. Needs PO change orders, supplier confirmations at line level, split delivery, partial receipt controls. |
| Contracts | Contract create/list/detail, milestones, variation orders, approval/reject, audit trail route | Partial. Needs CLM authoring, clause library, redlining, e-signature, obligation/renewal controls. |
| Delivery and progress claims | GRN create/list/detail, progress claim create, verify, approve | Good property/project fit. Needs service entry sheets, field inspection evidence, mobile receiving, partial claims/work measurement governance. |
| Invoice and payment | Invoice create/list/detail, duplicate checks, match, verify, payment status | Good base. Needs AP integration, tax/e-invoice, payment remittance, exception workbench, credit notes, non-PO invoices if required. |
| Matching | Matching service and tests | Good base. Needs exception workflow and tolerance configuration by category/vendor/project. |
| Vendor performance | Reviews, performance score, history, restricted vendor indicator | Good base. Needs category-specific scorecards, corrective actions, score decay, contract/vendor risk linkage. |
| Fraud/integrity | Fraud flags, exception reports, vendor risk score, red flag services | Strong direction. Needs scheduled detection, configurable rules, investigation workflow, conflict-of-interest declarations. |
| Reports/dashboard | Operational, project-control, executive, procurement health, export | Partial to good. Needs dedicated analytics model, data quality metrics, drill-down, subscriptions, and benchmark/classification. |
| Audit logs | Search/export audit, audit middleware, reject modification | Good. Needs tamper-evident storage, retention policy, SIEM export, audit hash chain. |
| Files | Upload/download/version endpoints, object storage support | Good base. Needs real malware scanning, file classification, retention/legal hold, signed download rules. |
| Notifications | List, read/read-all, preferences | Good base. Needs email/SMS/Teams/WhatsApp adapters, escalation, digest, event subscriptions. |
| Worker/background jobs | Worker task definitions and handlers | Early foundation. Needs production scheduling, retries, dead-letter queues, and operational dashboard. |

### 3.2 Business Process Flow in Current App

The implemented process can be described as:

1. **Project and budget setup**
   - Create project.
   - Define WBS and cost codes.
   - Upload budget lines.
   - Lock budgets.
   - Request and approve budget revisions.

2. **Supplier onboarding**
   - Vendor registers.
   - Vendor verifies email.
   - Vendor completes profile, contacts, bank accounts, and documents.
   - Internal reviewer verifies documents/bank accounts.
   - Vendor status moves through submission/review/registration.
   - Vendor catalog is submitted and approved.

3. **Procurement planning**
   - Internal user creates procurement plan and packages.
   - Budget allocation/roadmap/checks support planning.
   - Plan approval finalizes planned procurement packages.

4. **Request to source**
   - User creates PR with line items and budget context.
   - PR is submitted and approved/rejected.
   - RFQ is created from demand/package/PR context.
   - Vendors are invited.
   - RFQ is published.
   - Clarifications and addenda are managed.

5. **Bid and evaluation**
   - Vendor submits/updates/withdraws bid.
   - Technical and commercial evaluation are captured.
   - Normalization adjustments are added.
   - Ranking/comparative statement supports award.

6. **Order and contract**
   - PO is created, issued, and acknowledged.
   - Contract is created.
   - Milestones and variation orders are tracked.
   - Variation orders can be approved/rejected.

7. **Delivery and invoice**
   - GRN records receiving.
   - Progress claims are created, verified, and approved.
   - Invoice is submitted.
   - Matching is triggered.
   - Finance verifies invoice.
   - Payment status progresses.

8. **Performance, control, and reporting**
   - Vendor performance is reviewed.
   - Fraud flags/exceptions are generated/read.
   - Reports and dashboards summarize operational/project/executive health.
   - Audit logs track system actions.

## 4. Gap Analysis Against Best Practice

### 4.1 Business Process Gap Matrix

| Process area | Best-practice expectation | Current app | Gap severity | Recommended direction |
|---|---|---|---|---|
| Demand intake | Single front door for all requests, guided forms, category routing, policy questions, AI-assisted request capture | PR form exists, but intake is mostly manual and PR-centric | High | Add guided intake layer before PR/RFQ with request types, triage, policy prompts, and auto-routing. |
| Guided buying | Consumer-grade catalog/non-catalog buying, preferred suppliers, contracted items, budget/policy warnings | Catalog search and PR budget indicator exist | High | Add guided catalog buying, preferred/contracted item badges, alternative supplier/item recommendations. |
| Spend planning | Category plan, savings pipeline, demand aggregation, project/package forecast | Procurement plan/packages and roadmap exist | Medium | Add category strategy, savings target, demand aggregation across projects, package bundling recommendations. |
| Supplier registration | Self-service registration with validation, qualification, risk, compliance, workflow | Registration/profile/doc/bank review exists | Medium | Add configurable questionnaires, automatic document expiry alerts, tax/legal compliance checks, duplicate supplier checks. |
| Supplier network | Supplier portal for PO, confirmation, change, ASN/service entry, invoice, payment visibility | Vendor portal exists, but collaboration is not full network-grade | High | Extend vendor portal to transactional collaboration with PO line acknowledgements, change requests, service entries, invoice status. |
| Sourcing | Event templates, sourcing pipeline, supplier discovery, sealed bids, committees, negotiation, scenario analysis | RFQ, invites, clarifications, addenda, bids, evaluation exist | Medium/High | Add event templates, sealed bid opening, committee workflow, negotiation rounds, scenario award analysis. |
| Bid control | Time locks, bid encryption/sealing, bid opening minutes, bid bonds, compliance envelopes | Submission/update/withdraw flows exist | High for regulated procurement | Add bid lock/opening controls, evidence logs, bid bond attachment, compliance checklist, audit ceremony. |
| Evaluation | Configurable criteria/weights, consensus scoring, conflict declarations, comparative analytics | Technical/commercial evaluation, ranking, comparative statement exist | Medium | Add criteria library, evaluator assignment, consensus workflow, conflict-of-interest declaration, score change audit. |
| Approval | Configurable DoA, SLA, delegation, escalation, SoD | Matrix/delegates/SLA/pending approvals exist | Medium | Add no-code workflow builder, escalations, workflow simulation, SoD rules by object/value/project. |
| Contracts | Clause library, authoring, redlining, e-signature, obligations, renewals, contract compliance | Contract/VO/milestone basics exist | High | Add CLM module: templates, clauses, approval, signature, obligations, renewal alerts, contract-to-PO compliance. |
| Services procurement | SOW, service entry sheets, milestone acceptance, claim evidence, retention | Progress claims and GRN exist | Medium | Add SOW structure, field/service entry sheets, evidence attachments, QS/PM mobile workflows, retention release. |
| Invoicing | Automated invoice capture, e-invoice compliance, matching, exceptions, tax, payment scheduling | Invoice create/match/verify/payment status exists | High | Add AP/tax integration, e-invoice formats, OCR/email intake, exception queue, payment/remittance integration. |
| Analytics | Spend control tower, spend classification, supplier enrichment, KPI dashboards, benchmarks | Operational/project/executive dashboards exist | High | Add procurement analytics mart, UNSPSC/category classification, savings tracking, drill-downs, data quality dashboard. |
| Governance | Transparency, audit, fraud detection, SoD, integrity red flags | Audit logs, fraud flags, exception reports exist | Medium | Add configurable integrity rules, investigation workflow, conflict disclosure, tamper-evident audit, OCDS-style exports. |
| Integration | ERP/AP/GL/tax/bank/master data, APIs, webhooks, supplier network | REST API exists; integration adapters not evident | High | Add integration layer with OpenAPI, webhooks, ERP posting, master data sync, tax/e-invoice connectors. |

### 4.2 Functional Capability Gap Matrix

| Capability group | Current maturity | Details | Gap |
|---|---:|---|---|
| Project procurement controls | 4/5 | Strong WBS/cost-code/budget support, budget locking and revisions | Need deeper integration with project schedule, contract commitments, and actual cost from ERP. |
| Supplier onboarding | 3/5 | Registration, profile, docs, bank, reviews, status | Need questionnaires, risk enrichment, compliance integrations, sanctions/tax checks, duplicate detection. |
| Supplier catalog | 3/5 | Material/service catalog, bulk upload, approval/search | Need richer content validation, UNSPSC/category management, UOM/currency governance, contract price validity. |
| Procurement planning | 3/5 | Plans/packages/roadmap/budget check | Need category strategy, demand aggregation, procurement calendar heatmaps, sourcing pipeline analytics. |
| PR and approvals | 3.5/5 | PR line items, approvals, budget indicator | Need guided intake, configurable request types, policy engine, requester experience improvements. |
| RFQ and tendering | 3/5 | RFQ lifecycle, vendors, clarifications, addenda, overrides | Need sourcing templates, sealed bids, rounds, auction/optimization, bid opening controls. |
| Evaluation | 3/5 | Technical/commercial evaluation, ranking, comparative statement | Need configurable weighted scorecards, evaluator assignment, consensus, score audit, conflict declarations. |
| PO collaboration | 2.5/5 | PO issue/acknowledge | Need line-level acknowledgement, order change, delivery schedule, ASN/service entry, supplier comments. |
| Contract lifecycle | 2/5 | Contract records, milestones, VO | Need authoring, templates, clauses, redline/e-signature, obligations, renewals, contract compliance. |
| Delivery/progress claims | 3.5/5 | GRN and progress claim workflow | Need mobile evidence capture, service entry sheets, inspection checklists, retention release workflow. |
| Invoice/AP | 3/5 | Create, match, verify, payment status | Need invoice capture channels, tax/e-invoice, AP posting, exception queue, payment remittance. |
| Performance/risk | 3/5 | Performance reviews, risk score, fraud flags | Need automated risk feeds, corrective actions, risk trend, supplier segmentation, category-level performance. |
| Reports/dashboard | 2.5/5 after latest improvements | Operational/project/executive dashboards and procurement health | Need analytics data mart, drill-down, subscriptions, saved views, data quality, benchmark comparisons. |
| Audit/compliance | 3/5 | Audit logs and immutable route behavior | Need tamper-evident audit, retention policies, legal hold, SIEM, evidence packages for audits. |
| Notifications | 2.5/5 | In-app notifications and preferences | Need multi-channel delivery, escalation, digest, event subscriptions, templates. |
| Administration | 3/5 | Users, roles, permissions | Need SSO/OIDC/SAML, role templates, environment config UI, policy/rule configuration. |

### 4.3 Technical Gap Analysis

#### Architecture Strengths

- Clear domain-oriented backend modules under `backend/internal`.
- Clear feature-oriented frontend modules under `frontend/src/features`.
- Service/repository/handler layering in backend.
- React Query based data-fetching on frontend.
- Zod/schema usage in forms.
- Role and permission model already exists.
- Audit middleware exists.
- Redis cache is used for reports.
- Object storage/file versioning exists.
- Tests exist for many backend domains.
- Vendor isolation middleware exists.

#### Architecture Gaps

| Area | Current state | Gap | Recommendation |
|---|---|---|---|
| API contract | REST endpoints exist, but no visible OpenAPI spec or generated client | Frontend/backend drift has already occurred with snake/camel and report payloads | Introduce OpenAPI 3.1 as source of truth, generate TypeScript client/types, and validate responses in CI. |
| Frontend type contract | Axios interceptor adds camel aliases; hooks manually normalize many payloads | Useful but can hide contract drift and make debugging harder | Standardize API response DTOs and mapping layer per feature; reduce implicit alias reliance over time. |
| Workflow engine | Approval matrix exists, but workflows are mostly hard-coded per object | Hard to configure enterprise policies without code | Build a workflow/rule engine with conditions by object type, value, project, risk, category, vendor, and route. |
| Eventing | Worker task scaffolding exists | Domain events and async workflows are still thin | Add event outbox, job retries, dead-letter queue, scheduled fraud/report tasks, notification events. |
| Observability | Not enough evidence of metrics/tracing | Production support will be hard | Add structured request logs, OpenTelemetry traces, Prometheus metrics, alerting, and error reporting. |
| Security | JWT/RBAC exist; sanitizer exists; upload uses object storage | SSO, MFA policy, malware scanning, field encryption, and audit immutability are incomplete | Add OIDC/SAML, configurable MFA, real antivirus scanning, KMS-backed secrets, tamper-evident audit. |
| Data platform | Operational queries drive reports | Scaling analytics will be difficult | Add procurement analytics schema/materialized views or warehouse tables for spend, cycle time, supplier, risk, and budget KPIs. |
| Integration | REST API exists | ERP/AP/tax/bank/supplier network connectors missing | Add integration adapters, webhooks, idempotency keys, outbound queue, and reconciliation dashboards. |
| Testing | Backend unit tests and smoke tests exist | Need durable E2E coverage for business flows | Add Playwright E2E suite with seeded fixtures for PR-to-pay, vendor onboarding, RFQ, PO, invoice, reports. |
| Configuration | Business thresholds appear partly coded | Hard to adapt for different property companies/projects | Externalize thresholds, procurement routes, approval bands, tolerances, fraud rules, document requirements. |

### 4.4 Data and Reporting Gap Analysis

Best-practice reports should answer:

- What are we buying?
- Who are we buying from?
- Are we buying through contract/preferred suppliers?
- Are we getting competition?
- Are sourcing cycles on time?
- Are approvals and invoices stuck?
- Is spending within budget?
- Are vendors performing?
- Are there integrity risks?
- Is the data complete and reliable?

Current reports answer some of these:

- PR pending.
- RFQ active/overdue.
- Vendor response rate.
- PO pending issuance.
- Invoice pending verification.
- Document expiry count.
- Project budget metrics.
- Contract balance, VO value, retention balance.
- Invoice aging.
- Procurement by project/category.
- Direct appointment ratio.
- Single bidder ratio.
- Vendor concentration risks.
- Top vendors.
- Procurement cycle time.
- Fraud flags.

Major reporting gaps:

1. **Spend cube**
   - Need spend by project, WBS, cost code, category, vendor, contract, buyer, month, route, status, and budget type.

2. **Savings tracking**
   - Planned savings, negotiated savings, realized savings, cost avoidance, budget savings, and variance from benchmark.

3. **Contract leakage**
   - PO/invoice spend without contract.
   - Spend outside preferred supplier.
   - Price variance against catalog/contract/last purchase.

4. **Process cycle time**
   - PR creation to approval.
   - PR approval to RFQ.
   - RFQ publish to bid close.
   - Evaluation duration.
   - Award to PO.
   - PO to GRN/service entry.
   - Invoice to payment.

5. **Supplier performance analytics**
   - On-time delivery.
   - Quality rejection rate.
   - Claim dispute rate.
   - Invoice exception rate.
   - Responsiveness.
   - Safety/HSE/document compliance.

6. **Data quality**
   - Missing WBS/cost code.
   - Missing contract reference.
   - Missing supplier category.
   - Expired vendor document.
   - Unclassified catalog items.
   - Manual overrides.

7. **OCDS-aligned transparency**
   - Planning/tender/award/contract/implementation structured export for audit, board review, or public transparency where required.

## 5. Property-Specific Process Fit

Property procurement has several needs that generic procurement apps often treat as optional:

- Project-level budgets and commitments.
- WBS and cost code governance.
- Procurement packages tied to construction schedule.
- Long-running contracts with milestones.
- Variation orders.
- Progress claims.
- Retention.
- GRN/service acceptance for site work.
- Quantity surveyor and project manager approval chains.
- Vendor HSE/insurance/legal document validity.
- Cost overrun risk reporting.

This app already supports many of these. The recommended product positioning should therefore be:

> A property-focused source-to-pay platform with project budget control, supplier lifecycle, tendering, contract/VO governance, progress claims, invoice matching, fraud monitoring, and spend analytics.

The app should avoid becoming a generic catalog-only procurement tool. The differentiator is property project control.

## 6. Detailed Enhancement Plan

### Phase 0: Stabilization and Release Readiness

Target: 1-2 sprints  
Goal: make the current feature set reliable and easier to evolve.

Implementation status as of 2026-06-01: **baseline complete**. The codebase now has route smoke coverage, CI checks, an OpenAPI route contract with a generated frontend operation client, request ID propagation, idempotent API smoke handling for repeated create/register tests, and a real file scanning adapter path using local EICAR signature detection with optional ClamAV via `EP_CLAMAV_ADDR`.

#### Functional Enhancements

- Add consistent empty/error/loading states to every menu.
- Add report and dashboard route smoke tests.
- Add form-level backend error surfacing everywhere.
- Add confirmation and success states for all create/save/update flows.
- Add seeded demo data scripts for end-to-end flows.
- Add help text/tooltips for complex procurement states.

#### Technical Enhancements

- Define OpenAPI spec for every `/api/v1` endpoint.
- Generate TypeScript API client from OpenAPI.
- Add contract tests to catch frontend/backend payload mismatches.
- Add Playwright E2E tests for:
  - vendor registration to approval,
  - project budget setup,
  - PR to approval,
  - RFQ to bid to evaluation,
  - PO to GRN to invoice to payment,
  - report dashboard loading.
- Add request ID/correlation ID middleware.
- Add centralized frontend error logging.
- Replace placeholder/noop virus scanner with real scanning adapter.
- Add CI step for `go test ./...`, `npm run build`, `npm run lint`, and E2E smoke.

#### Exit Criteria

- No blank route for any menu.
- All create/save buttons have at least one automated smoke test.
- All API DTOs are covered by generated or contract-tested types.
- Reports load under admin user with no console errors.

### Phase 1: Guided Intake and Buying Experience

Target: 2-4 sprints  
Goal: turn PR creation into a guided procurement front door.

Implementation status as of 2026-06-01: **baseline complete**. Guided intake now supports configurable request type templates, policy checks, budget/package/duplicate guidance, catalog and supplier recommendations, requester dashboard visibility, and conversion from submitted intake requests into draft or submitted purchase requests with preserved project/WBS/cost-code, policy, and audit context.

#### Functional Enhancements

- Add intake request types:
  - material purchase,
  - service/subcontract,
  - consultant/professional service,
  - emergency procurement,
  - variation-related purchase,
  - contract call-off,
  - non-catalog request.
- Add guided questions by request type.
- Add preferred catalog/supplier recommendations.
- Add budget availability and policy warning before submission.
- Add request-to-package matching.
- Add duplicate/similar request detection.
- Add requester dashboard for request status and next action.

#### Technical Enhancements

- Create `intake_requests` domain.
- Add rules table for category/request routing.
- Add reusable form schema engine for request types.
- Add recommendation service for catalog/supplier suggestions.
- Add policy-check endpoint returning warnings/blockers.

#### KPIs

- PR rework rate.
- Intake-to-PR cycle time.
- Requests using catalog/preferred supplier.
- Budget warning acceptance/override rate.

### Phase 2: Supplier Lifecycle and Supplier Collaboration

Target: 3-5 sprints  
Goal: evolve vendor portal into a collaboration portal.

Implementation status as of 2026-06-01: **phase complete**. Supplier collaboration now has persistence and API coverage for qualification templates/document rules, PO line-level acknowledgement, supplier delivery/service notices, PO-scoped communication threads, and supplier activity events/timeline. Vendor lifecycle hardening now includes duplicate candidate detection, enforced required document evidence rules by document type, expiry requirements for expiring certificates, verified bank statement evidence before bank account verification, and vendor route authorization tests. The vendor PO collaboration view exposes line responses, notices, messages, PO invoice status tracking, and activity history. Notification email delivery now uses an outbound provider abstraction with no-op development behavior and SMTP wiring via `EP_SMTP_HOST`, `EP_SMTP_PORT`, `EP_SMTP_USERNAME`, `EP_SMTP_PASSWORD`, `EP_SMTP_FROM`, and `EP_SMTP_TLS`.

#### Functional Enhancements

- Add supplier qualification questionnaires.
- Add required document rules by category/vendor type.
- Add supplier duplicate detection.
- Add bank account verification workflow with stronger controls.
- Add PO line-level acknowledgement:
  - accept,
  - reject,
  - propose change,
  - confirm delivery/service date.
- Add supplier service entry / delivery notice.
- Add supplier invoice status tracking.
- Add supplier communication thread per RFQ/PO/contract/invoice.
- Add notification email templates for supplier actions.

#### Technical Enhancements

- Add supplier collaboration event model.
- Add vendor portal route-level authorization tests.
- Add file evidence rules by document type.
- Add supplier activity timeline.
- Add outbound email provider abstraction.

#### KPIs

- Supplier onboarding cycle time.
- Supplier document completeness.
- PO acknowledgement cycle time.
- Supplier response rate by RFQ/category.
- Invoice exception rate by supplier.

### Phase 3: Strategic Sourcing Maturity

Target: 4-6 sprints  
Goal: make RFQ/tendering closer to SAP Ariba/Coupa strategic sourcing.

Implementation status as of 2026-06-01: **phase complete**. The platform now has a `sourcing_events` abstraction over RFQ, seeded sourcing event templates, sourcing pipeline stages, event team and committee roles, configurable technical/commercial criteria, evaluator assignments, conflict-of-interest declarations, sealed bid opening minutes with tamper-evident audit hashes, negotiation/BAFO rounds, award scenario computation, award recommendation records, and an internal Strategic Sourcing workspace. Existing RFQ/bid/evaluation capabilities provide the underlying sealed bid price concealment, bid deadline controls, two-envelope evaluation, addendums, overrides, bid revisions, ranking, and comparative statement behavior.

#### Functional Enhancements

- Add sourcing event templates.
- Add sourcing pipeline and opportunity intake.
- Add event team and committee roles.
- Add evaluator assignment.
- Add configurable criteria/weights.
- Add sealed bid controls:
  - bid lock after deadline,
  - opening ceremony,
  - bid opening minutes,
  - tamper-evident bid audit,
  - late bid policy.
- Add negotiation rounds.
- Add best-and-final-offer support.
- Add award scenarios:
  - lowest evaluated price,
  - split award,
  - technical pass/fail,
  - weighted score,
  - preferred vendor,
  - budget-constrained award.
- Add award recommendation workflow.

#### Technical Enhancements

- Add `sourcing_events` abstraction over RFQ.
- Add criteria library tables.
- Add bid encryption/sealing support for high-control events.
- Add award scenario computation service.
- Add evaluator conflict-of-interest declaration.

#### KPIs

- Sourcing cycle time.
- Average bids per RFQ.
- Single-bid event ratio.
- Savings versus budget/benchmark.
- Direct appointment ratio.
- Fewer-vendor override rate.

### Phase 4: Contract Lifecycle Management

Target: 4-8 sprints  
Goal: convert contract records into controlled CLM.

Status: phase complete as of 2026-06-01. Implemented a dedicated CLM layer around existing contracts with contract request intake from awards, route/category templates, clause library metadata, generated/versioned documents, review/redline records, e-signature provider abstraction, obligation register, guarantee tracking, expiry dashboard metrics, compliance checks for PR/PO/invoice usage, and variation order impact assessment.

#### Functional Enhancements

- Add contract request from award.
- Add contract templates by procurement route/category.
- Add clause library.
- Add document generation.
- Add review/redline workflow.
- Add approval and e-signature integration.
- Add contract obligation register.
- Add renewal/expiry alerts.
- Add insurance/bond/guarantee tracking.
- Add contract compliance check in PR/PO:
  - price,
  - supplier,
  - category,
  - validity period,
  - budget,
  - milestone.
- Add variation order impact analysis:
  - budget impact,
  - schedule impact,
  - cumulative VO percentage,
  - approval threshold.

#### Technical Enhancements

- Add document template engine.
- Add versioned contract documents.
- Add clause metadata and approval history.
- Add e-signature provider abstraction.
- Add obligation scheduler.
- Add contract compliance service callable by PR/PO/invoice.

#### KPIs

- Contract cycle time.
- Contract leakage rate.
- Expiring contracts within 30/60/90 days.
- VO value as percentage of original contract.
- Obligations overdue.

### Phase 5: Finance, ERP, Tax, and Payment Integration

Target: 4-8 sprints  
Goal: make procure-to-pay financially complete.

Status: phase complete as of 2026-06-01. Implemented finance integration as a dedicated layer around invoices with GL/accounting distributions, tax and withholding details, credit/debit adjustment notes, configurable tolerances, AP posting records with idempotency keys, ERP connector abstraction, payment proposals, payment runs, supplier-visible remittances, invoice exception workbench, integration audit/outbox events, and finance KPI dashboard metrics.

#### Functional Enhancements

- Add GL/accounting distribution per line.
- Add tax code and withholding tax fields.
- Add AP posting status.
- Add payment proposal/payment run integration.
- Add payment remittance visibility for suppliers.
- Add credit note/debit note support.
- Add non-PO invoice policy if business requires it.
- Add invoice exception workbench.
- Add tolerance configuration:
  - quantity,
  - price,
  - tax,
  - freight,
  - retention,
  - progress claim.

#### Technical Enhancements

- Add ERP connector interface.
- Add idempotency keys for outbound postings.
- Add integration audit and retry dashboard.
- Add event outbox for financial postings.
- Add reconciliation jobs between app and ERP/AP.

#### KPIs

- Touchless invoice rate.
- Match exception rate.
- Invoice approval cycle time.
- Payment-on-time rate.
- Duplicate invoice prevented.
- AP posting failure rate.

### Phase 6: Spend Control Tower and Governance Analytics

Target: 4-8 sprints  
Goal: create enterprise-grade spend/reporting layer.

Status: phase complete as of 2026-06-01. Implemented a dedicated governance analytics layer with spend cube materialized view, category/UNSPSC classification governance, savings pipeline, supplier concentration and spend-under-contract KPIs, data-quality score, saved report views, scheduled report delivery metadata, async export jobs for OCDS/spend-cube exports, analytics refresh endpoint, and fraud red-flag investigation board.

#### Functional Enhancements

- Add spend cube:
  - project,
  - WBS,
  - cost code,
  - category,
  - supplier,
  - contract,
  - buyer,
  - route,
  - month,
  - status.
- Add category classification and UNSPSC governance.
- Add savings pipeline:
  - identified,
  - negotiated,
  - awarded,
  - realized.
- Add supplier concentration dashboards.
- Add process cycle-time dashboards.
- Add data-quality dashboard.
- Add custom saved report views.
- Add scheduled report delivery.
- Add OCDS-aligned export for planning/tender/award/contract/implementation records.
- Add fraud red-flag investigation board.

#### Technical Enhancements

- Add analytics schema/materialized views.
- Add report refresh jobs.
- Add query performance monitoring.
- Add dashboard drill-down APIs.
- Add export worker instead of synchronous export for large reports.
- Add row-level security for sensitive analytics.

#### KPIs

- Classified spend percentage.
- Spend under contract.
- Spend under preferred supplier.
- Savings realized.
- Data completeness score.
- Red flags by severity/status.

### Phase 7: Enterprise Platform Hardening

Target: continuous  
Goal: make the app production-ready for multi-project enterprise use.

Status: phase complete as of 2026-06-01. Implemented an enterprise hardening layer with organization/company hierarchy records, user organization assignment schema, platform security/integration settings, OIDC/SAML identity provider metadata, SIEM audit event queue, audit hash anchor registry, backup/restore runbooks, disaster recovery exercise records, an internal Enterprise Hardening admin workspace, OpenAPI coverage, route smoke coverage, and Redis-backed API rate limiting wired into the server middleware stack.

#### Functional Enhancements

- SSO login.
- Organization/company hierarchy.
- Delegation calendar and out-of-office.
- Mobile-optimized approvals/receiving.
- User activity monitoring.
- Admin configuration UI.

#### Technical Enhancements

- OIDC/SAML integration.
- ABAC/RBAC hybrid authorization.
- Multi-company/tenant partitioning if needed.
- Database performance indexes and query plans.
- Backup/restore runbooks.
- Disaster recovery plan.
- Audit hash chain.
- SIEM integration.
- Infrastructure-as-code.
- Environment-specific configuration management.
- Rate limiting and API abuse controls.
- Security scanning and dependency monitoring.

## 7. Recommended Target Architecture

### 7.1 Application Layers

1. **Frontend**
   - React feature modules.
   - Generated API client.
   - Route-level error boundaries.
   - E2E test selectors.
   - Strong empty/loading/error states.

2. **Backend API**
   - Go services by domain.
   - REST API with OpenAPI.
   - Validation and DTO mapping.
   - RBAC/ABAC policy middleware.
   - Idempotency middleware for mutations.

3. **Workflow and Rules**
   - Approval/routing rules.
   - Procurement policy checks.
   - Matching tolerances.
   - Fraud/integrity rules.
   - Notification rules.

4. **Domain Events**
   - Outbox table.
   - Worker processing.
   - Retries/dead-letter queue.
   - Integration event audit.

Implementation status as of 2026-06-02: **foundation complete**. Added a workflow automation and domain-event backbone with configurable workflow rule sets/rules, domain event outbox, event subscriptions, processing attempts, dead-letter queue records, backend automation APIs, OpenAPI coverage, and an internal Workflow Automation workspace for operational visibility and seed configuration.

5. **Data and Analytics**
   - Operational database.
   - Analytics schema/materialized views.
   - Report cache.
   - Scheduled report exports.

Implementation status as of 2026-06-02: **foundation complete**. Added a data-platform foundation around the existing analytics layer with KPI snapshots, report cache entries, report subscriptions, data-quality findings, analytics query performance samples, benchmark metrics, backend data-platform APIs, OpenAPI coverage, and an internal Data Platform workspace for cache, subscription, quality, performance, and benchmark operations.

6. **Integrations**
   - ERP/AP/GL.
   - Tax/e-invoice.
   - Email/SMS/chat.
   - E-signature.
   - Supplier network or supplier portal.
   - Identity provider.
   - File scanning.

Implementation status as of 2026-06-02: **foundation complete**. Added a shared integration hub across the point integrations with connector registry, connector endpoints, outbound integration jobs, job attempt audit records, webhook subscriptions, master-data sync runs, supplier-network message tracking, backend integration APIs, OpenAPI coverage, and an internal Integrations workspace for connector, job, webhook, sync, and supplier-network monitoring.

### 7.2 Suggested Domain Model Additions

- `intake_requests`
- `intake_request_types`
- `policy_rules`
- `sourcing_events`
- `sourcing_event_templates`
- `evaluation_criteria_templates`
- `evaluator_assignments`
- `bid_opening_sessions`
- `award_scenarios`
- `contract_templates`
- `contract_clauses`
- `contract_obligations`
- `contract_documents`
- `supplier_qualification_templates`
- `supplier_qualification_responses`
- `supplier_collaboration_events`
- `service_entries`
- `invoice_exceptions`
- `integration_jobs`
- `domain_events`
- `analytics_refresh_jobs`
- `report_subscriptions`
- `data_quality_findings`

## 8. Priority Backlog

| Priority | Enhancement | Business value | Effort |
|---:|---|---|---|
| P0 | OpenAPI + generated frontend client | Prevents recurring frontend/backend payload mismatches | Medium |
| P0 | E2E smoke tests for all menus | Prevents blank pages and broken create/save flows | Medium |
| P0 | Real file scanning adapter | Reduces security risk for vendor uploads | Low/Medium |
| P1 | Guided intake and policy check | Improves requester adoption and compliance | High |
| P1 | Supplier PO collaboration | Reduces email/manual follow-up and improves supplier accountability | High |
| P1 | Report data mart + data quality dashboard | Turns reports into management tool, not just endpoint summaries | High |
| P1 | Contract templates, clauses, obligations | Strong property contract control and audit readiness | High |
| P2 | Sealed bid/opening controls | Improves tender integrity and regulated procurement readiness | High |
| P2 | Invoice exception workbench and tolerance config | Reduces AP bottlenecks | Medium |
| P2 | ERP/AP/GL connector | Enables financial closure and avoids duplicate manual entry | High |
| P2 | Supplier qualification templates and risk enrichment | Improves supplier governance | Medium |
| P3 | E-signature integration | Speeds contract execution | Medium |
| P3 | OCDS-style export | Improves transparency and audit reporting | Medium |
| P3 | AI recommendations for catalog/supplier/savings | Improves sourcing quality after data matures | High |

## 9. Recommended KPIs for the Future Dashboard

### Operational KPIs

- PR pending count.
- PR average approval days.
- RFQ active count.
- RFQ overdue count.
- Average bids per RFQ.
- Vendor response rate.
- PO pending issuance.
- Invoice pending verification.
- Match exception rate.
- Payment status aging.

### Project Control KPIs

- Approved budget.
- Committed cost.
- Actual cost.
- Forecast final cost.
- Available budget.
- Budget variance.
- Cost overrun risk.
- Contract balance.
- VO value and VO percentage.
- Retention balance.
- Progress claim value by status.

### Strategic Sourcing KPIs

- Spend under competitive sourcing.
- Direct appointment ratio.
- Single bidder ratio.
- Fewer-vendor override rate.
- Route override rate.
- Savings identified/awarded/realized.
- Cycle time by sourcing stage.
- Awarded value by project/category/vendor.

### Supplier KPIs

- Onboarding cycle time.
- Document completeness.
- Expiring document count.
- Vendor response rate.
- On-time delivery.
- Quality rejection rate.
- Invoice exception rate.
- Performance score trend.
- Risk score trend.
- Supplier concentration by project/category.

### Governance KPIs

- Active fraud flags.
- Exceptions by severity/status.
- Conflicts of interest declared.
- SoD violations blocked.
- Manual overrides.
- Approval SLA breaches.
- Audit events by object type.
- Data completeness score.

## 10. Final Assessment

The current app is a solid property procurement workflow foundation. It is already more specialized than many generic e-procurement demos because it includes project budgets, WBS, cost codes, contracts, variation orders, progress claims, invoice matching, performance, fraud flags, and audit logs.

However, compared with SAP Ariba, SAP Business Network, Oracle Fusion Procurement, and Coupa, it is not yet a mature enterprise source-to-pay suite. The key missing capabilities are guided intake, supplier network collaboration, strategic sourcing maturity, contract lifecycle management, ERP/AP integration, and advanced spend analytics.

The next best investment is not to add isolated screens. The next best investment is to harden the platform and connect the process end to end:

1. Stabilize API contracts and E2E tests.
2. Build guided intake and policy checks.
3. Expand supplier collaboration.
4. Mature sourcing and contract lifecycle controls.
5. Integrate finance/ERP.
6. Build a spend control tower and governance analytics layer.

Following this path will move the system from a working property procurement application to a controlled, auditable, analytics-driven property source-to-pay platform.

## 11. Research Sources

- SAP Ariba Procure-to-Pay Software: https://www.sap.com/products/spend-management/procure-to-pay-software.html
- SAP Ariba Source-to-Contract Solutions: https://www.sap.com/products/spend-management/strategic-sourcing-and-contracts.html
- SAP Business Network for Procurement: https://www.sap.com/products/business-network/procurement.html
- SAP Spend Control Tower: https://www.sap.com/products/spend-management/spend-analytics-software.html
- Oracle Fusion Cloud Procurement: https://www.oracle.com/erp/procurement/
- Coupa Source-to-Pay: https://www.coupa.com/fr/resources/coupa-source-to-pay/
- Coupa Supplier Portal documentation: https://docs.coupa.com/en/supplier-documentation/coupa-for-suppliers
- Open Contracting Data Standard: https://www.open-contracting.org/data-standard/
- OECD Integrity in Public Procurement: https://www.oecd.org/en/topics/sub-issues/integrity-in-public-procurement.html
- OECD Recommendation on Public Procurement implementation overview: https://www.oecd.org/en/publications/implementing-the-oecd-recommendation-on-public-procurement-in-oecd-and-partner-countries_02a46a58-en/full-report/overview_fab2711c.html
