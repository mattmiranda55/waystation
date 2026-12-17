<script setup lang="ts">
import type { DropdownMenuItem } from '@nuxt/ui';
import { Head, router } from '@inertiajs/vue3';
import { computed, ref } from 'vue';

import PageHeader from '@/components/PageHeader.vue';
import RuleGroups from '@/components/RuleGroups.vue';
import UnsavedChanges from '@/components/UnsavedChanges.vue';
import { useConfirm } from '@/lib/confirm';
import { formatDateTime, replyStats } from '@/lib/format';
import { keyed, plainGroups, type Field, type KeyedGroup, type Match, type Rules } from '@/lib/rules';

interface Version {
    number: number;
    subject: string;
    body: string;
    published_by: { id: number; name: string } | null;
    created_at: string;
    sent: number;
    replied: number;
}

const props = defineProps<{
    template: {
        id: number;
        name: string;
        shared: boolean;
        owner: { id: number; name: string } | null;
    };
    draft: { name: string; subject: string; body: string; tag_ids: number[]; rules: Rules | null };
    versions: Version[];
    tags: { id: number; name: string }[];
    fields: Field[];
    mergeFields: string[];
}>();

const confirm = useConfirm();

const form = ref({
    name: props.draft.name,
    subject: props.draft.subject,
    body: props.draft.body,
    tag_ids: [...props.draft.tag_ids],
});
const rulesMatch = ref<Match>(props.draft.rules ? props.draft.rules.match : 'all');
const rulesGroups = ref<KeyedGroup[]>(keyed(props.draft.rules ? props.draft.rules.groups : []));
const errors = ref<Record<string, string>>({});
const saving = ref(false);
const publishing = ref(false);

function payload() {
    return {
        ...form.value,
        rules:
            rulesGroups.value.length > 0 ? { match: rulesMatch.value, groups: plainGroups(rulesGroups.value) } : null,
    };
}

const saved = ref(JSON.stringify(payload()));
const dirty = computed(() => JSON.stringify(payload()) !== saved.value);

const latest = computed(() => (props.versions.length > 0 ? props.versions[0] : null));
const unpublished = computed(
    () => !latest.value || latest.value.subject !== form.value.subject || latest.value.body !== form.value.body,
);
const nextNumber = computed(() => (latest.value ? latest.value.number + 1 : 1));

const tagItems = computed(() => props.tags.map((tag) => ({ value: tag.id, label: tag.name })));

function addRules() {
    rulesMatch.value = 'all';
    rulesGroups.value = keyed([
        { match: 'all', conditions: [{ field: 'lifecycle_stage', operator: 'in', value: [] }] },
    ]);
}

type TextField = 'subject' | 'body';
const cursors = new Map<TextField, number>();

function rememberCursor(field: TextField, event: FocusEvent) {
    const target = event.target as HTMLInputElement | HTMLTextAreaElement;
    cursors.set(field, target.selectionStart === null ? form.value[field].length : target.selectionStart);
}

function mergeItems(field: TextField): DropdownMenuItem[] {
    return props.mergeFields.map((name) => ({
        label: name,
        onSelect: () => {
            const token = `{{${name}}}`;
            const at = cursors.has(field) ? (cursors.get(field) as number) : form.value[field].length;
            form.value[field] = form.value[field].slice(0, at) + token + form.value[field].slice(at);
            cursors.set(field, at + token.length);
        },
    }));
}

function save(after?: () => void) {
    router.patch(`/sales-templates/${props.template.id}`, payload(), {
        preserveScroll: true,
        onStart: () => (saving.value = true),
        onFinish: () => (saving.value = false),
        onError: (response) => (errors.value = response),
        onSuccess: () => {
            errors.value = {};
            saved.value = JSON.stringify(payload());
            if (after) {
                after();
            }
        },
    });
}

const publishOptions = {
    preserveScroll: true,
    onStart: () => (publishing.value = true),
    onFinish: () => (publishing.value = false),
    onError: (response: Record<string, string>) => (errors.value = response),
};

function sendPublish() {
    router.post(`/sales-templates/${props.template.id}/publication`, {}, publishOptions);
}

