# E-Procurement UI/UX Enhancement Plan

Last updated: 2026-06-02

## 0. Current Implementation Status

Completed in the current enhancement slice:

1. Added a `Purchase Workspace` route at `/purchase` as the main Goods Order workbench.
2. Combined the visible Purchase menu around the workspace while preserving direct routes for PR, RFQ, Evaluation, and PO.
3. Updated PR creation into a two-stage document flow: draft header, Product Lines with Add a Line, then Request for Approval.
4. Updated RFQ creation into a two-stage document flow: draft RFQ header, Supplier Selection, then Publish RFQ.
5. Updated RFQ detail into document-style tabs for Supplier Selection, Clarifications, Addendums, and Vendor Offers.
6. Added `/purchase` to route smoke coverage.
7. Corrected popup/modal sizing so document forms open as wide workspace modals instead of narrow dialogs.
8. Applied wide document modal behavior to PR, PO, Contract, Variation Order, Procurement Plan, Package, Budget Upload, and Progress Claim forms.
9. Enhanced the Project budget tab into a budget control workspace with overview KPIs, budget health, detailed budget line monitoring, and transfer history.
10. Added budget line creation with Budgeted, Contingency, and Unbudgeted line types so out-of-budget exposure can be tracked without inflating approved budget.
11. Added budget transfer request, audit trail, and approval/apply flow so allocation movement is controlled and traceable.
12. Extended backend budget APIs, generated OpenAPI client code, and sqlc budget queries for transfer and manual budget-line operations.
13. Preserved the existing budget revision flow by applying transfers to approved budget allocation only, not to revised budget.
14. Added a Project list budget overview for procurement director users with portfolio KPIs, budget utilization, contingency reserve, status mix, and director attention signals.
15. Added a project budget overview API that aggregates approved, committed, actual, forecast, available, contingency, and unbudgeted exposure across all projects.
16. Enhanced the Project Register table with budget control, exposure, ending-soon signal, and attention reason per project.
17. Removed fixed max-width wrappers from internal dashboard menus so operational pages use the full available workspace width.
18. Condensed the Project Register table columns so Code and Actions remain visible without desktop horizontal clipping.

Verification completed:

1. `npm run build`
2. `npm run e2e -- --reporter=line`
3. Live login and `/purchase` render smoke test.
4. Live API checks for PR, RFQ, PO, operational report, and executive report endpoints.
5. Live PR modal sizing smoke test: 1280px desktop document modal and full-width mobile modal.
6. `go test ./...`
7. `npm run openapi:generate`
8. Project budget workspace desktop and mobile Playwright smoke tests with mocked APIs.
9. Project budget add-line and transfer modal smoke tests.
10. Project list budget overview desktop and mobile Playwright smoke tests with mocked APIs.
11. Project list full-width desktop smoke test confirming Code and Actions columns render without clipping.

Research input applied:

1. Budget overview should separate original baseline, approved allocation, commitments, actuals, forecast, available budget, and variance.
2. Commitments/encumbrances should reduce available budget before actual spend is posted.
3. Budget transfers should be auditable and approval-controlled because they change allocation authority.
4. Unbudgeted work should be visible as exposure outside the approved budget, not silently merged into normal budget consumption.
5. The UI should start with overview KPIs and allow drill-down into detailed lines, exceptions, contingency, and unbudgeted exposure.

## 1. Objective

Enhance every menu in the current E-Procurement application so the UI/UX feels closer to the provided reference materials while preserving the stronger functionality already built in this repository.

The reference materials show a HashMicro/Odoo-style procurement flow:

1. Login.
2. Home / Go to System.
3. Central dashboard.
4. Purchase module.
5. Goods Order menu.
6. Purchase Request creation.
7. Add product/request lines.
8. Request for Approval.
9. RFQ creation from PR.
10. Vendor quotation and negotiation.
11. RFQ comparison.
12. Winning RFQ selection.
13. Request approval to generate PO.
14. Purchase Order view.
15. Purchase Analysis report with filters, charts, tables, print/export output.

The current app is broader than the reference system. It already has guided intake, project controls, sourcing, CLM, finance, analytics, workflow automation, integrations, audit, and vendor portal features. The enhancement should adopt the reference experience patterns, not reduce the product scope.

