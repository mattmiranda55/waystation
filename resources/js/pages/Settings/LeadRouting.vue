<script setup lang="ts">
import type { DropdownMenuItem, FormError } from '@nuxt/ui';
import { Head, Link, router, usePage } from '@inertiajs/vue3';
import { computed, onBeforeUnmount, onMounted, ref, useTemplateRef, watch } from 'vue';

import CopyTextButton from '@/components/CopyTextButton.vue';
import SecretField from '@/components/SecretField.vue';
import SettingsLayout from '@/components/SettingsLayout.vue';
import SettingsSection from '@/components/SettingsSection.vue';
import StatusBadge from '@/components/StatusBadge.vue';
import { useConfirm } from '@/lib/confirm';
import { formatDate, formatDateTime, formatNumber, plural } from '@/lib/format';

type FieldType = 'select' | 'number' | 'text';
type Match = 'all' | 'any';
type Method = 'round_robin' | 'fixed';
type ConditionValue = string | string[] | number | null;

interface Option {
    id: number;
    name: string;
}

interface Condition {
    field: string;
    operator: string;
    value: ConditionValue;
}

interface KeyedCondition extends Condition {
    key: number;
}

interface Rule {
    id: number;
    name: string;
    active: boolean;
    match: Match;
    conditions: Condition[];
    method: Method;
    team_id: number | null;
    include_manager: boolean;
    user_id: number | null;
    leads_30d: number;
    last_matched_at: string | null;
}

interface Field {
    value: string;
    label: string;
    type: FieldType;
    options: { value: string; label: string }[];
}

interface Team {
    id: number;
    name: string;
    manager: Option;
    members: Option[];
}

interface ApiSource {
    id: number;
    name: string;
    key_hint: string;
    created_at: string;
    created_by: string | null;
    last_received_at: string | null;
    leads_30d: number;
}

const props = defineProps<{
    users: (Option & { team: string | null })[];
    teams: Team[];
    fields: Field[];
    rules: Rule[];
    fallbackOwner: number | null;
    fallback30d: number;
    intakeUrl: string;
    apiSources: ApiSource[];
}>();

const page = usePage();
const visit = { preserveScroll: true };

const confirm = useConfirm();

const operators: Record<FieldType, { value: string; label: string }[]> = {
    select: [
        { value: 'in', label: 'is any of' },
        { value: 'not_in', label: 'is none of' },
    ],
    number: [
        { value: 'gt', label: 'is more than' },
        { value: 'lt', label: 'is less than' },
        { value: 'eq', label: 'equals' },
    ],
    text: [
        { value: 'contains', label: 'contains' },
        { value: 'is', label: 'is' },
        { value: 'ends_with', label: 'ends with' },
    ],
};

const matchOptions = [
    { value: 'all', label: 'all' },
    { value: 'any', label: 'any' },
];

const methodOptions = [
    { value: 'round_robin', label: 'Round robin in a team' },
    { value: 'fixed', label: 'A fixed user' },
];

const fieldsByValue = computed(() => new Map(props.fields.map((field) => [field.value, field])));
const fieldItems = computed(() => props.fields.map((field) => ({ value: field.value, label: field.label })));
const userItems = computed(() =>
    props.users.map((user) => ({
        value: user.id,
        label: user.name,
        description: user.team ? user.team : undefined,
    })),
);
const teamItems = computed(() => props.teams.map((team) => ({ value: team.id, label: team.name })));

// Rules can outlive a field, team or user they name. Those still show, so the rule can be fixed.
function fieldFor(name: string): Pick<Field, 'label' | 'type' | 'options'> {
    return fieldsByValue.value.get(name) || { label: `${name} (deleted field)`, type: 'text', options: [] };
}

function operatorLabel(condition: Condition) {
    const operator = operators[fieldFor(condition.field).type].find((item) => item.value === condition.operator);

    return operator ? operator.label : condition.operator;
}

