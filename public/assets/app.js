import { shareStore } from './share-store.js';

const $ = (selector) => document.querySelector(selector);
const toast = (message) => {
    const el = $('#toast');
    if (!el) return;
    el.querySelector('span').textContent = message;
    el.hidden = false;
    clearTimeout(toast.timer);
    toast.timer = setTimeout(() => { el.hidden = true; }, 5500);
};
if ($('#toast') && !$('#toast').hidden) setTimeout(() => { $('#toast').hidden = true; }, 5500);

for (const button of document.querySelectorAll('[data-open]')) {
    button.addEventListener('click', () => {
        const dialog = document.getElementById(button.dataset.open);
        if (dialog && !dialog.open) dialog.showModal();
    });
}
for (const button of document.querySelectorAll('[data-close]')) button.addEventListener('click', () => document.getElementById(button.dataset.close)?.close());
for (const dialog of document.querySelectorAll('dialog[data-show]')) dialog.showModal();

document.addEventListener('keydown', (event) => {
    if (event.key === '/' && !event.ctrlKey && !event.metaKey && !event.altKey && !event.target.closest('input, textarea, select, [contenteditable]') && !document.querySelector('dialog[open]')) {
        if ($('#library-search')) { event.preventDefault(); $('#library-search').focus(); }
    }
});

const filesInput = $('#save-files');
const showFiles = () => {
    if (!filesInput) return;
    const files = Array.from(filesInput.files);
    $('#file-selection').textContent = files.map((file) => `${file.name} (${(file.size / 1048576).toFixed(1)} MB)`).join(' · ');
};
filesInput?.addEventListener('change', showFiles);
const uploadZone = $('#upload-zone');
for (const name of ['dragenter', 'dragover']) uploadZone?.addEventListener(name, (event) => { event.preventDefault(); uploadZone.classList.add('is-dragging'); });
for (const name of ['dragleave', 'drop']) uploadZone?.addEventListener(name, (event) => { event.preventDefault(); uploadZone.classList.remove('is-dragging'); });
uploadZone?.addEventListener('drop', (event) => {
    if (event.dataTransfer.files.length) { filesInput.files = event.dataTransfer.files; showFiles(); }
});

let pendingShare;
const query = new URLSearchParams(location.search);
let shareId = query.get('share');
try { shareId ||= sessionStorage.getItem('later-pending-share'); } catch { /* The query still supports incoming shares. */ }

async function restoreShare() {
    if (!shareId || !$('#save-dialog')) return;
    try {
        pendingShare = await shareStore('get', shareId);
        if (!pendingShare) return;
        try { sessionStorage.setItem('later-pending-share', shareId); } catch { /* URL is retained. */ }
        for (const link of document.querySelectorAll('[data-auth-link]')) {
            const url = new URL(link.href);
            url.searchParams.set('share', shareId);
            link.href = url.href;
        }
        if (document.body.dataset.auth === '1') {
            const text = String(pendingShare.text || '');
            const explicitUrl = String(pendingShare.url || '').trim();
            const extracted = text.match(/https?:\/\/[^\s<>]+/i)?.[0] || '';
            $('#save-url').value = /^https?:\/\//i.test(explicitUrl) ? explicitUrl : extracted;
            $('#save-name').value = String(pendingShare.title || '').slice(0, 255);
            $('#save-notes').value = text === $('#save-url').value ? '' : text.slice(0, 10000);
            if (pendingShare.files?.length) {
                const transfer = new DataTransfer();
                for (const file of pendingShare.files) transfer.items.add(file);
                filesInput.files = transfer.files;
                showFiles();
            }
        }
        if (!$('#save-dialog').open) $('#save-dialog').showModal();
    } catch {
        toast('Could not open the shared item. Try sharing it again.');
    }
}
await restoreShare();
if (query.has('share-error')) toast('The share could not be received. Share up to 10 files, 150 MB each, or paste a link.');

$('#save-form')?.addEventListener('submit', async (event) => {
    event.preventDefault();
    const form = event.currentTarget;
    const error = $('#save-error');
    const submit = $('#save-submit');
    if (submit.disabled) return;
    const files = Array.from(filesInput.files);
    if (files.length > 10 || files.some((file) => file.size > 150 * 1048576)) {
        error.textContent = 'Choose up to 10 files, no larger than 150 MB each.';
        error.hidden = false;
        return;
    }
    submit.disabled = true;
    error.hidden = true;
    try {
        const response = await fetch(form.action, { method: 'POST', body: new FormData(form), headers: { Accept: 'application/json' } });
        if (!response.ok) {
            let message = 'Could not save this item. Please try again.';
            if (response.status === 413) message = 'The upload exceeds the server’s file limit. Try a smaller file.';
            if (response.status === 419) message = 'Your session expired. Reload the page and try again.';
            if (response.status === 401) message = 'Sign in again to save your item.';
            if (response.status === 429) message = 'Too many saves at once. Wait a minute and try again.';
            try { const body = await response.json(); message = Object.values(body.errors || {}).flat().join(' ') || message; } catch { /* Use the status-specific message. */ }
            throw new Error(message);
        }
        if (shareId) {
            try { await shareStore('delete', shareId); sessionStorage.removeItem('later-pending-share'); } catch { /* The server has already saved the item. */ }
        }
        location.assign('/');
    } catch (failure) {
        error.textContent = failure instanceof TypeError ? 'You’re offline or the connection failed. Your selections are still here; reconnect and try again.' : failure.message;
        error.hidden = false;
        submit.disabled = false;
    }
});

