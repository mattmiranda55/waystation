<script setup lang="ts">
import type { FormError } from '@nuxt/ui';
import { Head, router } from '@inertiajs/vue3';
import { parseTime } from '@internationalized/date';
import { computed, ref, shallowRef, type Ref } from 'vue';

import CopyTextButton from '@/components/CopyTextButton.vue';
import PageHeader from '@/components/PageHeader.vue';
import SettingsSection from '@/components/SettingsSection.vue';
import StatusBadge from '@/components/StatusBadge.vue';
import { useConfirm } from '@/lib/confirm';
import { formatDate, formatDateTime, formatNumber } from '@/lib/format';

interface ApiToken {
    id: number;
    name: string;
    scopes: string[] | null;
    created_at: string;
    last_used_at: string | null;
    expires_at: string | null;
}

interface ConnectedApp {
    id: number;
    name: string;
    connected_at: string;
    last_used_at: string | null;
}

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
    mcpUrl: string;
    tokenScopes: { value: string; label: string }[];
    tokens: ApiToken[];
    connectedApps: ConnectedApp[];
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

const tokens = ref([...props.tokens]);
const scopeLabels = Object.fromEntries(props.tokenScopes.map((scope) => [scope.value, scope.label]));
const now = new Date();

const isExpired = (token: ApiToken) => token.expires_at !== null && new Date(token.expires_at) < now;

function scopeSummary(token: ApiToken) {
    return token.scopes === null ? 'Full access as you' : token.scopes.map((scope) => scopeLabels[scope]).join(', ');
}

const accessOptions = [
    { value: 'full', label: 'Full access as you' },
    { value: 'scoped', label: 'Selected scopes' },
];

const expiryOptions = [
    { value: '30', label: '30 days' },
    { value: '90', label: '90 days' },
    { value: '365', label: '1 year' },
    { value: 'never', label: 'Never' },
];

const tokenOpen = ref(false);
const creatingToken = ref(false);
const tokenForm = ref({ name: '', access: 'full', scopes: [] as string[], expires: '90' });
const newToken = ref('');

function openTokenModal() {
    tokenForm.value = { name: '', access: 'full', scopes: [], expires: '90' };
    newToken.value = '';
    tokenOpen.value = true;
}

function validateToken(state: typeof tokenForm.value) {
    const errors: FormError[] = [];
    if (state.name.trim() === '') {
        errors.push({ name: 'name', message: 'Enter a name for the token.' });
    }
    if (state.access === 'scoped' && state.scopes.length === 0) {
        errors.push({ name: 'scopes', message: 'Pick at least one scope.' });
    }
    return errors;
}

function createToken() {
    creatingToken.value = true;
    setTimeout(() => {
        const form = tokenForm.value;
        const bytes = crypto.getRandomValues(new Uint8Array(24));
        newToken.value = `wst_${Array.from(bytes, (byte) => byte.toString(16).padStart(2, '0')).join('')}`;
        tokens.value.unshift({
            id: Date.now(),
            name: form.name.trim(),
            scopes: form.access === 'full' ? null : [...form.scopes],
            created_at: new Date().toISOString(),
            last_used_at: null,
            expires_at:
                form.expires === 'never'
                    ? null
                    : new Date(Date.now() + Number(form.expires) * 86_400_000).toISOString(),
        });
        creatingToken.value = false;
    }, 400);
}

async function revokeToken(token: ApiToken) {
    const confirmed = await confirm({
        title: `Revoke ${token.name}?`,
        description: "Anything using this token stops working right away. This can't be undone.",
        confirmLabel: 'Revoke token',
    });
    if (confirmed) {
        tokens.value = tokens.value.filter((item) => item.id !== token.id);
        toast.add({ title: 'Token revoked', color: 'neutral' });
    }
}

const apps = ref([...props.connectedApps]);