function valueLabel(condition: Condition) {
    const field = fieldFor(condition.field);
    if (field.type === 'number') {
        return formatNumber(condition.value as number);
    }
    if (field.type === 'text') {
        return `"${condition.value}"`;
    }

    const labels = (condition.value as string[]).map((value) => {
        const option = field.options.find((item) => item.value === value);
        return option ? option.label : value;
    });

    return labels.length > 3 ? `${labels.slice(0, 3).join(', ')} and ${labels.length - 3} more` : labels.join(', ');
}

function teamMembers(team: Team, includeManager: boolean) {
    return (includeManager ? [team.manager, ...team.members] : team.members).map((member) => member.name).join(', ');
}

function assignee(rule: Rule) {
    if (rule.method === 'round_robin') {
        const team = props.teams.find((item) => item.id === rule.team_id);
        if (!team) {
            return {
                icon: 'i-lucide-triangle-alert',
                label: 'Deleted team',
                detail: 'Edit the rule to choose another.',
            };
        }
        return {
            icon: 'i-lucide-repeat',
            label: `Round robin in ${team.name}`,
            detail: teamMembers(team, rule.include_manager),
        };
    }

    const user = props.users.find((item) => item.id === rule.user_id);
    if (!user) {
        return {
            icon: 'i-lucide-triangle-alert',
            label: 'Deactivated user',
            detail: 'Edit the rule to choose another.',
        };
    }
    return { icon: 'i-lucide-user-round', label: user.name, detail: user.team };
}

const rules = ref<Rule[]>(JSON.parse(JSON.stringify(props.rules)));
const fallbackOwner = ref(ownerOrUndefined(props.fallbackOwner));
const savedOrder = ref(props.rules.map((rule) => rule.id));
const savedFallback = ref(fallbackOwner.value);

function ownerOrUndefined(owner: number | null) {
    return owner === null ? undefined : owner;
}
const saving = ref(false);

watch(
    () => props.rules,
    (fresh) => {
        const order = rules.value.map((rule) => rule.id);
        const position = (rule: Rule) => (order.includes(rule.id) ? order.indexOf(rule.id) : order.length);
        rules.value = JSON.parse(JSON.stringify(fresh)).sort((a: Rule, b: Rule) => position(a) - position(b));
        savedOrder.value = fresh.map((rule) => rule.id);
    },
);

watch(
    () => props.fallbackOwner,
    (owner) => {
        fallbackOwner.value = ownerOrUndefined(owner);
        savedFallback.value = ownerOrUndefined(owner);
    },
);

const dirty = computed(
    () =>
        rules.value.map((rule) => rule.id).join() !== savedOrder.value.join() ||
        fallbackOwner.value !== savedFallback.value,
);

function move(index: number, offset: number) {
    const [rule] = rules.value.splice(index, 1);
    rules.value.splice(index + offset, 0, rule);
}

function discard() {
    rules.value = [...rules.value].sort((a, b) => savedOrder.value.indexOf(a.id) - savedOrder.value.indexOf(b.id));
    fallbackOwner.value = savedFallback.value;
}

function save() {
    router.put(
        '/settings/lead-routing',
        { order: rules.value.map((rule) => rule.id), fallback_owner_id: fallbackOwner.value ?? null },
        {
            ...visit,
            onStart: () => (saving.value = true),
            onFinish: () => (saving.value = false),
        },
    );
}

function toggleActive(rule: Rule) {
    const url = `/settings/lead-routing/rules/${rule.id}/pause`;
    if (rule.active) {
        router.post(url, {}, visit);
    } else {
        router.delete(url, visit);
    }
}

async function removeRule(rule: Rule) {
    const confirmed = await confirm({
        title: `Delete ${rule.name}?`,
        description: "Leads it already routed keep their owner. This can't be undone.",
        confirmLabel: 'Delete rule',
    });
    if (confirmed) {
        router.delete(`/settings/lead-routing/rules/${rule.id}`, visit);
    }
}

function ruleActions(rule: Rule): DropdownMenuItem[][] {
    const pause = rule.active
        ? { label: 'Pause rule', icon: 'i-lucide-pause' }
        : { label: 'Resume rule', icon: 'i-lucide-play' };

    return [
        [{ ...pause, onSelect: () => toggleActive(rule) }],
        [{ label: 'Delete rule', icon: 'i-lucide-trash-2', color: 'error', onSelect: () => removeRule(rule) }],
    ];
}

