<script setup lang="ts">
import type { DropdownMenuItem, FormError, FormErrorEvent } from '@nuxt/ui';
import { Head, Link, router } from '@inertiajs/vue3';
import { computed, nextTick, onMounted, ref, useTemplateRef, watch } from 'vue';

import PageHeader from '@/components/PageHeader.vue';
import SequenceCanvas from '@/components/SequenceCanvas.vue';
import SequenceStepFields from '@/components/SequenceStepFields.vue';
import UnsavedChanges from '@/components/UnsavedChanges.vue';
import StatusBadge from '@/components/StatusBadge.vue';
import { useConfirm } from '@/lib/confirm';
import { sequenceStatuses } from '@/lib/format';
import { isFirstEmail, stepMeta, stepPositions, usesTemplate, type BankTemplate, type Step } from '@/lib/sequences';
import type { SequenceStatus } from '@/types';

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
        track_opens: boolean;
        track_clicks: boolean;
    };
    mergeFields: string[];
    templates: BankTemplate[];
}>();

const confirm = useConfirm();
const formRef = useTemplateRef('formRef');

function initialForm() {
    return { name: props.sequence.name, steps: props.steps.map((step) => ({ ...step })) as Step[] };
}

const form = ref(initialForm());
const settings = ref({ ...props.settings });
const isDraft = computed(() => props.sequence.status === 'draft');

const positions = computed(() => stepPositions(form.value.steps));

type View = 'canvas' | 'list' | 'settings';
const views = [
    { label: 'Canvas', value: 'canvas', icon: 'i-lucide-workflow' },
    { label: 'List', value: 'list', icon: 'i-lucide-list' },
    { label: 'Settings', value: 'settings', icon: 'i-lucide-settings' },
];
const view = ref<View>('canvas');
const canvas = useTemplateRef('canvas');

onMounted(() => {
    const remembered = localStorage.getItem('sequence-editor-view');
    if (remembered === 'canvas' || remembered === 'list' || remembered === 'settings') {
        view.value = remembered;
    }
});

watch(view, async (value) => {
    localStorage.setItem('sequence-editor-view', value);
    if (value === 'canvas') {
        // The canvas measures itself, which it can't do while hidden.
        await nextTick();
        canvas.value?.fit();
    }
});

// Errors show on the fields in the list and settings tabs, so the page moves to the first one.
function showTabFor(names: string[]) {
    if (names.some((name) => name.startsWith('steps'))) {
        view.value = 'list';
    } else if (names.length > 0) {
        view.value = 'settings';
    }
}

const editing = ref<number | null>(null);
const editOpen = computed({
    get: () => editing.value !== null,
    set: (open) => {
        if (!open) {
            editing.value = null;
        }
    },
});

// New steps get IDs above the saved ones, so the server can tell them apart.
let nextId = Math.max(0, ...props.steps.map((step) => step.id)) + 1;

function newStep(type: Step['type'], at: number): Step {
    const id = nextId++;
    if (type === 'email') {
        return {
            id,
            type,
            subject: '',
            body: '',
            same_thread: !isFirstEmail(form.value.steps, at),
            fillable: false,
            sales_template_id: null,
            template_version: null,
        };
    }
    if (type === 'wait') {
        return { id, type, days: 2 };
    }

    return { id, type, task_type: 'call', title: '', note: '' };
}

function addStep(type: Step['type'], at = form.value.steps.length) {
    form.value.steps.splice(at, 0, newStep(type, at));
    return at;
}

