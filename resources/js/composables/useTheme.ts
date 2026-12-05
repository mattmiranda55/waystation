import { ref } from 'vue';

export type ThemeMode = 'light' | 'dark' | 'system';

const storageKey = 'theme';
const media = window.matchMedia('(prefers-color-scheme: dark)');
const mode = ref<ThemeMode>(storedMode());

function storedMode(): ThemeMode {
    const stored = localStorage.getItem(storageKey);
    if (stored === 'light' || stored === 'dark') {
        return stored;
    }

    return 'system';
}

function apply() {
    const dark = mode.value === 'dark' || (mode.value === 'system' && media.matches);
    document.documentElement.classList.toggle('dark', dark);
}

media.addEventListener('change', apply);

export function useTheme() {
    function setMode(next: ThemeMode) {
        mode.value = next;
        if (next === 'system') {
            localStorage.removeItem(storageKey);
        } else {
            localStorage.setItem(storageKey, next);
        }
        apply();
    }

    return { mode, setMode };
}