function publish() {
    if (dirty.value) {
        save(sendPublish);
    } else {
        sendPublish();
    }
}

async function share() {
    const ok = await confirm({
        title: `Share ${props.template.name} to the bank?`,
        description: 'Everyone can see and copy it. Managers and admins can edit it, and it stays in the bank.',
        confirmLabel: 'Share to the bank',
    });
    if (ok) {
        router.post(`/sales-templates/${props.template.id}/share`, {}, { preserveScroll: true });
    }
}

async function destroy() {
    const ok = await confirm({
        title: `Delete ${props.template.name}?`,
        description: "The template and its versions are removed. This can't be undone.",
        confirmLabel: 'Delete template',
        color: 'error',
    });
    if (ok) {
        router.delete(`/sales-templates/${props.template.id}`);
    }
}

function copy() {
    router.post(`/sales-templates/${props.template.id}/copy`);
}

const moreItems = computed(() => {
    const items: DropdownMenuItem[] = [{ label: 'Copy to my templates', icon: 'i-lucide-copy', onSelect: copy }];
    if (!props.template.shared) {
        items.push({
            label: 'Share to the bank',
            icon: 'i-lucide-library',
            disabled: !latest.value,
            description: latest.value ? undefined : 'Publish it first.',
            onSelect: share,
        });
        items.push({ label: 'Delete', icon: 'i-lucide-trash-2', color: 'error', onSelect: destroy });
    }
    return items;
});

const viewing = ref<Version | null>(null);
const viewOpen = computed({
    get: () => viewing.value !== null,
    set: (open) => {
        if (!open) {
            viewing.value = null;
        }
    },
});

function useVersion(version: Version) {
    form.value.subject = version.subject;
    form.value.body = version.body;
    viewing.value = null;
}
</script>

