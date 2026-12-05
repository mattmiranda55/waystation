<script setup lang="ts">
import { Head } from '@inertiajs/vue3';
import { ref } from 'vue';

import PageHeader from '@/components/PageHeader.vue';
import StatusBadge from '@/components/StatusBadge.vue';

const props = defineProps<{
    settings: {
        organization_name: string;
        timezone: string;
        auto_associate_companies: boolean;
        track_opens: boolean;
        track_clicks: boolean;
    };
    timezones: string[];
    freeMailDomains: string[];
    signIn: {
        microsoft: { enabled: boolean; tenant: string };
        password: { enabled: boolean };
    };
}>();

const form = ref({ ...props.settings });
</script>

<template>
    <Head title="Settings" />

    <PageHeader title="Settings" description="Applies to everyone in this Waystation install." />

    <div class="flex max-w-3xl flex-col gap-6">
        <UCard>
            <template #header>
                <h2 class="text-sm font-semibold text-highlighted">Organization</h2>
            </template>
            <div class="flex flex-col gap-5">
                <UFormField label="Organization name" help="Shown in the app and on the email preference center.">
                    <UInput v-model="form.organization_name" class="w-full" />
                </UFormField>
                <UFormField
                    label="Timezone"
                    help="Campaigns are scheduled in this timezone. Each user still sees times in their own timezone."
                >
                    <USelectMenu v-model="form.timezone" :items="timezones" class="w-72" />
                </UFormField>
            </div>
        </UCard>

        <UCard>
            <template #header>
                <h2 class="text-sm font-semibold text-highlighted">Companies</h2>
            </template>
            <div class="flex flex-col gap-3">
                <USwitch
                    v-model="form.auto_associate_companies"
                    label="Link new contacts to companies by email domain"
                    description="A new contact joins the company whose domain matches their email. Free email domains are skipped."
                />
                <div v-if="form.auto_associate_companies" class="ml-11 flex flex-wrap gap-1">
                    <UBadge
                        v-for="domain in freeMailDomains"
                        :key="domain"
                        :label="domain"
                        color="neutral"
                        variant="outline"
                        size="sm"
                        class="font-mono"
                    />
                    <UButton label="Edit skipped domains" color="neutral" variant="link" size="xs" />
                </div>
            </div>
        </UCard>

        <UCard>
            <template #header>
                <h2 class="text-sm font-semibold text-highlighted">Tracking defaults</h2>
                <p class="mt-0.5 text-sm text-muted">
                    New campaigns start with these. Each campaign can turn them off.
                </p>
            </template>
            <div class="flex flex-col gap-4">
                <USwitch
                    v-model="form.track_opens"
                    label="Track opens"
                    description="Adds a tracking pixel. Likely machine opens, such as Apple Mail Privacy Protection, are flagged."
                />
                <USwitch
                    v-model="form.track_clicks"
                    label="Track clicks"
                    description="Links go through this install's tracking address before reaching their destination."
                />
            </div>
        </UCard>

        <UCard>
            <template #header>
                <h2 class="text-sm font-semibold text-highlighted">Sign-in methods</h2>
                <p class="mt-0.5 text-sm text-muted">
                    Set in the server's .env file. Change them there and restart Waystation.
                </p>
            </template>
            <ul class="divide-y divide-default text-sm">
                <li class="flex items-center justify-between gap-4 py-3 first:pt-0">
                    <div class="flex items-center gap-3">
                        <UIcon name="i-lucide-building" class="size-5 text-muted" />
                        <div>
                            <div class="font-medium text-highlighted">Microsoft</div>
                            <div class="font-mono text-xs text-muted">{{ signIn.microsoft.tenant }}</div>
                        </div>
                    </div>
                    <StatusBadge :tone="signIn.microsoft.enabled ? 'ok' : 'neutral'">
                        {{ signIn.microsoft.enabled ? 'On' : 'Off' }}
                    </StatusBadge>
                </li>
                <li class="flex items-center justify-between gap-4 py-3 last:pb-0">
                    <div class="flex items-center gap-3">
                        <UIcon name="i-lucide-key-round" class="size-5 text-muted" />
                        <div>
                            <div class="font-medium text-highlighted">Email and password</div>
                            <div class="text-xs text-muted">Password reset by email. Login attempts are throttled.</div>
                        </div>
                    </div>
                    <StatusBadge :tone="signIn.password.enabled ? 'ok' : 'neutral'">
                        {{ signIn.password.enabled ? 'On' : 'Off' }}
                    </StatusBadge>
                </li>
            </ul>
        </UCard>

        <div class="flex justify-end gap-2">
            <UButton label="Discard changes" color="neutral" variant="ghost" @click="form = { ...settings }" />
            <UButton label="Save settings" />
        </div>
    </div>
</template>
