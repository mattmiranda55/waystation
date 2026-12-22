<script setup lang="ts">
import type { DropdownMenuItem, FormError, TableColumn } from '@nuxt/ui';
import { Head, router, useForm, usePage } from '@inertiajs/vue3';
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
    manager_id: number | null;
    team: string | null;
    invite_id: number | null;
}

const props = defineProps<{ users: Member[] }>();

const page = usePage();
const currentUserId = computed(() => page.props.auth.user?.id);
const confirm = useConfirm();

const usersById = computed(() => Object.fromEntries(props.users.map((user) => [user.id, user])));

const roleOptions: { value: Role; label: string; description: string }[] = [
    {
        value: 'admin',
        label: 'Admin',
        description: 'Edits any contact. Manages users, settings, email sending, imports and deletes.',
    },
    {
        value: 'manager',
        label: 'Manager',
        description:
            'Edits contacts owned by anyone on their team. Manages lists, broadcasts, templates and suppressions.',
    },
    {
        value: 'marketing',
        label: 'Marketing',
        description: 'Edits the contacts they own. Manages lists, broadcasts, templates and suppressions.',
    },
    { value: 'member', label: 'Member', description: 'Edits the contacts they own. Views every contact.' },
];

const roleLabels = Object.fromEntries(roleOptions.map((role) => [role.value, role.label])) as Record<Role, string>;

