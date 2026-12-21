<script setup lang="ts">
import { usePage } from '@inertiajs/vue3';
import { watch } from 'vue';

import { setEmbedSession } from '@/lib/embed';

const page = usePage();

watch(
    () => page.props.embed,
    (embed) => {
        if (embed) {
            setEmbedSession(embed.session);
        }
    },
    { immediate: true },
);
</script>

<template>
    <slot />
</template>
