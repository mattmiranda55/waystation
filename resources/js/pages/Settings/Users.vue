<script setup lang="ts">
import type { DropdownMenuItem, TableColumn } from '@nuxt/ui';
import { Head, usePage } from '@inertiajs/vue3';
import { computed, ref } from 'vue';

import SettingsLayout from '@/components/SettingsLayout.vue';
import SettingsSection from '@/components/SettingsSection.vue';
import StatusBadge from '@/components/StatusBadge.vue';
import { formatDateTime, formatNumber } from '@/lib/format';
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

const roles = ref(Object.fromEntries(props.users.map((user) => [user.id, user.role])));

const admin = {
    value: 'admin',
    label: 'Admin',
    description: 'Edits any contact. Manages users, settings, email sending, imports and deletes.',
};
const manager = {
    value: 'manager',
    label: 'Manager',
    description: 'Edits any contact. Can remove addresses from the suppression list.',
};
const member = { value: 'member', label: 'Member', description: 'Edits the contacts they own. Views every contact.' };
const roleOptions = [admin, manager, member];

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
    { id: 'actions' },
];

function actions(user: Member): DropdownMenuItem[][] {
    if (user.status === 'invited') {
        const resend = { label: 'Resend invite', icon: 'i-lucide-mail' };
        const cancel = { label: 'Cancel invite', icon: 'i-lucide-x', color: 'error' as const };

        return [[resend], [cancel]];
    }
    if (user.status === 'deactivated') {
        return [[{ label: 'Reactivate', icon: 'i-lucide-user-check' }]];
    }

    const items: DropdownMenuItem[] = [];
    if (user.sign_in_methods.includes('password')) {
        items.push({ label: 'Send password reset', icon: 'i-lucide-key-round' });
    }

    return [items, [{ label: 'Deactivate', icon: 'i-lucide-user-x', color: 'error' }]];
}

const inviteOpen = ref(false);
const invite = ref({ name: '', email: '', role: 'member' });
</script>

<template>
    <Head title="Users" />

    <SettingsLayout>
        <template #actions>
            <UButton label="Invite user" icon="i-lucide-user-plus" @click="inviteOpen = true" />
        </template>

        <div>
            <SettingsSection title="Roles" description="Everyone can view every contact.">
                <div class="grid gap-3 md:grid-cols-3">
                    <div
                        v-for="role in roleOptions"
                        :key="role.value"
                        class="rounded-md border border-default bg-default p-4"
                    >
                        <div class="flex items-center justify-between">
                            <h3 class="font-medium text-highlighted">{{ role.label }}</h3>
                            <span class="text-xs text-muted tabular-nums">
                                {{
                                    users.filter((user) => user.role === role.value && user.status !== 'deactivated')
                                        .length
                                }}
                                users
                            </span>
                        </div>
                        <p class="mt-1.5 text-sm text-muted">{{ role.description }}</p>
                    </div>
                </div>
            </SettingsSection>
        </div>

        <div class="overflow-hidden rounded-md border border-default bg-default">
            <UTable
                :data="users"
                :columns="columns"
                :ui="{ th: 'py-2 text-xs', td: 'py-3 whitespace-nowrap', thead: 'bg-elevated/60' }"
            >
                <template #name-cell="{ row }">
                    <div class="flex items-center gap-3" :class="row.original.status === 'deactivated' && 'opacity-60'">
                        <UAvatar :alt="row.original.name" size="sm" class="bg-primary/10 text-primary" />
                        <div>
                            <div class="font-medium text-highlighted">
                                {{ row.original.name }}
                                <span v-if="row.original.id === currentUserId" class="font-normal text-muted"
                                    >(you)</span
                                >
                            </div>
                            <div class="text-xs text-muted">{{ row.original.email }}</div>
                        </div>
                    </div>
                </template>
                <template #role-cell="{ row }">
                    <USelect
                        v-model="roles[row.original.id]"
                        :items="roleOptions"
                        size="sm"
                        variant="ghost"
                        class="w-32"
                        :disabled="row.original.id === currentUserId || row.original.status === 'deactivated'"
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
                    <span v-else class="text-dimmed">Not signed in yet</span>
                </template>
                <template #status-cell="{ row }">
                    <StatusBadge :tone="statuses[row.original.status].tone">
                        {{ statuses[row.original.status].label }}
                    </StatusBadge>
                </template>
                <template #contacts_owned-cell="{ row }">
                    <span class="tabular-nums" :class="!row.original.contacts_owned && 'text-dimmed'">
                        {{ formatNumber(row.original.contacts_owned) }}
                    </span>
                </template>
                <template #last_active_at-cell="{ row }">
                    <span v-if="row.original.last_active_at" class="text-muted tabular-nums">
                        {{ formatDateTime(row.original.last_active_at) }}
                    </span>
                    <span v-else class="text-dimmed">Never</span>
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
            </UTable>
        </div>

        <p class="text-sm text-muted">
            Deactivating a user signs them out and blocks sign-in. Their contacts stay assigned to them until you change
            the owner.
        </p>
    </SettingsLayout>

    <UModal v-model:open="inviteOpen" title="Invite user">
        <template #body>
            <div class="flex flex-col gap-5">
                <UFormField label="Name" required>
                    <UInput v-model="invite.name" class="w-full" />
                </UFormField>
                <UFormField label="Email" required>
                    <UInput v-model="invite.email" type="email" placeholder="name@company.com" class="w-full" />
                </UFormField>
                <UFormField label="Role">
                    <URadioGroup v-model="invite.role" :items="roleOptions" variant="card" />
                </UFormField>
                <p class="text-xs text-muted">
                    <template v-if="microsoftEnabled">
                        They get an email with a link to set a password or sign in with Microsoft.
                    </template>
                    <template v-else>They get an email with a link to set a password.</template>
                </p>
            </div>
        </template>
        <template #footer>
            <div class="flex w-full justify-end gap-2">
                <UButton label="Cancel" color="neutral" variant="ghost" @click="inviteOpen = false" />
                <UButton label="Send invite" :disabled="!invite.email" @click="inviteOpen = false" />
            </div>
        </template>
    </UModal>
</template>