## 2. Target UX Principles

1. Keep the workflow visible from request to PO, invoice, and reporting.
2. Make each menu feel operational, not decorative.
3. Use dashboard cards, dense tables, status chips, workflow stages, and action buttons consistently.
4. Prefer list-detail workflows over disconnected screens.
5. Keep primary actions in predictable locations.
6. Use "Add a Line" editable grids for procurement documents with line items.
7. Use "Request for Approval" as the clear transition from draft to controlled workflow.
8. Use comparison charts and tables for vendor/RFQ decisions.
9. Provide print/export actions in reports and document detail pages.
10. Preserve current advanced enterprise capabilities while making them easier to navigate.

## 3. Global UI/UX Foundation

### 3.1 Layout Shell

Current sidebar is flat and long. Convert it into grouped navigation similar to a system module layout.

Recommended internal navigation groups:

1. Home
   - Dashboard
   - Notifications

2. Project Control
   - Projects
   - Procurement Plans
   - Guided Intake

3. Purchase / Goods Order
   - Purchase Requests
   - RFQ & Tenders
   - Strategic Sourcing
   - Evaluation
   - Approvals
   - Purchase Orders

4. Contract and Delivery
   - Contracts
   - Contract Lifecycle
   - Delivery & GRN

5. Finance
   - Invoices
   - Finance Integration

6. Supplier
   - Vendors
   - Vendor Performance

7. Reporting and Governance
   - Reports
   - Spend Control Tower
   - Audit Log

8. Administration
   - Workflow Automation
   - Data Platform
   - Integrations
   - Enterprise Hardening
   - Users & Roles

Reference behavior to adopt:

- A dark left sidebar with compact module groups.
- Active menu highlight.
- Collapsible group sections.
- A top bar with current module title, search, quick create, notification, and user menu.
- Breadcrumbs such as `Purchase / Goods Order / Purchase Requests / PRG-...`.

### 3.2 Page Template

Every menu should use the same page skeleton:

1. Page header
   - Title.
   - Short context metadata.
   - Primary action button.
   - Secondary actions: Print, Export, Refresh, More.

2. KPI strip
   - 3 to 6 compact cards.
   - Counts by status, overdue, pending approval, value, exceptions.

3. Filter/search row
   - Search input.
   - Date range.
   - Project/vendor/status filters.
   - Saved filters where useful.

4. Main work area
   - Table for list menus.
   - Form and editable line grid for creation menus.
   - Detail panel or tabs for selected records.

5. Workflow footer or side panel
   - Approval status.
   - Chatter/messages.
   - Audit timeline.
   - Attachments.

### 3.3 Shared Components To Build

Create or standardize these shared components:

- `ModuleSidebarGroup`
- `PageHeader`
- `KpiCard`
- `StatusChip`
- `WorkflowStageBar`
- `ActionToolbar`
- `DataTable`
- `TableActionMenu`
- `FilterBar`
- `DocumentFormShell`
- `DocumentLineGrid`
- `ApprovalActionBar`
- `AttachmentPanel`
- `AuditTimeline`
- `ComparisonMatrix`
- `ChartPanel`
- `PrintPreviewModal`
- `ExportMenu`

### 3.4 Visual Style Direction

Adopt the reference material's operational enterprise style:

- Dense but readable screens.
- White workspace with dark sidebar.
- Compact cards and tables.
- Clear orange/amber primary action accents for workflow transitions.
- Blue/teal for informational states.
- Green for approved/issued/paid.
- Red for rejected/blocked/overdue.
- Gray for draft/cancelled/archived.

Avoid large marketing-style sections. The first screen after login should be the working dashboard.

## 4. Menu-by-Menu Enhancement Plan

### 4.1 Login

Reference pattern:

- Simple login form.
- Brand area.
- Username/password fields.
- Login button.

Enhancements:

- Keep the current auth logic.
- Simplify visual layout to match a business system login.
- Add environment/version footer.
- Add optional quick text for vendor portal entry.
- Improve error states for invalid login, locked account, MFA required.

Acceptance criteria:

- Login remains functional.
- MFA flow remains preserved.
- User lands on the dashboard after successful login.

### 4.2 Dashboard

Reference pattern:

