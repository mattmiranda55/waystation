<script setup lang="ts">
import { Head } from '@inertiajs/vue3';
import { ref } from 'vue';

import SettingsLayout from '@/components/SettingsLayout.vue';
import SettingsSection from '@/components/SettingsSection.vue';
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
    <Head title="General settings" />

    <SettingsLayout>
        <template #actions>
            <UButton label="Discard changes" color="neutral" variant="ghost" @click="form = { ...settings }" />
            <UButton label="Save settings" />
        </template>

        <div>
            <SettingsSection title="Organization" description="Shown in the app and on the preference center.">
                <div class="grid gap-5 md:grid-cols-2">
                    <UFormField label="Organization name">
                        <UInput v-model="form.organization_name" class="w-full" />
                    </UFormField>
                    <UFormField label="Timezone" help="Campaigns are scheduled in this timezone.">
                        <USelectMenu v-model="form.timezone" :items="timezones" class="w-full" />
                    </UFormField>
                </div>
            </SettingsSection>

            <SettingsSection title="Companies" description="How new contacts are linked to companies.">
                <div class="flex flex-col gap-3">
                    <USwitch
                        v-model="form.auto_associate_companies"
                        label="Link new contacts to companies by email domain"
                        description="Free email domains are skipped."
                    />
                    <div v-if="form.auto_associate_companies" class="ml-11 flex flex-wrap items-center gap-1">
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
            </SettingsSection>

            <SettingsSection
                title="Tracking defaults"
                description="New campaigns start with these. Each campaign can turn them off."
            >
                <div class="flex flex-col gap-4">
                    <USwitch
                        v-model="form.track_opens"
                        label="Track opens"
                        description="Likely machine opens, such as Apple Mail Privacy Protection, are flagged."
                    />
                    <USwitch v-model="form.track_clicks" label="Track clicks" />
                </div>
            </SettingsSection>

            <SettingsSection
                title="Sign-in methods"
                description="Set in the server's .env file. Restart Waystation after changing them."
            >
                <ul class="divide-y divide-default rounded-md border border-default bg-default text-sm">
                    <li class="flex items-center justify-between gap-4 px-4 py-3">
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
                    <li class="flex items-center justify-between gap-4 px-4 py-3">
                        <div class="flex items-center gap-3">
                            <UIcon name="i-lucide-key-round" class="size-5 text-muted" />
                            <div>
                                <div class="font-medium text-highlighted">Email and password</div>
                                <div class="text-xs text-muted">Reset by email. Login attempts are throttled.</div>
                            </div>
                        </div>
                        <StatusBadge :tone="signIn.password.enabled ? 'ok' : 'neutral'">
                            {{ signIn.password.enabled ? 'On' : 'Off' }}
                        </StatusBadge>
                    </li>
                </ul>
            </SettingsSection>
        </div>
    </SettingsLayout>
</template>
