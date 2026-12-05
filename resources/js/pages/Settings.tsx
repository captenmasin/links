import { Link, router, usePage } from '@inertiajs/react';
import { useEffect, useRef, useState, type FormEvent } from 'react';
import { announce, deviceReady, deviceStore, sendWithProgress, type Shared } from '../device';
import Icon from '../components/Icon';
import SignOut from '../components/SignOut';
type Import = { id: number; status: string; error: string | null; imported: number; skipped: number };
export default function Settings({ imports }: { imports: Import[] }) {
    const { user } = usePage<Shared>().props;
    const [busy, setBusy] = useState(false);
    const [progress, setProgress] = useState(0);
    const [error, setError] = useState('');
    const [offlineStatus, setOfflineStatus] = useState('');
    const [seen, setSeen] = useState<number | null>(null);
    const controller = useRef<AbortController | null>(null);
    const result = imports[0];
    useEffect(() => {
        if (result?.status === 'pending') {
            const timer = window.setInterval(() => router.reload({ only: ['imports'] }), 2000);
            return () => clearInterval(timer);
        }
        if (result?.status === 'complete')
            void deviceReady
                .then(async () => {
                    const previous = await deviceStore('meta', 'get', 'last-import');
                    if (previous?.value !== String(result.id))
                        announce(
                            `${result.imported} imported${result.skipped ? `, ${result.skipped} duplicates skipped` : ''}.`,
                        );
                    await deviceStore('meta', 'put', { id: 'last-import', value: String(result.id) });
                    setSeen(result.id);
                })
                .catch(() => {});
    }, [result?.id, result?.status]);
    useEffect(() => () => controller.current?.abort(), []);
    async function upload(event: FormEvent<HTMLFormElement>) {
        event.preventDefault();
        if (controller.current) return;
        const data = new FormData(event.currentTarget);
        const archive = data.get('archive');
        if (!(archive instanceof File) || !archive.size) return;
        if (archive.size > 1510 * 1048576) {
            setError('Choose an export no larger than 1.5 GB.');
            return;
        }
        const transfer = new AbortController();
        controller.current = transfer;
        setBusy(true);
        setError('');
        try {
            await sendWithProgress('/settings/imports', data, {
                signal: transfer.signal,
                progress: (loaded: number, total: number) => setProgress(Math.round((loaded / total) * 100)),
            });
            router.reload({ only: ['imports'] });
        } catch (failure) {
            setError(
                failure instanceof Error
                    ? failure.name === 'AbortError'
                        ? 'Import upload canceled. Retry when ready.'
                        : failure.message
                    : 'Could not import. Retry when ready.',
            );
        } finally {
            controller.current = null;
            setBusy(false);
        }
    }
    return (
        <>
            <Link href="/" className="back-link">
                <Icon name="back" />
                Saved items
            </Link>
            <div className="settings-content">
                <h1>Settings</h1>
                <section className="settings-section">
                    <h2>Library</h2>
                    <a className="button secondary" href="/settings/export">
                        <Icon name="download" />
                        Export library
                    </a>
                    <p className="field-hint">ZIP with links, notes, saved text and uploaded files.</p>
                    <form
                        id="import-form"
                        aria-labelledby="import-title"
                        onSubmit={(event) => {
                            void upload(event);
                        }}
                    >
                        <label htmlFor="import-archive" id="import-title">
                            Import a Stash export
                        </label>
                        <input
                            id="import-archive"
                            type="file"
                            name="archive"
                            accept=".zip"
                            required
                            aria-describedby="import-hint"
                            disabled={busy}
                        />
                        <p id="import-hint" className="field-hint">
                            Up to 1.5 GB. Existing items are kept; duplicates are skipped.
                        </p>
                        <button className="button secondary" id="import-submit" disabled={busy}>
                            <Icon name="upload" />
                            Import library
                        </button>
                        <div className="transfer-progress" id="import-progress" hidden={!busy}>
                            <label htmlFor="import-bar" id="import-label">
                                Uploading export · {progress}%
                            </label>
                            <progress id="import-bar" max="100" value={progress} />
                            <button
                                type="button"
                                className="text-link"
                                id="import-cancel"
                                onClick={() => controller.current?.abort()}
                            >
                                Cancel
                            </button>
                        </div>
                        <p id="import-error" className="form-errors" role="alert" hidden={!error}>
                            {error}
                        </p>
                    </form>
                    {result && seen !== result.id && (
                        <p
                            className="import-result"
                            data-import={result.id}
                            data-import-status={result.status}
                            role="status"
                        >
                            {result.status === 'pending'
                                ? 'Importing library…'
                                : result.status === 'complete'
                                  ? `${result.imported} imported${result.skipped ? `, ${result.skipped} duplicates skipped` : ''}.`
                                  : result.error}
                        </p>
                    )}
                </section>
                <section className="settings-section">
                    <h2>Offline</h2>
                    <Link className="button secondary" href="/downloads">
                        Downloaded items
                    </Link>
                    <button
                        type="button"
                        className="button secondary"
                        id="clear-offline"
                        onClick={() => {
                            void (async () => {
                                try {
                                    await deviceStore('items', 'clear');
                                    await deviceStore('media', 'clear');
                                    for (const name of await caches.keys())
                                        if (name.startsWith('later-offline-')) await caches.delete(name);
                                    setOfflineStatus('Downloads cleared.');
                                } catch {
                                    announce('Could not clear device storage.');
                                }
                            })();
                        }}
                    >
                        Clear downloads
                    </button>
                    <button
                        type="button"
                        className="button secondary"
                        onClick={() => window.dispatchEvent(new Event('stash:install'))}
                    >
                        Install &amp; sharing
                    </button>
                    <p id="offline-settings-status" className="field-hint" role="status">
                        {offlineStatus}
                    </p>
                </section>
                <section className="settings-section">
                    <h2>Account</h2>
                    <p className="account-email">{user?.email}</p>
                    <SignOut />
                </section>
            </div>
        </>
    );
}
