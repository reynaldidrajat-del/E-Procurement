# Requirements Document

## Introduction

This document defines the requirements for the **E-Procurement System** — a Project Procurement Control System for property developers and construction companies. The system manages the full procurement lifecycle from planning and vendor registration through RFQ/tender, evaluation, PO/contract, delivery, invoicing, payment, and vendor performance review. It replaces manual processes (WhatsApp, Excel, email, personal folders) with a structured, auditable, and transparent platform aligned with CIPS, RICS NRM 2, RIBA, OCDS, ISO 20400, ISO 19650, ISO 27001, and OWASP ASVS standards.

## Glossary

- **System**: The E-Procurement application as a whole
- **Vendor_Portal**: The external-facing web application for vendor self-service
- **Internal_Dashboard**: The internal-facing web application for procurement, project, and management teams
- **Auth_Module**: The authentication and authorization subsystem
- **User_Manager**: The subsystem responsible for user and role management
- **Project_Manager_Module**: The subsystem managing projects, WBS, cost codes, and budgets
- **Vendor_Manager**: The subsystem managing vendor registration, qualification, and lifecycle
- **Catalog_Manager**: The subsystem managing vendor material and service catalogs
- **PR_Module**: The subsystem handling Purchase Requests and Material Requests
- **RFQ_Module**: The subsystem managing RFQ/tender creation, invitations, clarifications, addendums, and bid management
- **Bid_Manager**: The subsystem handling bid submission, locking, and sealed bidding
- **Evaluation_Engine**: The subsystem performing technical and commercial evaluation with weighted scoring
- **Normalization_Engine**: The subsystem performing quotation normalization before comparison
- **Approval_Engine**: The subsystem managing configurable approval workflows based on Delegation of Authority
- **PO_Module**: The subsystem managing Purchase Orders
- **Contract_Module**: The subsystem managing contracts and variation orders
- **Delivery_Module**: The subsystem managing GRN, work progress claims, and three-way matching
- **Invoice_Module**: The subsystem managing invoice submission, verification, and payment tracking
- **Performance_Module**: The subsystem managing vendor performance scoring and review
- **Report_Engine**: The subsystem generating dashboards, exception reports, and analytics
- **Fraud_Engine**: The subsystem detecting fraud red flags and risk indicators
- **Audit_Logger**: The cross-cutting subsystem recording all system activities
- **Notification_Service**: The subsystem sending notifications to users
- **File_Manager**: The subsystem managing file uploads, versioning, and virus scanning
- **Budget_Validator**: The subsystem checking budget availability before PR/RFQ/PO creation
- **Three_Way_Matcher**: The subsystem matching PO/GRN/Invoice or Contract/Progress/Invoice
- **PR**: Purchase Request
- **MR**: Material Request
- **RFQ**: Request for Quotation
- **PO**: Purchase Order
- **GRN**: Goods Receipt Note
- **VO**: Variation Order
- **BoQ**: Bill of Quantities
- **BOM**: Bill of Material
- **WBS**: Work Breakdown Structure
- **DoA**: Delegation of Authority
- **RBAC**: Role-Based Access Control
- **MFA**: Multi-Factor Authentication

## Requirements

### Requirement 1: User and Role Management

**User Story:** As a Super Admin, I want to manage internal users, vendor users, roles, and permissions, so that access control is enforced across the system.

#### Acceptance Criteria

1. THE User_Manager SHALL allow creation of internal users with first name (maximum 100 characters), last name (maximum 100 characters), email, role assignment, and status (Active, Inactive, or Suspended)
2. THE User_Manager SHALL allow creation of vendor users linked to a specific vendor entity, with first name (maximum 100 characters), last name (maximum 100 characters), email, role assignment, and status (Active, Inactive, or Suspended)
3. IF a user is created or updated with an email address that already exists in the system, THEN THE User_Manager SHALL reject the operation and display an error message indicating the email is already in use
4. WHEN a role is created, THE User_Manager SHALL allow assignment of one or more permissions from the permission registry, where each permission maps to a specific system action on a specific resource
5. THE Auth_Module SHALL support RBAC with 16 internal roles and 4 external vendor roles
6. WHERE MFA is enabled, THE Auth_Module SHALL require a second authentication factor before granting login access
7. WHEN a user account is deactivated, THE Auth_Module SHALL revoke all active sessions for that user within 5 seconds
8. THE Auth_Module SHALL record login history including timestamp, IP address, and user agent for each authentication attempt
9. IF a login attempt fails more than 5 consecutive times, THEN THE Auth_Module SHALL temporarily lock the account for 15 minutes and display an error message indicating the account is locked with the remaining lockout duration
10. IF a locked account receives a login attempt before the lockout period expires, THEN THE Auth_Module SHALL reject the attempt and display an error message indicating the remaining lockout duration

### Requirement 2: Project, WBS, Cost Code, and Budget Management

**User Story:** As a Project Manager, I want to set up projects with WBS, cost codes, and budgets, so that procurement is linked to project financial controls.

#### Acceptance Criteria

1. THE Project_Manager_Module SHALL allow creation of projects with project code (maximum 20 characters, alphanumeric), name (maximum 100 characters), location, start date, end date, and status where status is one of: Draft, Active, On Hold, Completed, or Cancelled
2. THE Project_Manager_Module SHALL allow creation of hierarchical WBS codes linked to a project, supporting a maximum hierarchy depth of 5 levels
3. THE Project_Manager_Module SHALL allow creation of cost codes with category classification, where each cost code is assigned to exactly one category from the system-configured cost category list
4. WHEN a budget is uploaded, THE Project_Manager_Module SHALL validate that each budget line references an existing project, WBS, and cost code combination before linking
5. IF a budget upload contains a line with an invalid project, WBS, or cost code reference, THEN THE Project_Manager_Module SHALL reject that line, display an error message indicating the invalid reference, and continue processing remaining valid lines
6. THE Project_Manager_Module SHALL track original budget, approved budget, revised budget, committed cost, actual cost, and forecast final cost per budget line, and SHALL calculate available budget as approved budget minus committed cost
7. WHEN a baseline budget is locked, THE Project_Manager_Module SHALL prevent modifications to budget line amounts, WBS assignments, and cost code assignments until a budget revision is submitted and approved through the Approval_Engine
8. IF a budget revision is requested, THEN THE Approval_Engine SHALL route the revision through the configured approval workflow based on the Delegation of Authority matrix
9. IF a budget revision is rejected by the Approval_Engine, THEN THE Project_Manager_Module SHALL retain the existing approved budget values unchanged and notify the requester with the rejection reason

### Requirement 3: Vendor Registration and Lifecycle

**User Story:** As a Vendor Admin, I want to register my company, upload documents, and manage my profile, so that I can participate in procurement opportunities.

#### Acceptance Criteria

