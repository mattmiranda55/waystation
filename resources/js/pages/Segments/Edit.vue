<script setup lang="ts">
import type { FormError, SelectMenuItem } from '@nuxt/ui';
import { Head, Link, router } from '@inertiajs/vue3';
import { computed, onBeforeUnmount, onMounted, ref, watch } from 'vue';

import PageHeader from '@/components/PageHeader.vue';
import StatusBadge from '@/components/StatusBadge.vue';
import { formatDateTime, formatNumber, lifecycleStages, plural } from '@/lib/format';
import type { LifecycleStage } from '@/types';

type FieldType = 'text' | 'select' | 'tags' | 'number' | 'campaign' | 'days' | 'flag';
type Match = 'all' | 'any';
type ConditionValue = string | string[] | number | null;

interface Condition {
    field: string;
    operator: string;
    value: ConditionValue;
}

interface Group {
    match: Match;
    conditions: Condition[];
}

interface KeyedCondition extends Condition {
    key: number;
}

interface KeyedGroup {
    key: number;
    match: Match;
    conditions: KeyedCondition[];
}

interface Field {
    value: string;
    label: string;
    group: string;
    type: FieldType;
    options: { value: string; label: string }[];
}

const props = defineProps<{
    segment: {
        id: number;
        name: string;
        description: string;
        match: Match;
        groups: Group[];
        owner: { id: number; name: string };
        updated_at: string;
        used_by: { id: number; name: string }[];
    };
    fields: Field[];
    preview: {
        count: number;
        saved_count: number;
        total_contacts: number;
        suppressed: number;
        last_computed_at: string;
        next_computed_at: string;
        sample: { id: number; name: string; email: string; company: string; lifecycle_stage: LifecycleStage }[];
    };
}>();

const toast = useToast();

const operators: Record<FieldType, { value: string; label: string }[]> = {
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
    campaign: [{ value: 'is', label: 'is' }],
    days: [
        { value: 'within', label: 'within the last' },
        { value: 'not_within', label: 'not within the last' },
    ],
    flag: [
        { value: 'true', label: 'yes' },
        { value: 'false', label: 'no' },
    ],
};

let nextKey = 1;

function keyed(groups: Group[]): KeyedGroup[] {
    return groups.map((group) => ({
        key: nextKey++,
        match: group.match,
        conditions: group.conditions.map((condition) => ({ ...condition, key: nextKey++ })),
    }));
}

function snapshot() {
    return JSON.stringify({
        name: form.value.name,
        description: form.value.description,
        match: form.value.match,
        groups: groups.value.map((group) => ({
            match: group.match,
            conditions: group.conditions.map(({ field, operator, value }) => ({ field, operator, value })),
        })),
    });
}

const form = ref({ name: props.segment.name, description: props.segment.description, match: props.segment.match });
const groups = ref<KeyedGroup[]>(keyed(JSON.parse(JSON.stringify(props.segment.groups))));

const savedName = ref(props.segment.name);
const saved = ref(snapshot());
const dirty = computed(() => snapshot() !== saved.value);
const saving = ref(false);

const matchOptions = [
    { value: 'all', label: 'all' },
    { value: 'any', label: 'any' },
];

const fieldsByValue = computed(() => new Map(props.fields.map((field) => [field.value, field])));

const fieldItems = computed<SelectMenuItem[][]>(() => {
    const byGroup = new Map<string, Field[]>();
    for (const field of props.fields) {
        byGroup.set(field.group, [...(byGroup.get(field.group) || []), field]);
    }

    return [...byGroup.entries()].map(([label, fields]) => [
        { type: 'label', label },
        ...fields.map((field) => ({ label: field.label, value: field.value })),
    ]);
});

function fieldFor(condition: Condition) {
    const field = fieldsByValue.value.get(condition.field);
    if (!field) {
        throw new Error(`Unknown segment field ${condition.field}`);
    }

    return field;
}

