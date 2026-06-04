import { Badge } from '@/components/ui';
import type { Vendor, VendorStatus } from '../types';

type BadgeVariant = 'default' | 'success' | 'warning' | 'danger' | 'info';
type StatusIcon = 'clock' | 'review' | 'check' | 'alert';

interface StatusContent {
  title: string;
  statusLabel: string;
  badgeVariant: BadgeVariant;
  icon: StatusIcon;
  summary: string;
  nextSteps: readonly string[];
  vendorActions: readonly string[];
  notice: string;
}

const VENDOR_STATUS_CONTENT: Record<VendorStatus, StatusContent> = {
  draft: {
    title: 'Registration In Progress',
    statusLabel: 'Draft',
    badgeVariant: 'default',
    icon: 'clock',
    summary: 'Complete the required company profile, contacts, bank account, and document sections before submitting.',
    nextSteps: [
      'Finish the required registration sections.',
      'Upload NIB, NPWP, and Bank Statement documents.',
      'Review your information and submit it for procurement review.',
    ],
    vendorActions: [
      'Keep all company identifiers consistent across uploaded documents.',
      'Make sure your contact and finance details are current.',
    ],
    notice: 'Your profile has not entered the review queue yet.',
  },
  submitted: {
    title: 'Registration Submitted',
    statusLabel: 'Submitted',
    badgeVariant: 'info',
    icon: 'clock',
    summary: 'Your registration has been received and is waiting for the procurement team to start review.',
    nextSteps: [
      'Completeness check for profile, contact, bank account, and required documents.',
      'Document verification for NIB, NPWP, and Bank Statement evidence.',
      'Review outcome notification when the team approves the registration or asks for corrections.',
    ],
    vendorActions: [
      'No further action is required unless the review team contacts you.',
      'Monitor your company email for review updates or correction requests.',
      'Prepare updated documents in case a reviewer requests clarification.',
    ],
    notice: 'If corrections are required, the registration will be reopened so you can update the affected sections.',
  },
  under_review: {
    title: 'Registration Under Review',
    statusLabel: 'Under Review',
    badgeVariant: 'warning',
    icon: 'review',
    summary: 'The procurement team is actively reviewing your vendor profile and submitted evidence.',
    nextSteps: [
      'Reviewer checks the company profile and legal identifiers.',
      'Reviewer verifies uploaded documents and bank account ownership evidence.',
      'Final vendor status is assigned after review is complete.',
    ],
    vendorActions: [
      'Wait for the review outcome before making changes.',
      'Respond promptly if the procurement team asks for additional information.',
      'Keep your finance and sales contacts available for follow-up questions.',
    ],
    notice: 'Editing is limited while the registration is under review.',
  },
  registered: {
    title: 'Registration Approved',
    statusLabel: 'Registered',
    badgeVariant: 'success',
    icon: 'check',
    summary: 'Your vendor record is active in the procurement system.',
    nextSteps: [
      'Your profile can be used by procurement teams during sourcing and supplier selection.',
      'Further qualification may be performed before preferred supplier status is granted.',
      'You may receive RFQ or sourcing invitations when relevant opportunities are available.',
    ],
    vendorActions: [
      'Keep company contacts and bank account information current.',
      'Maintain catalog information when requested by the procurement team.',
      'Monitor notifications and company email for sourcing activity.',
    ],
    notice: 'Approved registration does not guarantee award or invitation to every procurement event.',
  },
  qualified: {
    title: 'Vendor Qualified',
    statusLabel: 'Qualified',
    badgeVariant: 'success',
    icon: 'check',
    summary: 'Your vendor profile has passed qualification checks for eligible procurement activity.',
    nextSteps: [
      'Procurement teams can shortlist your company for matching sourcing needs.',
      'Performance, compliance, and risk information may be reviewed periodically.',
      'Your status may be updated as business requirements change.',
    ],
    vendorActions: [
      'Keep compliance documents current before they expire.',
      'Maintain responsive commercial and technical contacts.',
      'Monitor RFQ, order, and invoice communications through the usual procurement channels.',
    ],
    notice: 'Qualification status may change if documents expire or review findings require follow-up.',
  },
  preferred: {
    title: 'Preferred Vendor',
    statusLabel: 'Preferred',
    badgeVariant: 'success',
    icon: 'check',
    summary: 'Your vendor profile is marked as preferred for applicable procurement categories.',
    nextSteps: [
      'Procurement teams may prioritize your company for relevant sourcing needs.',
      'Performance and compliance history remain part of ongoing supplier management.',
      'Category alignment can be reviewed as business needs change.',
    ],
    vendorActions: [
      'Keep catalog, compliance, and contact information accurate.',
      'Respond to sourcing and order activity within agreed timelines.',
      'Maintain the service levels expected for preferred vendors.',
    ],
    notice: 'Preferred status is subject to ongoing performance and compliance review.',
  },
  restricted: {
    title: 'Vendor Restricted',
    statusLabel: 'Restricted',
    badgeVariant: 'danger',
    icon: 'alert',
    summary: 'Your vendor access is restricted while procurement resolves compliance, risk, or review findings.',
    nextSteps: [
      'Procurement reviews the restriction reason and required remediation.',
      'The team may request clarification, updated documents, or corrective action.',
      'Status can be restored only after the restriction is resolved.',
    ],
    vendorActions: [
      'Contact your procurement representative for the restriction reason.',
      'Prepare supporting documents requested by the review team.',
      'Avoid submitting duplicate registrations for the same company.',
    ],
    notice: 'Restricted vendors may be excluded from new procurement activity.',
  },
  suspended: {
    title: 'Vendor Suspended',
    statusLabel: 'Suspended',
    badgeVariant: 'danger',
    icon: 'alert',
    summary: 'Your vendor profile is suspended and procurement activity may be paused.',
    nextSteps: [
      'Procurement reviews the suspension reason and required resolution.',
      'Relevant internal stakeholders determine whether activity can resume.',
      'Status is updated after remediation or management decision.',
    ],
    vendorActions: [
      'Follow the instructions provided by your procurement representative.',
      'Provide requested corrective evidence as soon as possible.',
      'Keep company contacts reachable for clarification.',
    ],
    notice: 'Suspension limits vendor participation until the issue is resolved.',
  },
  blacklisted: {
    title: 'Vendor Blacklisted',
    statusLabel: 'Blacklisted',
    badgeVariant: 'danger',
    icon: 'alert',
    summary: 'Your vendor profile is blocked from procurement participation.',
    nextSteps: [
      'Procurement records the decision and related governance notes.',
      'Participation remains blocked unless the decision is formally reviewed.',
      'Any appeal or remediation path must be handled outside this portal.',
    ],
    vendorActions: [
      'Contact your procurement representative for formal guidance.',
      'Do not create duplicate company registrations.',
      'Keep any required supporting evidence ready for governance review.',
    ],
    notice: 'Blacklisted vendors cannot participate in procurement events through this portal.',
  },
};

