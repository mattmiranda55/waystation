<script setup lang="ts">
import type { DropdownMenuItem, FormError } from '@nuxt/ui';
import { Head, router } from '@inertiajs/vue3';
import { computed, nextTick, ref, useTemplateRef } from 'vue';

import PageHeader from '@/components/PageHeader.vue';
import UnsavedChanges from '@/components/UnsavedChanges.vue';
import { formatDateTime, plural } from '@/lib/format';

interface MergeField {
    group: string;
    key: string;
    label: string;
    sample: string;
}

const props = defineProps<{
    template: {
        id: number | null;
        name: string;
        subject: string;
        html: string;
        text: string;
        broadcasts_count: number;
        active_broadcasts: { id: number; name: string; status: string }[];
        updated_at: string | null;
        updated_by: { id: number; name: string } | null;
    };
    testRecipients: string[];
    mergeFields: MergeField[];
}>();

const form = ref({
    name: props.template.name,
    subject: props.template.subject,
    html: props.template.html,
    text: props.template.text,
});
const part = ref<'html' | 'text'>('html');
const device = ref<'desktop' | 'mobile'>('desktop');
const audience = ref<'default' | 'matches'>('default');
const editor = useTemplateRef<HTMLTextAreaElement>('editor');
const testOpen = ref(false);
const testRecipients = ref([...props.testRecipients]);

const saved = ref(JSON.stringify(form.value));
const errors = ref<Record<string, string>>({});
const saving = ref(false);
const sendingTest = ref(false);
const dirty = computed(() => JSON.stringify(form.value) !== saved.value);

const sampleName = computed(() =>
    ['contact.first_name', 'contact.last_name']
        .map((key) => props.mergeFields.find((field) => field.key === key)?.sample)
        .filter(Boolean)
        .join(' '),
);

const emailPattern = /^[^\s@]+@[^\s@]+\.[^\s@]+$/;

function validate(state: Partial<typeof form.value>): FormError[] {
    if (!state.name || state.name.trim() === '') {
        return [{ name: 'name', message: 'Give the template a name.' }];
    }

    return [];
}

function validateTest(): FormError[] {
    if (testRecipients.value.length === 0) {
        return [{ name: 'recipients', message: 'Add at least one address.' }];
    }
    const invalid = testRecipients.value.filter((email) => !emailPattern.test(email));
    if (invalid.length > 0) {
        return [{ name: 'recipients', message: `Check ${invalid.join(', ')}.` }];
    }

    return [];
}

function save() {
    const options = {
        preserveScroll: true,
        onStart: () => (saving.value = true),
        onFinish: () => (saving.value = false),
        onSuccess: () => {
            errors.value = {};
            // The server rewrites pasted Sendy tags, so take back what it stored.
            const { name, subject, html, text } = props.template;
            form.value = { name, subject, html, text };
            saved.value = JSON.stringify(form.value);
        },
        onError: (response: Record<string, string>) => (errors.value = response),
    };

    if (props.template.id) {
        router.patch(`/templates/${props.template.id}`, form.value, options);
    } else {
        router.post('/templates', form.value, options);
    }
}

function discardChanges() {
    form.value = {
        name: props.template.name,
        subject: props.template.subject,
        html: props.template.html,
        text: props.template.text,
    };
    saved.value = JSON.stringify(form.value);
}

function sendTest() {
    router.post(
        '/template-test',
        { recipients: testRecipients.value, subject: form.value.subject, html: form.value.html, text: form.value.text },
        {
            preserveScroll: true,
            preserveState: true,
            onStart: () => (sendingTest.value = true),
            onFinish: () => (sendingTest.value = false),
            onSuccess: () => (testOpen.value = false),
            onError: (response) => (errors.value = response),
        },
    );
}

const testError = computed(() => {
    const key = Object.keys(errors.value).find((name) => name.startsWith('recipients'));
    if (!key) {
        return undefined;
    }

    return errors.value[key];
});

const parts = [
    { value: 'html', label: 'HTML', icon: 'i-lucide-code' },
    { value: 'text', label: 'Plain text', icon: 'i-lucide-align-left' },
];

const devices = [
    { value: 'desktop', label: 'Desktop', icon: 'i-lucide-monitor' },
    { value: 'mobile', label: 'Mobile', icon: 'i-lucide-smartphone' },
];

const mergeMenu = computed<DropdownMenuItem[][]>(() => {
    const groups = [...new Set(props.mergeFields.map((field) => field.group))];

    return [
        ...groups.map((group) => [
            { label: group, type: 'label' as const },
            ...props.mergeFields
                .filter((field) => field.group === group)
                .map((field) => ({
                    label: field.label,
                    description: `{{${field.key}}}`,
                    onSelect: () => insert(`{{${field.key}}}`),
                })),
        ]),
        [
            { label: 'Drip campaign sections', type: 'label' as const },
            {
                label: 'Only for contacts who match',
                description: '{{#matches}}…{{/matches}}',
                onSelect: () => insert('{{#matches}}', '{{/matches}}'),
            },
            {
                label: 'Only for everyone else',
                description: '{{#default}}…{{/default}}',
                onSelect: () => insert('{{#default}}', '{{/default}}'),
            },
        ],
    ];
});

