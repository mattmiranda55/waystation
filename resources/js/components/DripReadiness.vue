<script setup lang="ts">
import { formatNumber } from '@/lib/format';

defineProps<{
    dripId: number;
    started: boolean;
    active: number;
    list: { name: string; contacts: number } | undefined;
    problems: string[];
    dirty: boolean;
    ready: boolean;
    startError: string | undefined;
}>();

const emit = defineEmits<{ start: [] }>();
</script>

<template>
    <UCard v-if="started" :ui="{ body: 'flex flex-col gap-3' }">
        <div>
            <div class="text-xs text-muted">In progress</div>
            <div class="text-3xl font-semibold text-highlighted tabular-nums">{{ formatNumber(active) }}</div>
        </div>
        <p class="text-sm text-muted">Saved changes apply to contacts already partway through.</p>
        <UButton :to="`/drip-campaigns/${dripId}`" label="View report" color="neutral" variant="outline" block />
    </UCard>

    <UCard v-else :ui="{ body: 'flex flex-col gap-2.5' }">
        <template #header>
            <h2 class="text-sm font-semibold text-highlighted">Before you start</h2>
        </template>
        <div v-if="list" class="mb-1">
            <div class="text-3xl font-semibold text-highlighted tabular-nums">{{ formatNumber(list.contacts) }}</div>
            <div class="text-xs text-muted">contacts in {{ list.name }} enroll when it starts</div>
        </div>
        <div v-for="problem in problems" :key="problem" class="flex items-start gap-2 text-sm">
            <UIcon name="i-lucide-circle-alert" class="mt-0.5 size-4 shrink-0 text-warning" />
            <span class="text-highlighted">{{ problem }}</span>
        </div>
        <div v-if="problems.length === 0" class="flex items-start gap-2 text-sm">
            <UIcon name="i-lucide-circle-check" class="mt-0.5 size-4 shrink-0 text-success" />
            <span>Ready to start</span>
        </div>
        <p v-if="dirty" class="text-xs text-muted">Save your changes before starting.</p>
        <UAlert v-if="startError" color="error" variant="subtle" icon="i-lucide-circle-x" :title="startError" />
        <UButton label="Start drip campaign" block class="mt-2" :disabled="!ready" @click="emit('start')" />
    </UCard>
</template>