interface VendorRegistrationStatusProps {
  vendor: Vendor;
}

export function VendorRegistrationStatus({ vendor }: VendorRegistrationStatusProps) {
  const content = VENDOR_STATUS_CONTENT[vendor.status];

  return (
    <section className="mx-auto max-w-4xl space-y-6">
      <div className="rounded-lg border border-secondary-200 bg-white p-6 shadow-sm">
        <div className="flex flex-col gap-4 sm:flex-row sm:items-start sm:justify-between">
          <div className="flex gap-4">
            <div className="flex h-12 w-12 shrink-0 items-center justify-center rounded-full bg-primary-50 text-primary-700">
              <StatusIconGlyph icon={content.icon} />
            </div>
            <div>
              <div className="flex flex-wrap items-center gap-2">
                <h2 className="text-xl font-semibold text-secondary-900">{content.title}</h2>
                <Badge variant={content.badgeVariant}>{content.statusLabel}</Badge>
              </div>
              <p className="mt-2 max-w-2xl text-sm text-secondary-600">{content.summary}</p>
            </div>
          </div>
        </div>

        <dl className="mt-6 grid gap-3 border-t border-secondary-200 pt-4 text-sm sm:grid-cols-3">
          <div>
            <dt className="font-medium text-secondary-500">Company</dt>
            <dd className="mt-1 text-secondary-900">{vendor.vendorName}</dd>
          </div>
          <div>
            <dt className="font-medium text-secondary-500">Notification Email</dt>
            <dd className="mt-1 break-words text-secondary-900">{vendor.companyEmail}</dd>
          </div>
          <div>
            <dt className="font-medium text-secondary-500">Last Status Update</dt>
            <dd className="mt-1 text-secondary-900">{formatDate(vendor.updatedAt)}</dd>
          </div>
        </dl>
      </div>

      <div className="grid gap-4 md:grid-cols-2">
        <StatusInfoPanel title="What Happens Next" items={content.nextSteps} />
        <StatusInfoPanel title="What You Can Do Now" items={content.vendorActions} />
      </div>

      <div className="rounded-md border border-blue-200 bg-blue-50 p-4">
        <p className="text-sm font-medium text-blue-900">Review Note</p>
        <p className="mt-1 text-sm text-blue-800">{content.notice}</p>
      </div>
    </section>
  );
}

