<script setup lang="ts">
import type { DropdownMenuItem } from '@nuxt/ui';

import { taskTypes } from '@/lib/format';
import { isFirstEmail, ownsSubject, previousSubject, type EmailStep, type Step } from '@/lib/sequences';
import type { TaskType } from '@/types';

type TextField = 'subject' | 'body';

const props = defineProps<{
    steps: Step[];
    index: number;
    mergeFields: string[];
}>();

const step = defineModel<Step>('step', { required: true });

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
        <UFormField label="Subject" :name="`steps.${index}.subject`">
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
                :model-value="`Re: ${previousSubject(steps, index)}`"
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
        <UFormField label="Message" :name="`steps.${index}.body`">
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
