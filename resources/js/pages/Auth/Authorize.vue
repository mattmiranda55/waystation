<script setup lang="ts">
import { Head, router, usePage } from '@inertiajs/vue3';
import { computed, ref } from 'vue';

import AuthShell from '@/components/AuthShell.vue';

const props = defineProps<{
    organization: string;
    client: { name: string; redirect_host: string };
    can: string[];
    cannot: string[];
}>();

const page = usePage();
const user = computed(() => page.props.auth.user);
const toast = useToast();

const allowing = ref(false);

function allow() {
    allowing.value = true;
    setTimeout(() => {
        allowing.value = false;
        toast.add({
            title: `${props.client.name} connected`,
            description: `Sending you back to ${props.client.redirect_host}.`,
            color: 'success',
        });
    }, 400);
}

function deny() {
    toast.add({ title: 'Access denied', description: `Sending you back to ${props.client.redirect_host}.` });
}
</script>

<template>
    <Head :title="`Connect ${client.name}`" />

    <AuthShell :title="`Connect ${client.name} to ${organization}`">
        <div
            v-if="user"
            class="flex flex-wrap items-center justify-between gap-x-3 gap-y-2 rounded-md bg-elevated px-3 py-2"
        >
            <div class="flex min-w-0 items-center gap-2.5">
                <UAvatar :alt="user.name" size="sm" class="bg-primary/10 text-primary" />
                <div class="min-w-0">
                    <div class="truncate text-sm font-medium text-highlighted">{{ user.name }}</div>
                    <div class="truncate text-xs text-muted">{{ user.email }}</div>
                </div>
            </div>
            <div class="shrink-0 text-xs text-muted">
                Not you?
                <button type="button" class="text-primary hover:underline" @click="router.post('/logout')">
                    Sign out
                </button>
            </div>
        </div>

        <div>
            <h2 class="text-sm font-medium text-highlighted">{{ client.name }} can</h2>
            <ul class="mt-2 flex flex-col gap-2 text-sm">
                <li v-for="item in can" :key="item" class="flex gap-2">
                    <UIcon name="i-lucide-check" class="mt-0.5 size-4 shrink-0 text-success" />
                    {{ item }}
                </li>
            </ul>
        </div>

        <div>
            <h2 class="text-sm font-medium text-highlighted">{{ client.name }} can't</h2>
            <ul class="mt-2 flex flex-col gap-2 text-sm">
                <li v-for="item in cannot" :key="item" class="flex gap-2">
                    <UIcon name="i-lucide-x" class="mt-0.5 size-4 shrink-0 text-muted" />
                    {{ item }}
                </li>
            </ul>
        </div>

        <p class="flex flex-wrap items-center gap-1.5 text-xs text-muted">
            <UIcon name="i-lucide-external-link" class="size-3.5 shrink-0" />
            Returns you to
            <span class="font-mono break-all text-default" translate="no">{{ client.redirect_host }}</span>
        </p>

        <div class="flex flex-col gap-2">
            <UButton label="Allow access" size="lg" block :loading="allowing" @click="allow" />
            <UButton label="Deny" color="neutral" variant="outline" size="lg" block @click="deny" />
        </div>
    </AuthShell>
</template>
