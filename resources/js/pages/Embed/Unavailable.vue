<script setup lang="ts">
import { Head } from '@inertiajs/vue3';

import BrandLogo from '@/components/BrandLogo.vue';

defineProps<{ message: string }>();
</script>

<template>
    <Head title="This view can't load" />

    <main class="flex min-h-screen flex-col items-center justify-center gap-3 bg-default p-6 text-center text-sm">
        <UIcon name="i-lucide-circle-alert" class="size-6 text-muted" />
        <h1 class="text-base font-semibold text-highlighted">This view can't load</h1>
        <p class="max-w-sm text-pretty text-muted">{{ message }}</p>
        <BrandLogo :size="16" class="mt-4" />
    </main>
</template>
