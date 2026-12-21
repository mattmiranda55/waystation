<script setup lang="ts">
import type { FormError } from '@nuxt/ui';
import { Head, router, usePage } from '@inertiajs/vue3';
import { computed, ref, useTemplateRef } from 'vue';

import CopyTextButton from '@/components/CopyTextButton.vue';
import SecretField from '@/components/SecretField.vue';
import SettingsLayout from '@/components/SettingsLayout.vue';
import SettingsSection from '@/components/SettingsSection.vue';
import StatusBadge from '@/components/StatusBadge.vue';
import { useConfirm } from '@/lib/confirm';
import { formatDate, formatDateTime } from '@/lib/format';

type Access = 'user' | 'read_only';

interface HostApp {
    id: number;
    name: string;
    app_id: string;
    secret_hint: string;
    origins: string[];
    access: Access;
    created_at: string;
    created_by: string | null;
    secret_rotated_at: string | null;
    last_used_at: string | null;
}

interface EmbedView {
    key: string;
    label: string;
    name: string;
    icon: string;
    patterns: string[];
    example: string;
    height: number;
}

const props = defineProps<{
    baseUrl: string;
    apps: HostApp[];
    views: EmbedView[];
}>();

const page = usePage();
const confirm = useConfirm();

const accessLabels: Record<Access, string> = {
    user: 'User and read-only tokens',
    read_only: 'Read-only tokens only',
};
const accessItems = Object.entries(accessLabels).map(([value, label]) => ({ value, label }));

const formOpen = ref(false);
const saving = ref(false);
const editingId = ref<number | null>(null);
const form = ref<{ name: string; origins: string[]; access: Access }>({ name: '', origins: [], access: 'user' });

function openForm(app?: HostApp) {
    editingId.value = app ? app.id : null;
    form.value = app
        ? { name: app.name, origins: [...app.origins], access: app.access }
        : { name: '', origins: [], access: 'user' };
    formOpen.value = true;
}

// Local http origins let a host app's developers try embedding before they deploy.
const originPattern = /^(https:\/\/[a-z0-9.-]+(:\d+)?|http:\/\/(localhost|127\.0\.0\.1)(:\d+)?)$/i;

function validateForm(state: typeof form.value): FormError[] {
    const errors: FormError[] = [];
    if (!state.name.trim()) {
        errors.push({ name: 'name', message: 'Name the app that embeds Waystation.' });
    }
    if (!state.origins.length) {
        errors.push({ name: 'origins', message: 'Add at least one origin.' });
    } else if (state.origins.some((origin) => !originPattern.test(origin))) {
        errors.push({
            name: 'origins',
            message: 'Use https:// origins with no path, such as https://app.example.com.',
        });
    }

    return errors;
}

const formRef = useTemplateRef('formRef');
const secretOpen = ref(false);
const secretView = ref({ title: '', app_id: '', secret: '' });

function showSecret() {
    const flashed = page.flash.embedSecret;
    if (!flashed) {
        throw new Error('The signing secret was not flashed');
    }
    secretView.value = flashed;
    secretOpen.value = true;
}

function saveForm() {
    const editing = editingId.value;
    const options = {
        preserveScroll: true,
        onStart: () => (saving.value = true),
        onFinish: () => (saving.value = false),
        onSuccess: () => {
            formOpen.value = false;
            if (editing === null) {
                showSecret();
            }
        },
        onError: (errors: Record<string, string>) =>
            formRef.value?.setErrors(
                Object.entries(errors).map(([name, message]) => ({ name: name.split('.')[0], message })),
            ),
    };
    if (editing === null) {
        router.post('/settings/embedding/apps', form.value, options);
    } else {
        router.put(`/settings/embedding/apps/${editing}`, form.value, options);
    }
}

