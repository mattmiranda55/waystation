<script setup lang="ts">
import StatusBadge from '@/components/StatusBadge.vue';
import type { Tone } from '@/types';

export type DripStatus = 'draft' | 'running' | 'paused' | 'archived';

defineProps<{ status: DripStatus; locked?: boolean }>();

const statuses: Record<DripStatus, { label: string; tone: Tone }> = {
    draft: { label: 'Draft', tone: 'neutral' },
    running: { label: 'Running', tone: 'ok' },
    paused: { label: 'Paused', tone: 'warn' },
    archived: { label: 'Archived', tone: 'neutral' },
};
</script>

<template>
    <span class="inline-flex items-center gap-1.5">
        <StatusBadge :tone="statuses[status].tone">{{ statuses[status].label }}</StatusBadge>
        <StatusBadge v-if="locked" tone="info">Locked</StatusBadge>
    </span>
</template>