function emptyValue(type: FieldType): ConditionValue {
    if (type === 'select' || type === 'tags') {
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

function newCondition(): KeyedCondition {
    return { key: nextKey++, field: 'lifecycle_stage', operator: 'in', value: [] };
}

function changeField(condition: Condition, value: string) {
    condition.field = value;
    const type = fieldFor(condition).type;
    condition.operator = operators[type][0].value;
    condition.value = emptyValue(type);
}

function addCondition(group: KeyedGroup) {
    group.conditions.push(newCondition());
}

function removeCondition(group: KeyedGroup, index: number) {
    group.conditions.splice(index, 1);
    if (group.conditions.length === 0) {
        groups.value.splice(groups.value.indexOf(group), 1);
    }
}

function addGroup() {
    groups.value.push({ key: nextKey++, match: 'all', conditions: [newCondition()] });
}

const conditionCount = computed(() => groups.value.reduce((sum, group) => sum + group.conditions.length, 0));
const delta = computed(() => props.preview.count - props.preview.saved_count);

const previewUpdating = ref(false);
let previewTimer: ReturnType<typeof setTimeout>;
watch(
    [groups, () => form.value.match],
    () => {
        previewUpdating.value = true;
        clearTimeout(previewTimer);
        previewTimer = setTimeout(() => (previewUpdating.value = false), 500);
    },
    { deep: true },
);

function validate(state: typeof form.value): FormError[] {
    return state.name.trim() ? [] : [{ name: 'name', message: 'Enter a name for the segment.' }];
}

function save() {
    saving.value = true;
    setTimeout(() => {
        saved.value = snapshot();
        savedName.value = form.value.name;
        saving.value = false;
        toast.add({ title: `Saved ${form.value.name}`, icon: 'i-lucide-check', color: 'success' });
    }, 400);
}

function discard() {
    const original = JSON.parse(saved.value);
    form.value = { name: original.name, description: original.description, match: original.match };
    groups.value = keyed(original.groups);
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
    clearTimeout(previewTimer);
});
</script>

<template>
    <Head :title="`Edit ${savedName}`" />

    <PageHeader :title="savedName" :back="{ href: '/lists', label: 'Lists and segments' }">
        <template #badges>
            <StatusBadge tone="accent">Segment</StatusBadge>
            <StatusBadge v-if="dirty" tone="warn">Unsaved changes</StatusBadge>
        </template>
        <template #meta>
            <p class="mt-1 text-xs text-muted">
                Owned by {{ segment.owner.name }}. Last saved
                <time :datetime="segment.updated_at">{{ formatDateTime(segment.updated_at) }}</time>.
            </p>
        </template>
        <template #actions>
            <UButton label="Discard changes" color="neutral" variant="ghost" :disabled="!dirty" @click="discard" />
            <UButton
                type="submit"
                form="segment"
                label="Save segment"
                icon="i-lucide-check"
                :disabled="!dirty"
                :loading="saving"
            />
        </template>
    </PageHeader>

    <div class="grid grid-cols-1 items-start gap-6 lg:grid-cols-[minmax(0,1fr)_340px]">
        <div class="flex flex-col gap-4">
            <UForm
                id="segment"
                :state="form"
                :validate="validate"
                class="grid grid-cols-1 gap-4 rounded-md border border-default bg-default p-4 sm:grid-cols-2"
                @submit="save"
            >
                <UFormField label="Name" name="name" required>
                    <UInput v-model="form.name" name="name" autocomplete="off" class="w-full" />
                </UFormField>
                <UFormField label="Description" name="description">
                    <UInput v-model="form.description" name="description" autocomplete="off" class="w-full" />
                </UFormField>
            </UForm>

            <section class="flex flex-col gap-3">
                <div class="flex min-h-8 items-center gap-2 text-sm">
                    <template v-if="groups.length > 1">
                        <span class="text-muted">Contacts must match</span>
                        <USelect
                            v-model="form.match"
                            :items="matchOptions"
                            size="sm"
                            aria-label="How groups combine"
                            class="w-20"
                        />
                        <span class="text-muted">of these groups</span>
                    </template>
                    <span class="ml-auto text-xs text-muted">{{ plural(conditionCount, 'condition') }}</span>
                </div>

                <div
                    v-if="!groups.length"
                    class="flex flex-col items-center gap-3 rounded-md border border-dashed border-default px-4 py-10 text-center"
                >
                    <p class="text-sm text-muted">No conditions yet. Add one to choose which contacts belong here.</p>
                    <UButton label="Add condition" icon="i-lucide-plus" size="sm" @click="addGroup" />
                </div>

                <template v-for="(group, groupIndex) in groups" :key="group.key">
                    <div v-if="groupIndex > 0" class="flex items-center gap-3" aria-hidden="true">
                        <span class="h-px flex-1 bg-(--ui-border)" />
                        <span class="rounded-full bg-elevated px-2.5 py-0.5 font-mono text-[11px] text-muted uppercase">
                            {{ form.match === 'all' ? 'and' : 'or' }}
                        </span>
                        <span class="h-px flex-1 bg-(--ui-border)" />
                    </div>

                    <div class="rounded-md border border-default bg-default">
                        <div class="flex flex-wrap items-center gap-2 border-b border-default px-4 py-2.5 text-sm">
                            <span class="font-medium text-highlighted">Group {{ groupIndex + 1 }}</span>
                            <template v-if="group.conditions.length > 1">
                                <span class="text-muted">matches</span>
                                <USelect
                                    v-model="group.match"
                                    :items="matchOptions"
                                    size="xs"
                                    :aria-label="`How conditions in group ${groupIndex + 1} combine`"
                                    class="w-18"
                                />
                                <span class="text-muted">of these conditions</span>
                            </template>
                        </div>

                        <div class="flex flex-col gap-2 p-3">
                            <div
                                v-for="(condition, index) in group.conditions"
                                :key="condition.key"
                                class="flex flex-wrap items-center gap-2 px-1 py-1"
                            >
                                <span class="w-10 text-right font-mono text-[11px] text-muted uppercase">
                                    {{ index === 0 ? 'where' : group.match === 'all' ? 'and' : 'or' }}
                                </span>
                                <USelectMenu
                                    :model-value="condition.field"
                                    :items="fieldItems"
                                    value-key="value"
                                    :aria-label="`Field, condition ${index + 1}`"
                                    class="w-52"
                                    @update:model-value="(value: string) => changeField(condition, value)"
                                />
                                <USelect
                                    v-model="condition.operator"
                                    :items="operators[fieldFor(condition).type]"
                                    :aria-label="`Comparison, condition ${index + 1}`"
                                    class="w-44"
                                />

                                <template
                                    v-if="fieldFor(condition).type === 'select' || fieldFor(condition).type === 'tags'"
                                >
                                    <USelectMenu
                                        :model-value="condition.value as string[]"
                                        :items="fieldFor(condition).options"
                                        value-key="value"
                                        multiple
                                        placeholder="Choose values…"
                                        :aria-label="`Values, condition ${index + 1}`"
                                        class="min-w-56 flex-1"
                                        @update:model-value="(value: string[]) => (condition.value = value)"
                                    />
                                </template>
                                <template v-else-if="fieldFor(condition).type === 'campaign'">
                                    <USelect
                                        :model-value="condition.value as string"
                                        :items="fieldFor(condition).options"
                                        placeholder="Choose a campaign…"
                                        :aria-label="`Campaign, condition ${index + 1}`"
                                        class="min-w-56 flex-1"
                                        @update:model-value="(value: string) => (condition.value = value)"
                                    />
                                </template>
                                <template v-else-if="fieldFor(condition).type === 'days'">
                                    <UInputNumber
                                        :model-value="condition.value as number"
                                        :min="1"
                                        :aria-label="`Days, condition ${index + 1}`"
                                        class="w-28"
                                        @update:model-value="(value: number | null) => (condition.value = value)"
                                    />
                                    <span class="text-sm text-muted">days</span>
                                </template>
                                <template v-else-if="fieldFor(condition).type === 'number'">
                                    <UInputNumber
                                        :model-value="condition.value as number"
                                        :aria-label="`Number, condition ${index + 1}`"
                                        class="w-32"
                                        @update:model-value="(value: number | null) => (condition.value = value)"
                                    />
                                </template>
                                <template
                                    v-else-if="fieldFor(condition).type === 'text' && condition.operator !== 'empty'"
                                >
                                    <UInput
                                        :model-value="condition.value as string"
                                        placeholder="Value…"
                                        :aria-label="`Value, condition ${index + 1}`"
                                        autocomplete="off"
                                        class="min-w-56 flex-1"
                                        @update:model-value="(value: string) => (condition.value = value)"
                                    />
                                </template>
                                <span v-else class="flex-1" />

                                <UButton
                                    icon="i-lucide-x"
                                    color="neutral"
                                    variant="ghost"
                                    size="sm"
                                    :aria-label="`Remove condition ${index + 1} from group ${groupIndex + 1}`"
                                    class="ml-auto"
                                    @click="removeCondition(group, index)"
                                />
                            </div>
                            <UButton
                                label="Add condition"
                                icon="i-lucide-plus"
                                color="neutral"
                                variant="ghost"
                                size="sm"
                                class="ml-12 self-start"
                                @click="addCondition(group)"
                            />
                        </div>
                    </div>
                </template>

                <UButton
                    v-if="groups.length"
                    label="Add group"
                    icon="i-lucide-square-plus"
                    color="neutral"
                    variant="outline"
                    class="self-start"
                    @click="addGroup"
                />
            </section>
        </div>

        <aside class="flex flex-col gap-4 lg:sticky lg:top-4">
            <section
                class="rounded-md border border-default bg-default p-4 transition-opacity"
                :class="{ 'opacity-60': previewUpdating }"
                :aria-busy="previewUpdating"
            >
                <div class="flex items-center justify-between text-[13px] text-muted">
                    <span>Matching contacts</span>
                    <span v-if="previewUpdating" class="flex items-center gap-1.5 text-xs" aria-live="polite">
                        <UIcon name="i-lucide-loader-circle" class="size-3.5 animate-spin" />
                        Updating…
                    </span>
                </div>
                <div class="mt-1 flex items-baseline gap-2">
                    <span class="text-3xl font-semibold text-highlighted tabular-nums">{{
                        formatNumber(preview.count)
                    }}</span>
                    <span
                        v-if="delta !== 0"
                        class="text-sm tabular-nums"
                        :class="delta > 0 ? 'text-success' : 'text-error'"
                    >
                        {{ delta > 0 ? '+' : '' }}{{ formatNumber(delta) }} vs saved
                    </span>
                </div>
                <UProgress
                    :model-value="(preview.count / preview.total_contacts) * 100"
                    size="sm"
                    class="mt-3"
                    aria-label="Share of all contacts"
                />
                <p class="mt-2 text-xs text-muted">
                    {{ formatNumber(preview.count) }} of {{ plural(preview.total_contacts, 'contact') }}.
                    <template v-if="preview.suppressed">
                        {{ formatNumber(preview.suppressed) }} of them
                        {{ preview.suppressed === 1 ? 'is' : 'are' }} suppressed and will be skipped on sends.
                    </template>
                </p>

                <template v-if="preview.sample.length">
                    <USeparator class="my-4" />

                    <h2 class="mb-2 text-xs font-medium text-muted">Sample</h2>
                    <ul class="flex flex-col gap-2.5">
                        <li v-for="contact in preview.sample" :key="contact.id" class="flex items-center gap-2.5">
                            <UAvatar :alt="contact.name" size="xs" />
                            <div class="min-w-0 flex-1">
                                <Link
                                    :href="`/contacts/${contact.id}`"
                                    class="block truncate text-sm text-highlighted hover:underline"
                                >
                                    {{ contact.name }}
                                </Link>
                                <div class="truncate text-xs text-muted">{{ contact.company }}</div>
                            </div>
                            <StatusBadge :tone="lifecycleStages[contact.lifecycle_stage].tone" :dot="false">
                                {{ lifecycleStages[contact.lifecycle_stage].label }}
                            </StatusBadge>
                        </li>
                    </ul>
                </template>
            </section>

            <UAlert
                icon="i-lucide-refresh-cw"
                color="neutral"
                variant="subtle"
                title="Membership updates hourly and before each send"
                :description="`Last run ${formatDateTime(preview.last_computed_at)}, next ${formatDateTime(preview.next_computed_at)}.`"
            />

            <section class="rounded-md border border-default bg-default p-4 text-sm">
                <h2 class="mb-2 text-xs font-medium text-muted">Used by</h2>
                <p v-if="!segment.used_by.length" class="text-muted">Not used by any campaign.</p>
                <Link
                    v-for="campaign in segment.used_by"
                    :key="campaign.id"
                    :href="`/campaigns/${campaign.id}`"
                    class="flex items-center gap-2 text-primary hover:underline"
                >
                    <UIcon name="i-lucide-send" class="size-3.5" />
                    {{ campaign.name }}
                </Link>
            </section>
        </aside>
    </div>
</template>
