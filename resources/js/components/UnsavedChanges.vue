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
        if (event.detail.visit.method === 'get' && props.dirty) {
            return window.confirm('You have unsaved changes. Leave without saving?');
        }
    });
    onBeforeUnmount(removeGuard);
});
</script>

<template>
    <slot />
</template>