let deferredInstall;
const installButton = $('#install-app');
const installStatus = $('#install-status');
const supportsInstall = typeof navigator.install === 'function';
const isStandalone = matchMedia('(display-mode: standalone)').matches || navigator.standalone;
if (installButton && supportsInstall && !isStandalone) installButton.hidden = false;
window.addEventListener('beforeinstallprompt', (event) => {
    event.preventDefault();
    deferredInstall = event;
    if (installButton && !isStandalone) installButton.hidden = false;
});
installButton?.addEventListener('click', async () => {
    if (installButton.getAttribute('aria-disabled') === 'true') return;
    installButton.setAttribute('aria-disabled', 'true');
    try {
        if (supportsInstall) {
            await navigator.install();
            installStatus.textContent = 'Later was installed or opened.';
            installButton.hidden = true;
        } else if (deferredInstall) {
            const prompt = deferredInstall;
            deferredInstall = undefined;
            await prompt.prompt();
            const choice = await prompt.userChoice;
            installStatus.textContent = choice.outcome === 'accepted' ? 'Later is installed.' : 'Installation canceled.';
            if (!deferredInstall) installButton.hidden = true;
        }
    } catch (failure) {
        installStatus.textContent = failure.name === 'AbortError' ? 'Installation canceled or unavailable.' : 'Installation could not start. Try your browser’s install option.';
    } finally {
        installButton.removeAttribute('aria-disabled');
    }
});
window.addEventListener('appinstalled', () => { if (installButton) installButton.hidden = true; deferredInstall = undefined; });

if (document.body.dataset.signedOut === '1') {
    try { await shareStore('clear'); sessionStorage.removeItem('later-pending-share'); } catch { /* Private pages are never cached. */ }
}
if ('serviceWorker' in navigator && window.isSecureContext) {
    navigator.serviceWorker.register('/sw.js', { type: 'module' }).catch(() => {
        if (isStandalone) toast('Offline support is unavailable. You can still save while connected.');
    });
}

function watchPreview(image) {
    image.addEventListener('error', () => image.remove(), { once: true });
    if (image.complete && !image.naturalWidth) image.remove();
}
for (const image of document.querySelectorAll('[data-link-preview]')) watchPreview(image);

let updateTimer;
async function updateItems() {
    clearTimeout(updateTimer);
    const rows = [...document.querySelectorAll('.saved-row[data-processing="1"]')];
    if (!rows.length) return;
    if (document.hidden) { updateTimer = setTimeout(updateItems, 5000); return; }
    try {
        const ids = rows.map((row) => row.dataset.item).join(',');
        const response = await fetch('/items/updates?ids=' + encodeURIComponent(ids), { headers: { Accept: 'application/json' }, cache: 'no-store', signal: AbortSignal.timeout(10000) });
        if (response.status === 401) { location.assign('/login'); return; }
        if (response.ok) {
            const { items } = await response.json();
            for (const item of items) {
                const row = rows.find((row) => row.dataset.item === String(item.id));
                if (!row) continue;
                row.dataset.processing = item.processing ? '1' : '0';
                row.querySelector('.row-title').textContent = item.title;
                row.querySelector('.row-details').setAttribute('aria-label', 'Details for ' + item.title);
                if (row.querySelector('.saved-link').hasAttribute('target')) row.querySelector('.row-meta').textContent = item.source;
                if (item.description) {
                    let description = row.querySelector('.row-description');
                    if (!description) { description = document.createElement('span'); description.className = 'row-description'; row.querySelector('.row-meta').before(description); }
                    description.textContent = item.description;
                }
                if (item.preview_url && !row.querySelector('[data-link-preview]')) {
                    const image = document.createElement('img');
                    image.dataset.linkPreview = ''; image.alt = ''; image.width = 144; image.height = 96; image.loading = 'lazy'; image.decoding = 'async';
                    image.src = item.preview_url; watchPreview(image);
                    row.querySelector('.row-preview').append(image);
                }
            }
        }
    } catch { /* Keep the saved entries usable while reconnecting. */ }
    updateTimer = setTimeout(updateItems, 2000);
}
if (document.querySelector('.saved-list')) updateTimer = setTimeout(updateItems, 1000);
