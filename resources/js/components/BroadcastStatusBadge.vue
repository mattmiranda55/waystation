<script setup lang="ts">
import StatusBadge from '@/components/StatusBadge.vue';
import type { Tone } from '@/types';

export type BroadcastStatus = 'draft' | 'scheduled' | 'sending' | 'sent';

defineProps<{ status: BroadcastStatus }>();

const statuses: Record<BroadcastStatus, { label: string; tone: Tone }> = {
    draft: { label: 'Draft', tone: 'neutral' },
    scheduled: { label: 'Scheduled', tone: 'info' },
    sending: { label: 'Sending', tone: 'warn' },
    sent: { label: 'Sent', tone: 'ok' },
};
</script>

<template>
    <StatusBadge :tone="statuses[status].tone">{{ statuses[status].label }}</StatusBadge>
</template>
