import { CatalogApproval } from '../components/catalog-approval';

export function CatalogApprovalPage() {
  return (
    <div className="w-full space-y-6">
      <div>
        <h1 className="text-xl font-semibold text-secondary-900">Catalog Approval</h1>
        <p className="mt-1 text-sm text-secondary-500">
          Review material and service catalog items submitted by vendors.
        </p>
      </div>

      <CatalogApproval showHeader={false} />
    </div>
  );
}
