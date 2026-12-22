export interface Trigger {
    type: 'broadcast' | 'drip' | 'sequence';
    id: number;
    name: string;
}

const paths = { broadcast: '/broadcasts', drip: '/drip-campaigns', sequence: '/sequences' };
const icons = { broadcast: 'i-lucide-send', drip: 'i-lucide-droplets', sequence: 'i-lucide-route' };

export const triggerHref = (trigger: Trigger) => `${paths[trigger.type]}/${trigger.id}`;
export const triggerIcon = (trigger: Trigger) => icons[trigger.type];
