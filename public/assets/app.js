import { shareStore } from './share-store.js';
import './reading.js?v=15';
import { deviceStore } from './device-store.js?v=15';
import { requestJSON, sendWithProgress, uploadFile } from './uploads.js?v=15';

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

document.addEventListener('click', (event) => {
    const button = event.target.closest('[data-open]');
    const dialog = button && document.getElementById(button.dataset.open);
    if (dialog && !dialog.open) dialog.showModal();
});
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
            const extracted = (text + '\n' + String(pendingShare.title || '')).match(/https?:\/\/[^\s<>]+/i)?.[0] || '';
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
        if (document.body.dataset.auth === '1' && ($('#save-url').value || filesInput.files.length)) {
            if ($('#save-form').checkValidity()) $('#save-form').requestSubmit();
            else if (!$('#save-dialog').open) $('#save-dialog').showModal();
        } else if (!$('#save-dialog').open) $('#save-dialog').showModal();
    } catch {
        toast('Could not open the shared item. Try sharing it again.');
    }
}

if (query.has('share-error')) toast('The share could not be received. Share up to 10 files, 150 MB each, or paste a link.');

let uploadController;
$('#save-cancel')?.addEventListener('click', () => uploadController?.abort());
$('#save-dialog')?.addEventListener('close', () => uploadController?.abort());
$('#save-form')?.addEventListener('submit', async (event) => {
    event.preventDefault();
    const form = event.currentTarget;
    const error = $('#save-error');
    const submit = $('#save-submit');
    if (submit.disabled) return;
    const files = Array.from(filesInput.files);
    if (files.length > 10 || files.some((file) => file.size > 150 * 1048576 || file.size === 0)) {
        error.textContent = 'Choose up to 10 files, between 1 byte and 150 MB each.';
        error.hidden = false;
        return;
    }
    const data = new FormData(form);
    if (!String(data.get('url') || '').trim() && !files.length) { error.textContent = 'Add a link or choose a file to save.'; error.hidden = false; return; }
    uploadController = new AbortController();
    const signal = uploadController.signal;
    submit.disabled = true;
    error.hidden = true;
    const inputs = [...form.querySelectorAll('input:not([type=hidden]), textarea')];
    inputs.forEach((input) => { input.disabled = true; });
    const references = [];
    const total = files.reduce((size, file) => size + file.size, 0);
    let sent = 0;
    if (files.length) { $('#save-progress').hidden = false; $('#save-cancel').hidden = false; if (!$('#save-dialog').open) $('#save-dialog').showModal(); }
    else if (shareId) toast('Saving…');
    try {
        for (const file of files) {
            $('#save-progress-label').textContent = `Preparing ${file.name}…`;
            const metadata = { notes: String(data.get('notes') || '') || null };
            if (!data.get('url') && files.length === 1 && data.get('title')) metadata.title = data.get('title');
            const result = await uploadFile(file, metadata, signal, (loaded) => {
                const percent = Math.min(100, Math.round((sent + loaded) / total * 100));
                $('#save-progress-bar').value = percent;
                $('#save-progress-label').textContent = `Uploading ${file.name} · ${percent}%`;
            });
            references.push(result.reference);
            sent += file.size;
        }
        if (data.get('url') || !files.length) {
            data.delete('files[]'); data.delete('files');
            await requestJSON(form.action, { method: 'POST', body: data, signal });
        }
        for (const reference of references) await deviceStore('uploads', 'delete', reference).catch(() => {});
        if (shareId) {
            try { await shareStore('delete', shareId); sessionStorage.removeItem('later-pending-share'); } catch { /* The server has saved the item. */ }
        }
        shareId = null;
        pendingShare = undefined;
        form.reset();
        showFiles();
        $('#save-progress').hidden = true;
        if ($('#app')) {
            $('#save-dialog').close();
            window.dispatchEvent(new CustomEvent('library:saved'));
            toast('Saved.');
        } else location.assign('/');
    } catch (failure) {
        error.textContent = failure.name === 'AbortError' ? 'Upload paused. Retry to continue.' : failure instanceof TypeError ? 'Connection lost. Retry to continue uploading.' : failure.message;
        error.hidden = false;
        if (!$('#save-dialog').open) $('#save-dialog').showModal();
        submit.textContent = files.length ? 'Retry upload' : 'Retry save';
        submit.disabled = false;
    } finally {
        uploadController = undefined;
        submit.disabled = false;
        inputs.forEach((input) => { input.disabled = false; });
        if ($('#save-cancel')) $('#save-cancel').hidden = true;
    }
});

