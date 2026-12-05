<script setup lang="ts">
import type { DropdownMenuItem } from '@nuxt/ui';
import { Head } from '@inertiajs/vue3';
import { computed, ref } from 'vue';

import PageHeader from '@/components/PageHeader.vue';
import StatusBadge from '@/components/StatusBadge.vue';
import { sequenceStatuses, taskTypes } from '@/lib/format';
import type { SequenceStatus, TaskType } from '@/types';

interface EmailStep {
    id: number;
    type: 'email';
    subject: string;
    body: string;
    same_thread: boolean;
}

interface WaitStep {
    id: number;
    type: 'wait';
    days: number;
}

interface TaskStep {
    id: number;
    type: 'task';
    task_type: TaskType;
    title: string;
    note: string;
}

type Step = EmailStep | WaitStep | TaskStep;

const props = defineProps<{
    sequence: {
        id: number;
        name: string;
        status: SequenceStatus;
        owner: { id: number; name: string };
    };
    steps: Step[];
    settings: {
        stop_on_reply: boolean;
        unenroll_company_on_reply: boolean;
        include_unsubscribe_link: boolean;
        send_days: string[];
        send_start: string;
        send_end: string;
    };
    mergeFields: string[];
}>();

const name = ref(props.sequence.name);
const steps = ref<Step[]>(props.steps.map((step) => ({ ...step })));
const settings = ref({ ...props.settings, send_days: [...props.settings.send_days] });

const weekdays = ['Mon', 'Tue', 'Wed', 'Thu', 'Fri', 'Sat', 'Sun'];

const stepMeta = {
    email: { label: 'Email', icon: 'i-lucide-mail' },
    wait: { label: 'Wait', icon: 'i-lucide-hourglass' },
    task: { label: 'Task', icon: 'i-lucide-list-checks' },
};

const taskTypeItems = (Object.keys(taskTypes) as TaskType[]).map((value) => ({ value, label: taskTypes[value].label }));

const days = computed(() => {
    let day = 1;

    return steps.value.map((step) => {
        const current = day;
        if (step.type === 'wait') {
            day += step.days;
        }

        return current;
    });
});

function previousSubject(index: number) {
    const earlier = steps.value.slice(0, index).filter((step): step is EmailStep => step.type === 'email');
    const first = earlier.find((step) => !step.same_thread);

    return first ? first.subject : '';
}

function isFirstEmail(index: number) {
    return !steps.value.slice(0, index).some((step) => step.type === 'email');
}

let nextId = Math.max(...props.steps.map((step) => step.id)) + 1;

function addStep(type: Step['type']) {
    const id = nextId++;
    if (type === 'email') {
        steps.value.push({ id, type, subject: '', body: '', same_thread: true });
    } else if (type === 'wait') {
        steps.value.push({ id, type, days: 2 });
    } else {
        steps.value.push({ id, type, task_type: 'call', title: '', note: '' });
    }
}

function move(index: number, offset: number) {
    const [step] = steps.value.splice(index, 1);
    steps.value.splice(index + offset, 0, step);
}

function remove(index: number) {
    steps.value.splice(index, 1);
}

const addItems: DropdownMenuItem[] = [
    { label: 'Email', icon: stepMeta.email.icon, onSelect: () => addStep('email') },
    { label: 'Wait', icon: stepMeta.wait.icon, onSelect: () => addStep('wait') },
    { label: 'Task', icon: stepMeta.task.icon, onSelect: () => addStep('task') },
];

function mergeItems(step: EmailStep): DropdownMenuItem[] {
    return props.mergeFields.map((field) => ({
        label: field,
        onSelect: () => {
            step.body = `${step.body}{{${field}}}`;
        },
    }));
}

function toggleDay(day: string) {
    const index = settings.value.send_days.indexOf(day);
    if (index === -1) {
        settings.value.send_days.push(day);
    } else {
        settings.value.send_days.splice(index, 1);
    }
}
</script>

