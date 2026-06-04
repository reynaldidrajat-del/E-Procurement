# Project Structure

## Folder Layout

```
src/
  app/                          # Next.js App Router routes
    (dashboard)/                # Internal user dashboard routes
    (vendor-portal)/            # Vendor-facing portal routes
    api/                        # API route handlers
    layout.tsx
    page.tsx
  components/
    ui/                         # Generic reusable UI (buttons, inputs, modals, tables)
    shared/                     # App-wide shared components (navigation, layouts, guards)
  features/
    auth/                       # Authentication & authorization
      components/
      hooks/
      services/
      schemas/
      types/
      utils/
    users/                      # User & role management
    projects/                   # Project, WBS, cost code, budget
    vendors/                    # Vendor registration, qualification, catalog, documents
    procurement-plan/           # Procurement planning & packages
    purchase-requests/          # PR / MR creation and approval
    rfq/                        # RFQ, tender, clarification, addendum, bid management
    evaluation/                 # Technical & commercial evaluation, scoring
    approval/                   # Approval workflows, delegation of authority
    orders/                     # PO & contract management, variation orders
    delivery/                   # GRN, work progress, three-way matching
    invoices/                   # Invoice submission, verification, payment tracking
    vendor-performance/         # Vendor scoring & performance review
    reports/                    # Dashboards, exception reports, fraud flags
    audit/                      # Audit log & compliance
    notifications/              # Notification system
  lib/
    api/                        # API client utilities, fetch wrappers
    auth/                       # Auth helpers, session, middleware
    db/                         # Database client, migrations, seed
    utils/                      # Cross-feature utility functions
    constants/                  # App-wide constants, enums
  hooks/                        # Shared custom hooks
  providers/                    # React context providers
  types/                        # Global shared type definitions
  styles/                       # Global styles, Tailwind config extensions
```

## Placement Rules

- **Route-specific components** go near the route if not reused elsewhere
- **Feature-specific logic** goes inside `features/<feature-name>/`
- **Shared generic UI** goes in `components/ui/`
- **App-wide shared components** go in `components/shared/`
- **Schemas** live near the feature they validate
- **Services** live in the feature folder if feature-scoped; in `lib/` if cross-feature
- **Types** stay feature-local unless broadly reused, then move to `types/`
- **Utilities** go in `lib/utils/` only if truly cross-feature

## Naming Conventions

- **Files:** kebab-case (e.g., `vendor-registration-form.tsx`)
- **Components:** PascalCase (e.g., `VendorRegistrationForm`)
- **Functions/variables:** camelCase (e.g., `createPurchaseRequest`)
- **Constants:** UPPER_SNAKE_CASE (e.g., `MAX_BID_ATTACHMENTS`)
- **Hooks:** prefixed with `use` (e.g., `useVendorFilters`)
- **Types/Interfaces:** PascalCase (e.g., `RfqItem`, `VendorStatus`)

## Key Architectural Boundaries

- Internal dashboard and vendor portal are separate route groups
- Vendor-facing pages never expose internal evaluation or approval data
- Sealed bidding logic is server-only (no client access to bid prices before deadline)
- Budget validation and three-way matching are server-side domain logic
- Approval workflows are configurable via Delegation of Authority matrix
- Audit logging is cross-cutting — applied at service layer, not UI