let nextKey = 1;

function newCondition(): KeyedCondition {
    return { key: nextKey++, field: 'source', operator: 'in', value: [] };
}

function blankRule() {
    return {
        name: '',
        match: 'all' as Match,
        conditions: [newCondition()],
        method: 'round_robin' as Method,
        team_id: undefined as number | undefined,
        include_manager: false,
        user_id: undefined as number | undefined,
    };
}

const ruleOpen = ref(false);
const editingId = ref<number | null>(null);
const ruleForm = ref(blankRule());
const savingRule = ref(false);

const formTeam = computed(() => props.teams.find((team) => team.id === ruleForm.value.team_id));

function openRule(rule: Rule | null = null) {
    editingId.value = rule ? rule.id : null;
    ruleForm.value = rule
        ? {
              name: rule.name,
              match: rule.match,
              conditions: JSON.parse(JSON.stringify(rule.conditions)).map((condition: Condition) => ({
                  ...condition,
                  key: nextKey++,
              })),
              method: rule.method,
              team_id: rule.team_id === null ? undefined : rule.team_id,
              include_manager: rule.include_manager,
              user_id: rule.user_id === null ? undefined : rule.user_id,
          }
        : blankRule();
    ruleOpen.value = true;
}

function changeField(condition: KeyedCondition, value: string) {
    condition.field = value;
    const type = fieldFor(value).type;
    condition.operator = operators[type][0].value;
    condition.value = type === 'select' ? [] : type === 'number' ? null : '';
}

function isEmpty(value: ConditionValue) {
    return value === null || value === '' || (Array.isArray(value) && value.length === 0);
}

function validateRule(state: typeof ruleForm.value): FormError[] {
    const errors: FormError[] = [];
    if (!state.name.trim()) {
        errors.push({ name: 'name', message: 'Enter a name for the rule.' });
    }
    if (!state.conditions.length) {
        errors.push({ name: 'conditions', message: 'Add at least one condition.' });
    } else if (state.conditions.some((condition) => isEmpty(condition.value))) {
        errors.push({ name: 'conditions', message: 'Fill in a value for each condition.' });
    }
    if (state.method === 'round_robin' && state.team_id === undefined) {
        errors.push({ name: 'team_id', message: 'Choose a team.' });
    }
    if (state.method === 'fixed' && state.user_id === undefined) {
        errors.push({ name: 'user_id', message: 'Choose a user.' });
    }

    return errors;
}

const ruleFormRef = useTemplateRef('ruleFormRef');

function saveRule() {
    const form = ruleForm.value;
    const fields = {
        name: form.name.trim(),
        match: form.match,
        conditions: form.conditions.map(({ field, operator, value }) => ({ field, operator, value })),
        method: form.method,
        team_id: form.method === 'round_robin' && form.team_id !== undefined ? form.team_id : null,
        include_manager: form.method === 'round_robin' && form.include_manager,
        user_id: form.method === 'fixed' && form.user_id !== undefined ? form.user_id : null,
    };
    const options = {
        ...visit,
        onStart: () => (savingRule.value = true),
        onFinish: () => (savingRule.value = false),
        onSuccess: () => (ruleOpen.value = false),
        onError: (errors: Record<string, string>) =>
            ruleFormRef.value?.setErrors(Object.entries(errors).map(([name, message]) => ({ name, message }))),
    };
    if (editingId.value === null) {
        router.post('/settings/lead-routing/rules', fields, options);
    } else {
        router.put(`/settings/lead-routing/rules/${editingId.value}`, fields, options);
    }
}

const sources = computed(() => props.apiSources);

const curlExample = computed(() =>
    [
        `curl ${props.intakeUrl} \\`,
        `  -H "Authorization: Bearer $WAYSTATION_KEY" \\`,
        `  -H "Content-Type: application/json" \\`,
        `  -d '{"email": "jane@example.com", "first_name": "Jane", "country": "DE"}'`,
    ].join('\n'),
);