<template>
    <UnsavedChanges :dirty="dirty" />
    <Head :title="`Edit ${template.name}`" />

    <PageHeader :title="template.name" :back="{ href: '/sales-templates', label: 'Sales templates' }">
        <template #badges>
            <UBadge v-if="dirty" label="Unsaved changes" color="warning" variant="subtle" size="sm" />
            <UBadge
                :label="template.shared ? 'In the bank' : 'Private'"
                :color="template.shared ? 'primary' : 'neutral'"
                variant="subtle"
                size="sm"
            />
            <UBadge
                :label="latest ? `Version ${latest.number}` : 'Not published'"
                color="neutral"
                variant="outline"
                size="sm"
            />
        </template>
        <template #actions>
            <UDropdownMenu :items="moreItems" :content="{ align: 'end' }" :ui="{ content: 'w-56' }">
                <UButton icon="i-lucide-ellipsis" color="neutral" variant="ghost" aria-label="More actions" />
            </UDropdownMenu>
            <UButton
                label="Save draft"
                color="neutral"
                variant="outline"
                :loading="saving && !publishing"
                :disabled="!dirty"
                @click="save()"
            />
            <UButton
                :label="`Publish version ${nextNumber}`"
                icon="i-lucide-upload"
                :loading="publishing"
                :disabled="!unpublished"
                @click="publish"
            />
        </template>
    </PageHeader>

    <div class="grid grid-cols-1 items-start gap-6 lg:grid-cols-[minmax(0,1fr)_340px]">
        <UCard :ui="{ body: 'flex flex-col gap-4' }">
            <template #header>
                <h2 class="text-sm font-semibold text-highlighted">Draft</h2>
            </template>
            <UFormField label="Name" :error="errors.name">
                <UInput v-model="form.name" class="w-full" />
            </UFormField>
            <UFormField label="Subject" :error="errors.subject">
                <template #hint>
                    <UDropdownMenu :items="mergeItems('subject')" :content="{ align: 'end' }">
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
                    v-model="form.subject"
                    class="w-full"
                    @blur="(event: FocusEvent) => rememberCursor('subject', event)"
                />
            </UFormField>
            <UFormField label="Message" :error="errors.body">
                <template #hint>
                    <UDropdownMenu :items="mergeItems('body')" :content="{ align: 'end' }">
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
                    v-model="form.body"
                    :rows="12"
                    autoresize
                    class="w-full"
                    @blur="(event: FocusEvent) => rememberCursor('body', event)"
                />
            </UFormField>
        </UCard>

        <aside class="flex flex-col gap-6">
            <UCard :ui="{ body: 'flex flex-col gap-4' }">
                <template #header>
                    <h2 class="text-sm font-semibold text-highlighted">Recommend for</h2>
                </template>
                <UFormField label="Contact tags" :error="errors.tag_ids">
                    <USelectMenu
                        v-model="form.tag_ids"
                        :items="tagItems"
                        value-key="value"
                        multiple
                        placeholder="Pick tags…"
                        class="w-full"
                    />
                </UFormField>
                <div class="flex flex-col gap-2">
                    <div class="flex items-center justify-between">
                        <span class="text-sm font-medium text-highlighted">Field rules</span>
                        <UButton
                            v-if="rulesGroups.length > 0"
                            label="Remove"
                            color="neutral"
                            variant="ghost"
                            size="xs"
                            @click="rulesGroups = []"
                        />
                    </div>
                    <RuleGroups
                        v-if="rulesGroups.length > 0"
                        v-model:match="rulesMatch"
                        v-model:groups="rulesGroups"
                        :fields="fields"
                        :errors="errors"
                        error-prefix="rules."
                        empty-text="No rules yet."
                    />
                    <UButton
                        v-else
                        label="Add field rules"
                        icon="i-lucide-plus"
                        color="neutral"
                        variant="outline"
                        size="sm"
                        class="self-start"
                        @click="addRules"
                    />
                    <p v-if="errors.rules" class="text-sm text-error">{{ errors.rules }}</p>
                </div>
            </UCard>

            <UCard :ui="{ body: 'p-0 sm:p-0' }">
                <template #header>
                    <h2 class="text-sm font-semibold text-highlighted">Versions</h2>
                </template>
                <p v-if="versions.length === 0" class="px-4 py-3 text-sm text-muted">
                    Nothing published yet. Sequences can use this template once it has a version.
                </p>
                <ul v-else class="divide-y divide-default">
                    <li v-for="version in versions" :key="version.number">
                        <button
                            type="button"
                            class="flex w-full flex-col gap-0.5 px-4 py-3 text-left hover:bg-elevated/50"
                            @click="viewing = version"
                        >
                            <span class="flex items-center gap-2 text-sm font-medium text-highlighted">
                                Version {{ version.number }}
                                <UBadge
                                    v-if="version.number === latest?.number"
                                    label="Current"
                                    color="primary"
                                    variant="subtle"
                                    size="sm"
                                />
                            </span>
                            <span class="truncate text-sm text-muted">{{ version.subject }}</span>
                            <span class="text-xs text-muted">
                                {{ formatDateTime(version.created_at) }}
                                <template v-if="version.published_by"> by {{ version.published_by.name }}</template>
                            </span>
                            <span class="text-xs text-muted tabular-nums">{{
                                replyStats(version.sent, version.replied)
                            }}</span>
                        </button>
                    </li>
                </ul>
            </UCard>
        </aside>
    </div>

    <UModal
        v-model:open="viewOpen"
        :title="viewing ? `Version ${viewing.number}` : ''"
        :ui="{ content: 'sm:max-w-2xl', footer: 'justify-end' }"
    >
        <template #body>
            <div v-if="viewing" class="flex flex-col gap-3 text-sm">
                <div>
                    <div class="text-xs text-muted">Subject</div>
                    <div class="text-highlighted">{{ viewing.subject }}</div>
                </div>
                <div>
                    <div class="text-xs text-muted">Message</div>
                    <p class="whitespace-pre-wrap text-highlighted">{{ viewing.body }}</p>
                </div>
            </div>
        </template>
        <template #footer>
            <UButton label="Close" color="neutral" variant="outline" @click="viewing = null" />
            <UButton
                v-if="viewing && viewing.number !== latest?.number"
                label="Copy into the draft"
                @click="viewing && useVersion(viewing)"
            />
        </template>
    </UModal>
</template>
