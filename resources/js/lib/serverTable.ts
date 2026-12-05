import type { FormDataConvertible } from '@inertiajs/core';
import type { RowSelectionState, SortingState } from '@tanstack/vue-table';
import { router } from '@inertiajs/vue3';
import { computed, ref, watch, type Ref } from 'vue';

interface ServerTableOptions {
    url: () => string;
    page: number;
    perPage: number;
    sort: string;
    filters: Record<string, Ref<FormDataConvertible>>;
    search?: Ref<string>;
}

function parseSort(sort: string): SortingState {
    return sort
        .split(',')
        .filter(Boolean)
        .map((column) => (column.startsWith('-') ? { id: column.slice(1), desc: true } : { id: column, desc: false }));
}

// Search, filters, sort, page and selection for a server-paginated table, kept in the URL.
export function useServerTable(options: ServerTableOptions) {
    const page = ref(options.page);
    const perPage = ref(options.perPage);
    const sorting = ref<SortingState>(parseSort(options.sort));
    const rowSelection = ref<RowSelectionState>({});

    const selectedIds = computed(() =>
        Object.entries(rowSelection.value)
            .filter(([, selected]) => selected)
            .map(([id]) => Number(id)),
    );

    function visit() {
        rowSelection.value = {};

        const query: Record<string, FormDataConvertible> = { page: page.value, per_page: perPage.value };
        const sort = sorting.value.map((column) => (column.desc ? `-${column.id}` : column.id)).join(',');
        if (sort) {
            query.sort = sort;
        }
        if (options.search && options.search.value) {
            query.search = options.search.value;
        }
        for (const [key, value] of Object.entries(options.filters)) {
            query[key] = value.value;
        }

        router.get(options.url(), query, { preserveState: true, preserveScroll: true, replace: true });
    }

    function restart() {
        if (page.value === 1) {
            visit();
            return;
        }
        page.value = 1;
    }

    let searchTimer: ReturnType<typeof setTimeout>;
    if (options.search) {
        watch(options.search, () => {
            clearTimeout(searchTimer);
            searchTimer = setTimeout(restart, 300);
        });
    }

    watch([sorting, ...Object.values(options.filters)], restart, { deep: true });
    watch(page, visit);
    watch(perPage, restart);

    return { page, perPage, sorting, rowSelection, selectedIds, getRowId: (row: { id: number }) => String(row.id) };
}
