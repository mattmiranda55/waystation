<script setup lang="ts">
import type { FlashData } from '@inertiajs/core';
import { router, usePage } from '@inertiajs/vue3';
import { onMounted, onUnmounted } from 'vue';

const toast = useToast();
const page = usePage();

function show(flash: FlashData) {
    if (flash.toast) {
        toast.add(flash.toast);
    }
}

onMounted(() => show(page.flash));

const stop = router.on('flash', (event) => show(event.detail.flash));
onUnmounted(stop);
</script>

<template>
    <span hidden />
</template>
