<script setup lang="ts">
import type { SelectMenuItem } from '@nuxt/ui';
import { computed } from 'vue';

import { plural } from '@/lib/format';
import {
    emptyValue,
    newKey,
    operators,
    type Condition,
    type Field,
    type KeyedCondition,
    type KeyedGroup,
    type Match,
} from '@/lib/rules';

const props = withDefaults(
    defineProps<{
        fields: Field[];
        errors?: Record<string, string>;
        errorPrefix?: string;
        emptyText: string;
    }>(),
    { errors: () => ({}), errorPrefix: '' },
);

const match = defineModel<Match>('match', { required: true });
const groups = defineModel<KeyedGroup[]>('groups', { required: true });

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
    return fieldsByValue.value.get(condition.field);
}

function newCondition(): KeyedCondition {
    return { key: newKey(), field: 'lifecycle_stage', operator: 'in', value: [] };
}

function changeField(condition: Condition, value: string) {
    condition.field = value;
    const type = (fieldsByValue.value.get(value) as Field).type;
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
    groups.value.push({ key: newKey(), match: 'all', conditions: [newCondition()] });
}

const conditionCount = computed(() => groups.value.reduce((sum, group) => sum + group.conditions.length, 0));

function conditionError(groupIndex: number, index: number) {
    return props.errors[`${props.errorPrefix}groups.${groupIndex}.conditions.${index}`];
}
</script>

<template>
    <section class="flex flex-col gap-3">
        <div class="flex min-h-8 items-center gap-2 text-sm">
            <template v-if="groups.length > 1">
                <span class="text-muted">Contacts must match</span>
                <USelect v-model="match" :items="matchOptions" size="sm" aria-label="How groups combine" class="w-20" />
                <span class="text-muted">of these groups</span>
            </template>
            <span class="ml-auto text-xs text-muted">{{ plural(conditionCount, 'condition') }}</span>
        </div>

        <div
            v-if="!groups.length"
            class="flex flex-col items-center gap-3 rounded-md border border-dashed border-default px-4 py-10 text-center"
        >
            <p class="text-sm text-muted">{{ emptyText }}</p>
            <UButton label="Add condition" icon="i-lucide-plus" size="sm" @click="addGroup" />
        </div>

        <template v-for="(group, groupIndex) in groups" :key="group.key">
            <div v-if="groupIndex > 0" class="flex items-center gap-3" aria-hidden="true">
                <span class="h-px flex-1 bg-(--ui-border)" />
                <span class="rounded-full bg-elevated px-2.5 py-0.5 font-mono text-[11px] text-muted uppercase">
                    {{ match === 'all' ? 'and' : 'or' }}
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
                            :model-value="fieldFor(condition) ? condition.field : undefined"
                            placeholder="Deleted field"
                            :items="fieldItems"
                            value-key="value"
                            :aria-label="`Field, condition ${index + 1}`"
                            class="w-52"
                            @update:model-value="(value: string) => changeField(condition, value)"
                        />
                        <USelect
                            v-if="fieldFor(condition)"
                            v-model="condition.operator"
                            :items="operators[fieldFor(condition)!.type]"
                            :aria-label="`Comparison, condition ${index + 1}`"
                            class="w-44"
                        />

                        <template v-if="['select', 'tags', 'email'].includes(fieldFor(condition)?.type || '')">
                            <USelectMenu
                                :model-value="condition.value as string[]"
                                :items="fieldFor(condition)!.options"
                                value-key="value"
                                multiple
                                placeholder="Choose values…"
                                :aria-label="`Values, condition ${index + 1}`"
                                class="min-w-56 flex-1"
                                @update:model-value="(value: string[]) => (condition.value = value)"
                            />
                        </template>
                        <template v-else-if="fieldFor(condition)?.type === 'days'">
                            <UInputNumber
                                :model-value="condition.value as number"
                                :min="1"
                                :aria-label="`Days, condition ${index + 1}`"
                                class="w-28"
                                @update:model-value="(value: number | null) => (condition.value = value)"
                            />
                            <span class="text-sm text-muted">days</span>
                        </template>
                        <template v-else-if="fieldFor(condition)?.type === 'number'">
                            <UInputNumber
                                :model-value="condition.value as number"
                                :aria-label="`Number, condition ${index + 1}`"
                                class="w-32"
                                @update:model-value="(value: number | null) => (condition.value = value)"
                            />
                        </template>
                        <template v-else-if="fieldFor(condition)?.type === 'text' && condition.operator !== 'empty'">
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
                        <p v-if="conditionError(groupIndex, index)" class="w-full pl-12 text-xs text-error">
                            {{ conditionError(groupIndex, index) }}
                        </p>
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
</template>
