import { deviceStore, useOwner } from './device-store.js?v=15';

export function csrf() { return document.querySelector('meta[name="csrf-token"]')?.content || ''; }
export function failureMessage(body, status) {
    if (status === 401 || status === 419) return 'Your session expired. Sign in again, then retry.';
    if (status === 413) return 'This upload exceeds the server limit.';
    if (status === 429) return 'Too many requests. Wait a minute and retry.';
    return Object.values(body?.errors || {}).flat().join(' ') || body?.message || 'Could not save. Please retry.';
}
export async function requestJSON(url, options = {}) {
    const response = await fetch(url, { ...options, cache: 'no-store', headers: { Accept: 'application/json', 'X-CSRF-TOKEN': csrf(), ...options.headers } });
    let body; try { body = await response.json(); } catch { body = {}; }
    if (!response.ok) { const error = new Error(failureMessage(body, response.status)); error.status = response.status; throw error; }
    return body;
}
export function sendWithProgress(url, body, { method = 'POST', signal, headers = {}, progress = () => {} } = {}) {
    return new Promise((resolve, reject) => {
        const xhr = new XMLHttpRequest();
        xhr.open(method, url);
        xhr.setRequestHeader('Accept', 'application/json');
        xhr.setRequestHeader('X-CSRF-TOKEN', csrf());
        for (const [key, value] of Object.entries(headers)) xhr.setRequestHeader(key, value);
        xhr.upload.addEventListener('progress', (event) => { if (event.lengthComputable) progress(event.loaded, event.total); });
        const abort = () => xhr.abort();
        const clean = () => signal?.removeEventListener('abort', abort);
        xhr.addEventListener('load', () => {
            clean(); let data; try { data = JSON.parse(xhr.responseText); } catch { data = {}; }
            if (xhr.status >= 200 && xhr.status < 300) resolve(data);
            else { const error = new Error(failureMessage(data, xhr.status)); error.status = xhr.status; reject(error); }
        });
        xhr.addEventListener('error', () => { clean(); reject(new Error('Connection lost. Retry to continue uploading.')); });
        xhr.addEventListener('abort', () => { clean(); reject(new DOMException('Upload paused.', 'AbortError')); });
        if (signal?.aborted) { reject(new DOMException('Upload paused.', 'AbortError')); return; }
        signal?.addEventListener('abort', abort, { once: true });
        xhr.send(body);
    });
}
const memoryUploads = new Map();
const chunkSize = 4 * 1048576;
const digest = async (data) => [...new Uint8Array(await crypto.subtle.digest('SHA-256', data))].map((byte) => byte.toString(16).padStart(2, '0')).join('');
async function fingerprint(file, signal) {
    const chunks = [];
    for (let offset = 0; offset < file.size; offset += chunkSize) {
        signal.throwIfAborted();
        chunks.push(await digest(await file.slice(offset, offset + chunkSize).arrayBuffer()));
    }
    return digest(new TextEncoder().encode(JSON.stringify([file.name, file.size, chunks])));
}
export async function uploadFile(file, metadata, signal, progress) {
    let persistent = true;
    try { await useOwner(document.body.dataset.user); } catch { persistent = false; }
    const id = await fingerprint(file, signal);
    const memoryKey = `${document.body.dataset.user}:${id}`;
    let reference = memoryUploads.get(memoryKey);
    if (!reference && persistent) {
        try { reference = await deviceStore('uploads', 'get', id); } catch { persistent = false; }
    }
    let state;
    if (reference) {
        try { state = await requestJSON(`/uploads/${reference.key}`, { signal }); }
        catch (error) { if (error.status !== 404) throw error; }
    }
    if (!state) {
        state = await requestJSON('/uploads', { method: 'POST', signal, headers: { 'Content-Type': 'application/json' }, body: JSON.stringify({ name: file.name, size: file.size }) });
        reference = { id, key: state.key };
        memoryUploads.set(memoryKey, reference);
        if (persistent) await deviceStore('uploads', 'put', reference).catch(() => { persistent = false; });
    }
    progress(state.offset);
    if (state.item_id) return { reference: id, item: state.item_id };
    let conflicts = 0;
    while (state.offset < file.size) {
        signal.throwIfAborted();
        const offset = state.offset;
        try {
            state = { ...state, ...await sendWithProgress(`/uploads/${reference.key}`, file.slice(offset, offset + chunkSize), {
                method: 'PATCH', signal, headers: { 'Content-Type': 'application/octet-stream', 'Upload-Offset': String(offset) }, progress: (loaded) => progress(offset + loaded),
            }) };
            progress(state.offset);
        } catch (error) {
            if (error.status !== 409 || ++conflicts > 3) throw error;
            state = await requestJSON(`/uploads/${reference.key}`, { signal });
        }
    }
    const result = await requestJSON(`/uploads/${reference.key}/complete`, { method: 'POST', signal, headers: { 'Content-Type': 'application/json' }, body: JSON.stringify(metadata) });
    return { reference: id, item: result.id };
}
