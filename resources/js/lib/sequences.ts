import type { TaskType } from '@/types';

export interface EmailStep {
    id: number;
    type: 'email';
    subject: string;
    body: string;
    same_thread: boolean;
    fillable: boolean;
    sales_template_id: number | null;
    template_version: number | null;
}

export interface BankTemplate {
    id: number;
    name: string;
    versions: { number: number; subject: string }[];
    match: { tags: string[] | null; rules: boolean } | null;
}

export interface WaitStep {
    id: number;
    type: 'wait';
    days: number;
}

export interface TaskStep {
    id: number;
    type: 'task';
    task_type: TaskType;
    title: string;
    note: string;
}

export type Step = EmailStep | WaitStep | TaskStep;

export const stepMeta = {
    email: { label: 'Email', icon: 'i-lucide-mail' },
    wait: { label: 'Wait', icon: 'i-lucide-hourglass' },
    task: { label: 'Task', icon: 'i-lucide-list-checks' },
};

// Waits aren't numbered, so each email or task step gets its number and business day here.
export function stepPositions(steps: Step[]) {
    let number = 0;
    let day = 1;

    return steps.map((step) => {
        if (step.type === 'wait') {
            day += step.days;
            return { number: 0, day };
        }
        number += 1;
        return { number, day };
    });
}

export function isFirstEmail(steps: Step[], index: number) {
    return !steps.slice(0, index).some((step) => step.type === 'email');
}

export function ownsSubject(steps: Step[], step: EmailStep, index: number) {
    return isFirstEmail(steps, index) || !step.same_thread;
}

export function usesTemplate(step: EmailStep) {
    return step.fillable || step.sales_template_id !== null;
}

export function previousSubject(steps: Step[], index: number, templates: BankTemplate[]) {
    const earlier = steps.slice(0, index).filter((step): step is EmailStep => step.type === 'email');
    const threadStart = earlier.findLast((step, at) => at === 0 || !step.same_thread);

    return threadStart ? emailSubject(threadStart, templates) : '';
}

export function pickedVersion(step: EmailStep, templates: BankTemplate[]) {
    const template = templates.find((candidate) => candidate.id === step.sales_template_id);
    const version = template?.versions.find((candidate) => candidate.number === step.template_version);

    return template && version ? { template, version } : null;
}

export function emailSubject(step: EmailStep, templates: BankTemplate[]) {
    if (!usesTemplate(step)) {
        return step.subject;
    }
    const picked = pickedVersion(step, templates);

    return picked ? picked.version.subject : '';
}