const roleCounts = computed(() =>
    Object.fromEntries(
        roleOptions.map((role) => [
            role.value,
            props.users.filter((user) => user.role === role.value && user.status !== 'deactivated').length,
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
    { id: 'manager', header: 'Manager' },
    { id: 'team', header: 'Team' },
    { id: 'sign_in', header: 'Sign-in' },
    { accessorKey: 'status', header: 'Status' },
    { accessorKey: 'contacts_owned', header: 'Contacts owned' },
    { accessorKey: 'last_active_at', header: 'Last active' },
    { id: 'actions', header: '' },
];

function managerOf(id: number) {
    const managerId = usersById.value[id].manager_id;

    return managerId === null ? null : usersById.value[managerId];
}

function reportsOf(id: number) {
    return props.users.filter((user) => user.manager_id === id);
}

function below(id: number): number[] {
    return reportsOf(id).flatMap((user) => [user.id, ...below(user.id)]);
}

function teamOf(id: number): string | null {
    const team = usersById.value[id].team;
    if (team) {
        return team;
    }
    const manager = managerOf(id);

    return manager ? teamOf(manager.id) : null;
}

function managerOptions(user: Member | null) {
    const excluded = user ? [user.id, ...below(user.id)] : [];

    return props.users
        .filter((option) => option.status !== 'deactivated' && !excluded.includes(option.id))
        .map((option) => ({
            id: option.id,
            name: option.name,
            description: [roleLabels[option.role], teamOf(option.id)].filter(Boolean).join(', '),
        }));
}

const view = ref('table');
const views = [
    { label: 'Table', value: 'table', icon: 'i-lucide-table-2' },
    { label: 'Org chart', value: 'chart', icon: 'i-lucide-network' },
];

interface ChartRow {
    user: Member;
    root: boolean;
    last: boolean;
    guides: boolean[];
    reports: number;
}

const chartRows = computed(() => {
    const users = props.users.filter((user) => user.status !== 'deactivated');
    const ids = users.map((user) => user.id);
    const parentOf = (user: Member) =>
        user.manager_id !== null && ids.includes(user.manager_id) ? user.manager_id : null;

    const rows: ChartRow[] = [];
    const walk = (parent: number | null, guides: boolean[]) => {
        const children = users.filter((user) => parentOf(user) === parent);
        children.forEach((user, index) => {
            const last = index === children.length - 1;
            const reports = users.filter((other) => parentOf(other) === user.id).length;
            rows.push({ user, root: parent === null, last, guides, reports });
            walk(user.id, parent === null ? [] : [...guides, !last]);
        });
    };
    walk(null, []);

    return rows;
});

const visit = { preserveScroll: true };

async function changeRole(user: Member, role: Role) {
    const approved = await confirm({
        title: `Make ${user.name} ${roleLabels[role].toLowerCase()}?`,
        description: roleOptions.find((option) => option.value === role)?.description,
        confirmLabel: `Change to ${roleLabels[role].toLowerCase()}`,
        color: 'primary',
    });
    if (approved) {
        router.patch(`/settings/users/${user.id}/role`, { role }, visit);
    }
}

async function deactivate(user: Member) {
    const approved = await confirm({
        title: `Deactivate ${user.name}?`,
        description: `They are signed out and can't sign in. Their ${plural(user.contacts_owned, 'contact')} stay assigned to them until you change the owner, and sequence enrollments for those contacts pause.`,
        confirmLabel: 'Deactivate user',
    });
    if (approved) {
        router.post(`/settings/users/${user.id}/deactivation`, {}, visit);
    }
}

async function cancelInvite(user: Member, inviteId: number) {
    const approved = await confirm({
        title: `Cancel the invite for ${user.email}?`,
        description: 'The link in their email stops working.',
        confirmLabel: 'Cancel invite',
    });
    if (approved) {
        router.delete(`/settings/invites/${inviteId}`, visit);
    }
}

function actions(user: Member): DropdownMenuItem[][] {
    const edit = { label: 'Edit user', icon: 'i-lucide-pencil', onSelect: () => openEdit(user) };

    if (user.id === currentUserId.value) {
        return [[edit]];
    }
    if (user.status === 'invited' && user.invite_id !== null) {
        const inviteId = user.invite_id;
        const resend = {
            label: 'Resend invite',
            icon: 'i-lucide-mail',
            onSelect: () => router.patch(`/settings/invites/${inviteId}`, {}, visit),
        };
        const cancel = {
            label: 'Cancel invite',
            icon: 'i-lucide-x',
            color: 'error' as const,
            onSelect: () => cancelInvite(user, inviteId),
        };

        return [[edit, resend], [cancel]];
    }
    if (user.status === 'deactivated') {
        return [
            [
                {
                    label: 'Reactivate',
                    icon: 'i-lucide-user-check',
                    onSelect: () => router.delete(`/settings/users/${user.id}/deactivation`, visit),
                },
            ],
        ];
    }

    const items: DropdownMenuItem[] = [edit];
    if (user.sign_in_methods.includes('password')) {
        items.push({
            label: 'Send password reset',
            icon: 'i-lucide-key-round',
            onSelect: () => router.post(`/settings/users/${user.id}/password-reset`, {}, visit),
        });
    }

    return [
        items,
        [{ label: 'Deactivate', icon: 'i-lucide-user-x', color: 'error', onSelect: () => deactivate(user) }],
    ];
}

const inviteOpen = ref(false);
const invite = useForm({ name: '', email: '', role: 'member' as Role, manager_id: null as number | null });
const inviteManagers = computed(() => managerOptions(null));

function validateInvite(): FormError[] {
    const errors: FormError[] = [];
    if (!invite.name.trim()) {
        errors.push({ name: 'name', message: 'Enter their name.' });
    }
    if (!/^[^\s@]+@[^\s@]+\.[^\s@]+$/.test(invite.email)) {
        errors.push({ name: 'email', message: 'Enter a valid email address.' });
    }

    return errors;
}

function sendInvite() {
    invite.post('/settings/invites', {
        ...visit,
        onSuccess: () => {
            inviteOpen.value = false;
            invite.reset();
        },
    });
}

const editOpen = ref(false);
const editing = ref<Member | null>(null);
const edit = useForm({ name: '', manager_id: null as number | null, team: '' });
const editManagers = computed(() => (editing.value ? managerOptions(editing.value) : []));
const editLeadsTeam = computed(() => (editing.value ? reportsOf(editing.value.id).length > 0 : false));

function openEdit(user: Member) {
    editing.value = user;
    edit.clearErrors();
    edit.name = user.name;
    edit.manager_id = user.manager_id;
    edit.team = user.team === null ? '' : user.team;
    editOpen.value = true;
}

function saveEdit() {
    const user = editing.value;
    if (!user) {
        return;
    }

    edit.patch(`/settings/users/${user.id}`, { ...visit, onSuccess: () => (editOpen.value = false) });
}
</script>

<template>
    <Head title="Users" />

    <SettingsLayout>
        <div>
            <SettingsSection :title="plural(users.length, 'user')" stacked>
                <template #actions>
                    <UTabs v-model="view" :items="views" :content="false" variant="pill" size="xs" />
                    <UButton label="Invite user" icon="i-lucide-user-plus" @click="inviteOpen = true" />
                </template>

                <div v-if="view === 'table'" class="overflow-hidden rounded-md border border-default bg-default">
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
                                :model-value="row.original.role"
                                :items="roleOptions"
                                size="sm"
                                variant="ghost"
                                class="w-32"
                                :aria-label="`Role for ${row.original.name}`"
                                :disabled="row.original.id === currentUserId || row.original.status === 'deactivated'"
                                @update:model-value="(role) => changeRole(row.original, role as Role)"
                            />
                        </template>
                        <template #manager-cell="{ row }">
                            <span v-if="managerOf(row.original.id)" class="flex items-center gap-2 whitespace-nowrap">
                                <UAvatar :alt="managerOf(row.original.id)?.name" size="2xs" />
                                {{ managerOf(row.original.id)?.name }}
                            </span>
                            <span v-else class="text-muted">None</span>
                        </template>
                        <template #team-cell="{ row }">
                            <span v-if="teamOf(row.original.id)" class="whitespace-nowrap">
                                {{ teamOf(row.original.id) }}
                            </span>
                            <span v-else class="text-muted">None</span>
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
                                <UDropdownMenu :items="actions(row.original)" :content="{ align: 'end' }">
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

                <ul v-else class="rounded-md border border-default bg-default px-3 py-2 sm:px-4" aria-label="Org chart">
                    <li v-for="row in chartRows" :key="row.user.id" class="flex items-stretch">
                        <span v-for="(guide, index) in row.guides" :key="index" class="relative w-7 shrink-0">
                            <span
                                v-if="guide"
                                class="absolute inset-y-0 left-3.5 w-px bg-(--ui-border-accented)"
                                aria-hidden="true"
                            />
                        </span>
                        <span v-if="!row.root" class="relative w-7 shrink-0" aria-hidden="true">
                            <span
                                class="absolute top-0 left-3.5 w-px bg-(--ui-border-accented)"
                                :class="row.last ? 'h-1/2' : 'h-full'"
                            />
                            <span class="absolute top-1/2 right-0 left-3.5 h-px bg-(--ui-border-accented)" />
                        </span>
                        <span class="relative flex w-7 shrink-0 items-center">
                            <span
                                v-if="row.reports"
                                class="absolute top-1/2 bottom-0 left-3.5 w-px bg-(--ui-border-accented)"
                                aria-hidden="true"
                            />
                            <UAvatar :alt="row.user.name" size="sm" class="relative bg-primary/10 text-primary" />
                        </span>
                        <div class="flex min-w-0 flex-1 items-center justify-between gap-3 py-2 pl-3">
                            <div class="min-w-0">
                                <div class="truncate text-sm font-medium text-highlighted">
                                    {{ row.user.name }}
                                    <span v-if="row.user.id === currentUserId" class="font-normal text-muted">
                                        (you)
                                    </span>
                                </div>
                                <div class="truncate text-xs text-muted">
                                    {{ roleLabels[row.user.role] }}
                                    <template v-if="row.user.team">, leads {{ row.user.team }}</template>
                                    <template v-if="row.reports">, {{ plural(row.reports, 'direct report') }}</template>
                                </div>
                            </div>
                            <div class="flex shrink-0 items-center gap-2">
                                <StatusBadge v-if="row.user.status === 'invited'" tone="info">Invited</StatusBadge>
                                <UButton
                                    icon="i-lucide-pencil"
                                    color="neutral"
                                    variant="ghost"
                                    size="xs"
                                    :aria-label="`Edit ${row.user.name}`"
                                    @click="openEdit(row.user)"
                                />
                            </div>
                        </div>
                    </li>
                </ul>
            </SettingsSection>

            <SettingsSection title="Roles" stacked>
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
                <UFormField label="Name" name="name" required :error="invite.errors.name">
                    <UInput v-model="invite.name" class="w-full" autocomplete="off" />
                </UFormField>
                <UFormField label="Email" name="email" required :error="invite.errors.email">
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
                <UFormField label="Manager" name="manager_id" :error="invite.errors.manager_id">
                    <USelectMenu
                        v-model="invite.manager_id"
                        :items="inviteManagers"
                        value-key="id"
                        label-key="name"
                        description-key="description"
                        placeholder="No manager"
                        clear
                        class="w-full"
                    />
                </UFormField>
            </UForm>
        </template>
        <template #footer>
            <UButton label="Cancel" color="neutral" variant="ghost" @click="inviteOpen = false" />
            <UButton type="submit" form="invite-form" label="Send invite" :loading="invite.processing" />
        </template>
    </UModal>

    <UModal
        v-model:open="editOpen"
        :title="editing ? `Edit ${editing.name}` : 'Edit user'"
        :ui="{ footer: 'justify-end' }"
    >
        <template #body>
            <UForm id="edit-form" :state="edit" class="flex flex-col gap-5" @submit="saveEdit">
                <UFormField label="Name" name="name" :error="edit.errors.name" required>
                    <UInput v-model="edit.name" autocomplete="off" class="w-full" />
                </UFormField>
                <UFormField
                    label="Manager"
                    name="manager_id"
                    :error="edit.errors.manager_id"
                    :help="
                        editing && !editManagers.length
                            ? `Everyone else reports to ${editing.name}, so nobody can be their manager.`
                            : undefined
                    "
                >
                    <USelectMenu
                        v-model="edit.manager_id"
                        :items="editManagers"
                        value-key="id"
                        label-key="name"
                        description-key="description"
                        placeholder="No manager"
                        clear
                        :disabled="!editManagers.length"
                        class="w-full"
                    />
                </UFormField>
                <UFormField v-if="editLeadsTeam" label="Team name" name="team" :error="edit.errors.team">
                    <UInput
                        v-model="edit.team"
                        placeholder="For example, Sales EMEA"
                        class="w-full"
                        autocomplete="off"
                    />
                </UFormField>
            </UForm>
        </template>
        <template #footer>
            <UButton label="Cancel" color="neutral" variant="ghost" @click="editOpen = false" />
            <UButton type="submit" form="edit-form" label="Save user" :loading="edit.processing" />
        </template>
    </UModal>
</template>
