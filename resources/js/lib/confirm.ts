import ConfirmDialog from '@/components/ConfirmDialog.vue';

interface ConfirmOptions {
    title: string;
    description?: string;
    confirmLabel: string;
    color?: 'error' | 'primary' | 'warning';
}

export function useConfirm() {
    const dialog = useOverlay().create(ConfirmDialog);

    return async (options: ConfirmOptions) => (await dialog.open(options).result) === true;
}