1. THE Vendor_Portal SHALL allow vendor self-registration with email verification, where the verification link expires after 24 hours and the vendor cannot proceed to profile completion until email is verified
2. WHEN a vendor registers, THE Vendor_Portal SHALL collect company profile including vendor name (max 200 characters), entity type, NIB, NPWP, registered address, operational address, website, company email, company phone, year established (1800 to current year), employee count (1 to 999,999), and service coverage area, where vendor name, entity type, NIB, NPWP, registered address, and company email are mandatory fields
3. THE Vendor_Portal SHALL allow vendors to add up to 20 contacts with type classification (sales, finance, technical, legal), where at least one contact is required before submission
4. THE Vendor_Portal SHALL allow vendors to add up to 5 bank account details including bank name, account number, holder name, currency, and branch, where at least one bank account is required before submission
5. THE Vendor_Portal SHALL allow vendors to upload legal and compliance documents (including NIB, NPWP, PKP, company deed, SBU, ISO certificates, HSE certificates, product certificates, principal letters, and insurance certificates) with issue date and expiry date, where each file must not exceed 10 MB and must be in PDF, JPG, or PNG format
6. WHEN a vendor submits registration data, THE Vendor_Manager SHALL validate that all mandatory profile fields, at least one contact, at least one bank account, and at least one legal document are provided, set vendor status to Submitted, and trigger internal review
7. THE Vendor_Manager SHALL support the following vendor statuses: Draft, Submitted, Under Review, Registered, Qualified, Preferred, Restricted, Suspended, Blacklisted
8. WHEN a vendor document approaches expiry (30 days before expiry date), THE Notification_Service SHALL send an expiry reminder to the vendor's registered email address
9. IF Finance rejects a bank account verification, THEN THE Vendor_Manager SHALL set the bank account verification status to Rejected, notify the vendor with the rejection reason, and prevent payment processing to that account until re-verified
10. IF Legal rejects a legal document verification, THEN THE Vendor_Manager SHALL set the document verification status to Rejected, notify the vendor with the rejection reason, and prevent vendor qualification advancement until the document is re-submitted and verified
11. IF a vendor is Suspended or Blacklisted, THEN THE RFQ_Module SHALL exclude that vendor from new RFQ invitations
12. WHILE a vendor status is Draft or Submitted, THE Vendor_Portal SHALL allow the vendor to edit all profile fields, contacts, bank accounts, and documents
13. IF a vendor submits registration data with missing mandatory fields or invalid format, THEN THE Vendor_Portal SHALL display a validation error indicating which fields require correction and retain all previously entered data

### Requirement 4: Vendor Material and Service Catalog

**User Story:** As a Vendor Sales user, I want to manage my material and service catalog, so that procurement teams can find and invite my company for relevant opportunities.

#### Acceptance Criteria

1. THE Catalog_Manager SHALL allow vendors to input materials with category, subcategory, name (maximum 200 characters), brand, specification (maximum 1000 characters), unit, and optional pricing information (indicative price, currency, and price validity period in days)
2. THE Catalog_Manager SHALL allow vendors to bulk upload catalog items using a standardized Excel or CSV template with a maximum of 500 rows per file and a maximum file size of 5 MB
3. WHEN a bulk upload is submitted, THE Catalog_Manager SHALL validate the template structure and each row against required field rules, report errors per row with field name and reason, and import all valid rows while skipping invalid rows
4. THE Catalog_Manager SHALL allow vendors to input service catalog entries with category, service name, scope description (maximum 2000 characters), experience in years, manpower capacity as a numeric value, service coverage area, and certifications
5. WHEN a catalog item is submitted, THE Catalog_Manager SHALL set status to Submitted pending procurement approval and prevent the vendor from editing the item until a decision is made
6. IF a catalog item is rejected by procurement, THEN THE Catalog_Manager SHALL set status to Rejected with a mandatory reason and allow the vendor to revise and resubmit the item
7. THE Catalog_Manager SHALL support mapping catalog items to internal categories and optionally to UNSPSC codes, where mapping is performed by procurement during the approval review
8. WHEN a procurement user searches for vendors, THE Catalog_Manager SHALL return vendors with Approved catalog items matching the query by material category, subcategory, brand, or partial keyword match against specification, sorted by relevance
9. IF a bulk upload file exceeds 500 rows or 5 MB, THEN THE Catalog_Manager SHALL reject the file and display an error message indicating the size or row limit exceeded

### Requirement 5: Procurement Planning

**User Story:** As a Procurement Manager, I want to create procurement plans linked to projects, so that procurement activities are scheduled and budgeted in advance.

#### Acceptance Criteria

1. THE System SHALL allow creation of procurement plans where project, WBS, and cost code are mandatory fields that must reference existing active records
2. WHEN a procurement plan is created, THE System SHALL require package code (maximum 50 characters), package name (maximum 200 characters), estimated budget (numeric value from 0.01 to 999,999,999,999.99 in project currency), procurement route (one of: Simple RFQ, Competitive RFQ, Technical and Commercial RFQ, Formal Tender, Two-Envelope Tender, Direct Appointment, or Emergency Purchase), RFQ level (integer from 0 to 5), and risk level (one of: Low, Medium, High, or Restricted)
3. THE System SHALL require planned RFQ date, planned PO date, and planned delivery date for each procurement package, where planned RFQ date must be earlier than planned PO date, and planned PO date must be earlier than planned delivery date
4. WHEN a procurement plan is approved, THE System SHALL lock the baseline by making package code, package name, estimated budget, procurement route, RFQ level, risk level, planned RFQ date, planned PO date, and planned delivery date read-only
5. IF a user attempts to modify any read-only field on a baselined procurement plan, THEN THE Approval_Engine SHALL route the change through a change approval workflow before applying the modification
6. WHEN a procurement plan is approved, THE System SHALL generate a procurement roadmap, package list, procurement schedule, long-lead item list (packages where planned delivery date minus planned PO date exceeds 90 calendar days), and budget allocation per package
7. IF the total estimated budget of all packages in a procurement plan exceeds the available budget for the linked cost code, THEN THE System SHALL display a warning indicating the budget overrun amount and prevent plan submission until resolved or override-approved

### Requirement 6: Purchase Request and Material Request

**User Story:** As a Project User, I want to create purchase requests linked to project budgets, so that procurement needs are formally captured and budget-checked.

#### Acceptance Criteria

