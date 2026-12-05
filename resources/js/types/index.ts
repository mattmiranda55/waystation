export type Role = 'admin' | 'manager' | 'member';

export interface User {
    id: number;
    name: string;
    email: string;
    role: Role;
}

export type Tone = 'accent' | 'ok' | 'warn' | 'danger' | 'info' | 'neutral';

export type LifecycleStage =
    | 'subscriber'
    | 'lead'
    | 'mql'
    | 'sql'
    | 'opportunity'
    | 'customer'
    | 'evangelist'
    | 'other';

export type SuppressionReason = 'unsubscribe' | 'hard_bounce' | 'complaint' | 'manual';

export interface Paginated {
    total: number;
    page: number;
    per_page: number;
}

declare module '@inertiajs/core' {
    export interface InertiaConfig {
        sharedPageProps: {
            name: string;
            status: string | null;
            auth: { user: User | null };
        };
    }
}

export type SequenceStatus = 'active' | 'paused' | 'draft';

export type EnrollmentStatus = 'active' | 'replied' | 'finished' | 'paused' | 'bounced' | 'unsubscribed';

export type TaskType = 'call' | 'email' | 'todo';
