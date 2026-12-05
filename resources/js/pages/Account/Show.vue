<script setup lang="ts">
import type { FormError } from '@nuxt/ui';
import { Head, router } from '@inertiajs/vue3';
import { parseTime } from '@internationalized/date';
import { computed, ref, shallowRef, type Ref } from 'vue';

import PageHeader from '@/components/PageHeader.vue';
import SettingsSection from '@/components/SettingsSection.vue';
import StatusBadge from '@/components/StatusBadge.vue';
import { useConfirm } from '@/lib/confirm';
import { formatDate, formatNumber } from '@/lib/format';

const props = defineProps<{
    account: { name: string; email: string; timezone: string; sign_in_method: 'password' | 'microsoft' };
    timezones: string[];
    mailbox: { address: string; status: 'connected' | 'disconnected'; connected_at: string } | null;
    signature: string;
    sending: {
        daily_limit: number;
        sent_today: number;
        business_days: string[];
        business_start: string;
        business_end: string;
    };
}>();

const confirm = useConfirm();
const toast = useToast();

function fakeSave(saving: Ref<boolean>, title: string) {
    saving.value = true;
    setTimeout(() => {
        saving.value = false;
        toast.add({ title, color: 'success' });
    }, 400);
}

const profile = ref({ name: props.account.name, email: props.account.email, timezone: props.account.timezone });
const savingProfile = ref(false);

function validateProfile(state: typeof profile.value) {
    const errors: FormError[] = [];
    if (state.name.trim() === '') {
        errors.push({ name: 'name', message: 'Enter your name.' });
    }
    if (!state.email.includes('@')) {
        errors.push({ name: 'email', message: 'Enter a valid email address.' });
    }
    return errors;
}

const saveProfile = () => fakeSave(savingProfile, 'Profile saved');

const mailbox = ref(props.mailbox);

async function disconnect() {
    const confirmed = await confirm({
        title: 'Disconnect your mailbox?',
        description:
            "Sequence emails to contacts you own stop sending, and replies aren't tracked. Contacts you own can't be enrolled until you connect a mailbox again.",
        confirmLabel: 'Disconnect',
    });
    if (confirmed) {
        mailbox.value = null;
        toast.add({ title: 'Mailbox disconnected', color: 'neutral' });
    }
}

const savedSignature = ref(props.signature);
const signature = ref({ text: props.signature });
const savingSignature = ref(false);
const signatureDirty = computed(() => signature.value.text !== savedSignature.value);

function saveSignature() {
    fakeSave(savingSignature, 'Signature saved');
    savedSignature.value = signature.value.text;
}

const weekdays = ['Mon', 'Tue', 'Wed', 'Thu', 'Fri', 'Sat', 'Sun'];
const hours = ref({ days: [...props.sending.business_days] });
const hoursStart = shallowRef(parseTime(props.sending.business_start));
const hoursEnd = shallowRef(parseTime(props.sending.business_end));
const savingHours = ref(false);

function validateHours(state: typeof hours.value) {
    const errors: FormError[] = [];
    if (state.days.length === 0) {
        errors.push({ name: 'days', message: 'Pick at least one day.' });
    }
    if (hoursEnd.value.compare(hoursStart.value) <= 0) {
        errors.push({ name: 'end', message: 'End time must be after the start time.' });
    }
    return errors;
}

const saveHours = () => fakeSave(savingHours, 'Business hours saved');

const password = ref({ current: '', next: '', confirm: '' });
const savingPassword = ref(false);

function validatePassword(state: typeof password.value) {
    const errors: FormError[] = [];
    if (state.current === '') {
        errors.push({ name: 'current', message: 'Enter your current password.' });
    }
    if (state.next.length < 12) {
        errors.push({ name: 'next', message: 'Use at least 12 characters.' });
    }
    if (state.confirm !== state.next) {
        errors.push({ name: 'confirm', message: "Passwords don't match." });
    }
    return errors;
}

function changePassword() {
    fakeSave(savingPassword, 'Password changed');
    password.value = { current: '', next: '', confirm: '' };
}

