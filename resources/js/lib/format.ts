import type {
    DripEnrollmentStatus,
    EnrollmentStatus,
    LifecycleStage,
    SequenceStatus,
    SuppressionReason,
    TaskType,
    Tone,
} from '@/types';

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

export const sequenceStatuses: Record<SequenceStatus, { label: string; tone: Tone }> = {
    active: { label: 'Active', tone: 'ok' },
    paused: { label: 'Paused', tone: 'warn' },
    draft: { label: 'Draft', tone: 'neutral' },
};

export const enrollmentStatuses: Record<EnrollmentStatus, { label: string; tone: Tone }> = {
    active: { label: 'Active', tone: 'info' },
    replied: { label: 'Replied', tone: 'ok' },
    finished: { label: 'Finished', tone: 'neutral' },
    paused: { label: 'Paused', tone: 'warn' },
    bounced: { label: 'Bounced', tone: 'danger' },
    unsubscribed: { label: 'Unsubscribed', tone: 'neutral' },
};

export const dripEnrollmentStatuses: Record<DripEnrollmentStatus, { label: string; tone: Tone }> = {
    active: { label: 'In progress', tone: 'info' },
    finished: { label: 'Finished', tone: 'neutral' },
    left: { label: 'Left the list', tone: 'neutral' },
    removed: { label: 'Removed', tone: 'neutral' },
};

export const taskTypes: Record<TaskType, { label: string; icon: string }> = {
    call: { label: 'Call', icon: 'i-lucide-phone' },
    email: { label: 'Email', icon: 'i-lucide-mail' },
    todo: { label: 'To-do', icon: 'i-lucide-square-check' },
};

export function plural(count: number, singular: string, pluralForm = `${singular}s`) {
    return `${formatNumber(count)} ${count === 1 ? singular : pluralForm}`;
}

export function ratio(part: number, whole: number) {
    return whole === 0 ? null : part / whole;
}

export function messageStats(counts: { sent: number; opened: number; clicked: number; replied: number }) {
    const { sent } = counts;
    if (sent === 0) {
        return 'Not sent yet';
    }
    const parts = [`${formatNumber(sent)} sent`];
    for (const key of ['opened', 'clicked', 'replied'] as const) {
        if (key === 'replied' || counts[key] > 0) {
            parts.push(`${formatPercent(counts[key] / sent)} ${key}`);
        }
    }

    return parts.join(', ');
}
