<script setup lang="ts">
import { router } from '@inertiajs/vue3';
import { computed, ref } from 'vue';

import { stepMeta, type BankTemplate } from '@/lib/sequences';

export interface PlanRow {
    step_id: number;
    change_id: number | null;
    type: 'email' | 'wait' | 'task';
    number: number;
    days: number;
    title: string;
    fillable: boolean;
    added: boolean;
    change: 'swap' | 'remove' | null;
    template: { id: number; name: string; version: number | null; locked: boolean } | null;
    done: boolean;
    changeable: boolean;
    add_after: boolean;
}

export interface Plan {
    enrollment_id: number;
    contact: { id: number; name: string };
    can_change: boolean;
    steps: PlanRow[];
    templates: BankTemplate[];
}

const props = defineProps<{
    sequenceId: number;
    plan: Plan | null;
}>();

const open = defineModel<boolean>('open', { required: true });

const base = computed(() =>
    props.plan ? `/sequences/${props.sequenceId}/enrollments/${props.plan.enrollment_id}/steps` : '',
);

function skipped(index: number) {
    if (!props.plan) {
        return false;
    }
    const row = props.plan.steps[index];
    if (row.change === 'remove') {
        return true;
    }
    const next = props.plan.steps.slice(index + 1).find((candidate) => !candidate.added);

    return row.type === 'wait' && next !== undefined && next.change === 'remove';
}

function templateLabel(template: NonNullable<PlanRow['template']>) {
    const version = template.version === null ? 'latest version' : `version ${template.version}`;

    return `${template.name}, ${version}`;
}

function rowLabel(row: PlanRow) {
    if (row.added) {
        return 'Added email';
    }

    return `Step ${row.number}: ${stepMeta[row.type].label}`;
}

const formOpen = ref(false);
const formKind = ref<'swap' | 'add'>('swap');
const formRow = ref<PlanRow | null>(null);
const templateId = ref<number>();
const version = ref(0);
const days = ref(2);
const toast = useToast();
const errors = ref<Record<string, string>>({});
const saving = ref(false);

const templateItems = computed(() =>
    (props.plan ? props.plan.templates : []).map((template) => {
        const reasons = template.match ? [...(template.match.tags || [])] : [];
        if (template.match && template.match.rules) {
            reasons.push('field rules');
        }

        return {
            value: template.id,
            label: template.name,
            description: reasons.length > 0 ? `Suggested: ${reasons.join(', ')}` : undefined,
        };
    }),
);

const versionItems = computed(() => {
    const template = props.plan
        ? props.plan.templates.find((candidate) => candidate.id === templateId.value)
        : undefined;
    const numbers = template
        ? template.versions.map((entry) => ({ value: entry.number, label: `Version ${entry.number}` }))
        : [];

    return [{ value: 0, label: 'Latest at send' }, ...numbers];
});

const formTitle = computed(() => {
    if (!formRow.value) {
        return '';
    }
    const after = formRow.value.added ? 'the added email' : `step ${formRow.value.number}`;

    return formKind.value === 'swap'
        ? `Swap the template on step ${formRow.value.number}`
        : `Add an email after ${after}`;
});

function openForm(kind: 'swap' | 'add', row: PlanRow) {
    formKind.value = kind;
    formRow.value = row;
    templateId.value = kind === 'swap' && row.template ? row.template.id : undefined;
    version.value = 0;
    days.value = 2;
    errors.value = {};
    formOpen.value = true;
}

function reloadPlan() {
    if (props.plan) {
        router.reload({ only: ['plan'], data: { plan: props.plan.enrollment_id }, preserveUrl: true });
    }
}

function submit() {
    if (!formRow.value) {
        return;
    }
    const data = {
        kind: formKind.value,
        step_id: formRow.value.step_id,
        sales_template_id: templateId.value || 0,
        locked_version: version.value === 0 ? null : version.value,
        days: days.value,
    };
    router.post(base.value, data, {
        preserveScroll: true,
        preserveState: true,
        onStart: () => (saving.value = true),
        onFinish: () => (saving.value = false),
        onError: (fields) => (errors.value = fields),
        onSuccess: () => {
            formOpen.value = false;
            reloadPlan();
        },
    });
}

function showError(fields: Record<string, string>) {
    toast.add({ title: Object.values(fields)[0], color: 'error' });
}

function remove(row: PlanRow) {
    const data = { kind: 'remove', step_id: row.step_id };
    router.post(base.value, data, {
        preserveScroll: true,
        preserveState: true,
        onSuccess: reloadPlan,
        onError: showError,
    });
}

function undo(row: PlanRow) {
    router.delete(`${base.value}/${row.change_id}`, {
        preserveScroll: true,
        preserveState: true,
        onSuccess: reloadPlan,
        onError: showError,
    });
}
</script>

