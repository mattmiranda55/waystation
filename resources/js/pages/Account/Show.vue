<script setup lang="ts">
import { Head } from '@inertiajs/vue3';
import { ref } from 'vue';

import PageHeader from '@/components/PageHeader.vue';
import StatusBadge from '@/components/StatusBadge.vue';
import { formatDate, formatNumber } from '@/lib/format';

const props = defineProps<{
    account: { name: string; email: string; timezone: string };
    timezones: string[];
    mailbox: { address: string; status: 'connected' | 'disconnected'; connected_at: string } | null;
    sending: {
        daily_limit: number;
        sent_today: number;
        business_days: string[];
        business_start: string;
        business_end: string;
    };
}>();

const profile = ref({ ...props.account });
const hours = ref({ start: props.sending.business_start, end: props.sending.business_end });
const password = ref({ current: '', next: '', confirm: '' });
</script>

<template>
    <Head title="Your account" />

    <PageHeader title="Your account" />

    <div class="divide-y divide-default rounded-md border border-default bg-default">
        <section class="grid gap-4 p-6 lg:grid-cols-[16rem_minmax(0,1fr)] lg:gap-10">
            <div>
                <h2 class="text-sm font-semibold text-highlighted">Profile</h2>
            </div>
            <div class="grid gap-5 md:grid-cols-2 xl:grid-cols-3">
                <UFormField label="Name">
                    <UInput v-model="profile.name" class="w-full" />
                </UFormField>
                <UFormField label="Email" help="Used to sign in and for password resets.">
                    <UInput v-model="profile.email" type="email" class="w-full" />
                </UFormField>
                <UFormField label="Timezone" help="Times in Waystation show in this timezone.">
                    <USelectMenu v-model="profile.timezone" :items="timezones" class="w-full" />
                </UFormField>
                <div class="md:col-span-2 xl:col-span-3">
                    <UButton label="Save profile" />
                </div>
            </div>
        </section>

        <section class="grid gap-4 p-6 lg:grid-cols-[16rem_minmax(0,1fr)] lg:gap-10">
            <div>
                <h2 class="text-sm font-semibold text-highlighted">Mailbox</h2>
                <p class="mt-1 text-sm text-muted">
                    Sequence emails send from this mailbox and replies are read from it.
                </p>
            </div>
            <div
                v-if="mailbox"
                class="flex flex-wrap items-center justify-between gap-4 rounded-md border border-default p-4"
            >
                <div class="flex items-center gap-3">
                    <span class="flex size-10 items-center justify-center rounded-md bg-elevated">
                        <UIcon name="i-lucide-mail" class="size-5 text-muted" />
                    </span>
                    <div>
                        <div class="flex flex-wrap items-center gap-2">
                            <span class="font-mono text-sm text-highlighted">{{ mailbox.address }}</span>
                            <StatusBadge :tone="mailbox.status === 'connected' ? 'ok' : 'danger'">
                                {{ mailbox.status === 'connected' ? 'Connected' : 'Disconnected' }}
                            </StatusBadge>
                        </div>
                        <div class="mt-0.5 text-xs text-muted">
                            Microsoft 365, connected {{ formatDate(mailbox.connected_at) }}
                        </div>
                    </div>
                </div>
                <div class="flex gap-2">
                    <UButton label="Reconnect" icon="i-lucide-refresh-cw" color="neutral" variant="outline" />
                    <UButton label="Disconnect" color="error" variant="ghost" />
                </div>
            </div>
            <div
                v-else
                class="flex flex-wrap items-center justify-between gap-4 rounded-md border border-dashed border-default p-4"
            >
                <p class="text-sm text-muted">No mailbox connected. Connect one to enroll contacts in sequences.</p>
                <UButton label="Connect Microsoft 365" icon="i-lucide-plug" />
            </div>
        </section>

        <section class="grid gap-4 p-6 lg:grid-cols-[16rem_minmax(0,1fr)] lg:gap-10">
            <div>
                <h2 class="text-sm font-semibold text-highlighted">Sending</h2>
                <p class="mt-1 text-sm text-muted">Sequence steps only send inside your business hours.</p>
            </div>
            <div class="grid gap-5 md:grid-cols-2 xl:grid-cols-3">
                <div>
                    <div class="text-sm font-medium text-default">Daily send limit</div>
                    <div class="mt-1 text-lg font-semibold text-highlighted tabular-nums">
                        {{ formatNumber(sending.daily_limit) }}
                    </div>
                    <div class="text-xs text-muted">
                        {{ formatNumber(sending.sent_today) }} sent today. An admin sets this limit.
                    </div>
                </div>
                <UFormField label="Business hours" :help="`${sending.business_days.join(', ')} in ${profile.timezone}`">
                    <div class="flex items-center gap-2">
                        <UInput v-model="hours.start" type="time" />
                        <span class="text-sm text-muted">to</span>
                        <UInput v-model="hours.end" type="time" />
                    </div>
                </UFormField>
                <div class="md:col-span-2 xl:col-span-3">
                    <UButton label="Save hours" color="neutral" variant="outline" />
                </div>
            </div>
        </section>

        <section class="grid gap-4 p-6 lg:grid-cols-[16rem_minmax(0,1fr)] lg:gap-10">
            <div>
                <h2 class="text-sm font-semibold text-highlighted">Password</h2>
            </div>
            <div class="grid gap-5 md:grid-cols-2 xl:grid-cols-3">
                <UFormField label="Current password">
                    <UInput v-model="password.current" type="password" class="w-full" />
                </UFormField>
                <UFormField label="New password">
                    <UInput v-model="password.next" type="password" class="w-full" />
                </UFormField>
                <UFormField label="Confirm new password">
                    <UInput v-model="password.confirm" type="password" class="w-full" />
                </UFormField>
                <div class="md:col-span-2 xl:col-span-3">
                    <UButton label="Change password" color="neutral" variant="outline" />
                </div>
            </div>
        </section>

        <section class="grid gap-4 p-6 lg:grid-cols-[16rem_minmax(0,1fr)] lg:gap-10">
            <div>
                <h2 class="text-sm font-semibold text-highlighted">Sign out</h2>
            </div>
            <div class="flex flex-wrap items-center gap-3">
                <UButton label="Sign out" icon="i-lucide-log-out" color="neutral" variant="outline" to="/login" />
                <UButton label="Sign out on all devices" color="neutral" variant="ghost" />
            </div>
        </section>
    </div>
</template>