- Central dashboard with module cards, counts, charts, and recent records.

Enhancements:

- Add Purchase module summary cards:
  - Purchase Requests.
  - RFQs.
  - Purchase Orders.
  - Vendors.
  - Pending Approvals.
  - Reports.
- Add "Go to Purchase" and "Create PR" quick actions.
- Add recent PR/RFQ/PO table.
- Add chart for PR/RFQ/PO status distribution.
- Add procurement activity timeline.

Acceptance criteria:

- Dashboard provides an operational starting point.
- User can reach Purchase Requests, RFQ, PO, and Reports in one click.

### 4.3 Projects

Current purpose:

- Project setup, WBS, cost codes, budgets.

Reference-aligned UX:

- Treat Projects as setup context before Purchase/Goods Order.

Enhancements:

- Add project list table with quick filters: Active, Planning, Closed.
- Add project detail tabs:
  - Overview.
  - WBS.
  - Cost Codes.
  - Budget.
  - Procurement Activity.
  - Documents.
- Add KPI cards:
  - Approved Budget.
  - Committed Cost.
  - Available Budget.
  - Open PRs.
  - Open POs.
- Add action buttons: Create Project, Upload Budget, Lock Budget, Request Revision.

Acceptance criteria:

- Project controls are easier to connect to downstream PR/RFQ/PO documents.

### 4.4 Procurement Plans

Current purpose:

- Procurement plans, packages, roadmap, budget checks.

Reference-aligned UX:

- Make this feel like the planning dashboard before PR creation.

Enhancements:

- Add plan list with package count, value, status, approval state.
- Add package board/table showing route, schedule, budget, assigned buyer.
- Add "Create PR from Package" and "Create RFQ from Package" actions.
- Add visual roadmap similar to a compact timeline.
- Add package status chips and approval stage bar.

Acceptance criteria:

- Users can move from procurement planning into PR/RFQ creation naturally.

### 4.5 Guided Intake

Current purpose:

- Guided buying/intake before PR.

Reference-aligned UX:

- This should become the user-friendly front door before Purchase Request.

Enhancements:

- Use a wizard-like request form.
- Use reference-style document form layout:
  - Header fields.
  - Request detail fields.
  - Line/request section.
  - Attachments.
  - Policy warning area.
- Add "Submit Intake" and "Convert to PR" as clear workflow actions.
- Show recommendations in a right-side panel:
  - Suggested catalog.
  - Suggested vendors.
  - Similar requests.
  - Budget warning.

Acceptance criteria:

- Intake visibly connects to PR creation.
- Current policy, budget, and recommendation logic remains preserved.

### 4.6 Purchase Requests

Reference pattern:

- Goods Order / Purchase Requests list.
- Create button.
- PR form.
- Add a Line.
- Request for Approval.

Enhancements:

- Redesign list page:
  - KPI cards by Draft, Waiting Approval, Approved, RFQ Created, Closed.
  - Search and filters.
  - Table with checkbox selection.
  - Row action menu.
- Redesign create/detail form:
  - Header: PR number, project, requester, date, required date, status.
  - Form tabs: Products/Lines, Attachments, Approval, RFQ Links, Audit.
  - Editable line grid with `Add a Line`.
  - Sticky action bar: Save Draft, Request for Approval, Create RFQ.
- Add workflow stage bar:
  - Draft -> Submitted -> Approved -> RFQ -> PO -> Closed.

Acceptance criteria:

- User can create PR in the same style as the video.
- The "Request for Approval" transition is prominent.
- Line entry is table/grid based.

### 4.7 RFQ & Tenders

Reference pattern:

- Create RFQ from PR.
- Select one or more suppliers.
- Send RFQ to vendor portal.
- Receive offers.

Enhancements:

- Add RFQ dashboard cards:
  - Draft RFQs.
  - Sent RFQs.
  - Vendor Offers.
  - Pending Comparison.
  - Awarded.
- Add create RFQ form:
  - Source PR/package.
  - Vendor multi-select.
  - Bid deadline.
  - Terms.
  - Lines copied from PR.
- Add supplier selection panel with vendor status/risk/performance.
- Add action buttons:
  - Send RFQ.
  - Add Vendor.
  - Request Clarification.
  - Open Comparison.
  - Create PO.