async function revokeApp(app: ConnectedApp) {
    const confirmed = await confirm({
        title: `Revoke access for ${app.name}?`,
        description: `${app.name} can't read or change CRM data until you connect it again.`,
        confirmLabel: 'Revoke access',
    });
    if (confirmed) {
        apps.value = apps.value.filter((item) => item.id !== app.id);
        toast.add({ title: `${app.name} disconnected`, color: 'neutral' });
    }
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

    <SettingsSection title="API tokens">
        <template #actions>
            <UButton
                label="Create token"
                icon="i-lucide-plus"
                color="neutral"
                variant="outline"
                @click="openTokenModal"
            />
        </template>
        <ul v-if="tokens.length" class="divide-y divide-default rounded-md border border-default bg-default">
            <li
                v-for="token in tokens"
                :key="token.id"
                class="flex flex-col gap-3 p-4 sm:flex-row sm:items-start sm:justify-between"
            >
                <div class="min-w-0">
                    <div class="flex flex-wrap items-center gap-2">
                        <span class="text-sm font-medium break-words text-highlighted">{{ token.name }}</span>
                        <StatusBadge v-if="isExpired(token)" tone="warn">Expired</StatusBadge>
                    </div>
                    <div class="mt-0.5 flex items-center gap-1.5 text-sm text-muted">
                        <UIcon
                            :name="token.scopes === null ? 'i-lucide-user-round' : 'i-lucide-key-round'"
                            class="size-3.5 shrink-0"
                        />
                        <span class="min-w-0">{{ scopeSummary(token) }}</span>
                    </div>
                    <div class="mt-2 flex flex-wrap gap-x-4 gap-y-1 text-xs text-muted tabular-nums">
                        <span>Created {{ formatDate(token.created_at) }}</span>
                        <span v-if="token.last_used_at">Last used {{ formatDateTime(token.last_used_at) }}</span>
                        <span v-else>Never used</span>
                        <span v-if="token.expires_at === null">Never expires</span>
                        <span v-else-if="isExpired(token)">Expired {{ formatDate(token.expires_at) }}</span>
                        <span v-else>Expires {{ formatDate(token.expires_at) }}</span>
                    </div>
                </div>
                <UButton
                    label="Revoke"
                    color="error"
                    variant="ghost"
                    size="sm"
                    class="self-start"
                    :aria-label="`Revoke ${token.name}`"
                    @click="revokeToken(token)"
                />
            </li>
        </ul>
        <div
            v-else
            class="flex flex-wrap items-center justify-between gap-4 rounded-md border border-dashed border-default p-4"
        >
            <p class="text-sm text-muted">No API tokens. Create one to call the API from a script or agent.</p>
            <UButton label="Create token" icon="i-lucide-plus" @click="openTokenModal" />
        </div>
    </SettingsSection>

    <SettingsSection title="Connected apps">
        <div class="flex flex-col gap-4">
            <div>
                <div class="text-xs text-muted">MCP server URL</div>
                <div class="mt-1 flex items-center gap-1 rounded-md bg-elevated/60 px-2.5 py-1.5">
                    <code class="min-w-0 flex-1 truncate font-mono text-xs" translate="no">{{ mcpUrl }}</code>
                    <CopyTextButton :value="mcpUrl" label="Copy URL" />
                </div>
            </div>
            <ul v-if="apps.length" class="divide-y divide-default rounded-md border border-default bg-default">
                <li v-for="app in apps" :key="app.id" class="flex flex-wrap items-center justify-between gap-3 p-4">
                    <div class="flex min-w-0 items-center gap-3">
                        <span class="flex size-10 shrink-0 items-center justify-center rounded-md bg-elevated">
                            <UIcon name="i-lucide-bot" class="size-5 text-muted" />
                        </span>
                        <div class="min-w-0">
                            <div class="truncate text-sm font-medium text-highlighted">{{ app.name }}</div>
                            <div class="flex flex-wrap gap-x-4 text-xs text-muted tabular-nums">
                                <span>Connected {{ formatDate(app.connected_at) }}</span>
                                <span v-if="app.last_used_at">Last used {{ formatDateTime(app.last_used_at) }}</span>
                                <span v-else>Never used</span>
                            </div>
                        </div>
                    </div>
                    <UButton
                        label="Revoke access"
                        color="error"
                        variant="ghost"
                        size="sm"
                        :aria-label="`Revoke access for ${app.name}`"
                        @click="revokeApp(app)"
                    />
                </li>
            </ul>
            <p v-else class="rounded-md border border-dashed border-default p-4 text-sm text-muted">
                No apps connected. Add the MCP server URL to an MCP client such as Claude or Cursor to connect one.
            </p>
        </div>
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

    <UModal
        v-model:open="tokenOpen"
        :title="newToken ? 'Token created' : 'Create API token'"
        :dismissible="!newToken"
        :ui="{ footer: 'justify-end' }"
    >
        <template #body>
            <UForm
                v-if="!newToken"
                id="token-form"
                :state="tokenForm"
                :validate="validateToken"
                :validate-on="[]"
                class="flex flex-col gap-5"
                @submit="createToken"
            >
                <UFormField label="Name" name="name" required>
                    <UInput
                        v-model="tokenForm.name"
                        placeholder="For example, Nightly warehouse sync"
                        autocomplete="off"
                        class="w-full"
                    />
                </UFormField>
                <UFormField label="Access" name="access">
                    <URadioGroup v-model="tokenForm.access" :items="accessOptions" />
                </UFormField>
                <UFormField v-if="tokenForm.access === 'scoped'" name="scopes">
                    <UCheckboxGroup
                        v-model="tokenForm.scopes"
                        legend="Scopes"
                        :items="tokenScopes"
                        :ui="{ fieldset: 'grid grid-cols-1 gap-2 sm:grid-cols-2' }"
                    />
                </UFormField>
                <UFormField label="Expires after" name="expires">
                    <USelect v-model="tokenForm.expires" :items="expiryOptions" class="w-full sm:w-48" />
                </UFormField>
            </UForm>
            <div v-else class="flex flex-col gap-4">
                <UAlert
                    color="warning"
                    variant="subtle"
                    icon="i-lucide-triangle-alert"
                    title="Copy this token now. It won't be shown again."
                />
                <div>
                    <div class="text-xs text-muted">{{ tokenForm.name }}</div>
                    <div class="mt-1 flex items-start gap-1 rounded-md bg-elevated/60 px-2.5 py-1.5">
                        <code class="min-w-0 flex-1 font-mono text-xs break-all text-default" translate="no">
                            {{ newToken }}
                        </code>
                        <CopyTextButton :value="newToken" label="Copy token" />
                    </div>
                </div>
            </div>
        </template>
        <template #footer>
            <template v-if="!newToken">
                <UButton label="Cancel" color="neutral" variant="ghost" @click="tokenOpen = false" />
                <UButton type="submit" form="token-form" label="Create token" :loading="creatingToken" />
            </template>
            <UButton v-else label="Done" @click="tokenOpen = false" />
        </template>
    </UModal>
</template>
