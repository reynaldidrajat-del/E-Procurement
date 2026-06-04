import { useNavigate, useParams } from 'react-router-dom';
import { Button } from '@/components/ui';
import { VendorDetailPanel } from '../components/vendor-detail-panel';

export function VendorDetailPage() {
  const { id } = useParams<{ id: string }>();
  const navigate = useNavigate();

  if (!id) {
    return (
      <div className="py-8 text-center text-secondary-500">
        Invalid vendor ID.
      </div>
    );
  }

  return (
    <div className="w-full">
      <div className="mb-4">
        <Button variant="ghost" size="sm" onClick={() => navigate('/vendors')}>
          Back to Vendors
        </Button>
      </div>

      <VendorDetailPanel vendorId={id} />
    </div>
  );
}