const sourceOpen = ref(false);
const sourceStep = ref<'name' | 'key'>('name');
const keyFor = ref('');
const newKey = ref('');
const savingSource = ref(false);
const sourceForm = ref({ name: '' });
const sourceFormRef = useTemplateRef('sourceFormRef');

const renaming = ref<ApiSource | null>(null);

function openSource(source: ApiSource | null) {
    renaming.value = source;
    sourceForm.value = { name: source ? source.name : '' };
    sourceStep.value = 'name';
    sourceOpen.value = true;
}

function validateSource(state: { name: string }): FormError[] {
    return state.name.trim() ? [] : [{ name: 'name', message: 'Name the system that posts leads.' }];
}

function showKey() {
    const flashed = page.flash.leadKey;
    if (!flashed) {
        throw new Error('The new API key was not flashed');
    }
    keyFor.value = flashed.source;
    newKey.value = flashed.key;
    sourceStep.value = 'key';
    sourceOpen.value = true;
}

function saveSource() {
    const options = {
        ...visit,
        onStart: () => (savingSource.value = true),
        onFinish: () => (savingSource.value = false),
        onError: (errors: Record<string, string>) =>
            sourceFormRef.value?.setErrors(Object.entries(errors).map(([name, message]) => ({ name, message }))),
    };
    if (renaming.value) {
        router.put(`/settings/lead-routing/sources/${renaming.value.id}`, sourceForm.value, {
            ...options,
            onSuccess: () => (sourceOpen.value = false),
        });
        return;
    }
    router.post('/settings/lead-routing/sources', sourceForm.value, { ...options, onSuccess: showKey });
}

async function rotateKey(source: ApiSource) {
    const confirmed = await confirm({
        title: `Rotate the key for ${source.name}?`,
        description: 'The current key stops working right away. Requests that use it are refused.',
        confirmLabel: 'Rotate key',
        color: 'warning',
    });
    if (confirmed) {
        router.put(`/settings/lead-routing/sources/${source.id}/key`, {}, { ...visit, onSuccess: showKey });
    }
}

async function removeSource(source: ApiSource) {
    const confirmed = await confirm({
        title: `Delete ${source.name}?`,
        description: "Requests with its key are refused. Leads it already sent stay. This can't be undone.",
        confirmLabel: 'Delete source',
    });
    if (confirmed) {
        router.delete(`/settings/lead-routing/sources/${source.id}`, visit);
    }
}

function sourceActions(source: ApiSource): DropdownMenuItem[][] {
    return [
        [
            { label: 'Rename source', icon: 'i-lucide-pencil', onSelect: () => openSource(source) },
            { label: 'Rotate key', icon: 'i-lucide-refresh-cw', onSelect: () => rotateKey(source) },
        ],
        [{ label: 'Delete source', icon: 'i-lucide-trash-2', color: 'error', onSelect: () => removeSource(source) }],
    ];
}

function warnBeforeUnload(event: BeforeUnloadEvent) {
    if (dirty.value) {
        event.preventDefault();
    }
}

const removeRouterGuard = router.on('before', (event) => {
    if (event.detail.visit.method === 'get' && dirty.value) {
        return window.confirm('You have unsaved changes. Leave without saving?');
    }
});

onMounted(() => window.addEventListener('beforeunload', warnBeforeUnload));
onBeforeUnmount(() => {
    window.removeEventListener('beforeunload', warnBeforeUnload);
    removeRouterGuard();
});
</script>

