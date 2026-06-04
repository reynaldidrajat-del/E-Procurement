import { useState, useEffect } from 'react';
import { Badge } from '@/components/ui';
import { parseValidDate } from '@/lib/utils';

interface SlaCountdownProps {
  deadline: string;
}

function getTimeRemaining(deadline: string) {
  const now = new Date().getTime();
  const end = parseValidDate(deadline)?.getTime();
  if (end === undefined) {
    return { hours: 0, minutes: 0, isOverdue: false, totalHours: Number.POSITIVE_INFINITY };
  }

  const diff = end - now;

  if (diff <= 0) {
    return { hours: 0, minutes: 0, isOverdue: true, totalHours: 0 };
  }

  const hours = Math.floor(diff / (1000 * 60 * 60));
  const minutes = Math.floor((diff % (1000 * 60 * 60)) / (1000 * 60));
  const totalHours = diff / (1000 * 60 * 60);

  return { hours, minutes, isOverdue: false, totalHours };
}

export function SlaCountdown({ deadline }: SlaCountdownProps) {
  const [remaining, setRemaining] = useState(() => getTimeRemaining(deadline));

  useEffect(() => {
    const interval = setInterval(() => {
      setRemaining(getTimeRemaining(deadline));
    }, 60_000); // Update every minute

    return () => clearInterval(interval);
  }, [deadline]);

  if (remaining.isOverdue) {
    return (
      <Badge variant="danger">
        Overdue
      </Badge>
    );
  }

  // Warning when less than 4 hours remaining
  const variant = remaining.totalHours <= 4 ? 'danger' : remaining.totalHours <= 12 ? 'warning' : 'info';

  return (
    <Badge variant={variant}>
      {remaining.hours}h {remaining.minutes}m
    </Badge>
  );
}
