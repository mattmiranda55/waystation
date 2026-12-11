<script setup lang="ts">
defineProps<{ label: string; to: string }>();
</script>

<template>
    <UButton :label="label" :to="to" color="neutral" variant="outline" size="lg" block>
        <template #leading>
            <svg viewBox="0 0 21 21" class="size-4" aria-hidden="true">
                <rect x="1" y="1" width="9" height="9" fill="#F25022" />
                <rect x="11" y="1" width="9" height="9" fill="#7FBA00" />
                <rect x="1" y="11" width="9" height="9" fill="#00A4EF" />
                <rect x="11" y="11" width="9" height="9" fill="#FFB900" />
            </svg>
        </template>
    </UButton>
</template>
