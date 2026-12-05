import { clearDevice, deviceStore, rememberReading, useOwner, onDeviceClear, removeDownload, saveDownload, storeMedia } from './device-store.js?v=16';

const owner = document.body.dataset.user;
const announce = (message) => {
    const toast = document.getElementById('toast');
    if (toast) { toast.querySelector('span').textContent = message; toast.hidden = false; setTimeout(() => { toast.hidden = true; }, 5500); }
};
let available = true;
try {
    if (owner) await useOwner(owner);
    else if (document.body.dataset.auth === '0' && await deviceStore('meta', 'get', 'owner')) await clearDevice();
} catch { available = false; }

for (const form of document.querySelectorAll('form[action="/logout"]')) {
    if (!available) continue;
    form.addEventListener('submit', (event) => {
    if (form.dataset.cleared) return;
    event.preventDefault();
    clearDevice().catch(() => {}).finally(() => { form.dataset.cleared = '1'; form.requestSubmit(); });
    });
}

for (const button of document.querySelectorAll('[data-offline-item]')) {
    const id = String(button.dataset.offlineItem);
    const refresh = async () => { button.textContent = await deviceStore('items', 'get', id) ? 'Remove offline copy' : 'Save offline'; };
    if (available) await refresh();
    button.addEventListener('click', async () => {
        button.disabled = true;
        try {
            if (!available) throw new Error('Device storage is unavailable.');
            if (await deviceStore('items', 'get', id)) {
                await removeDownload(id);
                announce('Offline copy removed.');
            } else {
                button.textContent = 'Downloading…';
                const response = await fetch(`/items/${id}/offline`, { headers: { Accept: 'application/json' }, cache: 'no-store' });
                if (!response.ok) throw new Error(response.status === 401 ? 'Sign in again to save offline.' : 'Could not download this item.');
                const item = await response.json();
                item.id = String(item.id);
                if (String(item.owner) !== String(owner)) throw new Error('Sign in again to save offline.');
                if (item.preview_url) {
                    try { const preview = await fetch(item.preview_url, { cache: 'no-store' }); if (preview.ok) { item.preview_media = await storeMedia(owner, id, 'preview', preview); } } catch { /* Article text can still be saved. */ }
                }
                if (item.file_url) {
                    const file = await fetch(item.file_url, { cache: 'no-store' });
                    if (!file.ok) throw new Error('Could not download the file. Try again.');
                    item.file_media = await storeMedia(owner, id, 'file', file);
                }
                const current = await deviceStore('meta', 'get', 'owner');
                if (!current || current.value !== String(owner)) throw new Error('Sign in again to save offline.');
                await saveDownload(item, owner);
                announce('Saved offline on this device.');
            }
            await refresh();
        } catch (error) { await removeDownload(id).catch(() => {}); announce(error?.name === 'QuotaExceededError' ? 'Not enough device storage. Remove an offline copy and retry.' : error?.message || 'Could not save offline. Try again.'); await refresh().catch(() => { button.textContent = 'Save offline'; }); }
        finally { button.disabled = false; }
    });
}

const reader = document.querySelector('[data-reader]');
if (reader && available) rememberReading(reader, reader.dataset.reader).catch(() => {});

document.getElementById('clear-offline')?.addEventListener('click', async () => {
    try { await deviceStore('items', 'clear'); await deviceStore('media', 'clear'); for (const name of await caches.keys()) if (name.startsWith('later-offline-')) await caches.delete(name); document.getElementById('offline-settings-status').textContent = 'Downloads cleared.'; }
    catch { announce('Could not clear device storage.'); }
});

for (const form of document.querySelectorAll('[data-delete-item]')) form.addEventListener('submit', () => {
    removeDownload(String(form.dataset.deleteItem)).catch(() => {});
    deviceStore('positions', 'delete', String(form.dataset.deleteItem)).catch(() => {});
});

onDeviceClear(() => { document.querySelector('main')?.replaceChildren(); location.replace('/login'); });
