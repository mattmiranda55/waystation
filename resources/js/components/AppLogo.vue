<script setup lang="ts">
withDefaults(defineProps<{ size?: number; wordmark?: boolean }>(), { size: 28, wordmark: true });
</script>

<template>
    <span class="inline-flex items-center gap-2.5">
        <svg :width="size" :height="size" viewBox="0 0 32 32" aria-hidden="true" class="shrink-0">
            <rect width="32" height="32" rx="7" fill="#1F5C45" />
            <rect x="14.5" y="5" width="3" height="22" rx="1.5" fill="#E4F0EA" />
            <circle cx="16" cy="16" r="6" fill="#FFFFFF" stroke="#C2410C" stroke-width="3.5" />
        </svg>
        <span v-if="wordmark" class="font-brand text-[1.35em] leading-none text-highlighted">Waystation</span>
    </span>
</template>