async function signOutEverywhere() {
    const confirmed = await confirm({
        title: 'Sign out on all devices?',
        description: 'You are signed out everywhere, including this browser.',
        confirmLabel: 'Sign out everywhere',
        color: 'warning',
    });
    if (confirmed) {
        router.post('/logout', { all_devices: true });
    }
}
</script>

<template>
    <Head title="Your account" />

    <PageHeader title="Your account" />

    <SettingsSection title="Profile">
        <UForm
            :state="profile"
            :validate="validateProfile"
            :validate-on="[]"
            class="flex flex-col gap-5"
            @submit="saveProfile"
        >
            <div class="grid gap-5 md:grid-cols-2">
                <UFormField label="Name" name="name" required>
                    <UInput v-model="profile.name" autocomplete="name" class="w-full" />
                </UFormField>
                <UFormField
                    label="Email"
                    name="email"
                    :help="
                        account.sign_in_method === 'microsoft'
                            ? 'Comes from the account you sign in with.'
                            : 'Used to sign in and for password resets.'
                    "
                    required
                >
                    <UInput
                        v-model="profile.email"
                        type="email"
                        autocomplete="email"
                        spellcheck="false"
                        :disabled="account.sign_in_method === 'microsoft'"
                        class="w-full"
                    />
                </UFormField>
                <UFormField label="Timezone" name="timezone" help="Times in Waystation show in this timezone.">
                    <USelectMenu v-model="profile.timezone" :items="timezones" class="w-full" />
                </UFormField>
            </div>
            <div>
                <UButton type="submit" label="Save profile" :loading="savingProfile" />
            </div>
        </UForm>
    </SettingsSection>

    <SettingsSection
        title="Mailbox"
        description="Sequence emails to contacts you own send from this mailbox, and replies are read from it."
    >
        <div v-if="mailbox" class="flex flex-col gap-3">
            <UAlert
                v-if="mailbox.status === 'disconnected'"
                color="warning"
                variant="subtle"
                icon="i-lucide-triangle-alert"
                title="Your mailbox lost its connection"
                description="Sequence emails to your contacts are on hold. Reconnect to start sending again."
            />
            <div class="flex flex-wrap items-center justify-between gap-4 rounded-md border border-default p-4">
                <div class="flex min-w-0 items-center gap-3">
                    <span class="flex size-10 shrink-0 items-center justify-center rounded-md bg-elevated">
                        <UIcon name="i-lucide-mail" class="size-5 text-muted" />
                    </span>
                    <div class="min-w-0">
                        <div class="flex flex-wrap items-center gap-2">
                            <span class="truncate font-mono text-sm text-highlighted">{{ mailbox.address }}</span>
                            <StatusBadge :tone="mailbox.status === 'connected' ? 'ok' : 'warn'">
                                {{ mailbox.status === 'connected' ? 'Connected' : 'Disconnected' }}
                            </StatusBadge>
                        </div>
                        <div v-if="mailbox.status === 'connected'" class="mt-0.5 text-xs text-muted">
                            Connected {{ formatDate(mailbox.connected_at) }}
                        </div>
                    </div>
                </div>
                <div class="flex gap-2">
                    <UButton v-if="mailbox.status === 'disconnected'" label="Reconnect" icon="i-lucide-refresh-cw" />
                    <UButton v-else label="Reconnect" icon="i-lucide-refresh-cw" color="neutral" variant="outline" />
                    <UButton label="Disconnect" color="error" variant="ghost" @click="disconnect" />
                </div>
            </div>
        </div>
        <div
            v-else
            class="flex flex-wrap items-center justify-between gap-4 rounded-md border border-dashed border-default p-4"
        >
            <p class="text-sm text-muted">No mailbox connected. Connect one to enroll your contacts in sequences.</p>
            <UButton label="Connect mailbox" icon="i-lucide-plug" />
        </div>
    </SettingsSection>

    <SettingsSection
        title="Signature"
        description="Added where a sequence email uses {{owner.signature}}. Signatures set in your mail app aren't added to sequence emails."
    >
        <UForm :state="signature" class="flex flex-col gap-4" @submit="saveSignature">
            <div class="grid gap-4 lg:grid-cols-2">
                <UFormField label="Signature" name="text" help="Plain text. Links are kept as typed.">
                    <UTextarea
                        v-model="signature.text"
                        :rows="6"
                        autoresize
                        class="w-full"
                        placeholder="Your name, title and phone number…"
                        :ui="{ base: 'font-sans' }"
                    />
                </UFormField>
                <div>
                    <div class="mb-1 text-sm font-medium text-default">Preview</div>
                    <div class="min-h-36 rounded-md border border-default bg-default p-4 text-sm">
                        <p class="text-muted">Hi Javier, …</p>
                        <p
                            v-if="signature.text.trim()"
                            class="mt-4 border-t border-dashed border-default pt-3 whitespace-pre-line text-default"
                        >
                            {{ signature.text }}
                        </p>
                        <p v-else class="mt-4 text-muted">No signature yet. Emails end after the message.</p>
                    </div>
                </div>
            </div>
            <div class="flex justify-end gap-2">
                <UButton
                    label="Discard changes"
                    color="neutral"
                    variant="ghost"
                    :disabled="!signatureDirty"
                    @click="signature.text = savedSignature"
                />
                <UButton type="submit" label="Save signature" :loading="savingSignature" :disabled="!signatureDirty" />
            </div>
        </UForm>
    </SettingsSection>

    <SettingsSection
        title="Business hours"
        description="Sequence emails and tasks for contacts you own only go out during these hours, in your timezone."
    >
        <template #aside>
            <p class="text-sm text-muted">
                Daily send limit: {{ formatNumber(sending.daily_limit) }}. {{ formatNumber(sending.sent_today) }} sent
                today. An admin sets this limit.
            </p>
        </template>
        <UForm
            :state="hours"
            :validate="validateHours"
            :validate-on="[]"
            class="flex flex-col gap-5"
            @submit="saveHours"
        >
            <UFormField name="days">
                <UCheckboxGroup v-model="hours.days" legend="Days" :items="weekdays" orientation="horizontal" />
            </UFormField>
            <div class="grid gap-5 sm:grid-cols-2 md:max-w-md">
                <UFormField label="Start" name="start">
                    <UInputTime v-model="hoursStart" class="w-full" />
                </UFormField>
                <UFormField label="End" name="end">
                    <UInputTime v-model="hoursEnd" class="w-full" />
                </UFormField>
            </div>
            <p class="text-xs text-muted">Times are in {{ profile.timezone }}.</p>
            <div>
                <UButton type="submit" label="Save hours" color="neutral" variant="outline" :loading="savingHours" />
            </div>
        </UForm>
    </SettingsSection>

    <SettingsSection title="Password">
        <p v-if="account.sign_in_method === 'microsoft'" class="text-sm text-muted">You sign in with Microsoft.</p>
        <UForm
            v-else
            :state="password"
            :validate="validatePassword"
            :validate-on="[]"
            class="flex flex-col gap-5"
            @submit="changePassword"
        >
            <div class="grid gap-5 md:grid-cols-2">
                <UFormField label="Current password" name="current" class="md:col-span-2 md:max-w-sm">
                    <UInput v-model="password.current" type="password" autocomplete="current-password" class="w-full" />
                </UFormField>
                <UFormField label="New password" name="next" help="At least 12 characters.">
                    <UInput v-model="password.next" type="password" autocomplete="new-password" class="w-full" />
                </UFormField>
                <UFormField label="Confirm new password" name="confirm">
                    <UInput v-model="password.confirm" type="password" autocomplete="new-password" class="w-full" />
                </UFormField>
            </div>
            <div>
                <UButton
                    type="submit"
                    label="Change password"
                    color="neutral"
                    variant="outline"
                    :loading="savingPassword"
                />
            </div>
        </UForm>
    </SettingsSection>

    <SettingsSection title="Sign out">
        <div class="flex flex-wrap items-center gap-3">
            <UButton
                label="Sign out"
                icon="i-lucide-log-out"
                color="neutral"
                variant="outline"
                @click="router.post('/logout')"
            />
            <UButton label="Sign out on all devices" color="neutral" variant="ghost" @click="signOutEverywhere" />
        </div>
    </SettingsSection>
</template>
