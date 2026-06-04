interface PlanLinkageWarningProps {
  isLinked: boolean;
  warningMessage: string | undefined;
}

export function PlanLinkageWarning({ isLinked, warningMessage }: PlanLinkageWarningProps) {
  if (isLinked) {
    return (
      <div className="rounded-md bg-green-50 p-3">
        <p className="text-sm font-medium text-green-800">
          ✓ Linked to Procurement Plan
        </p>
        <p className="mt-1 text-xs text-green-600">
          This purchase request is linked to an approved procurement plan package.
        </p>
      </div>
    );
  }

  return (
    <div className="rounded-md bg-amber-50 border border-amber-200 p-3">
      <p className="text-sm font-medium text-amber-800">
        ⚠️ Not Linked to Procurement Plan
      </p>
      <p className="mt-1 text-xs text-amber-700">
        {warningMessage ??
          'This purchase request is not linked to an approved procurement plan package. Submission is allowed but items will be flagged as unlinked.'}
      </p>
    </div>
  );
}
