import { shareStore } from './share-store.js';
const shareId = new URLSearchParams(location.search).get('share');
if (shareId) {
    try {
        const share = await shareStore('get', shareId);
        if (share) {
            try { sessionStorage.setItem('later-pending-share', shareId); } catch { /* Keep the share in the URL. */ }
            document.getElementById('offline-message').textContent = 'Your shared item is kept on this device. Reconnect to review it and save it to your library.';
            document.getElementById('retry').href = '/?share=' + encodeURIComponent(shareId);
        }
    } catch { document.getElementById('offline-message').textContent = 'Local storage is unavailable. Reconnect and share the item again.'; }
}
window.addEventListener('online', () => location.reload());
