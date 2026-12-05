<script setup lang="ts">
import { computed, watch } from 'vue';

import { formatNumber } from '@/lib/format';

const props = defineProps<{ total: number }>();
const page = defineModel<number>('page', { required: true });
const perPage = defineModel<number>('perPage', { required: true });

const sizes = [25, 50, 100, 250];

const first = computed(() => (props.total === 0 ? 0 : (page.value - 1) * perPage.value + 1));
const last = computed(() => Math.min(page.value * perPage.value, props.total));

watch(perPage, () => {
    page.value = 1;
});
</script>

<template>
    <div
        class="flex flex-wrap items-center justify-between gap-3 border-t border-default px-4 py-2.5 text-sm text-muted"
    >
        <span class="tabular-nums">
            {{ formatNumber(first) }} to {{ formatNumber(last) }} of {{ formatNumber(total) }}
        </span>
        <div class="flex flex-wrap items-center gap-4">
            <label class="flex items-center gap-2">
                <span>Rows per page</span>
                <USelect v-model="perPage" :items="sizes" size="sm" class="w-20" />
            </label>
            <UPagination v-model:page="page" :total="total" :items-per-page="perPage" size="sm" />
        </div>
    </div>
</template>
