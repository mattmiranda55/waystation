<script setup lang="ts">
import type { DropdownMenuItem, FormError, TableColumn } from '@nuxt/ui';
import { Head, usePage } from '@inertiajs/vue3';
import { computed, ref } from 'vue';

import SettingsLayout from '@/components/SettingsLayout.vue';
import SettingsSection from '@/components/SettingsSection.vue';
import StatusBadge from '@/components/StatusBadge.vue';
import { useConfirm } from '@/lib/confirm';
import { formatDateTime, formatNumber, plural } from '@/lib/format';
import type { Role, Tone } from '@/types';

type Status = 'active' | 'invited' | 'deactivated';

interface Member {
    id: number;
    name: string;
    email: string;
    role: Role;
    sign_in_methods: ('microsoft' | 'password')[];
    status: Status;
    last_active_at: string | null;
    contacts_owned: number;
}

const props = defineProps<{ microsoftEnabled: boolean; users: Member[] }>();

const page = usePage();
const currentUserId = computed(() => page.props.auth.user?.id);
const confirm = useConfirm();
const toast = useToast();

const roles = ref(Object.fromEntries(props.users.map((user) => [user.id, user.role])));

const roleOptions: { value: Role; label: string; description: string }[] = [
    {
        value: 'admin',
        label: 'Admin',
        description: 'Edits any contact. Manages users, settings, email sending, imports and deletes.',
    },
    {
        value: 'manager',
        label: 'Manager',
        description: 'Edits any contact. Can remove addresses from the suppression list.',
    },
    { value: 'member', label: 'Member', description: 'Edits the contacts they own. Views every contact.' },
];

const roleLabels = Object.fromEntries(roleOptions.map((role) => [role.value, role.label])) as Record<Role, string>;

const roleCounts = computed(() =>
    Object.fromEntries(
        roleOptions.map((role) => [
            role.value,
            props.users.filter((user) => roles.value[user.id] === role.value && user.status !== 'deactivated').length,
        ]),
    ),
);

const statuses: Record<Status, { label: string; tone: Tone }> = {
    active: { label: 'Active', tone: 'ok' },
    invited: { label: 'Invited', tone: 'info' },
    deactivated: { label: 'Deactivated', tone: 'neutral' },
};

const methods = { microsoft: 'Microsoft', password: 'Password' };

const columns: TableColumn<Member>[] = [
    { accessorKey: 'name', header: 'User' },
    { accessorKey: 'role', header: 'Role' },
    { id: 'sign_in', header: 'Sign-in' },
    { accessorKey: 'status', header: 'Status' },
    { accessorKey: 'contacts_owned', header: 'Contacts owned' },
    { accessorKey: 'last_active_at', header: 'Last active' },
    { id: 'actions', header: '' },
];

async function changeRole(user: Member, role: Role) {
    const approved = await confirm({
        title: `Make ${user.name} ${roleLabels[role].toLowerCase()}?`,
        description: roleOptions.find((option) => option.value === role)?.description,
        confirmLabel: `Change to ${roleLabels[role].toLowerCase()}`,
        color: 'primary',
    });
    if (!approved) {
        return;
    }

    roles.value[user.id] = role;
    toast.add({
        title: `${user.name} is now ${roleLabels[role].toLowerCase()}`,
        color: 'success',
        icon: 'i-lucide-check',
    });
}

async function deactivate(user: Member) {
    const approved = await confirm({
        title: `Deactivate ${user.name}?`,
        description: `They are signed out and can't sign in. Their ${plural(user.contacts_owned, 'contact')} stay assigned to them until you change the owner, and sequence enrollments for those contacts pause.`,
        confirmLabel: 'Deactivate user',
    });
    if (approved) {
        toast.add({ title: `${user.name} deactivated`, color: 'success', icon: 'i-lucide-check' });
    }
}

