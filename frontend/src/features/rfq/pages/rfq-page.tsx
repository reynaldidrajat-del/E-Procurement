import { useNavigate, useParams } from 'react-router-dom';
import { RfqList } from '../components/rfq-list';
import { CreateRfqForm } from '../components/create-rfq-form';
import { RfqDetailPage } from './rfq-detail-page';
import type { Rfq } from '../types';

export function RfqPage() {
  const navigate = useNavigate();
  const params = useParams();
  const routeSegment = params['*']?.split('/').filter(Boolean)[0];
  const isCreateRoute = routeSegment === 'create';
  const selectedRfqId = routeSegment && !isCreateRoute ? routeSegment : undefined;

  if (isCreateRoute) {
    return (
      <div className="w-full">
        <CreateRfqForm
          onSuccess={(rfqId) => navigate(`/rfq/${rfqId}`)}
          onCancel={() => navigate('/rfq')}
        />
      </div>
    );
  }

  if (selectedRfqId) {
    return (
      <RfqDetailPage
        rfqId={selectedRfqId}
        onBack={() => navigate('/rfq')}
      />
    );
  }

  return (
    <div className="w-full">
      <RfqList
        onCreateRfq={() => navigate('/rfq/create')}
        onSelectRfq={(rfq: Rfq) => navigate(`/rfq/${rfq.id}`)}
      />
    </div>
  );
}