1. THE PR_Module SHALL allow creation of purchase requests with project, WBS, cost code, and package selection, requiring all four fields before the PR can be saved
2. THE PR_Module SHALL allow adding line items with item code, description (maximum 500 characters), specification (maximum 2000 characters), quantity (0.01 to 999,999,999.99), unit, and estimated unit price (0.01 to 999,999,999,999.99), requiring at least 1 and no more than 200 line items per purchase request
3. THE PR_Module SHALL allow attachment of supporting documents to a purchase request, accepting PDF, DOCX, XLSX, JPG, and PNG formats, with a maximum file size of 25 MB per file and a maximum of 20 attachments per PR
4. WHEN a PR is submitted, THE Budget_Validator SHALL check budget availability by verifying that the approved budget minus the total committed cost for the selected project, WBS, and cost code is greater than or equal to the total estimated value of the PR
5. IF budget is insufficient, THEN THE PR_Module SHALL block submission, display the budget shortfall amount, and retain the PR in Draft status so the requester can revise and resubmit
6. WHEN a PR is submitted, THE PR_Module SHALL check whether each line item is linked to an approved procurement plan package for the selected project, and display a warning indicator on any unlinked items while still allowing submission
7. WHEN a PR passes budget check, THE Approval_Engine SHALL route it through the approval workflow defined in the Delegation of Authority matrix based on total estimated PR value and package risk level
8. WHEN a PR is approved, THE PR_Module SHALL set the PR status to "Approved" and make it available in the procurement queue for conversion to an RFQ by procurement staff
9. IF a PR is rejected, THEN THE PR_Module SHALL set the PR status to "Need Revision", return it to the requester with mandatory rejection remarks (minimum 10 characters, maximum 1000 characters), and allow the requester to revise and resubmit

### Requirement 7: RFQ and Tender Management

**User Story:** As Procurement Staff, I want to create and manage RFQs with configurable levels and procurement routes, so that vendor selection follows a structured and fair process.

#### Acceptance Criteria

1. THE RFQ_Module SHALL allow creation of RFQs from purchase requests that have reached "Approved" status or from procurement plan packages that have been finalized
2. THE RFQ_Module SHALL support 6 RFQ levels (L0 through L5) corresponding to project phases from feasibility to close-out
3. THE RFQ_Module SHALL enforce procurement route selection based on a configurable value-and-risk matrix that maps defined value brackets and risk ratings (low, medium, high) to one of the following routes: Simple RFQ, Competitive RFQ, Technical and Commercial RFQ, Formal Tender, Two-Envelope Tender, Direct Appointment, Emergency Purchase
4. WHEN a procurement route is Simple RFQ, THE RFQ_Module SHALL require a minimum of 2 invited vendors
5. WHEN a procurement route is Competitive RFQ, THE RFQ_Module SHALL require a minimum of 3 invited vendors
6. WHEN a procurement route is Technical and Commercial RFQ, Formal Tender, or Two-Envelope Tender, THE RFQ_Module SHALL require a minimum of 3 invited vendors
7. THE RFQ_Module SHALL capture all mandatory fields: RFQ number, project, WBS, cost code, package, title, level, route, scope of work, submission deadline, bid validity period (in calendar days, minimum 14 days), payment terms, evaluation method, technical weight, commercial weight, and clarification deadline
8. THE RFQ_Module SHALL validate that technical weight and commercial weight are each between 0 and 100 inclusive and that their sum equals exactly 100
9. THE RFQ_Module SHALL capture item-level details: item code, description, category, specification, drawing reference, quantity, unit, required delivery date, location, inclusions, and exclusions
10. WHEN an RFQ is published, THE Notification_Service SHALL send invitations to selected vendors within 5 minutes of publication
11. THE RFQ_Module SHALL allow vendors to acknowledge receipt of an RFQ invitation
12. THE RFQ_Module SHALL allow vendors to submit clarification questions before the clarification deadline
13. IF a vendor attempts to submit a clarification question after the clarification deadline, THEN THE RFQ_Module SHALL reject the submission and display a message indicating the clarification period has closed
14. WHEN a clarification is answered, THE RFQ_Module SHALL allow visibility setting as private (single vendor) or shared with all invited vendors
15. THE RFQ_Module SHALL allow procurement to issue addendums that are distributed to all invited vendors
16. IF a Direct Appointment route is selected, THEN THE RFQ_Module SHALL require a written justification of at least 50 characters and flag the RFQ for exception reporting
17. IF fewer vendors than the minimum required for the selected route are invited, THEN THE Approval_Engine SHALL require approval from a user with Procurement Manager role or above before the RFQ proceeds

### Requirement 8: Bid Submission and Sealed Bidding

**User Story:** As a Vendor Sales user, I want to submit bids before the deadline with confidence that my pricing is sealed, so that the process is fair and transparent.

#### Acceptance Criteria

1. WHILE the submission deadline has not passed, THE Bid_Manager SHALL allow vendors to save bid drafts with no limit on the number of saves
2. THE Bid_Manager SHALL allow vendors to submit bids containing: technical response, commercial response, unit prices, total price, discount percentage, tax amount, delivery time in calendar days, payment terms, warranty period in months, validity period (minimum 30 calendar days), and deviation statement — where technical response, unit prices, total price, delivery time, and validity period are mandatory fields, and submission SHALL be rejected if any mandatory field is empty
3. WHILE the submission deadline has not passed, THE Bid_Manager SHALL allow vendors to withdraw and resubmit bids, recording each withdrawal and resubmission as a separate revision
4. WHEN the submission deadline passes, THE Bid_Manager SHALL lock all submitted bids and prevent any modifications, withdrawals, or new submissions
5. WHILE sealed bidding is enabled for an RFQ, THE Bid_Manager SHALL prevent any user (including procurement) from viewing unit prices, total price, discount, and tax values before the bid opening time
6. THE Bid_Manager SHALL store all bid revisions with timestamps, submitter identity, and revision sequence number for audit purposes
7. IF a post-bid clarification is required, THEN THE Bid_Manager SHALL create a separate logged record initiated by procurement that does not modify the original sealed bid and records the clarification request, vendor response, and timestamps
8. THE Bid_Manager SHALL record the authorized submitter identity (user ID, full name, and role) and submission timestamp for each bid submission
9. IF a vendor attempts to submit a bid after the submission deadline has passed, THEN THE Bid_Manager SHALL reject the submission and display an error message indicating that the deadline has elapsed
10. WHEN a vendor successfully submits a bid, THE Bid_Manager SHALL display a submission confirmation with a unique submission reference number and the recorded submission timestamp

### Requirement 9: Technical and Commercial Evaluation

**User Story:** As a Technical Evaluator, I want to score vendor bids on technical and commercial criteria with configurable weights, so that vendor selection is objective and documented.

#### Acceptance Criteria

