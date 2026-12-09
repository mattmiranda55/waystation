<script setup lang="ts">
import FlashToast from '@/components/FlashToast.vue';
</script>

<template>
    <!-- Reka pauses toast timers on hover with no off switch, so hide the bar that would show it frozen. -->
    <UApp :toaster="{ progress: false }">
        <FlashToast />
        <slot />
    </UApp>
</template>