await restoreShare();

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
            installStatus.textContent = 'Stash was installed or opened.';
            installButton.hidden = true;
        } else if (deferredInstall) {
            const prompt = deferredInstall;
            deferredInstall = undefined;
            await prompt.prompt();
            const choice = await prompt.userChoice;
            installStatus.textContent = choice.outcome === 'accepted' ? 'Stash is installed.' : 'Installation canceled.';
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

let importController;
$('#import-cancel')?.addEventListener('click', () => importController?.abort());
$('#import-form')?.addEventListener('submit', async (event) => {
    event.preventDefault();
    const form = event.currentTarget;
    const button = $('#import-submit');
    const error = $('#import-error');
    if (button.disabled) return;
    const archive = $('#import-archive').files[0];
    if (!archive) return;
    if (archive.size > 1510 * 1048576) { error.textContent = 'Choose an export no larger than 1.5 GB.'; error.hidden = false; return; }
    importController = new AbortController();
    button.disabled = true; error.hidden = true; $('#import-progress').hidden = false; $('#import-cancel').hidden = false;
    try {
        await sendWithProgress(form.action, new FormData(form), { signal: importController.signal, progress: (loaded, total) => {
            const percent = Math.round(loaded / total * 100); $('#import-bar').value = percent; $('#import-label').textContent = `Uploading export · ${percent}%`;
        } });
        location.assign('/settings');
    } catch (failure) { error.textContent = failure.name === 'AbortError' ? 'Import upload canceled. Retry when ready.' : failure.message; error.hidden = false; button.disabled = false; }
    finally { importController = undefined; $('#import-cancel').hidden = true; }
});
const completedImport = $('[data-import-status="complete"]');
if (completedImport) {
    try {
        const seen = await deviceStore('meta', 'get', 'last-import');
        if (seen?.value !== completedImport.dataset.import) toast(completedImport.textContent.trim());
        await deviceStore('meta', 'put', { id: 'last-import', value: completedImport.dataset.import });
        completedImport.remove();
    } catch { /* The import result remains visible without device storage. */ }
}
const importResult = $('[data-import-status="pending"]');
if (importResult) {
    const checkImport = async () => {
        try {
            const result = await requestJSON(`/settings/imports/${importResult.dataset.import}`);
            if (result.status !== 'pending') { importResult.dataset.importStatus = result.status; if (result.status === 'complete') { toast(`${result.imported} imported${result.skipped ? `, ${result.skipped} duplicates skipped` : ''}.`); deviceStore('meta', 'put', { id: 'last-import', value: String(result.id) }).catch(() => {}); importResult.remove(); } else importResult.textContent = result.error; return; }
        } catch { /* Retry while the import remains queued. */ }
        setTimeout(checkImport, 2000);
    };
    setTimeout(checkImport, 1000);
}
const previewState = $('[data-preview-state][data-processing="1"]');
if (previewState) {
    let dirty = false;
    $('.edit-form')?.addEventListener('input', () => { dirty = true; });
    const checkPreview = async () => {
        try {
            const { items } = await requestJSON(`/items/updates?ids=${previewState.dataset.previewState}`);
            if (items[0] && !items[0].processing) {
                const item = items[0];
                previewState.dataset.processing = '0';
                previewState.querySelector('button').disabled = false;
                previewState.querySelector('button').textContent = item.preview_error ? 'Retry preview' : 'Refresh preview';
                if (!dirty) {
                    $('.item-heading h1').textContent = item.title;
                    if ($('#item-title')) $('#item-title').value = item.title;
                }
                let failure = $('#preview-failure');
                if (item.preview_error) {
                    if (!failure) { failure = document.createElement('p'); failure.id = 'preview-failure'; failure.className = 'form-errors'; failure.setAttribute('role', 'status'); $('.item-tools').after(failure); }
                    failure.textContent = item.preview_error;
                } else failure?.remove();
                if (item.description) {
                    let description = $('.item-description');
                    if (!description) { description = document.createElement('p'); description.className = 'item-description'; $('.item-content').prepend(description); }
                    description.textContent = item.description;
                }
                if (item.has_article && !$('.item-tools [data-reader-link]')) {
                    const link = document.createElement('a'); link.className = 'button secondary'; link.dataset.readerLink = ''; link.href = `/items/${item.id}/read`; link.textContent = 'Read article'; $('.item-tools').prepend(link);
                }
                if (item.preview_url) {
                    const video = $('.item-media video');
                    if (video) video.poster = item.preview_url;
                    else if (!$('.item-media img:not([data-link-preview])')) {
                        let image = $('.item-media [data-link-preview]');
                        if (!image) { const media = document.createElement('div'); media.className = 'item-media'; image = document.createElement('img'); image.dataset.linkPreview = ''; image.alt = ''; image.width = 640; media.append(image); $('.item-content').prepend(media); }
                        image.src = item.preview_url; watchPreview(image);
                    }
                }
                return;
            }
        } catch { /* The saved item remains usable while reconnecting. */ }
        setTimeout(checkPreview, 2000);
    };
    setTimeout(checkPreview, 1000);
}
