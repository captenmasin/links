import { shareStore } from './share-store.js';
import { clearDevice, deviceStore, paragraphs, rememberReading, onDeviceClear, mediaCache, removeDownload, loadMedia } from './device-store.js?v=15';

const main = document.getElementById('main');
const urls = [];
const objectURL = (blob) => { const url = URL.createObjectURL(blob); urls.push(url); return url; };
const element = (tag, className, text) => { const node = document.createElement(tag); if (className) node.className = className; if (text !== undefined) node.textContent = text; return node; };
const link = (text, href, className) => { const node = element('a', className, text); node.href = href; return node; };
const shareId = new URLSearchParams(location.search).get('share');
let owner;
try {
    owner = await deviceStore('meta', 'get', 'owner');
    if (navigator.onLine) {
        try {
            const response = await fetch('/device-state', { headers: { Accept: 'application/json' }, cache: 'no-store', signal: AbortSignal.timeout(5000) });
            if (response.status === 401) { await clearDevice(); owner = null; }
            else if (response.ok) { const state = await response.json(); if (owner && String(state.owner) !== owner.value) { await clearDevice(); owner = null; } }
        } catch { /* Downloaded items remain available without a network. */ }
    }
    const items = owner ? (await deviceStore('items', 'getAll')).filter((item) => String(item.owner) === owner.value) : [];
    const match = location.pathname.match(/^\/items\/(\d+)(?:\/read|\/file)?$/);
    const item = match && items.find((item) => String(item.id) === match[1]);
    if (item) await showItem(item);
    else if (items.length) await showList(items);
    else showEmpty();
} catch { showEmpty('Device storage is unavailable. Reconnect to open your library.'); }

async function showList(items) {
    main.replaceChildren();
    main.append(element('h1', 'offline-title', 'Downloaded items'));
    const search = element('input'); search.type = 'search'; search.placeholder = 'Search downloads'; search.setAttribute('aria-label', 'Search downloaded items'); search.className = 'offline-search';
    main.append(search);
    const list = element('ul', 'saved-list'); list.setAttribute('role', 'list');
    const rows = [];
    for (const item of items.sort((a, b) => Number(b.id) - Number(a.id))) {
        const row = element('li', 'saved-row');
        const anchor = link('', `/items/${item.id}${item.article ? '/read' : ''}`, 'saved-link');
        const preview = element('span', 'row-preview');
        const previewBlob = await savedMedia(item, 'preview');
        if (previewBlob) { const image = element('img'); image.src = objectURL(previewBlob); image.alt = ''; image.width = 144; image.height = 96; preview.append(image); }
        else preview.append(document.getElementById('offline-file-icon').content.cloneNode(true));
        const copy = element('span', 'row-copy'); copy.append(element('span', 'row-title', item.title), element('span', 'row-meta', item.source));
        anchor.append(preview, copy); row.append(anchor); list.append(row);
        rows.push({ row, text: `${item.title} ${item.source} ${item.article || ''}`.toLowerCase() });
    }
    search.addEventListener('input', () => { for (const entry of rows) entry.row.hidden = !entry.text.includes(search.value.toLowerCase()); });
    main.append(list);
}
async function showItem(item) {
    main.replaceChildren();
    const toolbar = element('div', 'reader-toolbar');
    toolbar.append(link('Downloaded items', '/offline.html', 'back-link'));
    const remove = element('button', 'button secondary', 'Remove offline copy'); remove.type = 'button';
    remove.addEventListener('click', async () => { await removeDownload(item.id); location.assign('/offline.html'); });
    toolbar.append(remove); main.append(toolbar);
    const article = element('article', 'reader'); article.dataset.reader = item.id;
    article.append(element('h1', '', item.title), element('p', 'reader-source', item.source));
    const fileBlob = await savedMedia(item, 'file');
    const previewBlob = await savedMedia(item, 'preview');
    if (fileBlob) {
        const url = objectURL(fileBlob);
        if (item.mime?.startsWith('image/')) { const image = element('img', 'offline-media'); image.src = url; image.alt = item.title; article.append(image); }
        else if (item.mime?.startsWith('video/')) { const video = element('video', 'offline-media'); video.src = url; video.controls = true; video.playsInline = true; if (previewBlob) video.poster = objectURL(previewBlob); article.append(video); }
        const download = link('Download file', url, 'button secondary'); download.download = item.name || item.title; article.append(download);
    }
    if (item.article) {
        const text = element('div', 'reader-text'); for (const part of paragraphs(item.article)) text.append(element('p', '', part)); article.append(text);
    } else if (item.url) article.append(link('Open original', item.url, 'item-url'));
    main.append(article);
    if (item.article) rememberReading(article, item.id).catch(() => {});
}
async function showEmpty(message) {
    main.replaceChildren();
    main.append(element('h1', 'offline-title', navigator.onLine ? 'Downloaded items' : 'You’re offline'));
    const text = element('p', 'dialog-description', message || 'No offline downloads on this device. Reconnect to open your library.');
    main.append(text, link(navigator.onLine ? 'Open library' : 'Try again', '/', 'button primary'));
    if (shareId) {
        try {
            if (await shareStore('get', shareId)) {
                try { sessionStorage.setItem('later-pending-share', shareId); } catch { /* Keep the share in the URL. */ }
                text.textContent = 'Your shared item is kept on this device. Reconnect to review it and save it to your library.';
                main.querySelector('a').href = '/?share=' + encodeURIComponent(shareId);
            }
        } catch { text.textContent = 'Local storage is unavailable. Reconnect and share the item again.'; }
    }
}
addEventListener('pagehide', () => { for (const url of urls) URL.revokeObjectURL(url); });
onDeviceClear(() => { main.replaceChildren(); location.replace('/login'); });

async function savedMedia(item, kind) {
    if (item[kind + '_media']) return loadMedia(item[kind + '_media']);
    if (item[kind + '_key']) {
        const response = await (await mediaCache(owner.value)).match(item[kind + '_key']);
        if (response) return response.blob();
    }
    return item[kind] || null;
}
