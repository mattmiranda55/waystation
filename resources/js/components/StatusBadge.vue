<script setup lang="ts">
import type { Tone } from '@/types';

const props = withDefaults(defineProps<{ tone?: Tone; dot?: boolean }>(), { tone: 'neutral', dot: true });

const colors = {
    accent: 'primary',
    ok: 'success',
    warn: 'warning',
    danger: 'error',
    info: 'info',
    neutral: 'neutral',
} as const;
</script>

<template>
    <UBadge :color="colors[props.tone]" variant="soft" class="gap-1.5 rounded-full whitespace-nowrap">
        <span v-if="props.dot" class="size-1.5 rounded-full bg-current" />
        <slot />
    </UBadge>
</template>