1. THE Evaluation_Engine SHALL allow technical evaluators to score bids on parameters: compliance to specification, experience, method statement, manpower, equipment, delivery capability, HSE compliance, warranty, quality assurance, after-sales service, document completeness, and deviation, using an integer scale of 0 to 100 per parameter
2. THE Evaluation_Engine SHALL allow commercial evaluators to score bids on parameters: total price, unit price, discount, tax, payment terms, delivery cost, lead time, retention, warranty value, commercial deviation, risk allowance, and price validity, using an integer scale of 0 to 100 per parameter
3. THE Evaluation_Engine SHALL support configurable weight allocation between technical and commercial scores per RFQ, where each weight is expressed as a percentage between 0 and 100 and the total of technical and commercial weights equals exactly 100
4. WHEN a two-envelope evaluation is configured, THE Evaluation_Engine SHALL complete technical evaluation before revealing commercial envelopes, where technical evaluation is complete when all assigned technical evaluators have submitted scores for every parameter on every bid
5. THE Normalization_Engine SHALL adjust vendor prices for missing scope items (delivery, installation, warranty, tax) by adding evaluator-entered estimated costs for each missing item before comparison
6. THE Normalization_Engine SHALL store normalized prices separately from submitted prices
7. WHEN all assigned evaluators have submitted scores for every parameter on every bid in both technical and commercial categories, THE Evaluation_Engine SHALL calculate final weighted scores and generate a vendor ranking sorted from highest to lowest total weighted score
8. THE Evaluation_Engine SHALL generate a comparative statement showing all vendor scores side by side, including each parameter score, weighted technical subtotal, weighted commercial subtotal, final weighted total score, and rank position for each vendor
9. IF an evaluator submits a score without completing all parameters for a bid, THEN THE Evaluation_Engine SHALL reject the submission and display an error message indicating which parameters remain unscored

### Requirement 10: Quotation Normalization

**User Story:** As a Quantity Surveyor, I want vendor quotations normalized to the same scope basis, so that price comparisons are fair and accurate.

#### Acceptance Criteria

1. THE Normalization_Engine SHALL present a scope comparison checklist per vendor quotation covering the following categories: missing delivery costs, installation, payment term differences, lead time variations, alternative specifications, and missing warranty, allowing the evaluator to flag which differences apply to each vendor
2. THE Normalization_Engine SHALL allow evaluators to add adjustment line items to normalize vendor prices to the RFQ scope basis, where each adjustment line item includes a description, a category from the scope comparison checklist, a positive or negative monetary value, and a mandatory justification text of at least 10 characters
3. THE Normalization_Engine SHALL calculate a normalized total price per vendor as the sum of the original submitted price plus all adjustment line items, rounded to 2 decimal places
4. THE Normalization_Engine SHALL preserve the original submitted price unchanged alongside the normalized price, and neither the evaluator nor the system shall modify the original submitted price value
5. WHEN a comparative statement is generated, THE Report_Engine SHALL display both the original submitted price and the normalized price per vendor, along with the count of adjustment line items applied to each vendor
6. IF an evaluator attempts to save a normalization adjustment without completing the mandatory justification field, THEN THE Normalization_Engine SHALL reject the save and display an error message indicating that justification is required for each adjustment

### Requirement 11: Approval Workflow and Delegation of Authority

**User Story:** As a Director, I want approval workflows to follow a configurable Delegation of Authority matrix, so that transactions are approved by the right people based on value and risk.

#### Acceptance Criteria

1. THE Approval_Engine SHALL support configurable approval matrices based on: transaction value (with configurable threshold bands defining min and max value per approval tier), project, department, cost code, risk level, procurement route, and contract type
2. THE Approval_Engine SHALL support multi-step sequential approval with configurable approver roles per step, supporting a minimum of 1 and a maximum of 10 sequential approval steps per workflow
3. THE Approval_Engine SHALL support the following approval statuses: Draft, Submitted, In Review, Need Revision, Approved, Rejected, Cancelled, Expired, Escalated
4. WHEN an approval request is submitted, THE Notification_Service SHALL send a notification to the next approver in the workflow within 60 seconds of submission
5. IF an approver does not approve, reject, or request revision within the configured SLA (configurable per approval step, default 48 hours, range 1 to 168 hours), THEN THE Approval_Engine SHALL change the request status to Escalated and notify the next-level approver
6. THE Approval_Engine SHALL apply to PR, RFQ, Award, PO, Contract, Variation Order, and Invoice objects
7. WHEN a Direct Appointment is submitted for approval, THE Approval_Engine SHALL require Procurement Manager, Legal, and Director approval in sequential order regardless of transaction value
8. IF an approver rejects a request, THEN THE Approval_Engine SHALL change the request status to Rejected, record the rejection reason provided by the approver, and notify the original submitter
9. IF an approver requests revision, THEN THE Approval_Engine SHALL change the request status to Need Revision, record the revision comments, notify the original submitter, and allow the submitter to resubmit the revised request which restarts the approval workflow from the first step
10. WHEN a designated approver is unavailable, THE Approval_Engine SHALL allow a pre-configured delegate (assigned per approver role) to act on behalf of the original approver, recording both the delegate identity and the original approver role in the approval history

### Requirement 12: Purchase Order Management

**User Story:** As Procurement Staff, I want to generate POs from awarded RFQs with all commercial terms, so that vendor commitments are formally documented.

#### Acceptance Criteria

1. WHEN an award is approved, THE PO_Module SHALL generate a purchase order in Draft status containing: auto-generated sequential PO number, project code, vendor code, RFQ reference, award reference, line items with descriptions, quantities, unit of measure, unit prices, applicable tax, total value, delivery schedule with dates and locations, payment terms, warranty period, and retention percentage
2. WHEN a PO is generated, THE PO_Module SHALL add the PO total value to the committed cost of the associated cost code in the project budget
3. WHEN a PO status changes to Issued, THE Notification_Service SHALL send a notification to the vendor through the Vendor Portal containing the PO number, project name, total value, and delivery schedule
4. THE Vendor_Portal SHALL allow vendors to view PO details and submit an acknowledgment, and THE PO_Module SHALL record the acknowledgment timestamp and update PO status from Issued to Acknowledged
5. IF a vendor has not acknowledged a PO within 5 business days of issuance, THEN THE Notification_Service SHALL send a reminder notification to the vendor and alert the Procurement Staff
6. THE PO_Module SHALL track PO status through the following sequential lifecycle: Draft, Issued, Acknowledged, Partially Delivered, Fully Delivered, Closed, Cancelled — where transitions from Draft to Issued require Procurement Staff action, from Issued to Acknowledged requires vendor acknowledgment, from Acknowledged to Partially Delivered or Fully Delivered requires a linked GRN, and Cancelled requires an authorized cancellation with reason
7. IF a PO total exceeds the approved budget for the cost code, THEN THE Budget_Validator SHALL block PO issuance, display an error message indicating the budget shortfall amount, and require budget revision approval before the PO can proceed to Issued status
8. IF a PO is cancelled after issuance, THEN THE PO_Module SHALL deduct the PO value from the committed cost of the associated cost code and notify the vendor through the Vendor Portal

### Requirement 13: Contract Management and Variation Orders

**User Story:** As a Legal reviewer, I want to manage contracts with full commercial terms and track variations, so that contractual obligations are controlled and auditable.

#### Acceptance Criteria

