<script setup lang="ts">
import type { DropdownMenuItem } from '@nuxt/ui';
import { computed } from 'vue';

import { taskTypes } from '@/lib/format';
import {
    isFirstEmail,
    ownsSubject,
    pickedVersion,
    previousSubject,
    usesTemplate,
    type BankTemplate,
    type EmailStep,
    type Step,
} from '@/lib/sequences';
import type { TaskType } from '@/types';

type TextField = 'subject' | 'body';

const props = defineProps<{
    steps: Step[];
    index: number;
    mergeFields: string[];
    templates: BankTemplate[];
}>();

const step = defineModel<Step>('step', { required: true });

const sourceItems = [
    { value: 'write', label: 'Write it here' },
    { value: 'template', label: 'Bank template' },
];

function useTemplate(email: EmailStep, template: BankTemplate | undefined) {
    email.sales_template_id = template ? template.id : null;
    email.template_version = template ? template.versions[0].number : null;
}

const source = computed({
    get: () => (step.value.type === 'email' && usesTemplate(step.value) ? 'template' : 'write'),
    set: (value) => {
        const email = step.value as EmailStep;
        if (value === 'template') {
            useTemplate(email, props.templates[0]);
        } else {
            email.fillable = false;
            useTemplate(email, undefined);
        }
    },
});

const fillable = computed({
    get: () => step.value.type === 'email' && step.value.fillable,
    set: (value) => {
        const email = step.value as EmailStep;
        email.fillable = value;
        if (value && email.sales_template_id === null) {
            useTemplate(email, props.templates[0]);
        }
    },
});

const templateItems = computed(() => props.templates.map((template) => ({ value: template.id, label: template.name })));

const versionItems = computed(() => {
    if (step.value.type !== 'email') {
        return [];
    }
    const template = props.templates.find((candidate) => candidate.id === (step.value as EmailStep).sales_template_id);

    return template
        ? template.versions.map((version) => ({ value: version.number, label: `Version ${version.number}` }))
        : [];
});

const picked = computed(() => (step.value.type === 'email' ? pickedVersion(step.value, props.templates) : null));

const taskTypeItems = (Object.keys(taskTypes) as TaskType[]).map((value) => ({ value, label: taskTypes[value].label }));

const cursors = new Map<TextField, number>();

function rememberCursor(email: EmailStep, field: TextField, event: FocusEvent) {
    const target = event.target as HTMLInputElement | HTMLTextAreaElement;
    cursors.set(field, target.selectionStart === null ? email[field].length : target.selectionStart);
}

function mergeItems(email: EmailStep, field: TextField): DropdownMenuItem[] {
    return props.mergeFields.map((name) => ({
        label: name,
        onSelect: () => {
            const token = `{{${name}}}`;
            const at = cursors.has(field) ? (cursors.get(field) as number) : email[field].length;
            email[field] = email[field].slice(0, at) + token + email[field].slice(at);
            cursors.set(field, at + token.length);
        },
    }));
}
</script>

<template>
    <div v-if="step.type === 'email'" class="flex flex-col gap-3">
        <USwitch
            v-if="!isFirstEmail(steps, index)"
            v-model="step.same_thread"
            label="Reply in the same thread"
            :ui="{ label: 'text-sm font-normal' }"
        />
        <USwitch v-model="fillable" label="Fillable" :ui="{ label: 'text-sm font-normal' }" />
        <UFormField v-if="!step.fillable" label="Content">
            <URadioGroup v-model="source" :items="sourceItems" orientation="horizontal" />
        </UFormField>

        <template v-if="source === 'template'">
            <div class="grid gap-3 sm:grid-cols-[minmax(0,1fr)_9rem]">
                <UFormField
                    :label="step.fillable ? 'Default template' : 'Template'"
                    :name="`steps.${index}.sales_template_id`"
                >
                    <USelectMenu
                        :model-value="step.sales_template_id === null ? undefined : step.sales_template_id"
                        :items="templateItems"
                        value-key="value"
                        placeholder="Pick a template"
                        class="w-full"
                        @update:model-value="
                            (id: number) =>
                                useTemplate(
                                    step as EmailStep,
                                    templates.find((template) => template.id === id),
                                )
                        "
                    />
                </UFormField>
                <UFormField label="Version" :name="`steps.${index}.template_version`">
                    <USelect
                        :model-value="step.template_version === null ? undefined : step.template_version"
                        :items="versionItems"
                        value-key="value"
                        :disabled="versionItems.length === 0"
                        class="w-full"
                        @update:model-value="(number: number) => ((step as EmailStep).template_version = number)"
                    />
                </UFormField>
            </div>
            <p v-if="picked" class="truncate text-sm text-muted">
                {{
                    ownsSubject(steps, step, index)
                        ? picked.version.subject
                        : `Re: ${previousSubject(steps, index, templates)}`
                }}
            </p>
        </template>

        <UFormField v-else label="Subject" :name="`steps.${index}.subject`">
            <template v-if="ownsSubject(steps, step, index)" #hint>
                <UDropdownMenu :items="mergeItems(step, 'subject')" :content="{ align: 'end' }">
                    <UButton
                        label="Insert merge field"
                        trailing-icon="i-lucide-chevron-down"
                        color="neutral"
                        variant="link"
                        size="xs"
                        class="px-0"
                    />
                </UDropdownMenu>
            </template>
            <UInput
                v-if="!ownsSubject(steps, step, index)"
                :model-value="`Re: ${previousSubject(steps, index, templates)}`"
                disabled
                class="w-full"
            />
            <UInput
                v-else
                v-model="step.subject"
                class="w-full"
                @blur="(event: FocusEvent) => rememberCursor(step as EmailStep, 'subject', event)"
            />
        </UFormField>
        <UFormField v-if="source === 'write'" label="Message" :name="`steps.${index}.body`">
            <template #hint>
                <UDropdownMenu :items="mergeItems(step, 'body')" :content="{ align: 'end' }">
                    <UButton
                        label="Insert merge field"
                        trailing-icon="i-lucide-chevron-down"
                        color="neutral"
                        variant="link"
                        size="xs"
                        class="px-0"
                    />
                </UDropdownMenu>
            </template>
            <UTextarea
                v-model="step.body"
                :rows="5"
                autoresize
                class="w-full"
                @blur="(event: FocusEvent) => rememberCursor(step as EmailStep, 'body', event)"
            />
        </UFormField>
    </div>

    <div v-else-if="step.type === 'task'" class="flex flex-col gap-3">
        <div class="grid gap-3 sm:grid-cols-[10rem_minmax(0,1fr)]">
            <UFormField label="Type">
                <USelect v-model="step.task_type" :items="taskTypeItems" value-key="value" class="w-full" />
            </UFormField>
            <UFormField label="Title" :name="`steps.${index}.title`">
                <UInput v-model="step.title" class="w-full" />
            </UFormField>
        </div>
        <UFormField label="Note">
            <UTextarea v-model="step.note" :rows="2" autoresize class="w-full" />
        </UFormField>
    </div>

    <UFormField v-else label="Business days to wait">
        <UInputNumber v-model="step.days" :min="1" :max="60" class="w-32" />
    </UFormField>
</template>
