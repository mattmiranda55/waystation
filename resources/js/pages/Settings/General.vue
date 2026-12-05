<script setup lang="ts">
import { Head, router } from '@inertiajs/vue3';
import { computed, onBeforeUnmount, onMounted, ref } from 'vue';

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

const toast = useToast();

const saved = ref({ ...props.settings });
const form = ref({ ...props.settings });
const saving = ref(false);
const dirty = computed(() => JSON.stringify(form.value) !== JSON.stringify(saved.value));

function discard() {
    form.value = { ...saved.value };
}

function save() {
    saving.value = true;
    setTimeout(() => {
        saved.value = { ...form.value };
        saving.value = false;
        toast.add({ title: 'Settings saved', color: 'success', icon: 'i-lucide-check' });
    }, 400);
}

function warnBeforeUnload(event: BeforeUnloadEvent) {
    if (dirty.value) {
        event.preventDefault();
    }
}

const removeRouterGuard = router.on('before', (event) => {
    if (event.detail.visit.method === 'get' && dirty.value) {
        return window.confirm('You have unsaved changes. Leave without saving?');
    }
});

onMounted(() => window.addEventListener('beforeunload', warnBeforeUnload));
onBeforeUnmount(() => {
    window.removeEventListener('beforeunload', warnBeforeUnload);
    removeRouterGuard();
});
</script>

<template>
    <Head title="General settings" />

    <SettingsLayout>
        <UForm :state="form" @submit="save">
            <SettingsSection title="Organization" description="Shown in the app and on the preference center.">
                <div class="grid gap-5 md:grid-cols-2">
                    <UFormField label="Organization name" name="organization_name" required>
                        <UInput v-model="form.organization_name" class="w-full" autocomplete="organization" />
                    </UFormField>
                    <UFormField label="Timezone" name="timezone" help="Campaigns are scheduled in this timezone.">
                        <USelectMenu v-model="form.timezone" :items="timezones" class="w-full" />
                    </UFormField>
                </div>
            </SettingsSection>

            <SettingsSection title="Companies" description="How new contacts are linked to companies.">
                <USwitch v-model="form.auto_associate_companies" label="Link new contacts to companies by email domain">
                    <template #description>
                        <span>Free email domains are skipped.</span>
                        <span v-if="form.auto_associate_companies" class="mt-2 flex flex-wrap items-center gap-1">
                            <UBadge
                                v-for="domain in freeMailDomains"
                                :key="domain"
                                :label="domain"
                                color="neutral"
                                variant="outline"
                                size="sm"
                                class="font-mono"
                                translate="no"
                            />
                            <UButton label="Edit skipped domains" color="neutral" variant="link" size="xs" />
                        </span>
                    </template>
                </USwitch>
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
                        <div class="flex min-w-0 items-center gap-3">
                            <UIcon name="i-lucide-building" class="size-5 shrink-0 text-muted" />
                            <div class="min-w-0">
                                <div class="font-medium text-highlighted">Microsoft</div>
                                <div class="truncate font-mono text-xs text-muted" translate="no">
                                    {{ signIn.microsoft.tenant }}
                                </div>
                            </div>
                        </div>
                        <StatusBadge :tone="signIn.microsoft.enabled ? 'ok' : 'neutral'">
                            {{ signIn.microsoft.enabled ? 'On' : 'Off' }}
                        </StatusBadge>
                    </li>
                    <li class="flex items-center justify-between gap-4 px-4 py-3">
                        <div class="flex min-w-0 items-center gap-3">
                            <UIcon name="i-lucide-key-round" class="size-5 shrink-0 text-muted" />
                            <div class="min-w-0">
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

            <div
                v-if="dirty"
                class="sticky bottom-0 z-10 -mx-1 mt-2 flex items-center justify-between gap-3 rounded-md border border-default bg-default/95 px-4 py-3 shadow-sm backdrop-blur"
                role="region"
                aria-label="Unsaved changes"
            >
                <span class="text-sm text-muted">You have unsaved changes.</span>
                <div class="flex items-center gap-2">
                    <UButton label="Discard changes" color="neutral" variant="ghost" @click="discard" />
                    <UButton type="submit" label="Save settings" :loading="saving" />
                </div>
            </div>
        </UForm>
    </SettingsLayout>
</template>
