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
        singular: string;
        plural?: string;
        count: number;
        filtered?: boolean;
        selected?: number;
        columns: ExportColumn[];
    }>(),
    { plural: undefined, filtered: false, selected: 0 },
);

const open = defineModel<boolean>('open', { required: true });

const toast = useToast();

// Bigger exports build in the background and arrive as an emailed link.
const emailThreshold = 10000;

const pluralForm = computed(() => props.plural || `${props.singular}s`);
const scope = ref<'selected' | 'view'>('view');
const chosen = ref<string[]>([]);

watch(open, (value) => {
    if (value) {
        scope.value = props.selected ? 'selected' : 'view';
        chosen.value = props.columns.filter((column) => column.default !== false).map((column) => column.key);
    }
});

const viewLabel = computed(() =>
    props.filtered
        ? `All ${formatNumber(props.count)} matching the current filters`
        : `All ${plural(props.count, props.singular, pluralForm.value)}`,
);

const scopeItems = computed(() => [
    { value: 'selected', label: `${formatNumber(props.selected)} selected` },
    { value: 'view', label: viewLabel.value },
]);

const rows = computed(() => (scope.value === 'selected' ? props.selected : props.count));

function exportRows() {
    const file = `${pluralForm.value.replaceAll(' ', '-')}-${new Date().toISOString().slice(0, 10)}.csv`;

    if (rows.value > emailThreshold) {
        toast.add({
            title: 'Preparing your export',
            description: `You'll get an email with a link to ${file} when it's ready.`,
            icon: 'i-lucide-mail',
        });
    } else {
        toast.add({ title: `Downloading ${file}`, icon: 'i-lucide-download', color: 'success' });
    }

    open.value = false;
}
</script>

<template>
    <UModal v-model:open="open" title="Export to CSV" :ui="{ footer: 'justify-end' }">
        <template #body>
            <div class="flex flex-col gap-5">
                <URadioGroup v-if="selected" v-model="scope" legend="Rows" :items="scopeItems" />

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
