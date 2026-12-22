<script setup lang="ts">
import type { FormError } from '@nuxt/ui';
import { Head, Link, router, useHttp } from '@inertiajs/vue3';
import { computed, onBeforeUnmount, onMounted, ref, watch } from 'vue';

import PageHeader from '@/components/PageHeader.vue';
import RuleGroups from '@/components/RuleGroups.vue';
import StatusBadge from '@/components/StatusBadge.vue';
import { useConfirm } from '@/lib/confirm';
import { formatDateTime, formatNumber, lifecycleStages, plural } from '@/lib/format';
import { keyed, plainGroups, type Field, type Group, type Match } from '@/lib/rules';
import type { LifecycleStage } from '@/types';

interface Preview {
    count: number;
    total_contacts: number;
    suppressed: number;
    sample: {
        id: number;
        name: string;
        email: string;
        company: string | null;
        lifecycle_stage: LifecycleStage;
    }[];
}

const props = defineProps<{
    segment: {
        id: number | null;
        name: string;
        description: string | null;
        match: Match;
        groups: Group[];
        owner: { id: number; name: string };
        updated_at: string | null;
        used_by: { id: number; name: string; status: string }[];
    };
    fields: Field[];
    problems: Record<string, string>;
    preview: Preview & {
        saved_count: number;
        last_computed_at: string | null;
        next_computed_at: string | null;
    };
}>();

function snapshot() {
    return JSON.stringify({
        name: form.value.name,
        description: form.value.description,
        match: form.value.match,
        groups: plainGroups(groups.value),
    });
}

const form = ref({
    name: props.segment.name,
    description: props.segment.description || '',
    match: props.segment.match,
});
const groups = ref(keyed(JSON.parse(JSON.stringify(props.segment.groups))));

const savedName = ref(props.segment.name);
const saved = ref(snapshot());
const dirty = computed(() => snapshot() !== saved.value);
const saving = ref(false);
const errors = ref<Record<string, string>>({ ...props.problems });

const preview = ref<Preview>(props.preview);
const delta = computed(() => preview.value.count - props.preview.saved_count);

const previewRequest = useHttp<{ match: Match; groups: Group[] }, Preview>('post', '/segment-preview', {
    match: props.segment.match,
    groups: [],
});
const previewUpdating = ref(false);
const previewFailed = ref(Object.keys(props.problems).length > 0);
let previewTimer: ReturnType<typeof setTimeout>;

function refreshPreview() {
    previewRequest.cancel();
    previewRequest.match = form.value.match;
    previewRequest.groups = plainGroups(groups.value);
    previewRequest.submit({
        onSuccess: (result) => {
            preview.value = result;
            previewFailed.value = false;
        },
        onError: () => (previewFailed.value = true),
        onHttpException: () => {
            previewFailed.value = true;
        },
        onNetworkError: () => {
            previewFailed.value = true;
        },
        onFinish: () => (previewUpdating.value = false),
    });
}

watch(
    [groups, () => form.value.match],
    () => {
        previewUpdating.value = true;
        clearTimeout(previewTimer);
        previewTimer = setTimeout(refreshPreview, 400);
    },
    { deep: true },
);

function validate(state: typeof form.value): FormError[] {
    return state.name.trim() ? [] : [{ name: 'name', message: 'Enter a name for the segment.' }];
}

function save() {
    const data = { ...form.value, groups: plainGroups(groups.value) };
    const options = {
        preserveScroll: true,
        onStart: () => (saving.value = true),
        onFinish: () => (saving.value = false),
        onSuccess: () => {
            errors.value = {};
            saved.value = snapshot();
            savedName.value = form.value.name;
        },
        onError: (response: Record<string, string>) => (errors.value = response),
    };

    if (props.segment.id) {
        router.patch(`/segments/${props.segment.id}`, data, options);
    } else {
        router.post('/segments', data, options);
    }
}

const confirm = useConfirm();

async function deleteSegment() {
    const approved = await confirm({
        title: `Delete ${savedName.value}?`,
        description: 'Its rules and membership history go with it. The contacts stay. This can’t be undone.',
        confirmLabel: 'Delete segment',
    });
    if (approved) {
        router.delete(`/lists/${props.segment.id}`);
    }
}

function discard() {
    const original = JSON.parse(saved.value);
    form.value = {
        name: original.name,
        description: original.description,
        match: original.match,
    };
    groups.value = keyed(original.groups);
}

function warnBeforeUnload(event: BeforeUnloadEvent) {
    if (dirty.value) {
        event.preventDefault();
    }
}

const removeRouterGuard = router.on('before', (event) => {
    if (event.detail.visit.method === 'get' && dirty.value) {
        return window.confirm('You have unsaved changes. Leave without saving?');
    }
});

onMounted(() => window.addEventListener('beforeunload', warnBeforeUnload));
onBeforeUnmount(() => {
    window.removeEventListener('beforeunload', warnBeforeUnload);
    removeRouterGuard();
    clearTimeout(previewTimer);
});
</script>

