<script setup lang="ts">
import { router } from '@inertiajs/vue3';
import { useEventListener } from '@vueuse/core';
import { onBeforeUnmount, onMounted } from 'vue';

const props = defineProps({ dirty: Boolean });

useEventListener('beforeunload', (event) => {
    if (props.dirty) {
        event.preventDefault();
    }
});

onMounted(() => {
    const removeGuard = router.on('before', (event) => {
        const { method, only } = event.detail.visit;
        // Partial reloads load more props into this page and keep what was typed.
        if (method === 'get' && only.length === 0 && props.dirty) {
            return window.confirm('You have unsaved changes. Leave without saving?');
        }
    });
    onBeforeUnmount(removeGuard);
});
</script>

<template>
    <slot />
</template>