1. THE Contract_Module SHALL allow creation of contracts with: contract number, title, vendor, project, scope, value, type, start date, end date, milestones (each with description, due date, and deliverable), payment terms (schedule, method, and conditions), retention percentage, liquidated damages rate, defect liability period in calendar days, insurance requirements, performance bond percentage, advance payment bond percentage, change order rules, and termination clause
2. WHEN a contract is submitted for issuance, THE Contract_Module SHALL route it to the designated Legal reviewer for approval before the contract status changes to "Issued"
3. THE Contract_Module SHALL allow creation of variation orders with: VO number, contract reference, reason, scope change description, quantity change, price change, schedule impact in calendar days, and up to 20 supporting documents each not exceeding 25 MB
4. WHEN a variation order is submitted, THE Approval_Engine SHALL route it through the configured approval workflow based on the Delegation of Authority matrix
5. WHEN a variation order is approved, THE Contract_Module SHALL add the variation order price change to the current contract value and update the revised contract end date by the approved schedule impact
6. IF a variation order is rejected, THEN THE Contract_Module SHALL retain the variation order record with status "Rejected", record the rejection reason, and leave the current contract value unchanged
7. WHEN a contract milestone due date is within 14 calendar days, THE Contract_Module SHALL notify the assigned Project Manager and Contract Owner of the upcoming deadline
8. IF total approved variation order value exceeds a configurable threshold percentage (default 15%) of original contract value, THEN THE Fraud_Engine SHALL flag the contract for exception reporting and notify the designated Auditor role
9. THE Contract_Module SHALL maintain a complete audit trail of all contract and variation order status changes including timestamp, actor, previous value, and new value

### Requirement 14: Delivery, GRN, and Work Progress

**User Story:** As a Project User, I want to record goods receipts and work progress, so that deliveries are verified before invoice payment.

#### Acceptance Criteria

1. THE Delivery_Module SHALL allow creation of Goods Receipt Notes with: GRN number (auto-generated, unique per project), PO reference, vendor, project, received date, line items matching PO items, ordered quantity, received quantity, accepted quantity, rejected quantity, quality status (one of: Accepted, Accepted with Deviation, Rejected, Pending Inspection), and receiver
2. WHEN a GRN records one or more items with rejected quantity greater than zero, THE Delivery_Module SHALL require a rejection note containing: affected item reference, rejected quantity, and reason for rejection (minimum 10 characters)
3. IF the cumulative received quantity for any PO line item would exceed the ordered quantity, THEN THE Delivery_Module SHALL prevent GRN submission and display an error message indicating the maximum remaining receivable quantity
4. THE Delivery_Module SHALL allow creation of work progress claims with: claim number (auto-generated, unique per contract), contract reference, claim period (start date and end date), claimed progress percentage (0.00 to 100.00), previous cumulative progress, current progress, cumulative progress, retention percentage as defined in the contract, and itemized deductions
5. WHEN a progress claim is submitted, THE Delivery_Module SHALL require QS verification of measured volume and calculated value, followed by Project Manager approval, before the claim status changes to Approved
6. IF a progress claim would result in cumulative progress exceeding 100.00%, THEN THE Delivery_Module SHALL prevent submission and display an error message indicating the maximum claimable progress for the current period
7. THE Delivery_Module SHALL support multiple partial deliveries and partial progress claims against a single PO or contract, provided the cumulative delivered quantity does not exceed the PO ordered quantity and cumulative progress does not exceed 100.00%

### Requirement 15: Invoice and Payment with Three-Way Matching

**User Story:** As Finance, I want invoices verified through three-way matching before payment, so that payments are only made for confirmed deliveries or approved progress.

#### Acceptance Criteria

1. THE Invoice_Module SHALL allow vendors to submit invoices through the Vendor Portal with: invoice number, PO or contract reference, invoice date, value, tax invoice, and supporting documents (maximum 10 files, each no larger than 20 MB, in PDF, JPG, or PNG format)
2. WHEN an invoice is submitted for materials, THE Three_Way_Matcher SHALL verify that the invoiced quantities do not exceed GRN accepted quantities and that invoiced unit prices do not exceed PO unit prices, applying a configurable tolerance threshold (default 0% for quantities, 0% for unit prices)
3. WHEN an invoice is submitted for services, THE Three_Way_Matcher SHALL verify that the invoiced value does not exceed the cumulative approved progress value minus previously invoiced amounts for the same contract
4. IF three-way matching fails, THEN THE Invoice_Module SHALL block payment processing, set the invoice status to On Hold, and display each discrepancy with the field name, expected value, and invoiced value to Finance for resolution
5. WHEN three-way matching passes, THE Invoice_Module SHALL set the invoice status to Pending Verification and allow Finance to verify and approve the invoice for payment within 14 calendar days of submission
6. THE Invoice_Module SHALL track payment status through the following sequential states: Pending Verification, Verified, Approved for Payment, Paid, Rejected, and On Hold
7. WHEN payment status changes, THE Notification_Service SHALL notify the vendor of the updated status through the Vendor Portal notification inbox and email within 60 seconds of the status change
8. IF a vendor submits an invoice with an invoice number that already exists for the same PO or contract reference, THEN THE Invoice_Module SHALL reject the submission and display an error message indicating a duplicate invoice number
9. WHEN an invoice is submitted against a PO with partial deliveries, THE Three_Way_Matcher SHALL verify matching only against the GRN line items referenced in the invoice, allowing multiple invoices per PO provided the cumulative invoiced quantity does not exceed the total GRN accepted quantity

### Requirement 16: Vendor Performance Review

**User Story:** As a Procurement Manager, I want to score vendor performance after each engagement, so that future procurement decisions are informed by historical performance data.

#### Acceptance Criteria

1. WHEN a PO status changes to Goods Received and Accepted or a contract status changes to Work Completed and Accepted, THE Performance_Module SHALL trigger a vendor performance review and assign it to the Procurement Manager responsible for that PO or contract
2. IF a triggered performance review is not submitted within 14 calendar days of triggering, THEN THE Performance_Module SHALL send a reminder notification to the assigned reviewer and escalate to the Procurement Manager's supervisor after 7 additional calendar days
3. THE Performance_Module SHALL score vendors on six dimensions — delivery timeliness, quality compliance, document completeness, communication responsiveness, HSE compliance, and claim/dispute history — each rated on a scale of 1 to 5 (where 1 is unacceptable and 5 is excellent)
4. THE Performance_Module SHALL calculate an overall performance score per vendor per engagement as a weighted average of the six dimension scores, using configurable weights that sum to 100%, with default equal weighting (each dimension at 16.67%)
5. THE Performance_Module SHALL maintain a cumulative performance score per vendor across all engagements, calculated as the arithmetic mean of all individual engagement overall scores for that vendor
6. WHEN a vendor cumulative score falls below a configurable threshold (default: 2.5 out of 5.0, configurable within the range of 1.0 to 4.0), THE Vendor_Manager SHALL automatically change vendor status to Restricted and send a notification to the vendor and the Procurement Manager
7. THE RFQ_Module SHALL display the vendor's cumulative performance score, total number of completed engagements, and most recent engagement score when selecting vendors for RFQ invitations
8. IF a vendor's status is Restricted due to low performance score, THEN THE RFQ_Module SHALL display a visual indicator on that vendor and require Procurement Manager override approval before including the vendor in an RFQ invitation

