import type { TaskType } from '@/types';

export interface EmailStep {
    id: number;
    type: 'email';
    subject: string;
    body: string;
    same_thread: boolean;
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

export function previousSubject(steps: Step[], index: number) {
    const earlier = steps.slice(0, index).filter((step): step is EmailStep => step.type === 'email');
    const threadStart = earlier.findLast((step) => !step.same_thread);

    return threadStart ? threadStart.subject : '';
}
