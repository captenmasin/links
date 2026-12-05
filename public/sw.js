import { shareStore } from './assets/share-store.js';

const CACHE = 'stash-shell-v16';
const SHELL = ['/offline.html', '/assets/device-store.js?v=16', '/assets/app.css?v=29', '/assets/share-store.js', '/icon.svg?v=21', '/logo.svg?v=20', '/fonts/DMSans-Variable.ttf', '/fonts/SpaceGrotesk-Variable.ttf'];
self.addEventListener('install', (event) => {
    event.waitUntil((async () => {
        const manifest = await (await fetch('/build/manifest.json', { cache: 'no-store' })).json();
        const assets = Object.values(manifest).map((asset) => '/build/' + asset.file).filter((path) => /\.(js|css)$/.test(path));
        await (await caches.open(CACHE)).addAll([...SHELL, ...assets]);
        await self.skipWaiting();
    })());
});
self.addEventListener('activate', (event) => {
    event.waitUntil(caches.keys().then((keys) => Promise.all(keys.filter((key) => (key.startsWith('stash-shell-') || key.startsWith('later-shell-')) && key !== CACHE).map((key) => caches.delete(key)))).then(() => self.clients.claim()));
});

async function receiveShare(request) {
    try {
        const data = await request.formData();
        const files = data.getAll('files').filter((file) => file instanceof File && file.size > 0);
        if (files.length > 10 || files.some((file) => file.size > 150 * 1048576) || files.reduce((size, file) => size + file.size, 0) > 300 * 1048576) {
            return Response.redirect(new URL('/?share-error=too-large', self.location.origin), 303);
        }
        const id = crypto.randomUUID();
        await shareStore('put', { id, title: String(data.get('title') || '').slice(0, 255), text: String(data.get('text') || '').slice(0, 10000), url: String(data.get('url') || '').slice(0, 8192), files });
        return Response.redirect(new URL('/?share=' + id, self.location.origin), 303);
    } catch {
        return Response.redirect(new URL('/?share-error=storage', self.location.origin), 303);
    }
}

self.addEventListener('fetch', (event) => {
    const url = new URL(event.request.url);
    if (url.origin !== self.location.origin) return;
    if (url.pathname === '/share' && event.request.method === 'POST') {
        event.respondWith(receiveShare(event.request));
        return;
    }
    if (event.request.method !== 'GET') return;
    if (event.request.mode === 'navigate') {
        // Private library pages and uploads are never cached on shared devices.
        event.respondWith(fetch(event.request).catch(() => caches.match('/offline.html')));
        return;
    }
    if (url.pathname.startsWith('/build/') || SHELL.includes(url.pathname + url.search) || SHELL.includes(url.pathname)) {
        event.respondWith(caches.match(event.request).then((cached) => cached || fetch(event.request)));
    }
});