### Requirement 17: Reporting and Dashboards

**User Story:** As Management, I want operational, project control, and executive dashboards with exception reports, so that procurement risks and performance are visible in real time.

#### Acceptance Criteria

1. THE Report_Engine SHALL provide an operational dashboard showing: PR pending count, RFQ active count, RFQ overdue count (RFQs past their submission deadline), vendor response rate as a percentage of invited vendors who submitted bids, PO pending issuance count, invoice pending verification count, and vendor document expiry status for documents expiring within 30 calendar days
2. THE Report_Engine SHALL provide a project control dashboard showing: approved budget, committed cost, actual cost, forecast final cost, budget variance, cost overrun risk value, procurement schedule variance in calendar days, contract balance, VO value, retention balance, and invoice aging grouped into brackets of 0–30, 31–60, 61–90, and over 90 calendar days
3. THE Report_Engine SHALL provide an executive dashboard showing: total procurement value by project and category, cost savings calculated as the difference between the highest evaluated bid and the awarded bid for each RFQ, direct appointment ratio as a percentage of POs issued without competitive bidding, single bidder ratio as a percentage of RFQs with only one responsive bid, vendor concentration risk flagged when a single vendor holds more than 30% of total procurement value within a project, top 10 vendors by awarded value, procurement cycle time in calendar days from PR approval to PO issuance, and fraud red flags triggered by conditions including split orders below approval threshold within 7 calendar days, duplicate invoice amounts to the same vendor within 30 days, and PO issued to a vendor with an expired qualification
4. THE Report_Engine SHALL calculate budget variance as Approved Budget minus Committed Cost
5. THE Report_Engine SHALL calculate cost overrun risk as Forecast Final Cost minus Approved Budget
6. THE Report_Engine SHALL support filtering by project, category, vendor, date range, and status across all dashboards, with date range selectable up to a maximum span of 24 months
7. THE Report_Engine SHALL support export to Excel and PDF formats, completing the export within 30 seconds for datasets up to 10,000 rows
8. WHEN dashboard data is requested, THE Report_Engine SHALL display data that is no more than 5 minutes old
9. IF an export request exceeds 10,000 rows, THEN THE Report_Engine SHALL display an error message indicating the row limit has been exceeded and prompt the user to apply additional filters
10. IF a metric cannot be calculated due to missing source data, THEN THE Report_Engine SHALL display a "data unavailable" indicator for that metric instead of showing zero or blank

### Requirement 18: Exception Reports and Fraud Detection

**User Story:** As an Auditor, I want automated exception reports and fraud red flags, so that compliance violations and suspicious patterns are detected early.

#### Acceptance Criteria

1. THE Fraud_Engine SHALL detect and flag the following fraud red flags: a vendor winning 3 or more awards on the same project within a 12-month period, a single vendor receiving more than 30% of total procurement value on a project, bid prices from 3 or more vendors varying by less than 2% from each other, same bank account registered among different vendors, same phone number or email address among different vendors, vendor registration completed within 7 calendar days before bid submission deadline, winning price within 5% below the applicable approval threshold, combined PR or PO value from the same requestor to the same vendor within 30 days exceeding the single-transaction approval threshold, a vendor receiving 3 or more direct appointments within 12 months, and scope revision issued after bid submission deadline without retender
2. THE Report_Engine SHALL generate exception reports for: RFQ with fewer than the configured minimum number of invited vendors, RFQ with only one bid submission, direct appointment without attached justification document, PO with a creation date after the documented work start date, PR with a creation date after the invoice received date, winning price exceeding the project benchmark price by more than 15%, vendor with any mandatory document expired at the time of RFQ invitation, and invoice submitted without a matching approved GRN or progress claim reference
3. WHEN a fraud red flag is detected, THE Notification_Service SHALL send an in-system notification and an email alert to the assigned Procurement Manager and Auditor within 60 minutes of detection, including the flag type, affected vendor or transaction reference, and detection timestamp
4. THE Fraud_Engine SHALL calculate vendor risk scores on a scale of 0 to 100 based on weighted parameters: legal completeness, tax compliance, financial stability, technical capability, delivery performance, quality performance, claim history, document expiry status, and concentration risk, where each parameter is scored from 0 to 100 and weights are configurable per organization with a default equal-weight distribution
5. THE Fraud_Engine SHALL classify vendors into risk levels based on calculated risk scores: Low (score 75 to 100), Medium (score 50 to 74), High (score 25 to 49), and Restricted (score 0 to 24)
6. WHEN an exception report is generated, THE Report_Engine SHALL include for each exception item: the exception type, affected entity reference, detection date, severity level, and supporting evidence data sufficient for audit review

### Requirement 19: Audit Logging

**User Story:** As an Auditor, I want a complete audit trail of all system activities, so that compliance can be verified and investigations can be conducted.

#### Acceptance Criteria

1. THE Audit_Logger SHALL record all state changes including: actor user ID, actor type, action performed, object type, object ID, before state, after state, IP address, user agent, and timestamp in UTC with millisecond precision
2. THE Audit_Logger SHALL record all approval actions with approver identity, approval decision, and remarks
3. THE Audit_Logger SHALL record all bid submissions with submitter identity, bid reference, and timestamp in UTC with millisecond precision
4. THE Audit_Logger SHALL record all login attempts (successful and failed) with IP address, user agent, and outcome status
5. THE Audit_Logger SHALL record all document version changes including document ID, previous version identifier, new version identifier, and actor identity
6. IF a non-system actor attempts to modify or delete an audit log entry, THEN THE Audit_Logger SHALL reject the operation, preserve the existing entry unchanged, and record the unauthorized attempt as a separate audit event
7. THE Audit_Logger SHALL support searching audit logs by actor, action, object type, object ID, and date range, returning results within 3 seconds for queries spanning up to 90 days and paginated in sets of no more than 100 entries per page
8. THE Audit_Logger SHALL support exporting audit logs to Excel and PDF formats for a maximum of 50,000 records per export operation, completing the export within 60 seconds
9. THE Audit_Logger SHALL retain all audit log entries for a minimum of 7 years from the date of creation

### Requirement 20: Notification System

**User Story:** As a system user, I want to receive timely notifications for actions requiring my attention, so that I can respond promptly to procurement activities.

#### Acceptance Criteria

