<script setup lang="ts">
import { computed, ref, watch } from 'vue';

import { formatNumber, plural } from '@/lib/format';

export interface ExportColumn {
    key: string;
    label: string;
    default?: boolean;
}

const props = withDefaults(
    defineProps<{
        url: string;
        singular: string;
        plural?: string;
        count: number;
        filtered?: boolean;
        selected?: number[];
        columns: ExportColumn[];
    }>(),
    { plural: undefined, filtered: false, selected: () => [] },
);

const open = defineModel<boolean>('open', { required: true });

const pluralForm = computed(() => props.plural || `${props.singular}s`);
const scope = ref<'selected' | 'view'>('view');
const chosen = ref<string[]>([]);

watch(open, (value) => {
    if (value) {
        scope.value = props.selected.length ? 'selected' : 'view';
        chosen.value = props.columns.filter((column) => column.default !== false).map((column) => column.key);
    }
});

const viewLabel = computed(() =>
    props.filtered
        ? `All ${formatNumber(props.count)} matching the current filters`
        : `All ${plural(props.count, props.singular, pluralForm.value)}`,
);

const scopeItems = computed(() => [
    { value: 'selected', label: `${formatNumber(props.selected.length)} selected` },
    { value: 'view', label: viewLabel.value },
]);

const rows = computed(() => (scope.value === 'selected' ? props.selected.length : props.count));

// The page keeps its filters in the URL, so the export uses the same ones.
function exportRows() {
    const params = new URLSearchParams(window.location.search);
    params.delete('page');
    params.delete('per_page');
    for (const column of chosen.value) {
        params.append('columns[]', column);
    }
    if (scope.value === 'selected') {
        for (const id of props.selected) {
            params.append('ids[]', String(id));
        }
    }

    window.location.href = `${props.url}?${params}`;
    open.value = false;
}
</script>

<template>
    <UModal v-model:open="open" title="Export to CSV" :ui="{ footer: 'justify-end' }">
        <template #body>
            <div class="flex flex-col gap-5">
                <URadioGroup v-if="selected.length" v-model="scope" legend="Rows" :items="scopeItems" />

                <UFormField label="Columns">
                    <template #hint>
                        <span class="flex gap-3">
                            <UButton
                                label="Select all"
                                color="neutral"
                                variant="link"
                                size="xs"
                                class="p-0"
                                @click="chosen = columns.map((column) => column.key)"
                            />
                            <UButton
                                label="Clear"
                                color="neutral"
                                variant="link"
                                size="xs"
                                class="p-0"
                                @click="chosen = []"
                            />
                        </span>
                    </template>
                    <UCheckboxGroup
                        v-model="chosen"
                        :items="columns"
                        value-key="key"
                        label-key="label"
                        class="mt-1"
                        :ui="{ fieldset: 'grid grid-cols-1 gap-2 sm:grid-cols-2' }"
                    />
                </UFormField>
            </div>
        </template>
        <template #footer>
            <UButton label="Cancel" color="neutral" variant="ghost" @click="open = false" />
            <UButton
                :label="`Export ${plural(rows, singular, pluralForm)}`"
                icon="i-lucide-download"
                :disabled="!chosen.length"
                @click="exportRows"
            />
        </template>
    </UModal>
</template>
