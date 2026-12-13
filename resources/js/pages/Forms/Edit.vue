<script setup lang="ts">
import type { DropdownMenuItem, FormError, FormErrorEvent } from '@nuxt/ui';
import { Head, router } from '@inertiajs/vue3';
import { computed, nextTick, onBeforeUnmount, onMounted, ref, useTemplateRef } from 'vue';

import CopyTextButton from '@/components/CopyTextButton.vue';
import PageHeader from '@/components/PageHeader.vue';
import StatusBadge from '@/components/StatusBadge.vue';
import { formatDateTime, lifecycleStages } from '@/lib/format';
import type { LifecycleStage } from '@/types';

type FieldType = 'email' | 'text' | 'dropdown' | 'number' | 'date' | 'checkbox';
type OptInMode = 'off' | 'checkbox' | 'auto';

interface AvailableField {
    key: string;
    label: string;
    type: FieldType;
    group: 'contact' | 'custom';
    options: string[];
}

interface FormField {
    key: string;
    label: string;
    placeholder: string;
    required: boolean;
}

const props = defineProps<{
    appUrl: string;
    form: {
        id: number;
        name: string;
        status: 'active' | 'paused';
        heading: string;
        fields: FormField[];
        list_id: number | null;
        subscriptions: { subscription_type_id: number; mode: OptInMode; label: string }[];
        lifecycle_stage: LifecycleStage;
        after_submit: 'message' | 'redirect';
        success_message: string;
        redirect_url: string;
        submit_label: string;
        allowed_domains: string[];
        updated_at: string;
        updated_by: { id: number; name: string };
    };
    availableFields: AvailableField[];
    lists: { id: number; name: string }[];
    subscriptionTypes: { id: number; name: string }[];
}>();

function initial(): typeof props.form {
    return JSON.parse(JSON.stringify(props.form));
}

const form = ref(initial());
const saved = ref(JSON.stringify(form.value));
const dirty = computed(() => JSON.stringify(form.value) !== saved.value);

const tab = ref('fields');
const tabs = [
    { label: 'Fields', value: 'fields', slot: 'fields' as const, icon: 'i-lucide-text-cursor-input' },
    { label: 'After submit', value: 'after', slot: 'after' as const, icon: 'i-lucide-circle-check' },
    { label: 'Embed', value: 'embed', slot: 'embed' as const, icon: 'i-lucide-code' },
];

const definitions = Object.fromEntries(props.availableFields.map((field) => [field.key, field]));
const typeNames = Object.fromEntries(props.subscriptionTypes.map((type) => [type.id, type.name]));

const typeLabels: Record<FieldType, string> = {
    email: 'Email',
    text: 'Text',
    dropdown: 'Dropdown',
    number: 'Number',
    date: 'Date',
    checkbox: 'Checkbox',
};

const previewFields = computed(() =>
    form.value.fields.map((field) => ({
        ...field,
        type: definitions[field.key].type,
        options: definitions[field.key].options,
    })),
);

function unusedFields(group: AvailableField['group']) {
    return props.availableFields.filter(
        (field) => field.group === group && !form.value.fields.some((added) => added.key === field.key),
    );
}

const addItems = computed(() => {
    const groups: DropdownMenuItem[][] = [];
    const contact = unusedFields('contact');
    const custom = unusedFields('custom');
    if (contact.length > 0) {
        groups.push([
            { type: 'label', label: 'Contact fields' },
            ...contact.map((field) => ({ label: field.label, onSelect: () => addField(field) })),
        ]);
    }
    if (custom.length > 0) {
        groups.push([
            { type: 'label', label: 'Custom fields' },
            ...custom.map((field) => ({ label: field.label, onSelect: () => addField(field) })),
        ]);
    }

    return groups;
});

function addField(field: AvailableField) {
    form.value.fields.push({ key: field.key, label: field.label, placeholder: '', required: false });
}

