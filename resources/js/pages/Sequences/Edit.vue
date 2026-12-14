<script setup lang="ts">
import type { DropdownMenuItem, FormError, FormErrorEvent } from '@nuxt/ui';
import { Head, Link, router } from '@inertiajs/vue3';
import { computed, ref, useTemplateRef } from 'vue';

import PageHeader from '@/components/PageHeader.vue';
import UnsavedChanges from '@/components/UnsavedChanges.vue';
import StatusBadge from '@/components/StatusBadge.vue';
import { useConfirm } from '@/lib/confirm';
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
type TextField = 'subject' | 'body';

const props = defineProps<{
    sequence: {
        id: number;
        name: string;
        status: SequenceStatus;
        owner: { id: number; name: string };
        active_enrollments: number;
    };
    steps: Step[];
    settings: {
        stop_on_reply: boolean;
        unenroll_company_on_reply: boolean;
        include_unsubscribe_link: boolean;
    };
    mergeFields: string[];
}>();

const confirm = useConfirm();
const formRef = useTemplateRef('formRef');

function initialForm() {
    return { name: props.sequence.name, steps: props.steps.map((step) => ({ ...step })) as Step[] };
}

const form = ref(initialForm());
const settings = ref({ ...props.settings });
const isDraft = computed(() => props.sequence.status === 'draft');

const stepMeta = {
    email: { label: 'Email', icon: 'i-lucide-mail' },
    wait: { label: 'Wait', icon: 'i-lucide-hourglass' },
    task: { label: 'Task', icon: 'i-lucide-list-checks' },
};

const taskTypeItems = (Object.keys(taskTypes) as TaskType[]).map((value) => ({ value, label: taskTypes[value].label }));

// Waits aren't numbered, so each email or task step gets its number and business day here.
const positions = computed(() => {
    let number = 0;
    let day = 1;

    return form.value.steps.map((step) => {
        if (step.type === 'wait') {
            day += step.days;
            return { number: 0, day };
        }
        number += 1;
        return { number, day };
    });
});

function previousSubject(index: number) {
    const earlier = form.value.steps.slice(0, index).filter((step): step is EmailStep => step.type === 'email');
    const threadStart = earlier.findLast((step) => !step.same_thread);

    return threadStart ? threadStart.subject : '';
}

function isFirstEmail(index: number) {
    return !form.value.steps.slice(0, index).some((step) => step.type === 'email');
}

function ownsSubject(step: EmailStep, index: number) {
    return isFirstEmail(index) || !step.same_thread;
}

// New steps get IDs above the saved ones, so the server can tell them apart.
let nextId = Math.max(0, ...props.steps.map((step) => step.id)) + 1;

function addStep(type: Step['type']) {
    const id = nextId++;
    if (type === 'email') {
        form.value.steps.push({ id, type, subject: '', body: '', same_thread: !isFirstEmail(form.value.steps.length) });
    } else if (type === 'wait') {
        form.value.steps.push({ id, type, days: 2 });
    } else {
        form.value.steps.push({ id, type, task_type: 'call', title: '', note: '' });
    }
}

function move(index: number, offset: number) {
    const [step] = form.value.steps.splice(index, 1);
    form.value.steps.splice(index + offset, 0, step);
}

async function remove(index: number) {
    const step = form.value.steps[index];
    const confirmed = await confirm({
        title: step.type === 'wait' ? 'Delete this wait?' : `Delete step ${positions.value[index].number}?`,
        description:
            step.type === 'wait'
                ? 'The steps after it move up.'
                : 'Its content is deleted and the steps after it move up.',
        confirmLabel: 'Delete step',
    });
    if (confirmed) {
        form.value.steps.splice(index, 1);
    }
}

const addItems: DropdownMenuItem[] = [
    { label: 'Email', icon: stepMeta.email.icon, onSelect: () => addStep('email') },
    { label: 'Wait', icon: stepMeta.wait.icon, onSelect: () => addStep('wait') },
    { label: 'Task', icon: stepMeta.task.icon, onSelect: () => addStep('task') },
];

const cursors = new Map<string, number>();