<template>
    <Head :title="segment.id ? `Edit ${savedName}` : 'New segment'" />

    <PageHeader :title="segment.id ? savedName : 'New segment'" :back="{ href: '/lists', label: 'Lists and segments' }">
        <template #badges>
            <StatusBadge tone="accent">Segment</StatusBadge>
            <StatusBadge v-if="dirty" tone="warn">Unsaved changes</StatusBadge>
        </template>
        <template #meta>
            <p class="mt-1 text-xs text-muted">
                Owned by {{ segment.owner.name }}.
                <template v-if="segment.updated_at">
                    Last saved
                    <time :datetime="segment.updated_at">{{ formatDateTime(segment.updated_at) }}</time>.
                </template>
            </p>
        </template>
        <template #actions>
            <UButton
                v-if="segment.id"
                label="New broadcast"
                icon="i-lucide-send"
                color="neutral"
                variant="outline"
                :disabled="dirty"
                @click="router.post('/broadcasts', { list_id: segment.id })"
            />
            <UButton
                v-if="segment.id"
                label="Delete segment"
                icon="i-lucide-trash-2"
                color="error"
                variant="ghost"
                @click="deleteSegment"
            />
            <UButton label="Discard changes" color="neutral" variant="ghost" :disabled="!dirty" @click="discard" />
            <UButton
                type="submit"
                form="segment"
                label="Save segment"
                icon="i-lucide-check"
                :disabled="!dirty"
                :loading="saving"
            />
        </template>
    </PageHeader>

    <div class="grid grid-cols-1 items-start gap-6 lg:grid-cols-[minmax(0,1fr)_340px]">
        <div class="flex flex-col gap-4">
            <UForm
                id="segment"
                :state="form"
                :validate="validate"
                class="grid grid-cols-1 gap-4 rounded-md border border-default bg-default p-4 sm:grid-cols-2"
                @submit="save"
            >
                <UFormField label="Name" name="name" :error="errors.name" required>
                    <UInput v-model="form.name" name="name" autocomplete="off" class="w-full" />
                </UFormField>
                <UFormField label="Description" name="description" :error="errors.description">
                    <UInput v-model="form.description" name="description" autocomplete="off" class="w-full" />
                </UFormField>
            </UForm>

            <RuleGroups
                v-model:match="form.match"
                v-model:groups="groups"
                :fields="fields"
                :errors="errors"
                empty-text="No conditions yet. Add one to choose which contacts belong here."
            />
        </div>

        <aside class="flex flex-col gap-4 lg:sticky lg:top-4">
            <section
                class="rounded-md border border-default bg-default p-4 transition-opacity"
                :class="{ 'opacity-60': previewUpdating }"
                :aria-busy="previewUpdating"
            >
                <div class="flex items-center justify-between text-[13px] text-muted">
                    <span>Matching contacts</span>
                    <span v-if="previewUpdating" class="flex items-center gap-1.5 text-xs" aria-live="polite">
                        <UIcon name="i-lucide-loader-circle" class="size-3.5 animate-spin" />
                        Updating…
                    </span>
                </div>
                <div class="mt-1 flex items-baseline gap-2">
                    <span class="text-3xl font-semibold text-highlighted tabular-nums">{{
                        formatNumber(preview.count)
                    }}</span>
                    <span
                        v-if="segment.id && delta !== 0"
                        class="text-sm tabular-nums"
                        :class="delta > 0 ? 'text-success' : 'text-error'"
                    >
                        {{ delta > 0 ? '+' : '' }}{{ formatNumber(delta) }} vs saved
                    </span>
                </div>
                <p v-if="previewFailed" class="mt-1 text-xs text-error" role="status">
                    This count is out of date. Check the conditions, or reload the page.
                </p>
                <UProgress
                    :model-value="preview.total_contacts ? (preview.count / preview.total_contacts) * 100 : 0"
                    size="sm"
                    class="mt-3"
                    aria-label="Share of all contacts"
                />
                <p class="mt-2 text-xs text-muted">
                    {{ formatNumber(preview.count) }} of {{ plural(preview.total_contacts, 'contact') }}.
                    <template v-if="preview.suppressed">
                        {{ formatNumber(preview.suppressed) }} of them
                        {{ preview.suppressed === 1 ? 'is' : 'are' }} suppressed and will be skipped on sends.
                    </template>
                </p>

                <template v-if="preview.sample.length">
                    <USeparator class="my-4" />

                    <h2 class="mb-2 text-xs font-medium text-muted">Sample</h2>
                    <ul class="flex flex-col gap-2.5">
                        <li v-for="contact in preview.sample" :key="contact.id" class="flex items-center gap-2.5">
                            <UAvatar :alt="contact.name" size="xs" />
                            <div class="min-w-0 flex-1">
                                <Link
                                    :href="`/contacts/${contact.id}`"
                                    class="block truncate text-sm text-highlighted hover:underline"
                                >
                                    {{ contact.name }}
                                </Link>
                                <div v-if="contact.company" class="truncate text-xs text-muted">
                                    {{ contact.company }}
                                </div>
                            </div>
                            <StatusBadge :tone="lifecycleStages[contact.lifecycle_stage].tone" :dot="false">
                                {{ lifecycleStages[contact.lifecycle_stage].label }}
                            </StatusBadge>
                        </li>
                    </ul>
                </template>
            </section>

            <UAlert
                v-if="props.preview.last_computed_at && props.preview.next_computed_at"
                icon="i-lucide-refresh-cw"
                color="neutral"
                variant="subtle"
                title="Membership updates hourly and before each send"
                :description="`Last run ${formatDateTime(props.preview.last_computed_at)}, next ${formatDateTime(props.preview.next_computed_at)}.`"
            />

            <section class="rounded-md border border-default bg-default p-4 text-sm">
                <h2 class="mb-2 text-xs font-medium text-muted">Used by</h2>
                <p v-if="!segment.used_by.length" class="text-muted">Not used by any broadcast.</p>
                <Link
                    v-for="broadcast in segment.used_by"
                    :key="broadcast.id"
                    :href="`/broadcasts/${broadcast.id}`"
                    class="flex items-center gap-2 text-primary hover:underline"
                >
                    <UIcon name="i-lucide-send" class="size-3.5" />
                    {{ broadcast.name }}
                </Link>
            </section>
        </aside>
    </div>
</template>