<template>
    <Head :title="`Edit ${sequence.name}`" />

    <PageHeader :title="sequence.name" :back="{ href: '/sequences', label: 'Sequences' }">
        <template #badges>
            <StatusBadge :tone="sequenceStatuses[sequence.status].tone">
                {{ sequenceStatuses[sequence.status].label }}
            </StatusBadge>
        </template>
        <template #actions>
            <UButton label="Save draft" color="neutral" variant="outline" />
            <UButton label="Activate sequence" icon="i-lucide-play" />
        </template>
    </PageHeader>

    <div class="grid gap-6 lg:grid-cols-[minmax(0,1fr)_340px]">
        <section class="flex flex-col">
            <ol class="flex flex-col">
                <li v-for="(step, index) in steps" :key="step.id" class="relative flex gap-4 pb-4">
                    <div class="flex flex-col items-center">
                        <span
                            class="flex size-8 shrink-0 items-center justify-center rounded-full border border-default bg-default text-sm font-medium text-highlighted tabular-nums"
                        >
                            {{ index + 1 }}
                        </span>
                        <span class="mt-1 w-px flex-1 bg-(--ui-border)" />
                    </div>

                    <UCard class="min-w-0 flex-1" :ui="{ header: 'px-4 py-3 sm:px-4', body: 'p-4 sm:p-4' }">
                        <template #header>
                            <div class="flex items-center justify-between gap-3">
                                <div class="flex items-center gap-2">
                                    <UIcon :name="stepMeta[step.type].icon" class="size-4 text-muted" />
                                    <span class="text-sm font-medium text-highlighted">
                                        {{ stepMeta[step.type].label }}
                                    </span>
                                    <span class="text-xs text-muted">Day {{ days[index] }}</span>
                                </div>
                                <div class="flex items-center gap-0.5">
                                    <UButton
                                        icon="i-lucide-arrow-up"
                                        color="neutral"
                                        variant="ghost"
                                        size="xs"
                                        aria-label="Move step up"
                                        :disabled="index === 0"
                                        @click="move(index, -1)"
                                    />
                                    <UButton
                                        icon="i-lucide-arrow-down"
                                        color="neutral"
                                        variant="ghost"
                                        size="xs"
                                        aria-label="Move step down"
                                        :disabled="index === steps.length - 1"
                                        @click="move(index, 1)"
                                    />
                                    <UButton
                                        icon="i-lucide-trash-2"
                                        color="neutral"
                                        variant="ghost"
                                        size="xs"
                                        aria-label="Delete step"
                                        @click="remove(index)"
                                    />
                                </div>
                            </div>
                        </template>

                        <div v-if="step.type === 'email'" class="flex flex-col gap-3">
                            <USwitch
                                v-if="!isFirstEmail(index)"
                                v-model="step.same_thread"
                                label="Reply in the same thread"
                                :ui="{ label: 'text-sm font-normal' }"
                            />
                            <UFormField label="Subject">
                                <UInput
                                    v-if="step.same_thread && !isFirstEmail(index)"
                                    :model-value="`Re: ${previousSubject(index)}`"
                                    disabled
                                    class="w-full"
                                />
                                <UInput v-else v-model="step.subject" class="w-full" />
                            </UFormField>
                            <UFormField label="Message">
                                <template #hint>
                                    <UDropdownMenu :items="mergeItems(step)" :content="{ align: 'end' }">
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
                                <UTextarea v-model="step.body" :rows="5" autoresize class="w-full" />
                            </UFormField>
                        </div>

                        <div v-else-if="step.type === 'wait'" class="flex items-center gap-2 text-sm">
                            <span>Wait</span>
                            <UInputNumber v-model="step.days" :min="1" :max="60" class="w-28" />
                            <span>business days before the next step</span>
                        </div>

                        <div v-else class="flex flex-col gap-3">
                            <div class="grid gap-3 sm:grid-cols-[10rem_minmax(0,1fr)]">
                                <UFormField label="Type">
                                    <USelect
                                        v-model="step.task_type"
                                        :items="taskTypeItems"
                                        value-key="value"
                                        class="w-full"
                                    />
                                </UFormField>
                                <UFormField label="Title">
                                    <UInput v-model="step.title" class="w-full" />
                                </UFormField>
                            </div>
                            <UFormField label="Note for the rep">
                                <UTextarea v-model="step.note" :rows="2" autoresize class="w-full" />
                            </UFormField>
                            <p class="text-xs text-muted">
                                Creates a task for the contact's owner. The sequence moves on once it's completed.
                            </p>
                        </div>
                    </UCard>
                </li>
            </ol>

            <div class="flex gap-4">
                <span class="w-8 shrink-0" />
                <UDropdownMenu :items="addItems">
                    <UButton label="Add step" icon="i-lucide-plus" color="neutral" variant="outline" />
                </UDropdownMenu>
            </div>
        </section>

        <aside class="flex flex-col gap-6">
            <UCard title="Sequence">
                <div class="flex flex-col gap-4">
                    <UFormField label="Name">
                        <UInput v-model="name" class="w-full" />
                    </UFormField>
                    <div class="text-sm">
                        <div class="text-xs text-muted">Sends from</div>
                        <div class="mt-0.5 text-highlighted">The enrolling rep's Microsoft 365 mailbox</div>
                    </div>
                </div>
            </UCard>

            <UCard title="Replies" :ui="{ body: 'flex flex-col gap-4' }">
                <USwitch
                    v-model="settings.stop_on_reply"
                    label="Stop when the contact replies"
                    description="Out-of-office replies don't stop the sequence."
                />
                <USwitch
                    v-model="settings.unenroll_company_on_reply"
                    label="Stop for everyone at the same company"
                    description="When one contact replies, other contacts from their company leave this sequence too."
                />
            </UCard>

            <UCard title="Send window">
                <div class="flex flex-col gap-4">
                    <div class="flex flex-wrap gap-1">
                        <UButton
                            v-for="day in weekdays"
                            :key="day"
                            :label="day"
                            size="xs"
                            :color="settings.send_days.includes(day) ? 'primary' : 'neutral'"
                            :variant="settings.send_days.includes(day) ? 'soft' : 'outline'"
                            @click="toggleDay(day)"
                        />
                    </div>
                    <div class="flex items-end gap-2">
                        <UFormField label="From">
                            <UInput v-model="settings.send_start" type="time" />
                        </UFormField>
                        <UFormField label="Until">
                            <UInput v-model="settings.send_end" type="time" />
                        </UFormField>
                    </div>
                    <p class="text-xs text-muted">Uses each rep's own timezone.</p>
                </div>
            </UCard>

            <UCard title="Unsubscribe link">
                <USwitch
                    v-model="settings.include_unsubscribe_link"
                    label="Add an unsubscribe link to each email"
                    description="Suppressed contacts are always skipped, with or without the link."
                />
            </UCard>
        </aside>
    </div>
</template>
