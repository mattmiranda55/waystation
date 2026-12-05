import type { LifecycleStage, SuppressionReason, Tone } from '@/types';

const number = new Intl.NumberFormat('en-US');
const dateTime = new Intl.DateTimeFormat('en-US', {
    month: 'short',
    day: 'numeric',
    hour: '2-digit',
    minute: '2-digit',
    hour12: false,
});
const date = new Intl.DateTimeFormat('en-US', { month: 'short', day: 'numeric', year: 'numeric' });

export const formatNumber = (value: number) => number.format(value);
export const formatDateTime = (value: string) => dateTime.format(new Date(value));
export const formatDate = (value: string) => date.format(new Date(value));
export const formatPercent = (value: number) => `${(value * 100).toFixed(1)}%`;

export const lifecycleStages: Record<LifecycleStage, { label: string; tone: Tone }> = {
    subscriber: { label: 'Subscriber', tone: 'neutral' },
    lead: { label: 'Lead', tone: 'info' },
    mql: { label: 'MQL', tone: 'info' },
    sql: { label: 'SQL', tone: 'accent' },
    opportunity: { label: 'Opportunity', tone: 'warn' },
    customer: { label: 'Customer', tone: 'ok' },
    evangelist: { label: 'Evangelist', tone: 'ok' },
    other: { label: 'Other', tone: 'neutral' },
};

export const suppressionReasons: Record<SuppressionReason, { label: string; tone: Tone }> = {
    unsubscribe: { label: 'Unsubscribe', tone: 'neutral' },
    hard_bounce: { label: 'Hard bounce', tone: 'danger' },
    complaint: { label: 'Spam complaint', tone: 'warn' },
    manual: { label: 'Manual', tone: 'info' },
};

export function initials(name: string) {
    return name
        .split(' ')
        .map((part) => part[0])
        .join('')
        .slice(0, 2)
        .toUpperCase();
}