async function cancelInvite(user: Member) {
    const approved = await confirm({
        title: `Cancel the invite for ${user.email}?`,
        description: 'The link in their email stops working.',
        confirmLabel: 'Cancel invite',
    });
    if (approved) {
        toast.add({ title: 'Invite canceled', color: 'success', icon: 'i-lucide-check' });
    }
}

function sent(title: string) {
    toast.add({ title, color: 'success', icon: 'i-lucide-check' });
}

function actions(user: Member): DropdownMenuItem[][] {
    if (user.status === 'invited') {
        const resend = { label: 'Resend invite', icon: 'i-lucide-mail', onSelect: () => sent('Invite sent again') };
        const cancel = {
            label: 'Cancel invite',
            icon: 'i-lucide-x',
            color: 'error' as const,
            onSelect: () => cancelInvite(user),
        };

        return [[resend], [cancel]];
    }
    if (user.status === 'deactivated') {
        return [
            [{ label: 'Reactivate', icon: 'i-lucide-user-check', onSelect: () => sent(`${user.name} reactivated`) }],
        ];
    }

    const items: DropdownMenuItem[] = [];
    if (user.sign_in_methods.includes('password')) {
        items.push({
            label: 'Send password reset',
            icon: 'i-lucide-key-round',
            onSelect: () => sent('Password reset email sent'),
        });
    }

    return [
        items,
        [{ label: 'Deactivate', icon: 'i-lucide-user-x', color: 'error', onSelect: () => deactivate(user) }],
    ];
}

const inviteOpen = ref(false);
const inviting = ref(false);
const invite = ref({ name: '', email: '', role: 'member' as Role });

function validateInvite(state: typeof invite.value): FormError[] {
    const errors: FormError[] = [];
    if (!state.name.trim()) {
        errors.push({ name: 'name', message: 'Enter their name.' });
    }
    if (!/^[^\s@]+@[^\s@]+\.[^\s@]+$/.test(state.email)) {
        errors.push({ name: 'email', message: 'Enter a valid email address.' });
    }

    return errors;
}

function sendInvite() {
    inviting.value = true;
    setTimeout(() => {
        inviting.value = false;
        inviteOpen.value = false;
        toast.add({ title: `Invite sent to ${invite.value.email}`, color: 'success', icon: 'i-lucide-check' });
        invite.value = { name: '', email: '', role: 'member' };
    }, 400);
}
</script>

