<script setup lang="ts">
import { Head, router } from '@inertiajs/vue3';
import { computed, ref } from 'vue';

import PageHeader from '@/components/PageHeader.vue';
import { formatDateTime, replyStats } from '@/lib/format';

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
        owner: { id: number; name: string } | null;
        tags: string[];
        has_rules: boolean;
    };
    versions: Version[];
}>();

const selected = ref(props.versions.length > 0 ? props.versions[0].number : 0);
const version = computed(() => props.versions.find((item) => item.number === selected.value));
</script>

<template>
    <Head :title="template.name" />

    <PageHeader :title="template.name" :back="{ href: '/sales-templates', label: 'Sales templates' }">
        <template #badges>
            <UBadge
                v-if="versions.length > 0"
                :label="`Version ${versions[0].number}`"
                color="neutral"
                variant="outline"
                size="sm"
            />
        </template>
        <template #actions>
            <UButton
                label="Copy to my templates"
                icon="i-lucide-copy"
                @click="router.post(`/sales-templates/${template.id}/copy`)"
            />
        </template>
    </PageHeader>

    <div class="grid grid-cols-1 items-start gap-6 lg:grid-cols-[minmax(0,1fr)_300px]">
        <UCard :ui="{ body: 'flex flex-col gap-3 text-sm' }">
            <template #header>
                <h2 class="text-sm font-semibold text-highlighted">
                    {{ version ? `Version ${version.number}` : 'Not published' }}
                </h2>
            </template>
            <template v-if="version">
                <div>
                    <div class="text-xs text-muted">Subject</div>
                    <div class="text-highlighted">{{ version.subject }}</div>
                </div>
                <div>
                    <div class="text-xs text-muted">Message</div>
                    <p class="whitespace-pre-wrap text-highlighted">{{ version.body }}</p>
                </div>
            </template>
        </UCard>

        <aside class="flex flex-col gap-6">
            <UCard :ui="{ body: 'flex flex-col gap-3 text-sm' }">
                <div>
                    <div class="text-xs text-muted">Owner</div>
                    <div class="text-highlighted">{{ template.owner ? template.owner.name : '' }}</div>
                </div>
                <div v-if="template.tags.length > 0 || template.has_rules">
                    <div class="text-xs text-muted">Recommended for</div>
                    <div class="mt-1 flex flex-wrap gap-1">
                        <UBadge
                            v-for="tag in template.tags"
                            :key="tag"
                            :label="tag"
                            color="neutral"
                            variant="outline"
                            size="sm"
                        />
                        <UBadge
                            v-if="template.has_rules"
                            label="Field rules"
                            color="neutral"
                            variant="outline"
                            size="sm"
                        />
                    </div>
                </div>
            </UCard>

            <UCard v-if="versions.length > 0" :ui="{ body: 'p-0 sm:p-0' }">
                <template #header>
                    <h2 class="text-sm font-semibold text-highlighted">Versions</h2>
                </template>
                <ul class="divide-y divide-default">
                    <li v-for="item in versions" :key="item.number">
                        <button
                            type="button"
                            class="flex w-full flex-col gap-0.5 px-4 py-3 text-left hover:bg-elevated/50"
                            :class="item.number === selected ? 'bg-elevated/50' : ''"
                            @click="selected = item.number"
                        >
                            <span class="text-sm font-medium text-highlighted">Version {{ item.number }}</span>
                            <span class="text-xs text-muted">
                                {{ formatDateTime(item.created_at) }}
                                <template v-if="item.published_by"> by {{ item.published_by.name }}</template>
                            </span>
                            <span class="text-xs text-muted tabular-nums">{{
                                replyStats(item.sent, item.replied)
                            }}</span>
                        </button>
                    </li>
                </ul>
            </UCard>
        </aside>
    </div>
</template>
