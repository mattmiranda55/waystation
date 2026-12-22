<script setup lang="ts">
import { parseDate } from '@internationalized/date';

import type { CustomFieldInput } from '@/types';

defineProps<{
    fields: CustomFieldInput[];
    errors: Record<string, string>;
}>();

const values = defineModel<Record<string, CustomFieldInput['value']>>({ required: true });

const yesNo = [
    { label: 'Yes', value: true },
    { label: 'No', value: false },
];

function text(key: string) {
    return (values.value[key] ?? '') as string;
}

function calendarDate(key: string) {
    try {
        return parseDate(text(key));
    } catch {
        return undefined;
    }
}

function set(key: string, value: CustomFieldInput['value'] | undefined) {
    values.value = { ...values.value, [key]: value === '' || value === undefined ? null : value };
}
</script>

<template>
    <UFormField
        v-for="field in fields"
        :key="field.key"
        :label="field.label"
        :name="`custom_fields.${field.key}`"
        :error="errors[`custom_fields.${field.key}`]"
    >
        <UInputNumber
            v-if="field.type === 'number'"
            :model-value="values[field.key] as number | null"
            :step="0.01"
            :step-snapping="false"
            :increment="false"
            :decrement="false"
            :format-options="{ maximumFractionDigits: 10 }"
            class="w-full"
            @update:model-value="set(field.key, $event)"
        />
        <UInputDate
            v-else-if="field.type === 'date'"
            :model-value="calendarDate(field.key)"
            class="w-full"
            @update:model-value="set(field.key, $event?.toString())"
        />
        <USelectMenu
            v-else-if="field.type === 'dropdown'"
            :model-value="text(field.key) || undefined"
            :items="field.options"
            placeholder="None"
            clear
            class="w-full"
            @update:model-value="set(field.key, $event)"
        />
        <USelectMenu
            v-else-if="field.type === 'boolean'"
            :model-value="(values[field.key] as boolean | null) ?? undefined"
            :items="yesNo"
            value-key="value"
            :search-input="false"
            placeholder="None"
            clear
            class="w-full"
            @update:model-value="set(field.key, $event)"
        />
        <UInput
            v-else
            :model-value="text(field.key)"
            autocomplete="off"
            class="w-full"
            @update:model-value="set(field.key, $event as string)"
        />
    </UFormField>
</template>
