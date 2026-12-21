<script setup lang="ts">
import BrandLogo from '@/components/BrandLogo.vue';

defineProps<{ title: string; description?: string }>();
</script>

<template>
    <div class="flex min-h-screen flex-col items-center justify-center bg-canvas px-4 py-12">
        <main class="w-full max-w-sm">
            <div class="mb-8 flex flex-col items-center gap-4 text-center">
                <BrandLogo :size="36" class="text-lg" />
                <div>
                    <h1 class="text-xl font-semibold tracking-tight text-pretty text-highlighted">{{ title }}</h1>
                    <p v-if="description" class="mt-1 text-sm text-pretty text-muted">{{ description }}</p>
                </div>
            </div>

            <div class="flex flex-col gap-5 rounded-lg border border-default bg-default p-6 shadow-xs">
                <slot />
            </div>

            <div v-if="$slots.footer" class="mt-6 text-center text-xs text-muted">
                <slot name="footer" />
            </div>
        </main>
    </div>
</template>