const sectionTag = /\{\{\s*([#/])(matches|default)\s*\}\}(?:\r?\n)?/g;
const sectionsIn = (source: string) => /\{\{\s*#(matches|default)\s*\}\}/.test(source);
const hasSections = computed(() => sectionsIn(form.value.html + form.value.text));
const audiences = [
    { value: 'default', label: 'Default' },
    { value: 'matches', label: 'Matches' },
];

// Mirrors actions.Sections: keeps the blocks for the audience and drops the tags.
function sections(source: string) {
    let keep = true;
    let last = 0;
    let output = '';
    for (const match of source.matchAll(sectionTag)) {
        if (keep) {
            output += source.slice(last, match.index);
        }
        keep = match[1] === '/' || (match[2] === 'matches') === (audience.value === 'matches');
        last = match.index + match[0].length;
    }

    return keep ? output + source.slice(last) : output;
}

const mergeTag = /\{\{\s*([a-z0-9_.]+)\s*(?:\|([^{}]*))?\}\}/g;

function withSamples(source: string) {
    return sections(source).replace(mergeTag, (tag, key: string, fallback: string | undefined) => {
        const field = props.mergeFields.find((candidate) => candidate.key === key);
        if (!field) {
            return tag;
        }
        return field.sample || fallback || '';
    });
}

const previewDoc = computed(() => {
    if (part.value === 'text') {
        const escaped = withSamples(form.value.text).replaceAll('&', '&amp;').replaceAll('<', '&lt;');
        return `<pre style="font:14px/1.6 ui-monospace,monospace;padding:24px;white-space:pre-wrap;margin:0">${escaped}</pre>`;
    }

    return withSamples(form.value.html);
});

// Sendy's tags count too, since saving turns them into merge tags.
const unsubscribeLink = /\{\{\s*(unsubscribe_url|preferences_url)\s*[|}]|\[unsubscribe\]|<unsubscribe>/i;

const blocked = computed(() => !unsubscribeLink.test(form.value.html));

const suggestions = computed(() => {
    const { html, text } = form.value;
    const missing: string[] = [];

    if (text.trim().length === 0) {
        missing.push('Add a plain-text version. Some mail apps and spam filters expect one.');
    } else if (!unsubscribeLink.test(text)) {
        missing.push('Add an unsubscribe link to the plain-text version.');
    }
    if (sectionsIn(html) && text.trim().length > 0 && !sectionsIn(text)) {
        missing.push('Add the drip campaign sections to the plain-text version too.');
    }

    return missing;
});

// Inserts the token at the cursor, or wraps the selection when there's a closing token.
async function insert(token: string, closing = '') {
    const target = editor.value;
    if (!target) {
        return;
    }

    const field = part.value;
    const source = form.value[field];
    const start = target.selectionStart;
    let end = target.selectionEnd;
    if (closing && end > start && source[end - 1] === '\n') {
        end--;
    }
    form.value[field] = source.slice(0, start) + token + source.slice(start, end) + closing + source.slice(end);

    await nextTick();
    target.setSelectionRange(start + token.length, end + token.length);
}

// The menu would otherwise move focus back to its button, away from the inserted text.
function returnToEditor(event: Event) {
    event.preventDefault();
    editor.value?.focus();
}
</script>

<template>
    <UnsavedChanges :dirty="dirty" />
    <Head :title="template.id ? `Edit ${template.name}` : 'New template'" />

    <PageHeader :title="form.name" :back="{ href: '/templates', label: 'Templates' }">
        <template #badges>
            <UBadge v-if="dirty" label="Unsaved changes" color="warning" variant="subtle" size="sm" />
        </template>
        <template #meta>
            <p v-if="template.updated_at" class="mt-1 text-sm text-muted">
                Used by {{ plural(template.broadcasts_count, 'broadcast') }}. Last saved
                {{ formatDateTime(template.updated_at)
                }}<template v-if="template.updated_by"> by {{ template.updated_by.name }}</template>.
            </p>
        </template>
        <template #actions>
            <UButton
                label="Send test"
                icon="i-lucide-send"
                color="neutral"
                variant="outline"
                @click="testOpen = true"
            />
            <UButton
                label="Discard changes"
                color="neutral"
                variant="ghost"
                :disabled="!dirty || saving"
                @click="discardChanges"
            />
            <UButton
                type="submit"
                form="template-form"
                label="Save template"
                icon="i-lucide-check"
                :loading="saving"
                :disabled="!dirty"
            />
        </template>
    </PageHeader>

    <UAlert
        v-if="template.active_broadcasts.length"
        color="info"
        variant="subtle"
        icon="i-lucide-info"
        title="Saving updates these broadcast drafts"
    >
        <template #description>
            <p>{{ template.active_broadcasts.map((broadcast) => broadcast.name).join(', ') }}</p>
            <p>Scheduled broadcasts keep their approved content.</p>
        </template>
    </UAlert>

    <UForm
        id="template-form"
        :state="form"
        :validate="validate"
        class="grid grid-cols-1 gap-4 md:grid-cols-2"
        @submit="save"
    >
        <UFormField label="Template name" name="name" :error="errors.name">
            <UInput v-model="form.name" class="w-full" />
        </UFormField>
        <UFormField label="Default subject" name="subject" :error="errors.subject">
            <UInput v-model="form.subject" class="w-full" />
        </UFormField>
    </UForm>

    <UAlert
        v-if="blocked"
        color="warning"
        variant="subtle"
        icon="i-lucide-triangle-alert"
        title="Add an unsubscribe link to the HTML version. Broadcasts and drip campaigns can't use this template without one."
    />
    <UAlert v-if="suggestions.length" color="neutral" variant="subtle" icon="i-lucide-info" title="Before you send">
        <template #description>
            <ul class="list-disc pl-4">
                <li v-for="suggestion in suggestions" :key="suggestion">{{ suggestion }}</li>
            </ul>
        </template>
    </UAlert>

    <UAlert v-if="errors.html" color="error" variant="subtle" icon="i-lucide-circle-x" :title="errors.html" />

    <div class="grid grid-cols-1 gap-4 xl:grid-cols-2">
        <section
            class="flex min-w-0 flex-col overflow-hidden rounded-md border border-default bg-default focus-within:border-primary focus-within:ring-1 focus-within:ring-primary"
        >
            <div class="flex flex-wrap items-center justify-between gap-2 border-b border-default px-3 py-2">
                <UTabs v-model="part" :items="parts" :content="false" size="xs" />
                <UDropdownMenu
                    :items="mergeMenu"
                    :content="{ align: 'end', onCloseAutoFocus: returnToEditor }"
                    :ui="{ content: 'w-72', itemDescription: 'font-mono text-[11px]' }"
                >
                    <UButton
                        label="Insert merge field"
                        icon="i-lucide-braces"
                        color="neutral"
                        variant="outline"
                        size="sm"
                        trailing-icon="i-lucide-chevron-down"
                    />
                </UDropdownMenu>
            </div>
            <textarea
                v-if="part === 'html'"
                ref="editor"
                v-model="form.html"
                spellcheck="false"
                aria-label="HTML part"
                class="h-[600px] w-full resize-none bg-elevated/40 p-4 font-mono text-[12.5px] leading-relaxed whitespace-pre text-highlighted outline-none"
            />
            <textarea
                v-else
                ref="editor"
                v-model="form.text"
                aria-label="Plain-text part"
                class="h-[600px] w-full resize-none bg-elevated/40 p-4 font-mono text-[12.5px] leading-relaxed text-highlighted outline-none"
            />
        </section>

        <section class="flex min-w-0 flex-col overflow-hidden rounded-md border border-default bg-default">
            <div class="flex items-center justify-between gap-2 border-b border-default px-3 py-2">
                <span class="text-sm text-muted">Preview with sample data for {{ sampleName }}</span>
                <div class="flex items-center gap-2">
                    <UTabs v-if="hasSections" v-model="audience" :items="audiences" :content="false" size="xs" />
                    <UTabs v-model="device" :items="devices" :content="false" size="xs" />
                </div>
            </div>
            <div class="flex h-[600px] justify-center overflow-auto bg-elevated/60 p-4">
                <iframe
                    :srcdoc="previewDoc"
                    title="Template preview"
                    sandbox=""
                    class="h-full rounded-md border border-default bg-white shadow-sm transition-[width] motion-reduce:transition-none"
                    :class="device === 'mobile' ? 'w-[375px]' : 'w-full'"
                />
            </div>
        </section>
    </div>

    <UModal v-model:open="testOpen" title="Send a test email" :ui="{ footer: 'justify-end' }">
        <template #body>
            <UForm
                id="template-test-form"
                :state="{ recipients: testRecipients }"
                :validate="validateTest"
                @submit="sendTest"
            >
                <div class="flex flex-col gap-4">
                    <UFormField
                        label="Send to"
                        name="recipients"
                        help="Press Enter or comma after each address."
                        :error="testError"
                    >
                        <UInputTags
                            v-model="testRecipients"
                            placeholder="name@example.com"
                            add-on-paste
                            add-on-blur
                            :delimiter="/[,\s]+/"
                            class="w-full"
                            autocomplete="off"
                            spellcheck="false"
                        />
                    </UFormField>
                </div>
            </UForm>
        </template>
        <template #footer>
            <UButton label="Cancel" color="neutral" variant="ghost" @click="testOpen = false" />
            <UButton
                type="submit"
                form="template-test-form"
                label="Send test"
                icon="i-lucide-send"
                :loading="sendingTest"
            />
        </template>
    </UModal>
</template>
