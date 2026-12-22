<script setup lang="ts">
import type { CommandPaletteItem } from '@nuxt/ui';
import { router, useHttp } from '@inertiajs/vue3';
import { useDebounceFn } from '@vueuse/core';
import { computed, ref, watch } from 'vue';

interface Match {
    id: number;
    name: string;
    detail: string;
}

interface Results {
    contacts: Match[];
    companies: Match[];
}

const props = defineProps<{ collapsed: boolean; pages: CommandPaletteItem[] }>();

const open = ref(false);
const term = ref('');
const results = ref<Results>({ contacts: [], companies: [] });
const failed = ref(false);
const lookup = useHttp<{ q: string }, Results>('get', '/search', { q: '' });

defineShortcuts({ meta_k: () => (open.value = !open.value) });

const search = useDebounceFn(() => {
    lookup.q = term.value.trim();
    if (!lookup.q) {
        return;
    }
    const asked = lookup.q;
    const fail = () => (failed.value = true);
    lookup.submit({
        onSuccess: (found) => {
            if (asked === term.value.trim()) {
                results.value = found;
            }
        },
        onError: fail,
        onHttpException: fail,
        onNetworkError: fail,
    });
}, 200);

watch(term, (value) => {
    failed.value = false;
    if (!value.trim()) {
        results.value = { contacts: [], companies: [] };
        return;
    }
    search();
});

watch(open, (isOpen) => {
    if (!isOpen) {
        term.value = '';
    }
});

function go(url: string) {
    open.value = false;
    router.visit(url);
}

function toItems(matches: Match[], path: string, icon: string): CommandPaletteItem[] {
    return matches.map((match) => ({
        id: `${path}-${match.id}`,
        label: match.name,
        suffix: match.detail === match.name ? undefined : match.detail,
        icon,
        onSelect: () => go(`/${path}/${match.id}`),
    }));
}

const groups = computed(() => [
    {
        id: 'contacts',
        label: 'Contacts',
        ignoreFilter: true,
        items: toItems(results.value.contacts, 'contacts', 'i-lucide-user'),
    },
    {
        id: 'companies',
        label: 'Companies',
        ignoreFilter: true,
        items: toItems(results.value.companies, 'companies', 'i-lucide-building-2'),
    },
    {
        id: 'pages',
        label: 'Pages',
        items: props.pages.map((item) => ({
            label: item.label,
            icon: item.icon,
            onSelect: () => go(String(item.to)),
        })),
    },
]);

const emptyMessage = computed(() => {
    if (failed.value) {
        return "The search didn't load. Check your connection and type again.";
    }

    return lookup.processing ? 'Searching…' : `Nothing matches "${term.value}". Try a name, email or domain.`;
});
</script>

<template>
    <UModal v-model:open="open" title="Search" description="Find a contact, company or page.">
        <UButton
            v-if="collapsed"
            icon="i-lucide-search"
            color="neutral"
            variant="ghost"
            aria-label="Search"
            class="justify-center"
        />
        <UButton
            v-else
            label="Search"
            icon="i-lucide-search"
            color="neutral"
            variant="outline"
            class="w-full text-muted"
        >
            <template #trailing>
                <span class="ms-auto flex items-center gap-0.5" aria-hidden="true">
                    <UKbd value="meta" size="sm" />
                    <UKbd value="K" size="sm" />
                </span>
            </template>
        </UButton>
        <template #content>
            <UCommandPalette
                v-model:search-term="term"
                :groups="groups"
                :loading="lookup.processing"
                placeholder="Search contacts, companies and pages…"
                class="h-96"
                close
                @update:open="open = $event"
            >
                <template #empty>{{ emptyMessage }}</template>
            </UCommandPalette>
        </template>
    </UModal>
</template>