<template>
    <Head title="Users" />

    <SettingsLayout>
        <div>
            <SettingsSection :title="plural(users.length, 'user')" stacked>
                <template #actions>
                    <UButton label="Invite user" icon="i-lucide-user-plus" @click="inviteOpen = true" />
                </template>

                <div class="overflow-hidden rounded-md border border-default bg-default">
                    <UTable :data="users" :columns="columns">
                        <template #name-cell="{ row }">
                            <div
                                class="flex items-center gap-3"
                                :class="row.original.status === 'deactivated' && 'opacity-60'"
                            >
                                <UAvatar :alt="row.original.name" size="sm" class="bg-primary/10 text-primary" />
                                <div class="min-w-0">
                                    <div class="font-medium text-highlighted">
                                        {{ row.original.name }}
                                        <span v-if="row.original.id === currentUserId" class="font-normal text-muted">
                                            (you)
                                        </span>
                                    </div>
                                    <div class="truncate text-xs text-muted">{{ row.original.email }}</div>
                                </div>
                            </div>
                        </template>
                        <template #role-cell="{ row }">
                            <USelect
                                :model-value="roles[row.original.id]"
                                :items="roleOptions"
                                size="sm"
                                variant="ghost"
                                class="w-32"
                                :aria-label="`Role for ${row.original.name}`"
                                :disabled="row.original.id === currentUserId || row.original.status === 'deactivated'"
                                @update:model-value="(role) => changeRole(row.original, role as Role)"
                            />
                        </template>
                        <template #sign_in-cell="{ row }">
                            <div v-if="row.original.sign_in_methods.length" class="flex gap-1.5">
                                <UBadge
                                    v-for="method in row.original.sign_in_methods"
                                    :key="method"
                                    color="neutral"
                                    variant="outline"
                                    :icon="method === 'microsoft' ? 'i-lucide-building' : 'i-lucide-key-round'"
                                >
                                    {{ methods[method] }}
                                </UBadge>
                            </div>
                            <span v-else class="text-muted">Not signed in yet</span>
                        </template>
                        <template #status-cell="{ row }">
                            <StatusBadge :tone="statuses[row.original.status].tone">
                                {{ statuses[row.original.status].label }}
                            </StatusBadge>
                        </template>
                        <template #contacts_owned-cell="{ row }">
                            <span class="tabular-nums" :class="!row.original.contacts_owned && 'text-muted'">
                                {{ formatNumber(row.original.contacts_owned) }}
                            </span>
                        </template>
                        <template #last_active_at-cell="{ row }">
                            <span v-if="row.original.last_active_at" class="text-muted tabular-nums">
                                {{ formatDateTime(row.original.last_active_at) }}
                            </span>
                            <span v-else class="text-muted">Never</span>
                        </template>
                        <template #actions-cell="{ row }">
                            <div class="flex justify-end">
                                <UDropdownMenu
                                    v-if="row.original.id !== currentUserId"
                                    :items="actions(row.original)"
                                    :content="{ align: 'end' }"
                                >
                                    <UButton
                                        icon="i-lucide-ellipsis"
                                        color="neutral"
                                        variant="ghost"
                                        size="sm"
                                        :aria-label="`Actions for ${row.original.name}`"
                                    />
                                </UDropdownMenu>
                            </div>
                        </template>
                        <template #empty>
                            <div class="flex flex-col items-center gap-3 text-sm text-muted">
                                <p>No users yet. Invite someone to get started.</p>
                                <UButton label="Invite user" icon="i-lucide-user-plus" @click="inviteOpen = true" />
                            </div>
                        </template>
                    </UTable>
                </div>
            </SettingsSection>

            <SettingsSection title="Roles" description="Everyone can view every contact." stacked>
                <div class="grid gap-3 md:grid-cols-3">
                    <div
                        v-for="role in roleOptions"
                        :key="role.value"
                        class="rounded-md border border-default bg-default p-4"
                    >
                        <div class="flex items-center justify-between">
                            <h3 class="text-sm font-medium text-highlighted">{{ role.label }}</h3>
                            <span class="text-xs text-muted tabular-nums">
                                {{ plural(roleCounts[role.value], 'user') }}
                            </span>
                        </div>
                        <p class="mt-1.5 text-sm text-muted">{{ role.description }}</p>
                    </div>
                </div>
            </SettingsSection>
        </div>
    </SettingsLayout>

    <UModal v-model:open="inviteOpen" title="Invite user" :ui="{ footer: 'justify-end' }">
        <template #body>
            <UForm
                id="invite-form"
                :state="invite"
                :validate="validateInvite"
                class="flex flex-col gap-5"
                @submit="sendInvite"
            >
                <UFormField label="Name" name="name" required>
                    <UInput v-model="invite.name" class="w-full" autocomplete="off" />
                </UFormField>
                <UFormField label="Email" name="email" required>
                    <UInput
                        v-model="invite.email"
                        type="email"
                        placeholder="name@company.com"
                        class="w-full"
                        autocomplete="off"
                        spellcheck="false"
                    />
                </UFormField>
                <UFormField label="Role" name="role">
                    <URadioGroup v-model="invite.role" :items="roleOptions" variant="card" />
                </UFormField>
                <p class="text-xs text-muted">
                    <template v-if="microsoftEnabled">
                        They get an email with a link to set a password or sign in with Microsoft.
                    </template>
                    <template v-else>They get an email with a link to set a password.</template>
                </p>
            </UForm>
        </template>
        <template #footer>
            <UButton label="Cancel" color="neutral" variant="ghost" @click="inviteOpen = false" />
            <UButton type="submit" form="invite-form" label="Send invite" :loading="inviting" />
        </template>
    </UModal>
</template>