- Add vendor response indicators in table.

Acceptance criteria:

- RFQ page mirrors the reference RFQ creation and vendor invitation flow.

### 4.8 Strategic Sourcing

Current purpose:

- Advanced sourcing events, templates, teams, criteria, negotiation, award scenarios.

Reference-aligned UX:

- Keep advanced sourcing, but visually align it to the RFQ workspace.

Enhancements:

- Use an event workspace with tabs:
  - Summary.
  - Vendors.
  - Criteria.
  - Bids.
  - Negotiation.
  - Award Scenarios.
  - Approval.
- Add pipeline stage bar.
- Add "Create from RFQ" and "Create Award Recommendation" actions.
- Show side-by-side scenario cards.

Acceptance criteria:

- Advanced sourcing feels like an extension of RFQ, not a separate abstract module.

### 4.9 Evaluation

Current purpose:

- Technical/commercial evaluation, ranking, comparative statement.

Reference pattern:

- RFQ comparison action produces comparison chart/table.

Enhancements:

- Make Evaluation default to comparison workspace.
- Add top summary:
  - RFQ number.
  - Vendors.
  - Lowest price.
  - Best score.
  - Recommended award.
- Add comparison matrix:
  - Vendor columns.
  - Technical score.
  - Commercial price.
  - Delivery.
  - Terms.
  - Rank.
- Add chart similar to reference comparison output.
- Add action: Select Winner, Request Approval, Export Comparison.

Acceptance criteria:

- User can clearly compare vendor offers and proceed to award/PO.

### 4.10 Approvals

Reference pattern:

- PR and RFQ become controlled documents through Request for Approval.

Enhancements:

- Add approval inbox with tabs:
  - My Pending.
  - Submitted by Me.
  - Delegated.
  - History.
- Add document preview side panel.
- Add approval stage bar.
- Add actions:
  - Approve.
  - Reject.
  - Request Revision.
  - Delegate.
- Add SLA and audit trail visibility.

Acceptance criteria:

- Approvers can act quickly without navigating away.
- Approval status is visible in all related document detail pages.

### 4.11 Purchase Orders

Reference pattern:

- Winning RFQ becomes PO.
- PO has list/detail views and document lines.

Enhancements:

- Redesign PO list:
  - KPI cards for Draft, Issued, Acknowledged, Partially Received, Closed.
  - Table with vendor, project, source RFQ, value, status.
- Redesign PO detail:
  - Header with PO number, vendor, project, amount, status.
  - Workflow bar: Draft -> Issued -> Acknowledged -> Received -> Invoiced -> Closed.
  - Tabs: Lines, Supplier Response, Delivery/GRN, Invoice, Attachments, Audit.
  - Actions: Issue PO, Send to Vendor, Cancel, Print PO, Export.
- Add `Purchase Order Lines` view consistent with video material.

Acceptance criteria:

- PO screen visibly follows from RFQ comparison and approval.

### 4.12 Contracts

Current purpose:

- Contracts, milestones, variation orders.

Reference-aligned UX:

- Use document workspace patterns like PO.

Enhancements:

- Add contract list with status, vendor, source PO/RFQ, value, expiry.
- Add detail tabs:
  - Overview.
  - Milestones.
  - Variation Orders.
  - Documents.
  - Approval.
  - Audit.
- Add workflow stage bar:
  - Draft -> Review -> Approved -> Active -> Closing -> Closed.
- Add actions:
  - Generate Contract.
  - Request Review.
  - Request Signature.
  - Create Variation.
  - Print.

Acceptance criteria:

- Contract screens feel like procurement document continuations.

### 4.13 Contract Lifecycle

Current purpose:

- CLM templates, clauses, redline, e-signature, obligations, guarantees.

Enhancements:

- Convert page into a CLM control workspace:
  - Requests.
  - Templates.
  - Clauses.
  - Documents.
  - Obligations.
  - Guarantees.
  - Expiring Soon.
- Add document preview and status chips.
- Add action toolbar: Generate, Review, Sign, Check Compliance.

Acceptance criteria:

- CLM advanced controls are understandable to procurement users.

### 4.14 Delivery & GRN

Current purpose:

- Goods receipt, service notice, progress claims.