function StatusInfoPanel({ title, items }: { title: string; items: readonly string[] }) {
  return (
    <div className="rounded-lg border border-secondary-200 bg-white p-5">
      <h3 className="text-sm font-semibold text-secondary-900">{title}</h3>
      <ul className="mt-3 space-y-3 text-sm text-secondary-600">
        {items.map((item) => (
          <li key={item} className="flex gap-2">
            <span className="mt-1 h-1.5 w-1.5 shrink-0 rounded-full bg-primary-500" />
            <span>{item}</span>
          </li>
        ))}
      </ul>
    </div>
  );
}

function StatusIconGlyph({ icon }: { icon: StatusIcon }) {
  if (icon === 'check') {
    return (
      <svg className="h-6 w-6" fill="none" viewBox="0 0 24 24" stroke="currentColor" strokeWidth={2} aria-hidden="true">
        <path strokeLinecap="round" strokeLinejoin="round" d="M5 13l4 4L19 7" />
      </svg>
    );
  }

  if (icon === 'alert') {
    return (
      <svg className="h-6 w-6" fill="none" viewBox="0 0 24 24" stroke="currentColor" strokeWidth={2} aria-hidden="true">
        <path strokeLinecap="round" strokeLinejoin="round" d="M12 9v4m0 4h.01M10.29 3.86 1.82 18a2 2 0 0 0 1.71 3h16.94a2 2 0 0 0 1.71-3L13.71 3.86a2 2 0 0 0-3.42 0Z" />
      </svg>
    );
  }

  if (icon === 'review') {
    return (
      <svg className="h-6 w-6" fill="none" viewBox="0 0 24 24" stroke="currentColor" strokeWidth={2} aria-hidden="true">
        <path strokeLinecap="round" strokeLinejoin="round" d="M9 12h6m-6 4h6M8 4h8l3 3v13a2 2 0 0 1-2 2H7a2 2 0 0 1-2-2V6a2 2 0 0 1 2-2h1Z" />
      </svg>
    );
  }

  return (
    <svg className="h-6 w-6" fill="none" viewBox="0 0 24 24" stroke="currentColor" strokeWidth={2} aria-hidden="true">
      <path strokeLinecap="round" strokeLinejoin="round" d="M12 6v6l4 2m6-2a10 10 0 1 1-20 0 10 10 0 0 1 20 0Z" />
    </svg>
  );
}

function formatDate(value: string): string {
  const date = new Date(value);
  if (Number.isNaN(date.getTime())) {
    return 'Not available';
  }

  return new Intl.DateTimeFormat('en', {
    dateStyle: 'medium',
    timeStyle: 'short',
  }).format(date);
}