<template>
    <USlideover v-model:open="open" :title="plan ? `Steps for ${plan.contact.name}` : 'Steps'">
        <template #body>
            <USkeleton v-if="!plan" class="h-40 w-full" />
            <ol v-else class="flex flex-col gap-2">
                <li
                    v-for="(row, index) in plan.steps"
                    :key="`${row.step_id}-${row.change_id}-${row.added}`"
                    :class="row.type === 'wait' ? 'px-3 py-1' : 'rounded-md border border-default p-3'"
                >
                    <p
                        v-if="row.type === 'wait'"
                        class="flex items-center gap-2 text-xs text-muted"
                        :class="skipped(index) ? 'line-through' : ''"
                    >
                        <UIcon :name="stepMeta.wait.icon" class="size-3.5" />
                        Wait {{ row.days }} business {{ row.days === 1 ? 'day' : 'days' }}
                    </p>
                    <div v-else class="flex flex-col gap-2">
                        <div class="flex flex-wrap items-center gap-2">
                            <UIcon :name="stepMeta[row.type].icon" class="size-4 text-muted" />
                            <span class="text-xs font-medium text-muted">{{ rowLabel(row) }}</span>
                            <UBadge v-if="row.fillable" label="Fillable" color="neutral" variant="subtle" size="sm" />
                            <UBadge
                                v-if="row.change === 'swap'"
                                label="Swapped"
                                color="info"
                                variant="subtle"
                                size="sm"
                            />
                            <UBadge
                                v-if="row.change === 'remove'"
                                label="Removed"
                                color="warning"
                                variant="subtle"
                                size="sm"
                            />
                            <UBadge v-if="row.done" label="Done" color="success" variant="subtle" size="sm" />
                        </div>
                        <p
                            class="text-sm font-medium text-highlighted"
                            :class="row.change === 'remove' ? 'text-muted line-through' : ''"
                        >
                            <template v-if="row.template">{{ templateLabel(row.template) }}</template>
                            <template v-else>{{ row.title || 'Reply in the same thread' }}</template>
                        </p>
                        <p v-if="row.added" class="text-xs text-muted">
                            {{ row.days }} business {{ row.days === 1 ? 'day' : 'days' }} after the step before
                        </p>
                        <div v-if="plan.can_change && (row.changeable || row.add_after)" class="flex flex-wrap gap-1">
                            <template v-if="row.changeable && row.change !== null && !row.added">
                                <UButton
                                    label="Undo change"
                                    color="neutral"
                                    variant="outline"
                                    size="xs"
                                    @click="undo(row)"
                                />
                            </template>
                            <template v-else-if="row.changeable && !row.added">
                                <UButton
                                    label="Swap template"
                                    color="neutral"
                                    variant="outline"
                                    size="xs"
                                    @click="openForm('swap', row)"
                                />
                                <UButton
                                    label="Remove"
                                    color="neutral"
                                    variant="ghost"
                                    size="xs"
                                    @click="remove(row)"
                                />
                            </template>
                            <UButton
                                v-if="row.added && row.changeable"
                                label="Remove"
                                color="neutral"
                                variant="ghost"
                                size="xs"
                                @click="undo(row)"
                            />
                            <UButton
                                v-if="row.add_after && !row.added"
                                label="Add email after"
                                icon="i-lucide-plus"
                                color="neutral"
                                variant="ghost"
                                size="xs"
                                @click="openForm('add', row)"
                            />
                        </div>
                    </div>
                </li>
            </ol>
        </template>
    </USlideover>

    <UModal v-model:open="formOpen" :title="formTitle" :ui="{ footer: 'justify-end' }">
        <template #body>
            <div class="flex flex-col gap-4">
                <UFormField label="Template" :error="errors.sales_template_id">
                    <USelectMenu
                        v-model="templateId"
                        :items="templateItems"
                        value-key="value"
                        placeholder="Pick a template"
                        class="w-full"
                        @update:model-value="version = 0"
                    />
                </UFormField>
                <UFormField label="Version" :error="errors.locked_version">
                    <USelect v-model="version" :items="versionItems" value-key="value" class="w-full" />
                </UFormField>
                <UFormField v-if="formKind === 'add'" label="Business days after" :error="errors.days">
                    <UInputNumber v-model="days" :min="0" :max="60" class="w-32" />
                </UFormField>
                <p v-if="errors.step_id" class="text-sm text-error">{{ errors.step_id }}</p>
            </div>
        </template>
        <template #footer>
            <UButton label="Cancel" color="neutral" variant="ghost" @click="formOpen = false" />
            <UButton
                :label="formKind === 'swap' ? 'Swap template' : 'Add email'"
                :loading="saving"
                :disabled="templateId === undefined"
                @click="submit"
            />
        </template>
    </UModal>
</template>
