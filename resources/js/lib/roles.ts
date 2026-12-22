import { usePage } from '@inertiajs/vue3';
import { computed } from 'vue';

// Admins, managers and marketing manage lists, segments, broadcasts, templates and suppressions.
export function useCanManageMarketing() {
    const page = usePage();

    return computed(() => {
        const user = page.props.auth.user;
        return user !== null && ['admin', 'manager', 'marketing'].includes(user.role);
    });
}

// Admins are the only people who can open Settings.
export function useIsAdmin() {
    const page = usePage();

    return computed(() => page.props.auth.user?.role === 'admin');
}