Reference-aligned UX:

- Make it the post-PO receiving workspace.

Enhancements:

- Add PO-linked receiving dashboard.
- Add table for due deliveries and service entries.
- Add create GRN form:
  - PO reference.
  - Received lines.
  - Quantity accepted/rejected.
  - Evidence attachments.
  - Quality status.
- Add workflow bar:
  - PO Issued -> Supplier Notice -> Received -> Verified -> Ready for Invoice.

Acceptance criteria:

- Users can see delivery as a continuation of PO lines.

### 4.15 Invoices

Current purpose:

- Invoice submission, matching, verification, payment status.

Enhancements:

- Add invoice list with status cards:
  - Draft.
  - Submitted.
  - Match Exception.
  - Verified.
  - Paid.
- Add invoice detail tabs:
  - Header.
  - Lines.
  - Matching.
  - Payment.
  - Attachments.
  - Audit.
- Add workflow bar:
  - Submitted -> Matched -> Verified -> Posted -> Paid.
- Add actions:
  - Match.
  - Verify.
  - Send to AP.
  - Mark Paid.
  - Print.

Acceptance criteria:

- Invoice users can trace invoice back to PO and GRN.

### 4.16 Finance Integration

Current purpose:

- AP posting, tax, payment proposals, payment runs, exception workbench.

Enhancements:

- Use a finance operations dashboard:
  - AP Postings.
  - Exceptions.
  - Payment Proposals.
  - Payment Runs.
  - Integration Events.
- Add filters by status, vendor, date, project.
- Add exception detail drawer.
- Add payment run wizard.

Acceptance criteria:

- Finance module feels like back-office processing after invoice verification.

### 4.17 Vendors

Current purpose:

- Vendor onboarding, profile, documents, bank accounts, catalog.

Reference pattern:

- Vendor portal receives RFQ and submits quotation.

Enhancements:

- Add vendor list with status/risk/document completeness.
- Add vendor detail tabs:
  - Profile.
  - Contacts.
  - Bank.
  - Documents.
  - Catalog.
  - RFQs.
  - POs.
  - Performance.
  - Audit.
- Add vendor RFQ participation panel.
- Add actions:
  - Invite to RFQ.
  - Request Documents.
  - Approve Vendor.
  - Restrict Vendor.

Acceptance criteria:

- Vendor data is connected to RFQ/PO workflows.

### 4.18 Vendor Performance

Enhancements:

- Add scorecard dashboard:
  - On-time delivery.
  - Quality.
  - RFQ response.
  - Invoice exception rate.
  - Overall score.
- Add vendor performance history chart.
- Add corrective action panel.
- Add "Use in Sourcing Recommendation" indicator.

Acceptance criteria:

- Performance is usable during RFQ supplier selection.

### 4.19 Reports

Reference pattern:

- Purchase Analysis report with charts, filters, table, print output.

Enhancements:

- Add report landing tabs:
  - Purchase Analysis.
  - PR Analysis.
  - RFQ Analysis.
  - PO Analysis.
  - Vendor Analysis.
  - Invoice Analysis.
- For Purchase Analysis:
  - Date/project/vendor/category filters.
  - Bar/line/pie charts.
  - Detail table.
  - Print preview.
  - Export PDF/Excel.
- Add saved filter views.

Acceptance criteria:

- Reports visually match the reference purchase analysis material.

### 4.20 Spend Control Tower

Current purpose:

- Advanced analytics layer.

Enhancements:

- Use the same report layout as Reports but with executive KPIs.
- Add drill-down from chart to detail table.
- Add dashboard tiles:
  - Spend under contract.
  - Savings realized.
  - Supplier concentration.
  - Data quality score.
  - Red flags.
- Add export and scheduled report actions.

Acceptance criteria:

- Executive analytics are consistent with operational report UX.

### 4.21 Enterprise Hardening

Current purpose:

- SSO, organization hierarchy, security settings, SIEM, rate limiting.

Enhancements:

- Use admin console layout:
  - Security.
  - Identity.
  - Organizations.
  - Rate Limits.
  - Audit Anchors.
  - Backup/DR.
- Add status indicators and last check/run timestamps.
- Add configuration forms with clear save/apply actions.

Acceptance criteria:

