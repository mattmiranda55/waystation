<script setup lang="ts">
import { usePage } from '@inertiajs/vue3';
import { useColorMode } from '@vueuse/core';
import { computed } from 'vue';

import AppLogo from '@/components/AppLogo.vue';

const props = withDefaults(defineProps<{ size?: number; wordmark?: boolean }>(), { size: 28, wordmark: true });

const page = usePage();
const { state } = useColorMode();

const logo = computed(() => {
    const brand = page.props.brand;
    return state.value === 'dark' && brand.logo_dark_url ? brand.logo_dark_url : brand.logo_url;
});
</script>

<template>
    <div class="inline-flex max-w-full">
        <img
            v-if="logo"
            :src="logo"
            :alt="page.props.brand.name"
            class="block w-auto max-w-full object-contain object-left"
            :style="{ height: `${props.size}px` }"
        />
        <slot v-else><AppLogo :size="size" :wordmark="wordmark" /></slot>
    </div>
</template>
