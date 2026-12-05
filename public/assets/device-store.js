// Keep legacy device identifiers so the Stash rename preserves existing downloads and reading state.
const channel = 'BroadcastChannel' in self ? new BroadcastChannel('later-device') : null;
const stores = ['meta', 'items', 'positions', 'uploads', 'media'];
const database = () => new Promise((resolve, reject) => {
    const request = indexedDB.open('later-device', 2);
    request.onupgradeneeded = () => { for (const store of stores) if (!request.result.objectStoreNames.contains(store)) request.result.createObjectStore(store, { keyPath: 'id' }); };
    request.onsuccess = () => resolve(request.result);
    request.onerror = () => reject(request.error);
});

export async function deviceStore(name, action, value) {
    const db = await database();
    try {
        return await new Promise((resolve, reject) => {
            const transaction = db.transaction(name, ['get', 'getAll', 'getAllKeys', 'count'].includes(action) ? 'readonly' : 'readwrite');
            const request = transaction.objectStore(name)[action](value);
            let result;
            request.onsuccess = () => { result = request.result; };
            transaction.oncomplete = () => resolve(result);
            transaction.onerror = (event) => reject(transaction.error || event.target?.error || new Error('Device storage is unavailable.'));
            transaction.onabort = () => reject(transaction.error || new Error('Device storage is unavailable.'));
        });
    } finally { db.close(); }
}

export async function clearDevice() {
    const previous = await deviceStore('meta', 'get', 'owner');
    const db = await database();
    try {
        await new Promise((resolve, reject) => {
            const transaction = db.transaction(stores, 'readwrite');
            for (const store of stores) transaction.objectStore(store).clear();
            transaction.oncomplete = resolve;
            transaction.onerror = (event) => reject(transaction.error || event.target?.error || new Error('Device storage is unavailable.'));
            transaction.onabort = () => reject(transaction.error || new Error('Device storage is unavailable.'));
        });
    } finally { db.close(); }
    for (const name of await caches.keys()) if (name.startsWith('later-offline-')) await caches.delete(name);
    if (previous) channel?.postMessage('clear');
}

export async function useOwner(id) {
    const owner = await deviceStore('meta', 'get', 'owner');
    if (!owner || String(owner.value) !== String(id)) await clearDevice();
    await deviceStore('meta', 'put', { id: 'owner', value: String(id) });
}

export function paragraphs(text) { return String(text || '').split(/\n\s*\n/).map((part) => part.replace(/\s+/g, ' ').trim()).filter(Boolean); }

export async function rememberReading(reader, id) {
    const saved = await deviceStore('positions', 'get', String(id));
    const position = () => {
        const top = reader.getBoundingClientRect().top + scrollY;
        return Math.max(0, Math.min(1, (scrollY - top) / Math.max(1, reader.offsetHeight - innerHeight)));
    };
    if (saved?.position > 0) {
        if (document.fonts?.ready) await document.fonts.ready;
        requestAnimationFrame(() => {
            const top = reader.getBoundingClientRect().top + scrollY;
            scrollTo({ top: Math.max(0, top + saved.position * Math.max(1, reader.offsetHeight - innerHeight)), behavior: 'instant' });
        });
    }
    if (!reader.isConnected) return () => {};
    let timer;
    let lastPosition = position();
    const save = () => deviceStore('positions', 'put', { id: String(id), position: lastPosition }).catch(() => {});
    const scroll = () => { lastPosition = position(); clearTimeout(timer); timer = setTimeout(save, 250); };
    const visibility = () => { if (document.hidden) save(); };
    addEventListener('scroll', scroll, { passive: true });
    addEventListener('pagehide', save);
    document.addEventListener('visibilitychange', visibility);
    return () => { clearTimeout(timer); save(); removeEventListener('scroll', scroll); removeEventListener('pagehide', save); document.removeEventListener('visibilitychange', visibility); };
}

export function onDeviceClear(callback) { channel?.addEventListener('message', callback); }

export async function mediaCache(owner) { return caches.open('later-offline-' + String(owner)); }
export function mediaKey(id, kind) { return '/__later_offline/' + String(id) + '/' + kind; }
export async function removeDownload(id) {
    await deviceStore('items', 'delete', String(id));
    for (const key of await deviceStore('media', 'getAllKeys')) if (String(key).startsWith(String(id) + ':')) await deviceStore('media', 'delete', key);
    for (const name of await caches.keys()) {
        if (!name.startsWith('later-offline-')) continue;
        const cache = await caches.open(name);
        await cache.delete(mediaKey(id, 'preview'));
        await cache.delete(mediaKey(id, 'file'));
    }
}

async function ownedPut(store, value, owner) {
    const db = await database();
    try {
        await new Promise((resolve, reject) => {
            const transaction = db.transaction(['meta', store], 'readwrite');
            const request = transaction.objectStore('meta').get('owner');
            request.onsuccess = () => {
                if (request.result?.value !== String(owner)) { transaction.abort(); return; }
                transaction.objectStore(store).put(value);
            };
            transaction.oncomplete = resolve;
            transaction.onerror = (event) => reject(transaction.error || event.target?.error || new Error('Could not save offline.'));
            transaction.onabort = () => reject(transaction.error || new Error('Sign in again to save offline.'));
        });
    } finally { db.close(); }
}

export function saveDownload(item, owner) { return ownedPut('items', item, owner); }

export async function storeMedia(owner, id, kind, response) {
    const reader = response.body.getReader();
    const size = 4 * 1048576;
    let buffer = new Uint8Array(size), filled = 0, count = 0;
    const save = async () => {
        await ownedPut('media', { id: `${id}:${kind}:${count++}`, owner: String(owner), bytes: buffer.buffer.slice(0, filled) }, owner);
        filled = 0;
    };
    try {
        while (true) {
            const { done, value } = await reader.read();
            if (done) break;
            let offset = 0;
            while (offset < value.length) {
                const amount = Math.min(size - filled, value.length - offset);
                buffer.set(value.subarray(offset, offset + amount), filled);
                offset += amount; filled += amount;
                if (filled === size) await save();
            }
        }
        if (filled) await save();
    } catch (error) { await reader.cancel().catch(() => {}); throw error; }
    finally { reader.releaseLock(); }
    return { owner: String(owner), item: String(id), kind, count, mime: response.headers.get('Content-Type') || 'application/octet-stream' };
}

export async function loadMedia(reference) {
    const owner = await deviceStore('meta', 'get', 'owner');
    if (!owner || owner.value !== reference.owner) return null;
    const parts = [];
    for (let i = 0; i < reference.count; i++) {
        const part = await deviceStore('media', 'get', `${reference.item}:${reference.kind}:${i}`);
        if (!part || part.owner !== owner.value) return null;
        parts.push(part.bytes);
    }
    return new Blob(parts, { type: reference.mime });
}