function move(index: number, offset: number) {
    const [field] = form.value.fields.splice(index, 1);
    form.value.fields.splice(index + offset, 0, field);
}

function removeField(index: number) {
    form.value.fields.splice(index, 1);
}

const stageOptions = Object.entries(lifecycleStages).map(([value, { label }]) => ({ value, label }));

const modeItems: { value: OptInMode; label: string }[] = [
    { value: 'off', label: "Don't opt in" },
    { value: 'checkbox', label: 'Show a checkbox' },
    { value: 'auto', label: 'Opt in without asking' },
];

const afterSubmitItems = [
    { value: 'message', label: 'Show a message' },
    { value: 'redirect', label: 'Go to a page' },
];

const checkboxConsents = computed(() => form.value.subscriptions.filter((item) => item.mode === 'checkbox'));

const hostedUrl = computed(() => `${props.appUrl}/f/${props.form.id}`);
// A literal closing script tag here would end this SFC's script block.
const closingScriptTag = '</' + 'script>';
const scriptSnippet = computed(
    () =>
        `<div data-waystation-form="${props.form.id}"></div>\n<script src="${props.appUrl}/f/embed.js" async>${closingScriptTag}`,
);
const iframeSnippet = computed(
    () =>
        `<iframe src="${hostedUrl.value}?embed=1" title="${form.value.name}" width="100%" height="640" style="border: 0"></iframe>`,
);

const preview = ref<'form' | 'done'>('form');
const previewTabs = [
    { label: 'Form', value: 'form' },
    { label: 'After submit', value: 'done' },
];

