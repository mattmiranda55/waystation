<script setup lang="ts">
import type { SelectMenuItem } from '@nuxt/ui';
import { Head, Link } from '@inertiajs/vue3';
import { computed, ref } from 'vue';

import PageHeader from '@/components/PageHeader.vue';
import StatusBadge from '@/components/StatusBadge.vue';
import { formatDateTime, formatNumber, lifecycleStages } from '@/lib/format';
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

const name = ref(props.segment.name);
const description = ref(props.segment.description);
const match = ref<Match>(props.segment.match);
const groups = ref<Group[]>(JSON.parse(JSON.stringify(props.segment.groups)));

const matchOptions = [
    { value: 'all', label: 'all' },
    { value: 'any', label: 'any' },
];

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
    const field = props.fields.find((candidate) => candidate.value === condition.field);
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

function changeField(condition: Condition, value: string) {
    condition.field = value;
    const type = fieldFor(condition).type;
    condition.operator = operators[type][0].value;
    condition.value = emptyValue(type);
}

function addCondition(group: Group) {
    group.conditions.push({ field: 'lifecycle_stage', operator: 'in', value: [] });
}

function removeCondition(group: Group, index: number) {
    group.conditions.splice(index, 1);
    if (group.conditions.length === 0) {
        groups.value.splice(groups.value.indexOf(group), 1);
    }
}

function addGroup() {
    groups.value.push({ match: 'all', conditions: [{ field: 'lifecycle_stage', operator: 'in', value: [] }] });
}

const conditionCount = computed(() => groups.value.reduce((sum, group) => sum + group.conditions.length, 0));
const delta = props.preview.count - props.preview.saved_count;
</script>

