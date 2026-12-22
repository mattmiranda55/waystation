export type FieldType = 'text' | 'select' | 'tags' | 'number' | 'days' | 'flag' | 'email';
export type Match = 'all' | 'any';
export type ConditionValue = string | string[] | number | null;

export type Condition = {
    field: string;
    operator: string;
    value: ConditionValue;
};

export type Group = {
    match: Match;
    conditions: Condition[];
};

export type Rules = {
    match: Match;
    groups: Group[];
};

export type KeyedCondition = Condition & { key: number };

export interface KeyedGroup {
    key: number;
    match: Match;
    conditions: KeyedCondition[];
}

export interface Field {
    value: string;
    label: string;
    group: string;
    type: FieldType;
    options: { value: string; label: string }[];
}

export const operators: Record<FieldType, { value: string; label: string }[]> = {
    text: [
        { value: 'contains', label: 'contains' },
        { value: 'is', label: 'is' },
        { value: 'starts_with', label: 'starts with' },
        { value: 'empty', label: 'is empty' },
    ],
    select: [
        { value: 'in', label: 'is any of' },
        { value: 'not_in', label: 'is none of' },
    ],
    tags: [
        { value: 'any', label: 'has any of' },
        { value: 'all', label: 'has all of' },
        { value: 'none', label: 'has none of' },
    ],
    number: [
        { value: 'gt', label: 'is more than' },
        { value: 'lt', label: 'is less than' },
        { value: 'eq', label: 'equals' },
    ],
    days: [
        { value: 'within', label: 'within the last' },
        { value: 'not_within', label: 'not within the last' },
    ],
    flag: [
        { value: 'true', label: 'yes' },
        { value: 'false', label: 'no' },
    ],
    email: [
        { value: 'opened', label: 'opened any of' },
        { value: 'not_opened', label: 'received, didn’t open' },
        { value: 'clicked', label: 'clicked in any of' },
    ],
};

let nextKey = 1;

export function newKey() {
    return nextKey++;
}

export function keyed(groups: Group[]): KeyedGroup[] {
    return groups.map((group) => ({
        key: newKey(),
        match: group.match,
        conditions: group.conditions.map((condition) => ({ ...condition, key: newKey() })),
    }));
}

export function plainGroups(groups: KeyedGroup[]): Group[] {
    return groups.map((group) => ({
        match: group.match,
        conditions: group.conditions.map(({ field, operator, value }) => ({ field, operator, value })),
    }));
}

export function emptyValue(type: FieldType): ConditionValue {
    if (type === 'select' || type === 'tags' || type === 'email') {
        return [];
    }
    if (type === 'days') {
        return 30;
    }
    if (type === 'number' || type === 'flag') {
        return null;
    }

    return '';
}

function describeCondition(condition: Condition, fields: Field[]) {
    const field = fields.find((item) => item.value === condition.field);
    if (!field) {
        return 'a deleted field';
    }
    const operator = operators[field.type].find((item) => item.value === condition.operator);
    const comparison = operator ? operator.label : condition.operator;

    switch (field.type) {
        case 'select':
        case 'tags':
        case 'email': {
            const values = (condition.value as string[]).map(
                (value) => field.options.find((option) => option.value === value)?.label || value,
            );
            return `${field.label} ${comparison} ${values.join(', ')}`;
        }
        case 'days':
            return `${field.label} ${comparison} ${String(condition.value)} days`;
        case 'flag':
            return `${field.label} is ${comparison}`;
        case 'text':
            return condition.operator === 'empty'
                ? `${field.label} ${comparison}`
                : `${field.label} ${comparison} “${String(condition.value)}”`;
        default:
            return `${field.label} ${comparison} ${String(condition.value)}`;
    }
}

export function describeRules(rules: Rules, fields: Field[]) {
    const joiner = (match: Match) => (match === 'all' ? ' and ' : ' or ');
    const groups = rules.groups.map((group) =>
        group.conditions.map((condition) => describeCondition(condition, fields)).join(joiner(group.match)),
    );
    if (groups.length === 1) {
        return groups[0];
    }

    return groups.map((group) => `(${group})`).join(joiner(rules.match));
}