1. WHEN an approval is pending, THE Notification_Service SHALL notify the designated approver as determined by the active Delegation of Authority matrix within 60 seconds of the approval request being created
2. WHEN an RFQ invitation is sent, THE Notification_Service SHALL notify the invited vendor within 60 seconds via the vendor's configured notification channel
3. WHEN a bid deadline is approaching, THE Notification_Service SHALL remind invited vendors who have not submitted, where the reminder period is configurable between 1 and 14 days before the deadline with a default of 3 days
4. WHEN a vendor document is expiring within 30 days, THE Notification_Service SHALL notify the vendor and procurement admin once, at the 30-day mark before expiry
5. WHEN a payment status changes, THE Notification_Service SHALL notify the vendor, indicating the previous status and the new status
6. THE Notification_Service SHALL deliver notifications via both in-app notifications and email notifications, where in-app notifications SHALL persist until the user marks them as read or dismisses them
7. THE Notification_Service SHALL allow users to configure notification preferences per event type, including enabling or disabling each channel (in-app, email) independently for each event type
8. IF a notification delivery fails via email, THEN THE Notification_Service SHALL retry delivery up to 3 times with exponential backoff and SHALL retain the notification as unread in the in-app channel
9. WHEN a user views the in-app notification list, THE Notification_Service SHALL display notifications in reverse chronological order and SHALL indicate unread count, supporting a maximum of 500 stored notifications per user with oldest read notifications archived beyond that limit
10. IF a user has disabled all notification channels for a given event type, THEN THE Notification_Service SHALL still persist the notification in-app as a fallback to ensure no actionable event is silently lost

### Requirement 21: Document and File Management

**User Story:** As a system user, I want to upload, version, and securely store documents, so that all procurement documents are centralized and traceable.

#### Acceptance Criteria

1. THE File_Manager SHALL allow file uploads with a configurable maximum file size per file, defaulting to 25 MB and supporting a configurable range of 1 MB to 100 MB
2. THE File_Manager SHALL restrict allowed file types to a configurable whitelist and SHALL reject any file whose extension or MIME type is not on the whitelist
3. WHEN a file is uploaded, THE File_Manager SHALL perform virus scanning before making the file available, and SHALL quarantine the file and mark its scan status as "infected" if a threat is detected
4. IF the virus scanning service is unavailable, THEN THE File_Manager SHALL hold the file in a "pending_scan" status and SHALL NOT make the file available for download until scanning completes successfully
5. THE File_Manager SHALL store files in S3-compatible object storage with signed URL access
6. THE File_Manager SHALL support document versioning by assigning sequential integer version numbers starting at 1, retaining all previous versions, and allowing authorized users to retrieve any prior version by version number
7. THE File_Manager SHALL store file metadata in the database: original name, stored name, path, MIME type, size, checksum, uploader, upload timestamp, and scan status
8. THE File_Manager SHALL generate signed URLs with a configurable expiration defaulting to 15 minutes and supporting a configurable range of 5 minutes to 60 minutes
9. IF a file upload exceeds the configured maximum file size or uses a disallowed file type, THEN THE File_Manager SHALL reject the upload, return an error message indicating the reason for rejection, and SHALL NOT store the file

### Requirement 22: Security and Access Control

**User Story:** As a Super Admin, I want the system to enforce security best practices, so that data is protected and access is controlled.

#### Acceptance Criteria

1. THE System SHALL enforce HTTPS for all communications
2. THE Auth_Module SHALL hash passwords using Argon2id or bcrypt
3. THE Auth_Module SHALL enforce session timeout after a configurable inactivity period with a default of 30 minutes and an allowed configuration range of 5 to 120 minutes
4. IF a user exceeds 5 failed authentication attempts within a 15-minute window, THEN THE Auth_Module SHALL lock the account for 15 minutes and return an error message indicating the account is temporarily locked
5. THE System SHALL implement CSRF protection for session-based interactions
6. THE System SHALL validate all user inputs on the server side using Zod schemas
7. THE System SHALL sanitize all user-supplied input to prevent SQL injection and XSS by rejecting or encoding any input containing executable code or query manipulation characters, and SHALL return a validation error message indicating invalid input
8. THE System SHALL set secure HTTP headers (Content-Security-Policy, X-Frame-Options, X-Content-Type-Options)
9. THE System SHALL encrypt sensitive data at rest, where sensitive data includes: passwords, bank account details, tax identification numbers, API keys, and authentication tokens
10. THE System SHALL isolate vendor data so that one vendor cannot access another vendor's data
11. THE Audit_Logger SHALL prevent audit log entries from being edited or deleted by regular users
12. THE System SHALL not store secrets in the source code repository
13. IF a security violation is detected (unauthorized data access attempt, repeated authentication failure, or CSRF token mismatch), THEN THE Audit_Logger SHALL record the event including timestamp, source IP, user identifier, and violation type within 5 seconds of occurrence

### Requirement 23: Performance and Availability

**User Story:** As a system user, I want the system to respond quickly and be available reliably, so that procurement operations are not delayed.

#### Acceptance Criteria

1. THE System SHALL render dashboard pages to interactive state within 5 seconds for data spanning 1 year, measured under a load of up to 100 concurrent active users
2. THE System SHALL return vendor search results within 3 seconds for a dataset of up to 5000 vendor records
3. THE System SHALL return RFQ list results within 3 seconds for a dataset of up to 10,000 RFQ records
4. THE System SHALL process bid submissions (validation, persistence, and confirmation response) within 5 seconds excluding file upload time
5. THE System SHALL support a minimum of 500 registered internal user accounts and 5000 registered vendor user accounts
6. THE System SHALL support 100 concurrent active users for MVP without response times exceeding the thresholds defined in criteria 1 through 4
7. THE System SHALL maintain minimum 99.5 percent uptime per calendar month for MVP, excluding scheduled maintenance windows of no more than 4 hours per month announced at least 24 hours in advance
8. THE System SHALL perform daily backups with a Recovery Point Objective (RPO) of no more than 24 hours, a Recovery Time Objective (RTO) of no more than 4 hours, and a backup retention period of at least 30 days
9. IF concurrent active users exceed 100, THEN THE System SHALL continue to serve requests with response times no greater than double the thresholds defined in criteria 1 through 4, up to a maximum of 200 concurrent active users

### Requirement 24: Budget Control Enforcement

**User Story:** As Cost Control, I want the system to enforce budget availability at every procurement stage, so that cost overruns are prevented.

#### Acceptance Criteria

1. WHEN a PR is submitted, THE Budget_Validator SHALL verify that the PR estimated value does not exceed available budget for the selected project, WBS, and cost code, and SHALL prevent submission if available budget is insufficient
2. WHEN an RFQ is created, THE Budget_Validator SHALL verify that the total estimated package value does not exceed available budget for the associated project, WBS, and cost code, and SHALL prevent creation if available budget is insufficient
3. WHEN a PO is generated, THE Budget_Validator SHALL verify that the PO total value (including all line items and applicable taxes) does not exceed available budget for the associated budget line, and SHALL prevent PO generation if available budget is insufficient
4. IF any procurement action (PR submission, RFQ creation, or PO generation) would cause committed cost to exceed the approved budget for the relevant budget line, THEN THE Budget_Validator SHALL block the action, display a notification indicating the budget shortfall amount, and require budget revision approval before the action can proceed
5. THE Budget_Validator SHALL calculate available budget as: Approved Budget minus Committed Cost, where Committed Cost equals the sum of all issued PO values plus all approved-but-not-yet-issued PR values against the same budget line
6. WHEN a PO is issued, THE Budget_Validator SHALL add the PO value to committed cost for the relevant budget line within 5 seconds of PO issuance
7. WHEN a PO is cancelled or reduced in value via amendment, THE Budget_Validator SHALL reduce committed cost for the relevant budget line by the cancelled or reduced amount within 5 seconds of the change being approved
8. WHEN multiple procurement actions target the same budget line concurrently, THE Budget_Validator SHALL process budget checks sequentially per budget line to prevent the same available budget from being allocated to more than one action