- Technical admin screens are easier to scan and operate.

### 4.22 Workflow Automation

Current purpose:

- Workflow rules, events, subscriptions, processing, dead letters.

Enhancements:

- Add workflow operations dashboard:
  - Active rule sets.
  - Pending events.
  - Failed attempts.
  - Dead letters.
- Add rule set list/detail with status chips.
- Add event timeline.
- Add retry/dead-letter actions.

Acceptance criteria:

- Workflow automation is understandable as the engine behind Request for Approval and document transitions.

### 4.23 Data Platform

Current purpose:

- KPI snapshots, report cache, subscriptions, quality, performance, benchmarks.

Enhancements:

- Add data operations dashboard:
  - Snapshot freshness.
  - Cache health.
  - Data-quality findings.
  - Query performance.
  - Benchmark metrics.
- Add status chips and refresh actions.
- Add table views with filter bars.

Acceptance criteria:

- Data platform supports Reports and Control Tower in a visible way.

### 4.24 Integrations

Current purpose:

- Connector registry, jobs, webhook subscriptions, sync runs, supplier network messages.

Enhancements:

- Add integration hub layout:
  - Connectors.
  - Outbound Jobs.
  - Webhooks.
  - Master Data Sync.
  - Supplier Network Messages.
- Add connector cards with health state.
- Add job retry and inspect actions.
- Add logs drawer for failed jobs.

Acceptance criteria:

- Integrations feel like a controlled operations module.

### 4.25 Audit Log

Current purpose:

- Audit search/export.

Enhancements:

- Add audit list with filters:
  - User.
  - Object type.
  - Action.
  - Date.
  - Severity.
- Add object timeline view.
- Add export action.
- Link audit events from document detail pages.

Acceptance criteria:

- Audit is reachable both globally and from each document.

### 4.26 Users & Roles

Current purpose:

- User CRUD, role CRUD, permissions.

Enhancements:

- Split workspace tabs:
  - Users.
  - Roles.
  - Permissions.
  - Delegation.
  - Activity.
- Add role permission matrix.
- Add status and last-login columns.
- Add action menus for activate/deactivate/reset MFA.

Acceptance criteria:

- Admin can manage access without losing context.

### 4.27 Notifications

Enhancements:

- Add inbox layout:
  - All.
  - Approvals.
  - RFQs.
  - Vendor.
  - Finance.
  - System.
- Add unread counts.
- Add quick action links to source documents.
- Add preferences panel.

Acceptance criteria:

- Notifications drive users back into PR/RFQ/PO approval work.

## 5. Vendor Portal Enhancement Plan

Reference pattern:

- Vendors receive RFQs, submit quotations, negotiate, acknowledge POs, and see invoice/payment status.

Enhancements:

1. Vendor Dashboard
   - RFQ invitations.
   - Pending quotes.
   - POs awaiting acknowledgement.
   - Invoices/payment status.

2. Profile
   - Completion score.
   - Required documents.
   - Expiring documents.

3. Catalog
   - Product/service table.
   - Bulk upload.
   - Approval status.

4. RFQ Invitations
   - RFQ detail.
   - Lines.
   - Clarifications.
   - Submit quotation.
   - Revise quotation before deadline.

5. My Bids
   - Bid status and negotiation rounds.
   - Award/loss feedback where available.

6. Orders
   - PO detail.
   - Line acknowledgement.
   - Proposed change.
   - Delivery/service notice.

7. Invoices
   - Submit invoice.
   - Match status.
   - Payment/remittance status.

8. Notifications
   - RFQ deadlines.
   - PO actions.
   - Document expiry.
   - Payment updates.

Acceptance criteria:

- Vendor portal mirrors the supplier side of the RFQ/PO flow shown in the reference.

## 6. Implementation Roadmap

### Phase 1: UI Foundation and Navigation

Scope:

- Group sidebar into modules.
- Add top bar and breadcrumb improvements.
- Build shared page primitives.
- Standardize cards, status chips, action toolbar, filter bar, and table actions.

Target menus:

- Dashboard.
- Sidebar/all menus.
- Notifications.

Estimated effort:

- 1 to 2 sprints.

### Phase 2: Purchase / Goods Order Workflow

Scope:

