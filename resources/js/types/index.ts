export type Role = 'admin' | 'manager' | 'marketing' | 'member';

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

export interface CustomFieldInput {
    key: string;
    label: string;
    type: 'text' | 'number' | 'date' | 'dropdown' | 'boolean';
    options: string[];
    value: string | number | boolean | null;
}

export type SuppressionReason = 'unsubscribe' | 'hard_bounce' | 'complaint' | 'manual';

export interface Paginated {
    total: number;
    page: number;
    per_page: number;
}

export interface Brand {
    name: string;
    color: string | null;
    logo_url: string | null;
    logo_dark_url: string | null;
}

export interface Toast {
    title: string;
    description?: string;
    color?: 'success' | 'error' | 'warning' | 'info' | 'neutral';
}

declare module '@inertiajs/core' {
    export interface InertiaConfig {
        sharedPageProps: {
            name: string;
            status: string | null;
            auth: { user: User | null };
            brand: Brand;
            unread: number;
            embed?: { session: string; read_only: boolean };
        };
        flashDataType: {
            toast?: Toast;
            token?: string;
            leadKey?: { source: string; key: string };
            embedSecret?: { title: string; app_id: string; secret: string };
        };
    }
}

export type SequenceStatus = 'active' | 'paused' | 'draft';

export type EnrollmentStatus = 'active' | 'replied' | 'finished' | 'paused' | 'bounced' | 'unsubscribed';
export type DripEnrollmentStatus = 'active' | 'finished' | 'left' | 'removed';

export type TaskType = 'call' | 'email' | 'todo';