function rememberCursor(step: EmailStep, field: TextField, event: FocusEvent) {
    const target = event.target as HTMLInputElement | HTMLTextAreaElement;
    cursors.set(`${step.id}:${field}`, target.selectionStart === null ? step[field].length : target.selectionStart);
}

function mergeItems(step: EmailStep, field: TextField): DropdownMenuItem[] {
    return props.mergeFields.map((name) => ({
        label: name,
        onSelect: () => {
            const token = `{{${name}}}`;
            const key = `${step.id}:${field}`;
            const at = cursors.has(key) ? (cursors.get(key) as number) : step[field].length;
            step[field] = step[field].slice(0, at) + token + step[field].slice(at);
            cursors.set(key, at + token.length);
        },
    }));
}

function validate(state: typeof form.value): FormError[] {
    const errors: FormError[] = [];
    if (state.name.trim() === '') {
        errors.push({ name: 'name', message: 'Give the sequence a name.' });
    }
    if (!state.steps.some((step) => step.type === 'email')) {
        errors.push({ name: 'steps', message: 'Add at least one email step.' });
    }
    if (state.steps.length > 0 && state.steps[state.steps.length - 1].type === 'wait') {
        errors.push({ name: 'steps', message: "A sequence can't end with a wait." });
    }
    state.steps.forEach((step, index) => {
        if (step.type === 'email') {
            if (ownsSubject(step, index) && step.subject.trim() === '') {
                errors.push({ name: `steps.${index}.subject`, message: 'Add a subject.' });
            }
            if (step.body.trim() === '') {
                errors.push({ name: `steps.${index}.body`, message: 'Write the message.' });
            }
        }
        if (step.type === 'task' && step.title.trim() === '') {
            errors.push({ name: `steps.${index}.title`, message: 'Add a title so the owner knows what to do.' });
        }
    });

    return errors;
}

const activating = ref(false);
const saving = ref(false);

function payload() {
    return { name: form.value.name, steps: form.value.steps, ...settings.value };
}

const saved = ref(JSON.stringify(payload()));
const dirty = computed(() => JSON.stringify(payload()) !== saved.value);

function showErrors(response: Record<string, string>) {
    formRef.value?.setErrors(Object.entries(response).map(([name, message]) => ({ name, message })));
}

function activate() {
    router.post(`/sequences/${props.sequence.id}/activation`, payload(), {
        preserveScroll: true,
        onStart: () => (activating.value = true),
        onFinish: () => (activating.value = false),
        onError: showErrors,
    });
}

function onError(event: FormErrorEvent) {
    const first = event.errors[0];
    if (first && first.id) {
        document.getElementById(first.id)?.focus();
    }
}

function save() {
    router.patch(`/sequences/${props.sequence.id}`, payload(), {
        preserveScroll: true,
        onStart: () => (saving.value = true),
        onFinish: () => (saving.value = false),
        onError: showErrors,
        onSuccess: () => {
            formRef.value?.clear();
            form.value = initialForm();
            settings.value = { ...props.settings };
            saved.value = JSON.stringify(payload());
            nextId = Math.max(0, ...props.steps.map((step) => step.id)) + 1;
        },
    });
}
</script>

