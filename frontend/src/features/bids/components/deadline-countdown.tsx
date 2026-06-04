import { useState, useEffect } from 'react';
import { differenceInSeconds, differenceInDays, differenceInHours, differenceInMinutes, isPast } from 'date-fns';
import { cn, parseValidDate } from '@/lib/utils';

interface DeadlineCountdownProps {
  deadline: string;
  className?: string;
}

interface TimeRemaining {
  days: number;
  hours: number;
  minutes: number;
  seconds: number;
  isExpired: boolean;
}

function calculateTimeRemaining(deadline: string): TimeRemaining {
  const deadlineDate = parseValidDate(deadline);
  if (!deadlineDate) {
    return { days: 0, hours: 0, minutes: 0, seconds: 0, isExpired: false };
  }

  if (isPast(deadlineDate)) {
    return { days: 0, hours: 0, minutes: 0, seconds: 0, isExpired: true };
  }

  const now = new Date();
  const totalSeconds = differenceInSeconds(deadlineDate, now);
  const days = differenceInDays(deadlineDate, now);
  const hours = differenceInHours(deadlineDate, now) % 24;
  const minutes = differenceInMinutes(deadlineDate, now) % 60;
  const seconds = totalSeconds % 60;

  return { days, hours, minutes, seconds, isExpired: false };
}

export function DeadlineCountdown({ deadline, className }: DeadlineCountdownProps) {
  const [timeRemaining, setTimeRemaining] = useState<TimeRemaining>(() =>
    calculateTimeRemaining(deadline),
  );

  useEffect(() => {
    const interval = setInterval(() => {
      setTimeRemaining(calculateTimeRemaining(deadline));
    }, 1000);

    return () => clearInterval(interval);
  }, [deadline]);

  if (timeRemaining.isExpired) {
    return (
      <div
        className={cn(
          'flex items-center gap-2 rounded-md bg-red-50 px-4 py-3 text-red-700',
          className,
        )}
        role="status"
        aria-live="polite"
      >
        <svg className="h-5 w-5" fill="none" viewBox="0 0 24 24" stroke="currentColor" aria-hidden="true">
          <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M12 8v4l3 3m6-3a9 9 0 11-18 0 9 9 0 0118 0z" />
        </svg>
        <span className="font-semibold">Deadline Passed</span>
      </div>
    );
  }

  const isUrgent = timeRemaining.days === 0 && timeRemaining.hours < 24;

  return (
    <div
      className={cn(
        'flex items-center gap-2 rounded-md px-4 py-3',
        isUrgent ? 'bg-amber-50 text-amber-700' : 'bg-blue-50 text-blue-700',
        className,
      )}
      role="timer"
      aria-live="polite"
      aria-label={`Time remaining: ${timeRemaining.days} days, ${timeRemaining.hours} hours, ${timeRemaining.minutes} minutes`}
    >
      <svg className="h-5 w-5" fill="none" viewBox="0 0 24 24" stroke="currentColor" aria-hidden="true">
        <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M12 8v4l3 3m6-3a9 9 0 11-18 0 9 9 0 0118 0z" />
      </svg>
      <span className="text-sm font-medium">Submission Deadline:</span>
      <div className="flex gap-1 font-mono text-sm font-semibold">
        <span>{String(timeRemaining.days).padStart(2, '0')}d</span>
        <span>:</span>
        <span>{String(timeRemaining.hours).padStart(2, '0')}h</span>
        <span>:</span>
        <span>{String(timeRemaining.minutes).padStart(2, '0')}m</span>
        <span>:</span>
        <span>{String(timeRemaining.seconds).padStart(2, '0')}s</span>
      </div>
    </div>
  );
}
