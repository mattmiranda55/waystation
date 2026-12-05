<script setup lang="ts">
import type { DropdownMenuItem } from '@nuxt/ui';
import { Head } from '@inertiajs/vue3';
import { computed, nextTick, ref, useTemplateRef } from 'vue';

import PageHeader from '@/components/PageHeader.vue';
import { formatDateTime } from '@/lib/format';

interface MergeField {
    group: string;
    key: string;
    label: string;
    sample: string;
}

const props = defineProps<{
    template: {
        id: number;
        name: string;
        subject: string;
        html: string;
        text: string;
        campaigns_count: number;
        updated_at: string;
        updated_by: { id: number; name: string };
    };
    mergeFields: MergeField[];
}>();

const name = ref(props.template.name);
const subject = ref(props.template.subject);
const html = ref(props.template.html);
const text = ref(props.template.text);
const part = ref<'html' | 'text'>('html');
const device = ref<'desktop' | 'mobile'>('desktop');
const editor = useTemplateRef<HTMLTextAreaElement>('editor');
const testOpen = ref(false);
const testRecipients = ref('matt@example.com');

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

    return groups.map((group) => [
        { label: group, type: 'label' as const },
        ...props.mergeFields
            .filter((field) => field.group === group)
            .map((field) => ({
                label: field.label,
                description: `{{${field.key}}}`,
                onSelect: () => insert(field.key),
            })),
    ]);
});

function withSamples(source: string) {
    return props.mergeFields.reduce((output, field) => output.replaceAll(`{{${field.key}}}`, field.sample), source);
}

const previewDoc = computed(() => {
    if (part.value === 'text') {
        const escaped = withSamples(text.value).replaceAll('&', '&amp;').replaceAll('<', '&lt;');
        return `<pre style="font:14px/1.6 ui-monospace,monospace;padding:24px;white-space:pre-wrap;margin:0">${escaped}</pre>`;
    }

    return withSamples(html.value);
});

const problems = computed(() => {
    const missing: string[] = [];

    if (!html.value.includes('{{unsubscribe_url}}')) {
        missing.push('Add an unsubscribe link to the HTML version.');
    }
    if (text.value.trim().length === 0) {
        missing.push('Add a plain-text version. Some mail apps and spam filters expect one.');
    } else if (!text.value.includes('{{unsubscribe_url}}')) {
        missing.push('Add an unsubscribe link to the plain-text version.');
    }
    if (!html.value.includes('{{preferences_url}}')) {
        missing.push('Add a link to the email preferences page so contacts can opt out of one type of email.');
    }

    return missing;
});

async function insert(key: string) {
    const target = editor.value;
    if (!target) {
        return;
    }

    const token = `{{${key}}}`;
    const start = target.selectionStart;
    const end = target.selectionEnd;
    const source = part.value === 'html' ? html : text;
    source.value = source.value.slice(0, start) + token + source.value.slice(end);

    await nextTick();
    target.focus();
    target.setSelectionRange(start + token.length, start + token.length);
}
</script>

<template>
    <Head :title="`Edit ${template.name}`" />

    <PageHeader :title="name" :back="{ href: '/templates', label: 'Templates' }">
        <template #meta>
            <p class="mt-1 text-sm text-muted">
                Used by {{ template.campaigns_count }} campaigns. Last saved
                {{ formatDateTime(template.updated_at) }} by {{ template.updated_by.name }}.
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
            <UButton label="Save template" icon="i-lucide-check" />
        </template>
    </PageHeader>

    <div class="grid gap-4 md:grid-cols-2">
        <UFormField label="Template name">
            <UInput v-model="name" class="w-full" />
        </UFormField>
        <UFormField label="Default subject" hint="Campaigns can override it">
            <UInput v-model="subject" class="w-full" />
        </UFormField>
    </div>

    <UAlert
        v-if="problems.length"
        color="warning"
        variant="subtle"
        icon="i-lucide-triangle-alert"
        title="Campaigns can't use this template until these are fixed"
    >
        <template #description>
            <ul class="list-disc pl-4">
                <li v-for="problem in problems" :key="problem">{{ problem }}</li>
            </ul>
        </template>
    </UAlert>

    <div class="grid gap-4 xl:grid-cols-2">
        <section class="flex min-w-0 flex-col overflow-hidden rounded-md border border-default bg-default">
            <div class="flex items-center justify-between gap-2 border-b border-default px-3 py-2">
                <UTabs v-model="part" :items="parts" :content="false" size="xs" />
                <UDropdownMenu
                    :items="mergeMenu"
                    :content="{ align: 'end' }"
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
                v-model="html"
                spellcheck="false"
                aria-label="HTML part"
                class="h-[600px] w-full resize-none bg-elevated/40 p-4 font-mono text-[12.5px] leading-relaxed whitespace-pre text-highlighted outline-none"
            />
            <textarea
                v-else
                ref="editor"
                v-model="text"
                aria-label="Plain-text part"
                class="h-[600px] w-full resize-none bg-elevated/40 p-4 font-mono text-[12.5px] leading-relaxed text-highlighted outline-none"
            />
        </section>

        <section class="flex min-w-0 flex-col overflow-hidden rounded-md border border-default bg-default">
            <div class="flex items-center justify-between gap-2 border-b border-default px-3 py-2">
                <span class="text-sm text-muted">Preview with sample data for Javier Alvarez</span>
                <UTabs v-model="device" :items="devices" :content="false" size="xs" />
            </div>
            <div class="flex h-[600px] justify-center overflow-auto bg-elevated/60 p-4">
                <iframe
                    :srcdoc="previewDoc"
                    title="Template preview"
                    sandbox=""
                    class="h-full rounded-md border border-default bg-white shadow-sm transition-[width]"
                    :class="device === 'mobile' ? 'w-[375px]' : 'w-full'"
                />
            </div>
        </section>
    </div>

    <UModal v-model:open="testOpen" title="Send a test email">
        <template #body>
            <div class="flex flex-col gap-4">
                <UFormField label="Send to" help="Separate addresses with commas. Merge fields use the sample contact.">
                    <UInput v-model="testRecipients" class="w-full" />
                </UFormField>
                <p class="text-xs text-muted">Test emails skip tracking and start with [Test] in the subject.</p>
            </div>
        </template>
        <template #footer>
            <div class="flex w-full justify-end gap-2">
                <UButton label="Cancel" color="neutral" variant="ghost" @click="testOpen = false" />
                <UButton label="Send test" icon="i-lucide-send" @click="testOpen = false" />
            </div>
        </template>
    </UModal>
</template>
