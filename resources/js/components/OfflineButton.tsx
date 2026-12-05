import { useEffect, useState } from 'react';
import { announce, deviceReady, deviceStore, removeDownload, saveDownload, storeMedia } from '../device';
export default function OfflineButton({ id, href, owner }: { id: number; href: string; owner: number }) {
    const [saved, setSaved] = useState(false);
    const [busy, setBusy] = useState(false);
    useEffect(() => {
        let active = true;
        void deviceReady
            .then(() => deviceStore('items', 'get', String(id)))
            .then((item) => {
                if (active) setSaved(Boolean(item));
                if (active && item && item.href !== href) return saveDownload({ ...item, href }, owner);
            })
            .catch(() => {});
        return () => {
            active = false;
        };
    }, [id, href, owner]);
    return (
        <button
            type="button"
            className="button secondary"
            data-offline-item={id}
            disabled={busy}
            onClick={() => {
                void (async () => {
                    setBusy(true);
                    try {
                        await deviceReady;
                        if (saved) {
                            await removeDownload(String(id));
                            setSaved(false);
                            announce('Offline copy removed.');
                            return;
                        }
                        const response = await fetch(`${href}/offline`, {
                            headers: { Accept: 'application/json' },
                            cache: 'no-store',
                        });
                        if (!response.ok)
                            throw new Error(
                                response.status === 401
                                    ? 'Sign in again to save offline.'
                                    : 'Could not download this item.',
                            );
                        const item = await response.json();
                        item.id = String(item.id);
                        if (String(item.owner) !== String(owner)) throw new Error('Sign in again to save offline.');
                        if (item.preview_url) {
                            try {
                                const preview = await fetch(item.preview_url, { cache: 'no-store' });
                                if (preview.ok)
                                    item.preview_media = await storeMedia(owner, String(id), 'preview', preview);
                            } catch {
                                /* Text can still be saved. */
                            }
                        }
                        if (item.file_url) {
                            const file = await fetch(item.file_url, { cache: 'no-store' });
                            if (!file.ok) throw new Error('Could not download the file. Try again.');
                            item.file_media = await storeMedia(owner, String(id), 'file', file);
                        }
                        await saveDownload(item, owner);
                        setSaved(true);
                        announce('Saved offline on this device.');
                    } catch (error) {
                        await removeDownload(String(id)).catch(() => {});
                        announce(
                            error instanceof DOMException && error.name === 'QuotaExceededError'
                                ? 'Not enough device storage. Remove an offline copy and retry.'
                                : error instanceof Error
                                  ? error.message
                                  : 'Could not save offline.',
                        );
                        setSaved(false);
                    } finally {
                        setBusy(false);
                    }
                })();
            }}
        >
            {busy ? 'Downloading…' : saved ? 'Remove offline copy' : 'Save offline'}
        </button>
    );
}
