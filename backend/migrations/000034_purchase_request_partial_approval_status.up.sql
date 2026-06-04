-- Allow purchase requests to represent multi-step approvals.

ALTER TABLE purchase_requests
    DROP CONSTRAINT IF EXISTS purchase_requests_status_check;

ALTER TABLE purchase_requests
    ADD CONSTRAINT purchase_requests_status_check
    CHECK (status IN (
        'draft',
        'submitted',
        'partially_approved',
        'budget_checked',
        'approved',
        'rejected',
        'in_procurement',
        'completed',
        'cancelled'
    ));