<template>
    <Head title="Lead routing" />

    <SettingsLayout>
        <div>
            <SettingsSection title="Routing rules" stacked>
                <template #actions>
                    <UButton label="Add rule" icon="i-lucide-plus" @click="openRule()" />
                </template>

                <ol class="divide-y divide-default overflow-hidden rounded-md border border-default bg-default">
                    <li v-if="!rules.length" class="flex flex-col items-center gap-3 px-6 py-10 text-center">
                        <UIcon name="i-lucide-split" class="size-6 text-muted" />
                        <p class="text-sm text-muted">
                            No routing rules yet. New leads go to the owner chosen below, or stay unowned.
                        </p>
                        <UButton label="Add rule" icon="i-lucide-plus" size="sm" @click="openRule()" />
                    </li>

                    <li
                        v-for="(rule, index) in rules"
                        :key="rule.id"
                        class="flex flex-col gap-3 px-4 py-4 sm:flex-row sm:items-start"
                        :class="{ 'bg-elevated/30': !rule.active }"
                    >
                        <div class="flex min-w-0 flex-1 gap-3">
                            <span
                                class="flex size-7 shrink-0 items-center justify-center rounded-full border border-default text-xs font-medium tabular-nums"
                                :class="rule.active ? 'text-highlighted' : 'text-muted'"
                            >
                                {{ index + 1 }}
                            </span>
                            <div class="min-w-0 flex-1">
                                <div class="flex flex-wrap items-center gap-2">
                                    <span class="font-medium" :class="rule.active ? 'text-highlighted' : 'text-muted'">
                                        {{ rule.name }}
                                    </span>
                                    <StatusBadge v-if="!rule.active" tone="neutral">Paused</StatusBadge>
                                </div>
                                <p class="mt-1 text-sm text-muted">
                                    <template
                                        v-for="(condition, conditionIndex) in rule.conditions"
                                        :key="conditionIndex"
                                    >
                                        <span v-if="conditionIndex > 0" class="mx-1 font-mono text-[11px] uppercase">
                                            {{ rule.match === 'all' ? 'and' : 'or' }}
                                        </span>
                                        <span class="text-default">{{ fieldFor(condition.field).label }}</span>
                                        {{ operatorLabel(condition) }}
                                        <span class="text-default">{{ valueLabel(condition) }}</span>
                                    </template>
                                </p>
                                <div class="mt-2 flex flex-wrap items-center gap-x-2 gap-y-0.5 text-sm">
                                    <UIcon :name="assignee(rule).icon" class="size-4 shrink-0 text-muted" />
                                    <span class="text-highlighted">{{ assignee(rule).label }}</span>
                                    <span v-if="assignee(rule).detail" class="text-xs text-muted">
                                        {{ assignee(rule).detail }}
                                    </span>
                                </div>
                            </div>
                        </div>

                        <div class="flex items-center justify-between gap-3 pl-10 sm:pl-0">
                            <div class="text-xs text-muted sm:w-36 sm:text-right">
                                <div class="tabular-nums">{{ plural(rule.leads_30d, 'lead') }} in 30 days</div>
                                <div v-if="rule.last_matched_at" class="tabular-nums">
                                    Last {{ formatDateTime(rule.last_matched_at) }}
                                </div>
                            </div>
                            <div class="flex items-center gap-0.5">
                                <UButton
                                    icon="i-lucide-arrow-up"
                                    color="neutral"
                                    variant="ghost"
                                    size="xs"
                                    :aria-label="`Move ${rule.name} up`"
                                    :disabled="index === 0"
                                    @click="move(index, -1)"
                                />
                                <UButton
                                    icon="i-lucide-arrow-down"
                                    color="neutral"
                                    variant="ghost"
                                    size="xs"
                                    :aria-label="`Move ${rule.name} down`"
                                    :disabled="index === rules.length - 1"
                                    @click="move(index, 1)"
                                />
                                <UButton
                                    icon="i-lucide-pencil"
                                    color="neutral"
                                    variant="ghost"
                                    size="xs"
                                    :aria-label="`Edit ${rule.name}`"
                                    @click="openRule(rule)"
                                />
                                <UDropdownMenu :items="ruleActions(rule)" :content="{ align: 'end' }">
                                    <UButton
                                        icon="i-lucide-ellipsis"
                                        color="neutral"
                                        variant="ghost"
                                        size="xs"
                                        :aria-label="`More actions for ${rule.name}`"
                                    />
                                </UDropdownMenu>
                            </div>
                        </div>
                    </li>

                    <li class="flex flex-col gap-3 bg-elevated/40 px-4 py-4 sm:flex-row sm:items-center">
                        <div class="flex min-w-0 flex-1 items-center gap-3">
                            <span
                                class="flex size-7 shrink-0 items-center justify-center rounded-full border border-dashed border-accented text-muted"
                            >
                                <UIcon name="i-lucide-corner-down-right" class="size-3.5" />
                            </span>
                            <label for="fallback-owner" class="text-sm font-medium text-highlighted">
                                No rule matches
                            </label>
                        </div>
                        <div class="flex flex-wrap items-center gap-3 pl-10 sm:pl-0">
                            <span class="text-xs text-muted tabular-nums sm:w-36 sm:text-right">
                                {{ plural(fallback30d, 'lead') }} in 30 days
                            </span>
                            <USelectMenu
                                id="fallback-owner"
                                v-model="fallbackOwner"
                                :items="userItems"
                                value-key="value"
                                :search-input="false"
                                clear
                                placeholder="Leave unowned"
                                class="w-52"
                            />
                        </div>
                    </li>
                </ol>
            </SettingsSection>

            <SettingsSection title="API sources" stacked>
                <template #actions>
                    <UButton
                        label="Manage forms"
                        icon="i-lucide-file-text"
                        color="neutral"
                        variant="outline"
                        to="/forms"
                    />
                    <UButton label="Add API source" icon="i-lucide-plus" @click="openSource(null)" />
                </template>

                <div
                    v-if="!sources.length"
                    class="flex flex-col items-center gap-3 rounded-md border border-dashed border-default px-6 py-12 text-center"
                >
                    <UIcon name="i-lucide-plug" class="size-6 text-muted" />
                    <p class="text-sm text-muted">
                        No API sources yet. Add one for each system that posts leads, such as a chat tool.
                    </p>
                    <UButton label="Add API source" icon="i-lucide-plus" @click="openSource(null)" />
                </div>

                <div v-else class="grid grid-cols-1 gap-4 xl:grid-cols-2">
                    <article
                        v-for="source in sources"
                        :key="source.id"
                        class="flex flex-col gap-4 rounded-md border border-default bg-default p-4"
                    >
                        <div class="flex items-start justify-between gap-3">
                            <div class="flex min-w-0 items-center gap-3">
                                <span
                                    class="grid size-9 shrink-0 place-items-center rounded-md bg-primary/10 text-primary"
                                >
                                    <UIcon name="i-lucide-plug" class="size-5" />
                                </span>
                                <h3 class="truncate text-sm font-semibold text-highlighted">{{ source.name }}</h3>
                            </div>
                            <UDropdownMenu :items="sourceActions(source)" :content="{ align: 'end' }">
                                <UButton
                                    icon="i-lucide-ellipsis"
                                    color="neutral"
                                    variant="ghost"
                                    size="xs"
                                    :aria-label="`Actions for ${source.name}`"
                                />
                            </UDropdownMenu>
                        </div>

                        <div class="text-sm">
                            <div class="text-xs text-muted">API key</div>
                            <code
                                class="mt-1 block truncate rounded-md bg-elevated/60 px-2.5 py-1.5 font-mono text-xs"
                                translate="no"
                                >{{ source.key_hint }}••••••••••••••••</code
                            >
                        </div>

                        <dl class="grid grid-cols-1 gap-3 border-t border-default pt-4 text-sm sm:grid-cols-3">
                            <div>
                                <dt class="text-xs text-muted">Last received</dt>
                                <dd class="mt-0.5 tabular-nums">
                                    {{ source.last_received_at ? formatDateTime(source.last_received_at) : 'Never' }}
                                </dd>
                            </div>
                            <div>
                                <dt class="text-xs text-muted">Leads in 30 days</dt>
                                <dd class="mt-0.5">
                                    <Link
                                        :href="`/leads?sources[]=api:${source.id}`"
                                        class="text-primary tabular-nums hover:underline"
                                    >
                                        {{ formatNumber(source.leads_30d) }}
                                    </Link>
                                </dd>
                            </div>
                            <div>
                                <dt class="text-xs text-muted">Created</dt>
                                <dd class="mt-0.5">
                                    <span class="tabular-nums">{{ formatDate(source.created_at) }}</span>
                                    <span v-if="source.created_by" class="block text-xs text-muted">
                                        by {{ source.created_by }}
                                    </span>
                                </dd>
                            </div>
                        </dl>
                    </article>
                </div>

                <div class="mt-4">
                    <div class="flex items-center justify-between gap-2">
                        <h3 class="text-xs text-muted">Example request</h3>
                        <CopyTextButton :value="curlExample" label="Copy example" />
                    </div>
                    <pre
                        class="mt-1 overflow-x-auto rounded-md bg-elevated/60 px-3 py-2.5 font-mono text-xs leading-relaxed"
                        translate="no"
                    ><code>{{ curlExample }}</code></pre>
                </div>
            </SettingsSection>

            <div
                v-if="dirty"
                class="sticky bottom-0 z-10 -mx-1 mt-2 flex flex-wrap items-center justify-between gap-3 rounded-md border border-default bg-default/95 px-4 py-3 shadow-sm backdrop-blur"
                role="region"
                aria-label="Unsaved changes"
            >
                <span class="text-sm text-muted">You have unsaved changes.</span>
                <div class="flex items-center gap-2">
                    <UButton label="Discard changes" color="neutral" variant="ghost" @click="discard" />
                    <UButton label="Save routing" :loading="saving" @click="save" />
                </div>
            </div>
        </div>
    </SettingsLayout>

    <UModal
        v-model:open="ruleOpen"
        :title="editingId === null ? 'Add routing rule' : 'Edit routing rule'"
        :ui="{ content: 'sm:max-w-3xl', footer: 'justify-end' }"
    >
        <template #body>
            <UForm
                id="rule-form"
                ref="ruleFormRef"
                :state="ruleForm"
                :validate="validateRule"
                :validate-on="[]"
                class="flex flex-col gap-5"
                @submit="saveRule"
            >
                <UFormField label="Name" name="name" required>
                    <UInput
                        v-model="ruleForm.name"
                        placeholder="For example, EMEA demo requests"
                        autocomplete="off"
                        class="w-full"
                    />
                </UFormField>

                <UFormField label="Conditions" name="conditions" required>
                    <div class="flex flex-col gap-2 rounded-md border border-default p-3">
                        <div v-if="ruleForm.conditions.length > 1" class="flex items-center gap-2 px-1 text-sm">
                            <span class="text-muted">Leads must match</span>
                            <USelect
                                v-model="ruleForm.match"
                                :items="matchOptions"
                                size="xs"
                                aria-label="How conditions combine"
                                class="w-18"
                            />
                            <span class="text-muted">of these conditions</span>
                        </div>

                        <div
                            v-for="(condition, index) in ruleForm.conditions"
                            :key="condition.key"
                            class="flex flex-wrap items-center gap-2 px-1 py-1"
                        >
                            <span class="w-10 text-right font-mono text-[11px] text-muted uppercase">
                                {{ index === 0 ? 'where' : ruleForm.match === 'all' ? 'and' : 'or' }}
                            </span>
                            <USelect
                                :model-value="condition.field"
                                :items="fieldItems"
                                :aria-label="`Field, condition ${index + 1}`"
                                class="w-40"
                                @update:model-value="(value: string) => changeField(condition, value)"
                            />
                            <USelect
                                v-model="condition.operator"
                                :items="operators[fieldFor(condition.field).type]"
                                :aria-label="`Comparison, condition ${index + 1}`"
                                class="w-36"
                            />
                            <USelectMenu
                                v-if="fieldFor(condition.field).type === 'select'"
                                :model-value="condition.value as string[]"
                                :items="fieldFor(condition.field).options"
                                value-key="value"
                                multiple
                                placeholder="Choose values…"
                                :aria-label="`Values, condition ${index + 1}`"
                                class="min-w-48 flex-1"
                                @update:model-value="(value: string[]) => (condition.value = value)"
                            />
                            <UInputNumber
                                v-else-if="fieldFor(condition.field).type === 'number'"
                                :model-value="condition.value as number"
                                :min="0"
                                :aria-label="`Number, condition ${index + 1}`"
                                class="w-32"
                                @update:model-value="(value: number | null) => (condition.value = value)"
                            />
                            <UInput
                                v-else
                                :model-value="condition.value as string"
                                placeholder="Value…"
                                autocomplete="off"
                                :aria-label="`Value, condition ${index + 1}`"
                                class="min-w-48 flex-1"
                                @update:model-value="(value: string) => (condition.value = value)"
                            />
                            <UButton
                                icon="i-lucide-x"
                                color="neutral"
                                variant="ghost"
                                size="sm"
                                :aria-label="`Remove condition ${index + 1}`"
                                class="ml-auto"
                                @click="ruleForm.conditions.splice(index, 1)"
                            />
                        </div>

                        <UButton
                            label="Add condition"
                            icon="i-lucide-plus"
                            color="neutral"
                            variant="ghost"
                            size="sm"
                            class="self-start sm:ml-12"
                            @click="ruleForm.conditions.push(newCondition())"
                        />
                    </div>
                </UFormField>

                <URadioGroup
                    v-model="ruleForm.method"
                    legend="Assign to"
                    :items="methodOptions"
                    orientation="horizontal"
                />

                <div v-if="ruleForm.method === 'round_robin'" class="grid grid-cols-1 gap-4 sm:grid-cols-2">
                    <UFormField
                        label="Team"
                        name="team_id"
                        :help="formTeam ? teamMembers(formTeam, ruleForm.include_manager) : undefined"
                    >
                        <USelect
                            v-model="ruleForm.team_id"
                            :items="teamItems"
                            placeholder="Choose a team"
                            class="w-full"
                        />
                    </UFormField>
                    <UCheckbox
                        v-if="formTeam"
                        v-model="ruleForm.include_manager"
                        :label="`Include ${formTeam.manager.name}`"
                        class="sm:mt-7"
                    />
                </div>

                <UFormField v-else label="User" name="user_id" class="sm:max-w-xs">
                    <USelectMenu
                        v-model="ruleForm.user_id"
                        :items="userItems"
                        value-key="value"
                        placeholder="Choose a user"
                        class="w-full"
                    />
                </UFormField>
            </UForm>
        </template>
        <template #footer>
            <UButton label="Cancel" color="neutral" variant="ghost" @click="ruleOpen = false" />
            <UButton
                type="submit"
                form="rule-form"
                :label="editingId === null ? 'Add rule' : 'Save rule'"
                :loading="savingRule"
            />
        </template>
    </UModal>

    <UModal
        v-model:open="sourceOpen"
        :title="sourceStep === 'key' ? `API key for ${keyFor}` : renaming ? 'Rename API source' : 'Add API source'"
        :dismissible="sourceStep === 'name'"
        :ui="{ footer: 'justify-end' }"
    >
        <template #body>
            <UForm
                v-if="sourceStep === 'name'"
                id="source-form"
                ref="sourceFormRef"
                :state="sourceForm"
                :validate="validateSource"
                @submit="saveSource"
            >
                <UFormField label="Name" name="name" required>
                    <UInput
                        v-model="sourceForm.name"
                        placeholder="For example, Website chat"
                        autocomplete="off"
                        class="w-full"
                    />
                </UFormField>
            </UForm>
            <div v-else class="flex flex-col gap-4 text-sm">
                <UAlert
                    color="warning"
                    variant="subtle"
                    icon="i-lucide-triangle-alert"
                    title="Copy this key now. It won't be shown again."
                />
                <div>
                    <div class="text-xs text-muted">API key</div>
                    <SecretField :value="newKey" label="API key" class="mt-1" />
                </div>
                <div>
                    <div class="text-xs text-muted">Endpoint URL</div>
                    <div class="mt-1 flex items-center gap-1 rounded-md bg-elevated/60 px-2.5 py-1.5">
                        <code class="min-w-0 flex-1 truncate font-mono text-xs" translate="no">{{ intakeUrl }}</code>
                        <CopyTextButton :value="intakeUrl" label="Copy URL" />
                    </div>
                </div>
            </div>
        </template>
        <template #footer>
            <template v-if="sourceStep === 'name'">
                <UButton label="Cancel" color="neutral" variant="ghost" @click="sourceOpen = false" />
                <UButton
                    type="submit"
                    form="source-form"
                    :label="renaming ? 'Save name' : 'Add source'"
                    :loading="savingSource"
                />
            </template>
            <UButton v-else label="Close" @click="sourceOpen = false" />
        </template>
    </UModal>
</template>