<template>
    <UnsavedChanges :dirty="dirty" />
    <Head :title="`Edit ${form.name === '' ? 'Untitled sequence' : form.name}`" />

    <UForm
        id="sequence-form"
        :inert="saving || activating"
        ref="formRef"
        :state="form"
        :validate="validate"
        :validate-on="[]"
        @submit="activate"
        @error="onError"
    >
        <div class="flex flex-col gap-6">
            <PageHeader
                :title="form.name === '' ? 'Untitled sequence' : form.name"
                :back="
                    isDraft
                        ? { href: '/sequences', label: 'Sequences' }
                        : { href: `/sequences/${sequence.id}`, label: sequence.name }
                "
            >
                <template #badges>
                    <UBadge v-if="dirty" label="Unsaved changes" color="warning" variant="subtle" size="sm" />
                    <StatusBadge :tone="sequenceStatuses[sequence.status].tone">
                        {{ sequenceStatuses[sequence.status].label }}
                    </StatusBadge>
                </template>
                <template #actions>
                    <template v-if="isDraft">
                        <UButton label="Save draft" color="neutral" variant="outline" :loading="saving" @click="save" />
                        <UButton type="submit" label="Activate sequence" icon="i-lucide-play" :loading="activating" />
                    </template>
                    <UButton v-else label="Save changes" :loading="saving" @click="save" />
                </template>
            </PageHeader>

            <UAlert
                v-if="!isDraft"
                color="info"
                variant="subtle"
                icon="i-lucide-info"
                :title="`${sequence.active_enrollments} contacts are in this sequence`"
                description="Changes apply to the next step each contact reaches. Steps that already went out aren't sent again."
            />

            <div class="grid gap-6 lg:grid-cols-[minmax(0,1fr)_340px]">
                <section class="flex flex-col" aria-label="Steps">
                    <UFormField name="steps" class="mb-3" />

                    <div
                        v-if="form.steps.length === 0"
                        class="mb-4 flex flex-col items-center gap-3 rounded-md border border-dashed border-default px-6 py-10 text-center"
                    >
                        <p class="text-sm text-muted">No steps yet. Start with the first email.</p>
                        <UButton label="Add the first email" icon="i-lucide-plus" size="sm" @click="addStep('email')" />
                    </div>

                    <ol class="flex flex-col">
                        <li v-for="(step, index) in form.steps" :key="step.id" class="relative flex gap-4">
                            <template v-if="step.type === 'wait'">
                                <div class="flex w-8 shrink-0 justify-center">
                                    <span class="w-px border-l border-dashed border-accented" />
                                </div>
                                <div class="flex min-w-0 flex-1 flex-wrap items-center gap-2 py-2 text-sm text-muted">
                                    <UIcon name="i-lucide-hourglass" class="size-4" />
                                    <span aria-hidden="true">Wait</span>
                                    <UInputNumber
                                        v-model="step.days"
                                        :min="1"
                                        :max="60"
                                        size="sm"
                                        class="w-24"
                                        aria-label="Business days to wait"
                                    />
                                    <span aria-hidden="true">{{
                                        step.days === 1 ? 'business day' : 'business days'
                                    }}</span>
                                    <div class="ml-auto flex items-center gap-0.5">
                                        <UButton
                                            icon="i-lucide-arrow-up"
                                            color="neutral"
                                            variant="ghost"
                                            size="xs"
                                            aria-label="Move wait up"
                                            :disabled="index === 0"
                                            @click="move(index, -1)"
                                        />
                                        <UButton
                                            icon="i-lucide-arrow-down"
                                            color="neutral"
                                            variant="ghost"
                                            size="xs"
                                            aria-label="Move wait down"
                                            :disabled="index === form.steps.length - 1"
                                            @click="move(index, 1)"
                                        />
                                        <UButton
                                            icon="i-lucide-trash-2"
                                            color="neutral"
                                            variant="ghost"
                                            size="xs"
                                            aria-label="Delete wait"
                                            @click="remove(index)"
                                        />
                                    </div>
                                </div>
                            </template>

                            <template v-else>
                                <div class="flex flex-col items-center">
                                    <span
                                        class="flex size-8 shrink-0 items-center justify-center rounded-full border border-default bg-default text-sm font-medium text-highlighted tabular-nums"
                                    >
                                        {{ positions[index].number }}
                                    </span>
                                    <span class="mt-1 w-px flex-1 bg-(--ui-border)" />
                                </div>

                                <UCard
                                    class="mb-2 min-w-0 flex-1"
                                    :ui="{ header: 'px-4 py-3 sm:px-4', body: 'p-4 sm:p-4' }"
                                >
                                    <template #header>
                                        <div class="flex items-center justify-between gap-3">
                                            <div class="flex items-center gap-2">
                                                <UIcon :name="stepMeta[step.type].icon" class="size-4 text-muted" />
                                                <h2 class="text-sm font-semibold text-highlighted">
                                                    Step {{ positions[index].number }}: {{ stepMeta[step.type].label }}
                                                </h2>
                                                <span class="text-xs text-muted">
                                                    Business day {{ positions[index].day }}
                                                </span>
                                            </div>
                                            <div class="flex items-center gap-0.5">
                                                <UButton
                                                    icon="i-lucide-arrow-up"
                                                    color="neutral"
                                                    variant="ghost"
                                                    size="xs"
                                                    :aria-label="`Move step ${positions[index].number} up`"
                                                    :disabled="index === 0"
                                                    @click="move(index, -1)"
                                                />
                                                <UButton
                                                    icon="i-lucide-arrow-down"
                                                    color="neutral"
                                                    variant="ghost"
                                                    size="xs"
                                                    :aria-label="`Move step ${positions[index].number} down`"
                                                    :disabled="index === form.steps.length - 1"
                                                    @click="move(index, 1)"
                                                />
                                                <UButton
                                                    icon="i-lucide-trash-2"
                                                    color="neutral"
                                                    variant="ghost"
                                                    size="xs"
                                                    :aria-label="`Delete step ${positions[index].number}`"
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
                                        <UFormField label="Subject" :name="`steps.${index}.subject`">
                                            <template v-if="ownsSubject(step, index)" #hint>
                                                <UDropdownMenu
                                                    :items="mergeItems(step, 'subject')"
                                                    :content="{ align: 'end' }"
                                                >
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
                                                v-if="!ownsSubject(step, index)"
                                                :model-value="`Re: ${previousSubject(index)}`"
                                                disabled
                                                class="w-full"
                                            />
                                            <UInput
                                                v-else
                                                v-model="step.subject"
                                                class="w-full"
                                                @blur="(event: FocusEvent) => rememberCursor(step, 'subject', event)"
                                            />
                                        </UFormField>
                                        <UFormField label="Message" :name="`steps.${index}.body`">
                                            <template #hint>
                                                <UDropdownMenu
                                                    :items="mergeItems(step, 'body')"
                                                    :content="{ align: 'end' }"
                                                >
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
                                                @blur="(event: FocusEvent) => rememberCursor(step, 'body', event)"
                                            />
                                        </UFormField>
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
                                            <UFormField label="Title" :name="`steps.${index}.title`">
                                                <UInput v-model="step.title" class="w-full" />
                                            </UFormField>
                                        </div>
                                        <UFormField label="Note">
                                            <UTextarea v-model="step.note" :rows="2" autoresize class="w-full" />
                                        </UFormField>
                                    </div>
                                </UCard>
                            </template>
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
                    <UCard>
                        <template #header>
                            <h2 class="text-sm font-semibold text-highlighted">Sequence</h2>
                        </template>
                        <div class="flex flex-col gap-4">
                            <UFormField label="Name" name="name">
                                <UInput v-model="form.name" class="w-full" />
                            </UFormField>
                            <dl class="flex flex-col gap-3 text-sm">
                                <div>
                                    <dt class="text-xs text-muted">Sends from</dt>
                                    <dd class="mt-0.5 text-highlighted">Each contact owner's mailbox</dd>
                                </div>
                                <div>
                                    <dt class="text-xs text-muted">Send times</dt>
                                    <dd class="mt-0.5 text-highlighted">
                                        During each owner's business hours, set on their
                                        <Link href="/account" class="text-primary hover:underline">account page</Link>
                                    </dd>
                                </div>
                            </dl>
                        </div>
                    </UCard>

                    <UCard :ui="{ body: 'flex flex-col gap-4' }">
                        <template #header>
                            <h2 class="text-sm font-semibold text-highlighted">Replies</h2>
                        </template>
                        <USwitch v-model="settings.stop_on_reply" label="Stop when the contact replies" />
                        <USwitch
                            v-model="settings.unenroll_company_on_reply"
                            :disabled="!settings.stop_on_reply"
                            label="Stop for everyone at the same company"
                        />
                    </UCard>

                    <UCard>
                        <template #header>
                            <h2 class="text-sm font-semibold text-highlighted">Unsubscribe link</h2>
                        </template>
                        <USwitch
                            v-model="settings.include_unsubscribe_link"
                            label="Add an unsubscribe link to each email"
                        />
                    </UCard>
                </aside>
            </div>
        </div>
    </UForm>
</template>
