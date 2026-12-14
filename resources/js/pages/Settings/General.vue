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
        free_mail_domains: string[];
        track_opens: boolean;
        track_clicks: boolean;
        require_opt_in: boolean;
    };
    signIn: {
        microsoft: { enabled: boolean; tenant: string | null };
        password: { enabled: boolean };
    };
}>();

const timezones = Intl.supportedValuesOf('timeZone');

const saved = ref({ ...props.settings });
const form = ref({ ...props.settings });
const errors = ref<Record<string, string>>({});
const saving = ref(false);
const dirty = computed(() => JSON.stringify(form.value) !== JSON.stringify(saved.value));

function discard() {
    form.value = { ...saved.value };
    errors.value = {};
}

function save() {
    router.patch('/settings', form.value, {
        preserveScroll: true,
        preserveState: true,
        onStart: () => (saving.value = true),
        onFinish: () => (saving.value = false),
        onSuccess: () => {
            errors.value = {};
            saved.value = { ...props.settings };
            form.value = { ...props.settings };
        },
        onError: (problems) => (errors.value = problems),
    });
}

const domainsError = computed(() =>
    Object.entries(errors.value)
        .filter(([key]) => key.startsWith('free_mail_domains'))
        .map(([, message]) => message)
        .at(0),
);

const domainsOpen = ref(false);
const domainsText = ref('');

function editDomains() {
    domainsText.value = form.value.free_mail_domains.join('\n');
    domainsOpen.value = true;
}

function applyDomains() {
    form.value.free_mail_domains = domainsText.value
        .split(/[\s,]+/)
        .map((domain) => domain.trim().toLowerCase())
        .filter(Boolean);
    domainsOpen.value = false;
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
            <SettingsSection title="Organization">
                <div class="grid gap-5 md:grid-cols-2">
                    <UFormField
                        label="Organization name"
                        name="organization_name"
                        required
                        :error="errors.organization_name"
                    >
                        <UInput v-model="form.organization_name" class="w-full" autocomplete="organization" />
                    </UFormField>
                    <UFormField label="Timezone" name="timezone" :error="errors.timezone">
                        <USelectMenu v-model="form.timezone" :items="timezones" class="w-full" />
                    </UFormField>
                </div>
            </SettingsSection>

            <SettingsSection title="Companies">
                <USwitch v-model="form.auto_associate_companies" label="Link new contacts to companies by email domain">
                    <template #description>
                        <span v-if="form.auto_associate_companies" class="mt-2 flex flex-wrap items-center gap-1">
                            <UBadge
                                v-for="domain in form.free_mail_domains"
                                :key="domain"
                                :label="domain"
                                color="neutral"
                                variant="outline"
                                size="sm"
                                class="font-mono"
                                translate="no"
                            />
                            <UButton
                                label="Edit skipped domains"
                                color="neutral"
                                variant="link"
                                size="xs"
                                @click="editDomains"
                            />
                        </span>
                    </template>
                </USwitch>
                <p v-if="domainsError" class="mt-2 text-sm text-error">{{ domainsError }}</p>
            </SettingsSection>

            <SettingsSection
                title="Marketing email"
                description="Opt-outs and suppressions always block marketing email. Imports don’t count as consent."
            >
                <USwitch
                    v-model="form.require_opt_in"
                    label="Require opt-in for each email type"
                    description="When off, contacts who haven’t chosen a preference can receive campaigns."
                />
            </SettingsSection>

            <SettingsSection title="Tracking defaults">
                <div class="flex flex-col gap-4">
                    <USwitch v-model="form.track_opens" label="Track opens" />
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
                                <div
                                    v-if="signIn.microsoft.tenant"
                                    class="truncate font-mono text-xs text-muted"
                                    translate="no"
                                >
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

    <UModal v-model:open="domainsOpen" title="Skipped domains" :ui="{ footer: 'justify-end' }">
        <template #body>
            <UFormField label="One domain per line" name="free_mail_domains">
                <UTextarea v-model="domainsText" :rows="10" autoresize spellcheck="false" class="w-full font-mono" />
            </UFormField>
        </template>
        <template #footer>
            <UButton label="Cancel" color="neutral" variant="ghost" @click="domainsOpen = false" />
            <UButton label="Use these domains" @click="applyDomains" />
        </template>
    </UModal>
</template>
