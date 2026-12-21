import { http } from '@inertiajs/vue3';

// Browsers block cookies in iframes from other sites, so an embedded view sends its session in a header.
let session = '';

http.onRequest((config) =>
    session ? { ...config, headers: { ...config.headers, 'X-Embed-Session': session } } : config,
);

export function setEmbedSession(id: string) {
    session = id;
}