const urlPattern = /^https?:\/\/[^\s/$.?#].[^\s]*$/i;
const domainPattern = /^(\*\.)?([a-z0-9-]+\.)+[a-z]{2,}$/i;

function validate(state: typeof form.value): FormError[] {
    const errors: FormError[] = [];
    if (state.name.trim() === '') {
        errors.push({ name: 'name', message: 'Give the form a name.' });
    }
    state.fields.forEach((field, index) => {
        if (field.label.trim() === '') {
            errors.push({ name: `fields.${index}.label`, message: 'Add a label.' });
        }
    });
    if (state.submit_label.trim() === '') {
        errors.push({ name: 'submit_label', message: 'Add a label for the button.' });
    }
    state.subscriptions.forEach((item, index) => {
        if (item.mode === 'checkbox' && item.label.trim() === '') {
            errors.push({ name: `subscriptions.${index}.label`, message: 'Add the text shown next to the checkbox.' });
        }
    });
    if (state.after_submit === 'message' && state.success_message.trim() === '') {
        errors.push({ name: 'success_message', message: 'Write the message visitors see.' });
    }
    if (state.after_submit === 'redirect' && !urlPattern.test(state.redirect_url)) {
        errors.push({ name: 'redirect_url', message: 'Enter a full URL, like https://northwind.io/thanks.' });
    }
    const badDomains = state.allowed_domains.filter((domain) => !domainPattern.test(domain));
    if (badDomains.length > 0) {
        errors.push({ name: 'allowed_domains', message: `Check ${badDomains.join(', ')}.` });
    }

    return errors;
}

function tabFor(name: string | undefined) {
    if (name === 'name' || (name && name.startsWith('fields'))) {
        return 'fields';
    }
    if (name === 'allowed_domains') {
        return 'embed';
    }

    return 'after';
}

async function onError(event: FormErrorEvent) {
    const first = event.errors[0];
    if (!first) {
        return;
    }
    tab.value = tabFor(first.name);
    await nextTick();
    if (first.id) {
        document.getElementById(first.id)?.focus();
    }
}

const builder = useTemplateRef('builder');
const saving = ref(false);

function save() {
    const state = form.value;
    const data = {
        name: state.name,
        heading: state.heading,
        fields: state.fields,
        list_id: state.list_id,
        subscriptions: state.subscriptions,
        lifecycle_stage: state.lifecycle_stage,
        after_submit: state.after_submit,
        success_message: state.success_message,
        redirect_url: state.redirect_url,
        submit_label: state.submit_label,
        allowed_domains: state.allowed_domains,
    };
    router.patch(`/forms/${props.form.id}`, data, {
        preserveScroll: true,
        onStart: () => (saving.value = true),
        onFinish: () => (saving.value = false),
        onError: (response: Record<string, string>) => {
            const errors = Object.entries(response).map(([name, message]) => ({ name, message }));
            builder.value?.setErrors(errors);
            tab.value = tabFor(errors[0].name);
        },
        onSuccess: () => {
            form.value = initial();
            saved.value = JSON.stringify(form.value);
        },
    });
}

function discardChanges() {
    form.value = initial();
    saved.value = JSON.stringify(form.value);
}

const unsavedMessage = 'You have unsaved changes. Leave without saving?';

function warnBeforeUnload(event: BeforeUnloadEvent) {
    if (dirty.value) {
        event.preventDefault();
    }
}

let removeRouterGuard: () => void;

onMounted(() => {
    window.addEventListener('beforeunload', warnBeforeUnload);
    removeRouterGuard = router.on('before', (event) => {
        if (event.detail.visit.method === 'get' && dirty.value) {
            return window.confirm(unsavedMessage);
        }
    });
});

onBeforeUnmount(() => {
    window.removeEventListener('beforeunload', warnBeforeUnload);
    removeRouterGuard();
});
</script>

<template>
    <Head :title="`Edit ${form.name}`" />

    <PageHeader
        :title="form.name === '' ? 'Untitled form' : form.name"
        :back="{ href: `/forms/${props.form.id}`, label: props.form.name }"
    >
        <template #badges>
            <StatusBadge :tone="props.form.status === 'active' ? 'ok' : 'warn'">
                {{ props.form.status === 'active' ? 'Active' : 'Paused' }}
            </StatusBadge>
            <UBadge v-if="dirty" label="Unsaved changes" color="warning" variant="subtle" size="sm" />
        </template>
        <template #meta>
            <p class="mt-1 text-sm text-muted">
                Last saved {{ formatDateTime(props.form.updated_at) }} by {{ props.form.updated_by.name }}.
            </p>
        </template>
        <template #actions>
            <UButton
                label="Discard changes"
                color="neutral"
                variant="ghost"
                :disabled="!dirty"
                @click="discardChanges"
            />
            <UButton type="submit" form="form-builder" label="Save form" :disabled="!dirty" :loading="saving" />
        </template>
    </PageHeader>

    <div class="grid grid-cols-1 items-start gap-6 lg:grid-cols-[minmax(0,1fr)_minmax(0,400px)]">
        <UForm
            id="form-builder"
            ref="builder"
            :state="form"
            :validate="validate"
            :validate-on="[]"
            class="min-w-0"
            @submit="save"
            @error="onError"
        >
            <UTabs v-model="tab" :items="tabs" variant="link" class="w-full" :ui="{ content: 'pt-4' }">
                <template #fields>
                    <div class="flex flex-col gap-6">
                        <UCard :ui="{ body: 'grid grid-cols-1 gap-4 sm:grid-cols-2' }">
                            <UFormField label="Form name" name="name">
                                <UInput v-model="form.name" class="w-full" autocomplete="off" />
                            </UFormField>
                            <UFormField label="Heading" name="heading" hint="Optional">
                                <UInput v-model="form.heading" class="w-full" autocomplete="off" />
                            </UFormField>
                        </UCard>

                        <UCard :ui="{ body: 'p-0 sm:p-0' }">
                            <template #header>
                                <div class="flex items-center justify-between gap-3">
                                    <h2 class="text-sm font-semibold text-highlighted">Fields</h2>
                                    <UDropdownMenu :items="addItems" :content="{ align: 'end' }">
                                        <UButton
                                            label="Add field"
                                            icon="i-lucide-plus"
                                            color="neutral"
                                            variant="outline"
                                            size="sm"
                                            :disabled="addItems.length === 0"
                                        />
                                    </UDropdownMenu>
                                </div>
                            </template>

                            <ol class="divide-y divide-default">
                                <li v-for="(field, index) in form.fields" :key="field.key" class="px-4 py-4 sm:px-6">
                                    <div class="mb-3 flex items-center justify-between gap-3">
                                        <div class="flex min-w-0 items-center gap-2">
                                            <span class="w-5 text-sm text-muted tabular-nums">{{ index + 1 }}</span>
                                            <span class="truncate text-sm font-medium text-highlighted">
                                                {{ definitions[field.key].label }}
                                            </span>
                                            <UBadge
                                                :label="typeLabels[definitions[field.key].type]"
                                                color="neutral"
                                                variant="outline"
                                                size="sm"
                                            />
                                            <UBadge
                                                v-if="definitions[field.key].group === 'custom'"
                                                label="Custom"
                                                color="neutral"
                                                variant="soft"
                                                size="sm"
                                            />
                                        </div>
                                        <div v-if="index > 0" class="flex shrink-0 items-center gap-0.5">
                                            <UButton
                                                icon="i-lucide-arrow-up"
                                                color="neutral"
                                                variant="ghost"
                                                size="xs"
                                                :aria-label="`Move ${field.label} up`"
                                                :disabled="index === 1"
                                                @click="move(index, -1)"
                                            />
                                            <UButton
                                                icon="i-lucide-arrow-down"
                                                color="neutral"
                                                variant="ghost"
                                                size="xs"
                                                :aria-label="`Move ${field.label} down`"
                                                :disabled="index === form.fields.length - 1"
                                                @click="move(index, 1)"
                                            />
                                            <UButton
                                                icon="i-lucide-trash-2"
                                                color="neutral"
                                                variant="ghost"
                                                size="xs"
                                                :aria-label="`Remove ${field.label}`"
                                                @click="removeField(index)"
                                            />
                                        </div>
                                    </div>
                                    <div
                                        class="grid grid-cols-1 gap-3 sm:grid-cols-[minmax(0,1fr)_minmax(0,1fr)_auto] sm:items-end"
                                    >
                                        <UFormField label="Label" :name="`fields.${index}.label`">
                                            <UInput v-model="field.label" class="w-full" autocomplete="off" />
                                        </UFormField>
                                        <UFormField
                                            v-if="definitions[field.key].type !== 'checkbox'"
                                            label="Placeholder"
                                            :name="`fields.${index}.placeholder`"
                                        >
                                            <UInput v-model="field.placeholder" class="w-full" autocomplete="off" />
                                        </UFormField>
                                        <div v-else />
                                        <UCheckbox
                                            v-model="field.required"
                                            label="Required"
                                            :disabled="index === 0"
                                            class="sm:pb-2"
                                        />
                                    </div>
                                    <p v-if="index === 0" class="mt-2 text-xs text-muted">
                                        Email is always first and required.
                                    </p>
                                </li>
                            </ol>
                        </UCard>
                    </div>
                </template>

                <template #after>
                    <div class="flex flex-col gap-6">
                        <UCard :ui="{ body: 'grid grid-cols-1 gap-4 sm:grid-cols-2' }">
                            <template #header>
                                <h2 class="text-sm font-semibold text-highlighted">Contact</h2>
                            </template>
                            <UFormField label="Add to static list" name="list_id">
                                <USelectMenu
                                    v-model.nullable="form.list_id"
                                    :items="lists"
                                    value-key="id"
                                    label-key="name"
                                    placeholder="Don't add to a list"
                                    clear
                                    class="w-full"
                                />
                            </UFormField>
                            <UFormField label="Lifecycle stage for new contacts" name="lifecycle_stage">
                                <USelect
                                    v-model="form.lifecycle_stage"
                                    :items="stageOptions"
                                    value-key="value"
                                    class="w-full"
                                />
                            </UFormField>
                        </UCard>

                        <UCard :ui="{ body: 'p-0 sm:p-0' }">
                            <template #header>
                                <h2 class="text-sm font-semibold text-highlighted">Subscription types</h2>
                            </template>
                            <ul class="divide-y divide-default">
                                <li
                                    v-for="(item, index) in form.subscriptions"
                                    :key="item.subscription_type_id"
                                    class="grid grid-cols-1 gap-3 px-4 py-3 sm:grid-cols-[minmax(0,1fr)_14rem] sm:items-center sm:px-6"
                                >
                                    <span
                                        :id="`subscription-${item.subscription_type_id}`"
                                        class="text-sm font-medium text-highlighted"
                                    >
                                        {{ typeNames[item.subscription_type_id] }}
                                    </span>
                                    <USelect
                                        v-model="item.mode"
                                        :items="modeItems"
                                        value-key="value"
                                        :aria-labelledby="`subscription-${item.subscription_type_id}`"
                                        class="w-full"
                                    />
                                    <UFormField
                                        v-if="item.mode === 'checkbox'"
                                        label="Checkbox text"
                                        :name="`subscriptions.${index}.label`"
                                        class="sm:col-span-2"
                                    >
                                        <UInput v-model="item.label" class="w-full" autocomplete="off" />
                                    </UFormField>
                                </li>
                            </ul>
                        </UCard>

                        <UCard :ui="{ body: 'flex flex-col gap-4' }">
                            <template #header>
                                <h2 class="text-sm font-semibold text-highlighted">Confirmation</h2>
                            </template>
                            <UFormField label="Submit button label" name="submit_label" class="sm:max-w-xs">
                                <UInput v-model="form.submit_label" class="w-full" autocomplete="off" />
                            </UFormField>
                            <URadioGroup
                                v-model="form.after_submit"
                                :items="afterSubmitItems"
                                value-key="value"
                                orientation="horizontal"
                                legend="After someone submits"
                            />
                            <UFormField v-if="form.after_submit === 'message'" label="Message" name="success_message">
                                <UTextarea v-model="form.success_message" :rows="3" autoresize class="w-full" />
                            </UFormField>
                            <UFormField v-else label="Redirect URL" name="redirect_url">
                                <UInput
                                    v-model="form.redirect_url"
                                    type="url"
                                    placeholder="https://northwind.io/thanks"
                                    class="w-full"
                                    autocomplete="off"
                                    spellcheck="false"
                                />
                            </UFormField>
                        </UCard>
                    </div>
                </template>

                <template #embed>
                    <div class="flex flex-col gap-6">
                        <UCard>
                            <template #header>
                                <h2 class="text-sm font-semibold text-highlighted">Hosted page</h2>
                            </template>
                            <div class="flex items-center gap-2 rounded-md border border-default px-3 py-2">
                                <UIcon name="i-lucide-link" class="size-4 shrink-0 text-muted" />
                                <span class="min-w-0 flex-1 truncate font-mono text-sm" translate="no">
                                    {{ hostedUrl }}
                                </span>
                                <CopyTextButton :value="hostedUrl" label="Copy link" />
                                <UButton
                                    :to="`/f/${props.form.id}`"
                                    target="_blank"
                                    icon="i-lucide-external-link"
                                    color="neutral"
                                    variant="ghost"
                                    size="xs"
                                    aria-label="Open hosted page"
                                />
                            </div>
                        </UCard>

                        <UCard :ui="{ body: 'flex flex-col gap-5' }">
                            <template #header>
                                <h2 class="text-sm font-semibold text-highlighted">Embed code</h2>
                            </template>
                            <section>
                                <div class="flex items-center justify-between gap-3">
                                    <h3 class="text-sm font-medium text-highlighted">JavaScript</h3>
                                    <CopyTextButton :value="scriptSnippet" label="Copy JavaScript snippet" />
                                </div>
                                <pre
                                    class="mt-2 overflow-x-auto rounded-md bg-elevated p-3 font-mono text-xs leading-relaxed"
                                    translate="no"
                                    >{{ scriptSnippet }}</pre>
                            </section>
                            <section>
                                <div class="flex items-center justify-between gap-3">
                                    <h3 class="text-sm font-medium text-highlighted">Iframe</h3>
                                    <CopyTextButton :value="iframeSnippet" label="Copy iframe snippet" />
                                </div>
                                <pre
                                    class="mt-2 overflow-x-auto rounded-md bg-elevated p-3 font-mono text-xs leading-relaxed"
                                    translate="no"
                                    >{{ iframeSnippet }}</pre>
                            </section>
                        </UCard>

                        <UCard>
                            <template #header>
                                <h2 class="text-sm font-semibold text-highlighted">Allowed domains</h2>
                            </template>
                            <UFormField
                                label="Domains"
                                name="allowed_domains"
                                :help="
                                    form.allowed_domains.length === 0
                                        ? 'With no domains, any site can embed this form.'
                                        : undefined
                                "
                            >
                                <UInputTags
                                    v-model="form.allowed_domains"
                                    placeholder="example.com"
                                    add-on-paste
                                    add-on-blur
                                    :delimiter="/[,\s]+/"
                                    class="w-full"
                                    autocomplete="off"
                                    spellcheck="false"
                                />
                            </UFormField>
                        </UCard>
                    </div>
                </template>
            </UTabs>
        </UForm>

        <aside class="flex min-w-0 flex-col gap-3 lg:sticky lg:top-4" aria-label="Preview">
            <div class="flex items-center justify-between gap-3">
                <h2 class="text-sm font-semibold text-highlighted">Preview</h2>
                <UTabs v-model="preview" :items="previewTabs" :content="false" size="xs" />
            </div>
            <div class="rounded-md border border-default bg-elevated/60 p-3 sm:p-6">
                <div class="rounded-lg border border-default bg-default p-5 shadow-xs">
                    <form v-if="preview === 'form'" class="flex flex-col gap-4" @submit.prevent="preview = 'done'">
                        <h3 v-if="form.heading" class="text-lg font-semibold text-highlighted">{{ form.heading }}</h3>
                        <template v-for="field in previewFields" :key="field.key">
                            <UCheckbox
                                v-if="field.type === 'checkbox'"
                                :label="field.label"
                                :required="field.required"
                            />
                            <UFormField v-else :label="field.label" :required="field.required">
                                <USelect
                                    v-if="field.type === 'dropdown'"
                                    :items="field.options"
                                    :placeholder="field.placeholder"
                                    class="w-full"
                                />
                                <UInput v-else :type="field.type" :placeholder="field.placeholder" class="w-full" />
                            </UFormField>
                        </template>
                        <div v-if="checkboxConsents.length > 0" class="flex flex-col gap-2">
                            <UCheckbox
                                v-for="item in checkboxConsents"
                                :key="item.subscription_type_id"
                                :label="item.label"
                            />
                        </div>
                        <UButton type="submit" :label="form.submit_label" block />
                    </form>

                    <div
                        v-else-if="form.after_submit === 'message'"
                        class="flex flex-col items-center gap-3 py-6 text-center"
                    >
                        <UIcon name="i-lucide-circle-check" class="size-8 text-success" />
                        <p class="text-sm whitespace-pre-line text-highlighted">{{ form.success_message }}</p>
                    </div>
                    <div v-else class="flex flex-col items-center gap-3 py-6 text-center">
                        <UIcon name="i-lucide-external-link" class="size-8 text-muted" />
                        <p v-if="form.redirect_url" class="text-sm text-highlighted">
                            Visitors go to
                            <span class="font-mono break-all" translate="no">{{ form.redirect_url }}</span>
                        </p>
                        <p v-else class="text-sm text-muted">Add a redirect URL in After submit.</p>
                    </div>
                </div>
            </div>
        </aside>
    </div>
</template>
