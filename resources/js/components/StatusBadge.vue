<script setup lang="ts">
import type { Tone } from '@/types';

const props = withDefaults(defineProps<{ tone?: Tone; dot?: boolean }>(), { tone: 'neutral', dot: true });

const tones: Record<Tone, string> = {
    accent: 'bg-accent-soft text-accent-soft-ink',
    ok: 'bg-ok-soft text-ok-ink',
    warn: 'bg-warn-soft text-warn-ink',
    danger: 'bg-danger-soft text-danger-ink',
    info: 'bg-info-soft text-info-ink',
    neutral: 'bg-neutral-soft text-neutral-ink',
};
</script>

<template>
    <span
        class="inline-flex items-center gap-1.5 rounded-full px-2 py-0.5 text-xs leading-5 font-medium whitespace-nowrap"
        :class="tones[props.tone]"
    >
        <span v-if="props.dot" class="size-1.5 rounded-full bg-current" />
        <slot />
    </span>
</template>