<template>
    <Head :title="`Edit ${segment.name}`" />

    <PageHeader :title="name" :back="{ href: '/lists', label: 'Lists and segments' }">
        <template #badges><StatusBadge tone="accent">Segment</StatusBadge></template>
        <template #meta>
            <p class="mt-1 text-xs text-muted">
                Owned by {{ segment.owner.name }}. Last saved {{ formatDateTime(segment.updated_at) }}.
            </p>
        </template>
        <template #actions>
            <UButton label="Discard changes" color="neutral" variant="ghost" />
            <UButton label="Save segment" icon="i-lucide-check" />
        </template>
    </PageHeader>

    <div class="grid items-start gap-6 lg:grid-cols-[minmax(0,1fr)_340px]">
        <div class="flex flex-col gap-4">
            <section class="grid gap-4 rounded-md border border-default bg-default p-4 sm:grid-cols-2">
                <UFormField label="Name" required>
                    <UInput v-model="name" class="w-full" />
                </UFormField>
                <UFormField label="Description">
                    <UInput v-model="description" class="w-full" />
                </UFormField>
            </section>

            <section class="flex flex-col gap-3">
                <div class="flex items-center gap-2 text-sm">
                    <span class="text-muted">Contacts must match</span>
                    <USelect v-model="match" :items="matchOptions" size="sm" class="w-20" />
                    <span class="text-muted">of these groups</span>
                    <span class="ml-auto text-xs text-muted">{{ conditionCount }} conditions</span>
                </div>

                <template v-for="(group, groupIndex) in groups" :key="groupIndex">
                    <div v-if="groupIndex > 0" class="flex items-center gap-3" aria-hidden="true">
                        <span class="h-px flex-1 bg-(--ui-border)" />
                        <span class="rounded-full bg-elevated px-2.5 py-0.5 font-mono text-[11px] text-muted uppercase">
                            {{ match === 'all' ? 'and' : 'or' }}
                        </span>
                        <span class="h-px flex-1 bg-(--ui-border)" />
                    </div>

                    <div class="rounded-md border border-default bg-default">
                        <div class="flex items-center gap-2 border-b border-default px-4 py-2.5 text-sm">
                            <span class="font-medium text-highlighted">Group {{ groupIndex + 1 }}</span>
                            <span class="text-muted">matches</span>
                            <USelect v-model="group.match" :items="matchOptions" size="xs" class="w-18" />
                            <span class="text-muted">of these conditions</span>
                        </div>

                        <div class="flex flex-col gap-2 p-3">
                            <div
                                v-for="(condition, index) in group.conditions"
                                :key="index"
                                class="flex flex-wrap items-center gap-2 rounded-md px-1 py-1 hover:bg-elevated/50"
                            >
                                <span class="w-10 text-right font-mono text-[11px] text-muted uppercase">
                                    {{ index === 0 ? 'where' : group.match === 'all' ? 'and' : 'or' }}
                                </span>
                                <USelectMenu
                                    :model-value="condition.field"
                                    :items="fieldItems"
                                    value-key="value"
                                    class="w-52"
                                    @update:model-value="(value: string) => changeField(condition, value)"
                                />
                                <USelect
                                    v-model="condition.operator"
                                    :items="operators[fieldFor(condition).type]"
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
                                        placeholder="Choose values"
                                        class="min-w-56 flex-1"
                                        @update:model-value="(value: string[]) => (condition.value = value)"
                                    />
                                </template>
                                <template v-else-if="fieldFor(condition).type === 'campaign'">
                                    <USelect
                                        :model-value="condition.value as string"
                                        :items="fieldFor(condition).options"
                                        placeholder="Choose a campaign"
                                        class="min-w-56 flex-1"
                                        @update:model-value="(value: string) => (condition.value = value)"
                                    />
                                </template>
                                <template v-else-if="fieldFor(condition).type === 'days'">
                                    <UInputNumber
                                        :model-value="condition.value as number"
                                        :min="1"
                                        class="w-28"
                                        @update:model-value="(value: number | null) => (condition.value = value)"
                                    />
                                    <span class="text-sm text-muted">days</span>
                                </template>
                                <template v-else-if="fieldFor(condition).type === 'number'">
                                    <UInputNumber
                                        :model-value="condition.value as number"
                                        class="w-32"
                                        @update:model-value="(value: number | null) => (condition.value = value)"
                                    />
                                </template>
                                <template
                                    v-else-if="fieldFor(condition).type === 'text' && condition.operator !== 'empty'"
                                >
                                    <UInput
                                        :model-value="condition.value as string"
                                        placeholder="Value"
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
                                    aria-label="Remove condition"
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
            <section class="rounded-md border border-default bg-default p-4">
                <div class="text-[13px] text-muted">Matching contacts</div>
                <div class="mt-1 flex items-baseline gap-2">
                    <span class="text-3xl font-semibold text-highlighted tabular-nums">{{
                        formatNumber(preview.count)
                    }}</span>
                    <span class="text-sm tabular-nums" :class="delta >= 0 ? 'text-success' : 'text-error'">
                        {{ delta >= 0 ? '+' : '' }}{{ formatNumber(delta) }} vs saved
                    </span>
                </div>
                <UProgress
                    :model-value="(preview.count / preview.total_contacts) * 100"
                    size="sm"
                    class="mt-3"
                    aria-label="Share of all contacts"
                />
                <p class="mt-2 text-xs text-muted">
                    {{ formatNumber(preview.count) }} of {{ formatNumber(preview.total_contacts) }} contacts.
                    {{ formatNumber(preview.suppressed) }} of them are suppressed and will be skipped on sends.
                </p>

                <USeparator class="my-4" />

                <div class="mb-2 text-xs font-medium text-muted">Sample</div>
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
            </section>

            <UAlert
                icon="i-lucide-refresh-cw"
                color="neutral"
                variant="subtle"
                title="When membership updates"
                :description="`Recomputed every hour and right before a campaign sends to this segment. Last run ${formatDateTime(preview.last_computed_at)}, next ${formatDateTime(preview.next_computed_at)}.`"
            />

            <section class="rounded-md border border-default bg-default p-4 text-sm">
                <div class="mb-2 text-xs font-medium text-muted">Used by</div>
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
