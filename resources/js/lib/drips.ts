export type StartType = 'after_joining' | 'on_date' | 'yearly';
export type DelayUnit = 'hours' | 'days' | 'weeks';

export const startTypes: Record<StartType, { label: string }> = {
    after_joining: { label: 'After joining' },
    on_date: { label: 'On a date' },
    yearly: { label: 'Every year' },
};

export const delayUnits: { value: DelayUnit; label: string }[] = [
    { value: 'hours', label: 'Hours' },
    { value: 'days', label: 'Days' },
    { value: 'weeks', label: 'Weeks' },
];

export function timing(startType: StartType, amount: number, unit: DelayUnit, minutes: number) {
    const span = `${amount} ${amount === 1 ? unit.slice(0, -1) : unit}`;
    if (startType === 'after_joining') {
        return amount === 0 ? 'Right after joining' : `${span} after joining`;
    }
    if (amount === 0) {
        return 'On the date';
    }

    return `${span} ${minutes < 0 ? 'before' : 'after'} the date`;
}
