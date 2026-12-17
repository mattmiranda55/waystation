<script setup lang="ts">
import { onMounted, ref, useTemplateRef } from 'vue';

const props = defineProps<{
    half: number;
    height: number;
    links: string[];
}>();

const viewport = useTemplateRef<HTMLDivElement>('viewport');
const x = ref(0);
const y = ref(24);
const scale = ref(1);
const dragging = ref(false);
let drag = { pointer: 0, x: 0, y: 0 };

function clamp(value: number) {
    return Math.min(1.5, Math.max(0.3, value));
}

function zoomAt(factor: number, pointX: number, pointY: number) {
    const next = clamp(scale.value * factor);
    x.value = pointX - (pointX - x.value) * (next / scale.value);
    y.value = pointY - (pointY - y.value) * (next / scale.value);
    scale.value = next;
}

function zoomBy(factor: number) {
    const el = viewport.value;
    if (el) {
        zoomAt(factor, el.clientWidth / 2, el.clientHeight / 2);
    }
}

function fit() {
    const el = viewport.value;
    if (!el) {
        return;
    }
    const width = props.half * 2 + 96;
    const height = props.height + 96;
    scale.value = clamp(Math.min(1, el.clientWidth / width, el.clientHeight / height));
    x.value = el.clientWidth / 2;
    y.value = Math.max(48 * scale.value, (el.clientHeight - props.height * scale.value) / 2);
}

function wheel(event: WheelEvent) {
    const el = viewport.value;
    if (!el) {
        return;
    }
    if (event.ctrlKey || event.metaKey) {
        const rect = el.getBoundingClientRect();
        zoomAt(Math.exp(-event.deltaY / 300), event.clientX - rect.left, event.clientY - rect.top);
        return;
    }
    x.value -= event.deltaX;
    y.value -= event.deltaY;
}

function pointerDown(event: PointerEvent) {
    if (event.button !== 0 || (event.target as HTMLElement).closest('button, a')) {
        return;
    }
    drag = { pointer: event.pointerId, x: event.clientX - x.value, y: event.clientY - y.value };
    dragging.value = true;
    (event.currentTarget as HTMLElement).setPointerCapture(event.pointerId);
}

function pointerMove(event: PointerEvent) {
    if (dragging.value && drag.pointer === event.pointerId) {
        x.value = event.clientX - drag.x;
        y.value = event.clientY - drag.y;
    }
}

function pointerUp(event: PointerEvent) {
    if (drag.pointer === event.pointerId) {
        dragging.value = false;
    }
}

onMounted(fit);

defineExpose({ fit });
</script>

<template>
    <div
        ref="viewport"
        class="relative size-full touch-none overflow-hidden bg-default select-none"
        :class="dragging ? 'cursor-grabbing' : 'cursor-grab'"
        :style="{
            backgroundImage: 'radial-gradient(var(--ui-border-accented) 1px, transparent 1px)',
            backgroundSize: `${20 * scale}px ${20 * scale}px`,
            backgroundPosition: `${x}px ${y}px`,
        }"
        @wheel.prevent="wheel"
        @pointerdown="pointerDown"
        @pointermove="pointerMove"
        @pointerup="pointerUp"
        @pointercancel="pointerUp"
    >
        <div
            class="absolute top-0 left-0 origin-top-left"
            :style="{ transform: `translate(${x}px, ${y}px) scale(${scale})` }"
        >
            <svg
                class="absolute overflow-visible text-(--ui-border-accented)"
                :style="{ left: `${-half}px`, top: '0px' }"
                :width="half * 2"
                :height="height"
                aria-hidden="true"
            >
                <g :transform="`translate(${half} 0)`" fill="none" stroke="currentColor" stroke-width="1.5">
                    <path v-for="(d, index) in links" :key="index" :d="d" />
                </g>
            </svg>

            <slot />
        </div>

        <div
            class="absolute bottom-3 left-3 flex items-center gap-1 rounded-md border border-default bg-default p-1 shadow-sm"
        >
            <UButton
                icon="i-lucide-minus"
                size="xs"
                color="neutral"
                variant="ghost"
                aria-label="Zoom out"
                @click="zoomBy(1 / 1.2)"
            />
            <span class="w-10 text-center text-xs text-muted tabular-nums">{{ Math.round(scale * 100) }}%</span>
            <UButton
                icon="i-lucide-plus"
                size="xs"
                color="neutral"
                variant="ghost"
                aria-label="Zoom in"
                @click="zoomBy(1.2)"
            />
            <UButton
                icon="i-lucide-scan"
                size="xs"
                color="neutral"
                variant="ghost"
                aria-label="Fit to view"
                @click="fit"
            />
        </div>
    </div>
</template>