async function rotate(app: HostApp) {
    const approved = await confirm({
        title: `Rotate the secret for ${app.name}?`,
        description: `The current secret stops working right away. Views embedded in ${app.name} fail to load until its server signs tokens with the new secret.`,
        confirmLabel: 'Rotate secret',
        color: 'warning',
    });
    if (approved) {
        router.put(`/settings/embedding/apps/${app.id}/secret`, {}, { preserveScroll: true, onSuccess: showSecret });
    }
}

async function remove(app: HostApp) {
    const approved = await confirm({
        title: `Remove ${app.name}?`,
        description: `Views embedded in ${app.name} stop loading right away.`,
        confirmLabel: 'Remove host app',
    });
    if (approved) {
        router.delete(`/settings/embedding/apps/${app.id}`, { preserveScroll: true });
    }
}

const selectedKey = ref(props.views[0].key);
const viewTabs = props.views.map((view) => ({ label: view.label, value: view.key }));
const selectedView = computed(() => props.views.find((view) => view.key === selectedKey.value) as EmbedView);

const iframeSnippet = computed(() => {
    const view = selectedView.value;
    const separator = view.example.includes('?') ? '&' : '?';

    return `<iframe
    src="${props.baseUrl}${view.example}${separator}token=EMBED_TOKEN"
    title="${view.name}"
    width="100%"
    height="${view.height}"
    style="border: 0"
    loading="lazy"
></iframe>`;
});

const signingSnippet = `import { createHmac } from 'node:crypto';

const encode = (value) => Buffer.from(JSON.stringify(value)).toString('base64url');

// email is the Waystation user to act as, or null for a read-only token.
export function embedToken(email) {
    const now = Math.floor(Date.now() / 1000);
    const header = encode({ alg: 'HS256', typ: 'JWT' });
    const payload = encode({
        iss: process.env.WAYSTATION_EMBED_APP_ID,
        sub: email,
        iat: now,
        exp: now + 600, // 10 minutes at most
    });
    const signature = createHmac('sha256', process.env.WAYSTATION_EMBED_SECRET)
        .update(\`\${header}.\${payload}\`)
        .digest('base64url');

    return \`\${header}.\${payload}.\${signature}\`;
}`;
</script>

