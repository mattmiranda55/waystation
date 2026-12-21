<script setup lang="ts">
import { usePage } from '@inertiajs/vue3';
import { watch } from 'vue';

import FlashToast from '@/components/FlashToast.vue';
import { applyBrand } from '@/lib/brand';

const page = usePage();

watch(() => page.props.brand.color, applyBrand, { immediate: true });
</script>

<template>
    <!-- Reka pauses toast timers on hover with no off switch, so hide the bar that would show it frozen. -->
    <UApp :toaster="{ progress: false }">
        <FlashToast />
        <slot />
    </UApp>
</template>
