<script setup lang="ts">
import { Head } from '@inertiajs/vue3';

import AuthShell from '@/components/AuthShell.vue';

defineProps<{ message: string }>();
</script>

<template>
    <Head title="App can't connect" />

    <AuthShell title="This app can't connect">
        <p class="text-sm text-pretty text-default">{{ message }}</p>
        <p class="text-sm text-pretty text-muted">
            Start connecting again from the app. If this keeps happening, send this message to the app's developer.
        </p>
    </AuthShell>
</template>