### Requirement 25: Procurement Route Enforcement

**User Story:** As a Procurement Manager, I want procurement routes enforced by value and risk matrix, so that the appropriate level of competition and oversight is applied.

#### Acceptance Criteria

1. THE RFQ_Module SHALL determine the applicable procurement route based on a configurable value-and-risk matrix that maps defined value bands (small, medium, large) against defined risk levels (low, medium, high) to one of the following routes: Simple RFQ, Competitive RFQ, Formal Tender, Two-Envelope Tender, Direct Appointment, or Emergency Purchase
2. WHEN a Simple RFQ route is selected, THE RFQ_Module SHALL enforce a minimum of 2 vendor invitations before the RFQ can be published
3. WHEN a Competitive RFQ route is selected, THE RFQ_Module SHALL enforce a minimum of 3 vendor invitations before the RFQ can be published
4. WHEN a Formal Tender route is selected, THE RFQ_Module SHALL enforce sealed bidding (vendor prices hidden until submission deadline) and require tender committee approval before award recommendation proceeds
5. WHEN a Two-Envelope Tender route is selected, THE RFQ_Module SHALL enforce separation of technical and commercial evaluation such that commercial envelopes are not accessible until technical evaluation is completed and scored
6. WHEN a Direct Appointment route is selected, THE RFQ_Module SHALL require written justification (minimum 1 character of free-text rationale), approval from Procurement Manager, Legal, and Director, and automatic audit flagging visible in the exception report
7. WHEN an Emergency Purchase route is selected, THE RFQ_Module SHALL require approval from Procurement Manager and Director, and schedule a mandatory post-review task to be completed within a configurable timeframe (default 30 calendar days from purchase date)
8. IF procurement is split to avoid approval limits, THEN THE Fraud_Engine SHALL detect and flag the split pattern, where a split is identified when two or more requisitions from the same requester, for the same project and cost code, to the same or related vendors, are created within a configurable time window (default 30 calendar days) and their cumulative value exceeds the next approval threshold
9. IF the number of available qualified vendors for a selected route is fewer than the required minimum, THEN THE RFQ_Module SHALL prevent RFQ publication and display an error message indicating the shortfall, unless a special approval override is obtained from the Procurement Manager and Director
10. WHEN a user attempts to manually override the system-determined procurement route, THE RFQ_Module SHALL require written justification and approval from the Procurement Manager, and log the override in the audit trail

### Requirement 26: Segregation of Duties

**User Story:** As an Auditor, I want segregation of duties enforced, so that no single person controls the entire procurement cycle.

#### Acceptance Criteria

1. THE System SHALL prevent the same user from both creating a purchase request and approving it within the same transaction
2. THE System SHALL prevent the same user from both evaluating bids and approving the award within the same procurement package
3. THE System SHALL prevent the same user from both issuing a PO and verifying the corresponding invoice
4. THE System SHALL prevent the same user from both registering a vendor and approving that vendor's qualification
5. WHEN a user attempts an action that conflicts with a prior action they performed on the same transaction, THE System SHALL block the action and display a message indicating the conflicting role pair and the transaction reference
6. WHEN a user delegates authority to another user, THE System SHALL apply the delegator's segregation of duties conflicts to the delegate for that transaction
7. WHEN a segregation of duties violation is blocked, THE System SHALL record an audit log entry containing the user identity, the attempted action, the conflicting prior action, and a timestamp

### Requirement 27: Data Export and Integration

**User Story:** As a Management Viewer, I want to export procurement data in standard formats, so that data can be used in external analysis tools.

#### Acceptance Criteria

1. THE System SHALL support export of tabular data to Excel (.xlsx) format with column headers matching the displayed table headings and cell data types matching the source field types (text, number, date, currency)
2. THE System SHALL support export of reports and documents to PDF format preserving the on-screen layout, charts, and tabular formatting
3. THE System SHALL provide a REST API layer following the documented API design for external system integration
4. THE System SHALL support server-side pagination with a default page size of 25 records and a maximum page size of 100 records, filtering, and sorting on all list endpoints
5. THE System SHALL version the API using URL path versioning (e.g., /api/v1)
6. IF an export request exceeds 50,000 rows for Excel or 200 pages for PDF, THEN THE System SHALL reject the request and display an error message indicating the export size limit has been exceeded
7. IF an export operation fails due to a timeout or server error, THEN THE System SHALL notify the user with an error message indicating the failure reason and preserve any filter or selection state so the user can retry without re-entering parameters
8. THE System SHALL require authentication via API key or bearer token for all REST API endpoints and return an unauthorized error response for unauthenticated requests

### Requirement 28: Technology Stack

**User Story:** As a development team, I want a clearly defined technology stack, so that all team members build on the same platform with consistent tooling.

#### Acceptance Criteria

1. THE System SHALL use React with TypeScript as the frontend framework for both the Internal Dashboard and Vendor Portal applications
2. THE System SHALL use Golang as the backend language for all API services, domain logic, and background workers
3. THE System SHALL use PostgreSQL as the primary relational database, accessible via the configured connection string stored in environment variables (host, port, database name, username, and password SHALL NOT be hardcoded in source code)
4. THE System SHALL structure the frontend using a feature-oriented folder layout with shared UI components, where Tailwind CSS is used for styling, Zod for schema validation, React Hook Form for form handling, TanStack Query for async data fetching, and TanStack Table for complex data grids
5. THE System SHALL structure the backend using a modular architecture with separate packages per domain (auth, users, projects, vendors, rfq, evaluation, approval, orders, delivery, invoices, reports, audit, notifications, files)
6. THE System SHALL use environment variables or a secrets manager for all sensitive configuration including database credentials, API keys, JWT secrets, and S3 access keys
7. THE System SHALL expose a RESTful API from the Golang backend consumed by the React frontend, with JSON as the data interchange format
8. THE System SHALL use database migrations managed through a versioned migration tool compatible with Golang (such as golang-migrate or goose) to ensure reproducible schema changes
9. THE System SHALL use Redis for session management, caching, and background job queuing
10. THE System SHALL use S3-compatible object storage for file uploads with signed URL access managed by the Golang backend
