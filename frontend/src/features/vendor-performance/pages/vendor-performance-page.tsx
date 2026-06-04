import { useEffect, useMemo, useState } from 'react';
import { Badge, Card, CardHeader, CardTitle, CardContent } from '@/components/ui';
import { useVendors } from '@/features/vendors/hooks/use-vendors';
import { VendorPerformanceDashboard } from '../components/vendor-performance-dashboard';

export function VendorPerformancePage() {
  const { data: vendorResponse, isLoading } = useVendors({ pageSize: 100 });
  const [selectedVendorId, setSelectedVendorId] = useState<string | undefined>(undefined);

  const vendors = useMemo(() => vendorResponse?.data ?? [], [vendorResponse?.data]);

  useEffect(() => {
    if (!selectedVendorId && vendors.length > 0) {
      setSelectedVendorId(vendors[0]?.id);
    }
  }, [selectedVendorId, vendors]);

  const selectedVendor = vendors.find((vendor) => vendor.id === selectedVendorId);

  return (
    <div className="space-y-6">
      <div>
        <h1 className="text-2xl font-bold text-secondary-900">Vendor Performance</h1>
        <p className="mt-1 text-sm text-secondary-500">
          Vendor scoring, performance reviews, and engagement history.
        </p>
      </div>

      <div className="grid grid-cols-1 gap-6 lg:grid-cols-3">
        <Card>
          <CardHeader>
            <CardTitle>Vendors</CardTitle>
          </CardHeader>
          <CardContent>
            {isLoading ? (
              <div className="flex justify-center py-6">
                <div className="h-6 w-6 animate-spin rounded-full border-4 border-primary-600 border-t-transparent" />
              </div>
            ) : vendors.length === 0 ? (
              <p className="py-6 text-center text-sm text-secondary-500">No vendors found.</p>
            ) : (
              <div className="space-y-2">
                {vendors.map((vendor) => (
                  <button
                    key={vendor.id}
                    type="button"
                    onClick={() => setSelectedVendorId(vendor.id)}
                    className={`w-full rounded-md border px-3 py-2 text-left text-sm transition-colors ${
                      selectedVendorId === vendor.id
                        ? 'border-primary-400 bg-primary-50'
                        : 'border-secondary-200 hover:border-secondary-300 hover:bg-secondary-50'
                    }`}
                  >
                    <div className="flex items-center justify-between gap-2">
                      <span className="font-medium text-secondary-900">{vendor.vendorName}</span>
                      <Badge variant={vendor.status === 'restricted' ? 'danger' : 'info'} size="sm">
                        {vendor.status}
                      </Badge>
                    </div>
                    <p className="mt-1 text-xs text-secondary-500">{vendor.companyEmail}</p>
                  </button>
                ))}
              </div>
            )}
          </CardContent>
        </Card>

        <div className="lg:col-span-2">
          {selectedVendor ? (
            <VendorPerformanceDashboard vendorId={selectedVendor.id} />
          ) : (
            <Card>
              <CardContent>
                <p className="py-8 text-center text-sm text-secondary-500">
                  Select a vendor to view performance data.
                </p>
              </CardContent>
            </Card>
          )}
        </div>
      </div>
    </div>
  );
}