- Redesign Purchase Requests.
- Redesign RFQ & Tenders.
- Redesign Evaluation comparison workspace.
- Redesign Purchase Orders.
- Add reference-style workflow stage bars.
- Add `Add a Line` editable grids where needed.
- Add Request for Approval action prominence.

Target menus:

- Guided Intake.
- Purchase Requests.
- RFQ & Tenders.
- Evaluation.
- Approvals.
- Purchase Orders.

Estimated effort:

- 3 to 5 sprints.

### Phase 3: Supplier and Vendor Portal

Scope:

- Improve internal vendor screens.
- Improve supplier RFQ/bid/PO screens.
- Add vendor-facing dashboard and quote workflow improvements.

Target menus:

- Vendors.
- Vendor Performance.
- Vendor Portal Dashboard.
- Vendor Portal RFQ.
- Vendor Portal Orders.
- Vendor Portal Invoices.

Estimated effort:

- 2 to 4 sprints.

### Phase 4: Contract, Delivery, Invoice, Finance

Scope:

- Apply same document workspace pattern after PO.
- Improve contract, delivery, invoice, and finance screens.
- Add print/export where document outputs are expected.

Target menus:

- Contracts.
- CLM.
- Delivery & GRN.
- Invoices.
- Finance Integration.

Estimated effort:

- 3 to 5 sprints.

### Phase 5: Reporting and Analytics

Scope:

- Build Purchase Analysis report similar to material.
- Add chart/table/filter/print/export structure.
- Align Control Tower with report design.

Target menus:

- Reports.
- Spend Control Tower.
- Data Platform.

Estimated effort:

- 2 to 4 sprints.

### Phase 6: Admin, Governance, and Operations

Scope:

- Standardize admin module UX.
- Improve audit, workflow, integration, platform, users, and roles screens.

Target menus:

- Audit Log.
- Workflow Automation.
- Integrations.
- Enterprise Hardening.
- Users & Roles.

Estimated effort:

- 2 to 4 sprints.

## 7. Priority Backlog

### P0

- Group sidebar by modules and add breadcrumbs.
- Standardize page headers, KPI cards, status chips, and action toolbars.
- Redesign Purchase Request list/detail/create around Add a Line and Request for Approval.
- Redesign RFQ creation and vendor selection.
- Redesign RFQ comparison workspace.
- Redesign Purchase Order detail with workflow stage bar.

### P1

- Redesign Reports with Purchase Analysis chart/table/export.
- Improve Vendor Portal RFQ and PO workflows.
- Add document print/export actions for PR, RFQ comparison, PO, and reports.
- Improve approval inbox and document preview.

### P2

- Apply document workspace pattern to Contracts, Delivery, Invoices, and Finance.
- Align Strategic Sourcing and CLM advanced screens with core purchase workflow.
- Improve Data Platform, Integrations, Workflow Automation, and Enterprise Hardening as operations consoles.

## 8. Success Metrics

Track these before and after the UI/UX enhancement:

- Time to create PR.
- Time from PR approval to RFQ creation.
- Time to compare vendor quotations.
- Time from winning RFQ to PO issue.
- Number of clicks from dashboard to Create PR.
- Number of clicks from PR to RFQ comparison.
- User error rate on line item entry.
- Approval turnaround time.
- Vendor RFQ response completion rate.
- Report export usage.

## 9. Non-Goals

- Do not remove current enterprise capabilities.
- Do not copy HashMicro branding or proprietary visual identity.
- Do not change API contracts unless needed for confirmed UX behavior.
- Do not weaken permission, approval, audit, fraud, budget, or validation rules.
- Do not make screens less dense if the workflow needs operational scanning.

## 10. Recommended First Implementation Slice

Start with a focused purchase workflow slice because it matches the provided materials most closely:

1. Sidebar grouping and top-bar breadcrumbs.
2. Dashboard quick cards for Purchase module.
3. Purchase Request list and detail redesign.
4. RFQ creation and supplier selection redesign.
5. Evaluation comparison redesign.
6. Purchase Order detail redesign.
7. Reports Purchase Analysis redesign.

This gives users the same practical workflow as the videos: PR creation, approval, RFQ, comparison, PO, and reporting. After that, extend the same layout and component patterns to every remaining menu.