function insertFromCanvas(at: number, type: Step['type']) {
    editing.value = addStep(type, at);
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

const editingTitle = computed(() => {
    if (editing.value === null || !form.value.steps[editing.value]) {
        return '';
    }
    const step = form.value.steps[editing.value];
    if (step.type === 'wait') {
        return 'Wait';
    }

    return `Step ${positions.value[editing.value].number}: ${stepMeta[step.type].label}`;
});

const addItems: DropdownMenuItem[] = [
    { label: 'Email', icon: stepMeta.email.icon, onSelect: () => addStep('email') },
    { label: 'Wait', icon: stepMeta.wait.icon, onSelect: () => addStep('wait') },
    { label: 'Task', icon: stepMeta.task.icon, onSelect: () => addStep('task') },
];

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
        if (step.type === 'email' && usesTemplate(step)) {
            if (step.sales_template_id === null) {
                const message = step.fillable
                    ? 'Pick a default template from the bank.'
                    : 'Pick a template from the bank.';
                errors.push({ name: `steps.${index}.sales_template_id`, message });
            } else if (step.template_version === null) {
                errors.push({ name: `steps.${index}.template_version`, message: 'Pick a published version.' });
            }
        } else if (step.type === 'email') {
            if ((isFirstEmail(state.steps, index) || !step.same_thread) && step.subject.trim() === '') {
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

const problems = computed(() =>
    validate(form.value).map((error) => {
        const index = Number((error.name || '').split('.')[1]);
        return Number.isNaN(index) ? error.message : `Step ${positions.value[index].number}: ${error.message}`;
    }),
);

const activating = ref(false);
const saving = ref(false);

function payload() {
    return { name: form.value.name, steps: form.value.steps, ...settings.value };
}

const saved = ref(JSON.stringify(payload()));
const dirty = computed(() => JSON.stringify(payload()) !== saved.value);

function showErrors(response: Record<string, string>) {
    showTabFor(Object.keys(response));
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

async function onError(event: FormErrorEvent) {
    showTabFor(event.errors.map((error) => error.name || ''));
    await nextTick();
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

            <UTabs v-model="view" :items="views" :content="false" class="w-fit" />

            <div
                v-show="view === 'canvas'"
                class="relative h-[calc(100dvh-16rem)] min-h-[520px] overflow-hidden rounded-lg border border-default"
            >
                <SequenceCanvas
                    ref="canvas"
                    :steps="form.steps"
                    :templates="templates"
                    @edit="(index) => (editing = index)"
                    @remove="remove"
                    @add="insertFromCanvas"
                />
                <div
                    class="absolute top-3 right-3 flex items-center gap-2 rounded-md border border-default bg-default p-1.5 px-3 shadow-sm"
                >
                    <UPopover v-if="problems.length > 0" :content="{ align: 'end' }">
                        <UButton
                            :label="problems.length === 1 ? '1 thing to fix' : `${problems.length} things to fix`"
                            icon="i-lucide-circle-alert"
                            size="sm"
                            color="warning"
                            variant="ghost"
                        />
                        <template #content>
                            <ul class="flex w-72 flex-col gap-2 p-3 text-sm">
                                <li v-for="problem in problems" :key="problem" class="flex items-start gap-2">
                                    <UIcon name="i-lucide-circle-alert" class="mt-0.5 size-4 shrink-0 text-warning" />
                                    <span class="text-highlighted">{{ problem }}</span>
                                </li>
                            </ul>
                        </template>
                    </UPopover>
                    <span v-else class="flex items-center gap-1.5 text-sm text-highlighted">
                        <UIcon name="i-lucide-circle-check" class="size-4 text-success" />
                        {{ isDraft ? 'Ready to activate' : 'No problems' }}
                    </span>
                </div>
            </div>

            <section v-show="view === 'list'" class="flex max-w-3xl flex-col" aria-label="Steps">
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
                                <span aria-hidden="true">{{ step.days === 1 ? 'business day' : 'business days' }}</span>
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
                                            <UBadge
                                                v-if="step.type === 'email' && step.fillable"
                                                label="Fillable"
                                                color="neutral"
                                                variant="subtle"
                                                size="sm"
                                            />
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

                                <SequenceStepFields
                                    v-model:step="form.steps[index]"
                                    :steps="form.steps"
                                    :index="index"
                                    :merge-fields="mergeFields"
                                    :templates="templates"
                                />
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

            <div v-show="view === 'settings'" class="grid max-w-3xl gap-6">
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

                <UCard :ui="{ body: 'flex flex-col gap-4' }">
                    <template #header>
                        <h2 class="text-sm font-semibold text-highlighted">Tracking</h2>
                    </template>
                    <USwitch v-model="settings.track_opens" label="Track opens" />
                    <USwitch v-model="settings.track_clicks" label="Track clicks" />
                </UCard>
            </div>
        </div>

        <USlideover v-model:open="editOpen" :title="editingTitle" :ui="{ footer: 'justify-end' }">
            <template #body>
                <SequenceStepFields
                    v-if="editing !== null && form.steps[editing]"
                    v-model:step="form.steps[editing]"
                    :steps="form.steps"
                    :index="editing"
                    :merge-fields="mergeFields"
                    :templates="templates"
                />
            </template>
            <template #footer>
                <UButton label="Done" @click="editing = null" />
            </template>
        </USlideover>
    </UForm>
</template>