<template>
    <Head title="Embedding" />

    <SettingsLayout>
        <div>
            <SettingsSection title="Host apps" stacked>
                <template #actions>
                    <UButton label="Add host app" icon="i-lucide-plus" @click="openForm()" />
                </template>

                <div
                    v-if="!apps.length"
                    class="flex flex-col items-center gap-3 rounded-md border border-dashed border-default px-6 py-12 text-center"
                >
                    <UIcon name="i-lucide-app-window" class="size-6 text-muted" />
                    <p class="text-sm text-muted">
                        No host apps yet. Add the app that should show Waystation views to get its signing secret.
                    </p>
                    <UButton label="Add host app" icon="i-lucide-plus" @click="openForm()" />
                </div>

                <div v-else class="grid grid-cols-1 gap-4 xl:grid-cols-2">
                    <article
                        v-for="app in apps"
                        :key="app.id"
                        class="flex flex-col gap-4 rounded-md border border-default bg-default p-4"
                    >
                        <div class="flex items-start justify-between gap-3">
                            <div class="flex min-w-0 items-center gap-3">
                                <span
                                    class="grid size-9 shrink-0 place-items-center rounded-md bg-primary/10 text-primary"
                                >
                                    <UIcon name="i-lucide-app-window" class="size-5" />
                                </span>
                                <h3 class="truncate text-sm font-semibold text-highlighted">{{ app.name }}</h3>
                            </div>
                            <StatusBadge :tone="app.access === 'read_only' ? 'neutral' : 'info'" :dot="false">
                                <UIcon
                                    :name="app.access === 'read_only' ? 'i-lucide-lock' : 'i-lucide-user'"
                                    class="size-3"
                                />
                                {{ accessLabels[app.access] }}
                            </StatusBadge>
                        </div>

                        <dl class="flex flex-col gap-3 text-sm">
                            <div>
                                <dt class="text-xs text-muted">App ID</dt>
                                <dd class="mt-1 flex items-center gap-1 rounded-md bg-elevated/60 px-2.5 py-1.5">
                                    <code class="min-w-0 flex-1 truncate font-mono text-xs" translate="no">
                                        {{ app.app_id }}
                                    </code>
                                    <CopyTextButton :value="app.app_id" label="Copy app ID" />
                                </dd>
                            </div>
                            <div>
                                <dt class="text-xs text-muted">Signing secret</dt>
                                <dd class="mt-1 flex flex-wrap items-center gap-x-3 gap-y-1">
                                    <code class="font-mono text-xs" translate="no">
                                        ••••••••{{ app.secret_hint }}
                                    </code>
                                    <span class="text-xs text-muted">
                                        {{
                                            app.secret_rotated_at
                                                ? `Rotated ${formatDate(app.secret_rotated_at)}`
                                                : `Created ${formatDate(app.created_at)}`
                                        }}
                                    </span>
                                </dd>
                            </div>
                            <div>
                                <dt class="text-xs text-muted">Allowed origins</dt>
                                <dd class="mt-1 flex flex-wrap gap-1.5">
                                    <UBadge
                                        v-for="origin in app.origins"
                                        :key="origin"
                                        color="neutral"
                                        variant="outline"
                                        class="font-mono font-normal break-all"
                                        translate="no"
                                    >
                                        {{ origin }}
                                    </UBadge>
                                </dd>
                            </div>
                        </dl>

                        <dl class="grid grid-cols-1 gap-3 border-t border-default pt-4 text-sm sm:grid-cols-2">
                            <div>
                                <dt class="text-xs text-muted">Created</dt>
                                <dd class="mt-0.5">
                                    {{ formatDate(app.created_at) }}
                                    <template v-if="app.created_by">by {{ app.created_by }}</template>
                                </dd>
                            </div>
                            <div>
                                <dt class="text-xs text-muted">Last used</dt>
                                <dd class="mt-0.5 tabular-nums">
                                    {{ app.last_used_at ? formatDateTime(app.last_used_at) : 'Never' }}
                                </dd>
                            </div>
                        </dl>

                        <div class="-mx-1 flex flex-wrap items-center gap-1 border-t border-default pt-3">
                            <UButton
                                label="Edit"
                                icon="i-lucide-pencil"
                                color="neutral"
                                variant="ghost"
                                size="sm"
                                @click="openForm(app)"
                            />
                            <UButton
                                label="Rotate secret"
                                icon="i-lucide-rotate-ccw-key"
                                color="neutral"
                                variant="ghost"
                                size="sm"
                                @click="rotate(app)"
                            />
                            <UButton
                                label="Remove"
                                icon="i-lucide-trash-2"
                                color="error"
                                variant="ghost"
                                size="sm"
                                class="ms-auto"
                                @click="remove(app)"
                            />
                        </div>
                    </article>
                </div>
            </SettingsSection>

            <SettingsSection title="Embeddable views" stacked>
                <div class="flex flex-col gap-6">
                    <ul class="grid grid-cols-1 gap-3 md:grid-cols-2">
                        <li
                            v-for="view in views"
                            :key="view.key"
                            class="flex min-w-0 flex-col gap-3 rounded-md border border-default bg-default p-4"
                        >
                            <div class="flex items-center gap-2">
                                <UIcon :name="view.icon" class="size-4 shrink-0 text-muted" />
                                <h3 class="text-sm font-medium text-highlighted">{{ view.name }}</h3>
                            </div>
                            <ul class="flex flex-col gap-1.5">
                                <li
                                    v-for="pattern in view.patterns"
                                    :key="pattern"
                                    class="flex items-center gap-1 rounded-md bg-elevated/60 px-2.5 py-1"
                                >
                                    <code class="min-w-0 flex-1 truncate font-mono text-xs" translate="no">
                                        {{ pattern }}
                                    </code>
                                    <CopyTextButton :value="`${baseUrl}${pattern}`" label="Copy URL" />
                                </li>
                            </ul>
                        </li>
                    </ul>

                    <div class="grid grid-cols-1 gap-4 xl:grid-cols-2">
                        <div class="min-w-0 overflow-hidden rounded-md border border-default bg-default">
                            <div
                                class="flex flex-wrap items-center justify-between gap-2 border-b border-default px-4 py-2"
                            >
                                <h3 class="text-sm font-medium text-highlighted">Iframe</h3>
                                <div class="flex items-center gap-2">
                                    <UTabs
                                        v-model="selectedKey"
                                        :items="viewTabs"
                                        :content="false"
                                        size="xs"
                                        variant="pill"
                                    />
                                    <CopyTextButton :value="iframeSnippet" label="Copy snippet" />
                                </div>
                            </div>
                            <pre class="overflow-x-auto p-4 font-mono text-xs leading-relaxed" translate="no">{{
                                iframeSnippet
                            }}</pre>
                        </div>

                        <div class="min-w-0 overflow-hidden rounded-md border border-default bg-default">
                            <div class="flex items-center justify-between gap-2 border-b border-default px-4 py-2">
                                <h3 class="text-sm font-medium text-highlighted">Sign a token in Node.js</h3>
                                <CopyTextButton :value="signingSnippet" label="Copy code" />
                            </div>
                            <pre class="overflow-x-auto p-4 font-mono text-xs leading-relaxed" translate="no">{{
                                signingSnippet
                            }}</pre>
                        </div>
                    </div>
                </div>
            </SettingsSection>
        </div>
    </SettingsLayout>

    <UModal
        v-model:open="formOpen"
        :title="editingId === null ? 'Add host app' : 'Edit host app'"
        :ui="{ footer: 'justify-end' }"
    >
        <template #body>
            <UForm
                id="app-form"
                ref="formRef"
                :state="form"
                :validate="validateForm"
                class="flex flex-col gap-5"
                @submit="saveForm"
            >
                <UFormField label="Name" name="name" required>
                    <UInput
                        v-model="form.name"
                        placeholder="For example, Support desk"
                        class="w-full"
                        autocomplete="off"
                    />
                </UFormField>
                <UFormField label="Allowed origins" name="origins" required>
                    <UInputTags
                        v-model="form.origins"
                        placeholder="https://app.example.com"
                        class="w-full"
                        :ui="{ item: 'font-mono', input: 'font-mono' }"
                    />
                </UFormField>
                <UFormField label="Tokens" name="access">
                    <URadioGroup v-model="form.access" :items="accessItems" />
                </UFormField>
            </UForm>
        </template>
        <template #footer>
            <UButton label="Cancel" color="neutral" variant="ghost" @click="formOpen = false" />
            <UButton
                type="submit"
                form="app-form"
                :label="editingId === null ? 'Add host app' : 'Save changes'"
                :loading="saving"
            />
        </template>
    </UModal>

    <UModal v-model:open="secretOpen" :title="secretView.title" :dismissible="false" :ui="{ footer: 'justify-end' }">
        <template #body>
            <div class="flex flex-col gap-4 text-sm">
                <UAlert
                    color="warning"
                    variant="subtle"
                    icon="i-lucide-triangle-alert"
                    title="Copy the secret now. It won't be shown again."
                />
                <div>
                    <div class="text-xs text-muted">App ID</div>
                    <div class="mt-1 flex items-center gap-1 rounded-md bg-elevated/60 px-2.5 py-1.5">
                        <code class="min-w-0 flex-1 truncate font-mono text-xs" translate="no">{{
                            secretView.app_id
                        }}</code>
                        <CopyTextButton :value="secretView.app_id" label="Copy app ID" />
                    </div>
                </div>
                <div>
                    <div class="text-xs text-muted">Signing secret</div>
                    <SecretField :value="secretView.secret" label="Signing secret" class="mt-1" />
                </div>
            </div>
        </template>
        <template #footer>
            <UButton label="Done" @click="secretOpen = false" />
        </template>
    </UModal>
</template>
