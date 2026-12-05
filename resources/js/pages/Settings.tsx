import { Form, Link, router, usePage } from '@inertiajs/react';
import { useEffect, useRef, useState, type FormEvent } from 'react';
import { announce, deviceReady, deviceStore, sendWithProgress, type Shared } from '../device';
import Icon from '../components/Icon';
import SignOut from '../components/SignOut';
import Avatar from '../components/Avatar';
import FormErrors from '../components/FormErrors';
import AISettings, { type AIConfiguration } from '../components/AISettings';
type Import = { id: number; status: string; error: string | null; imported: number; skipped: number };
export default function Settings({ imports, ai }: { imports: Import[]; ai: AIConfiguration }) {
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
        <div className="settings-content">
            <header className="settings-heading">
                <Link href="/" className="back-link">
                    <Icon name="back" />
                    Your library
                </Link>
                <h1>Settings</h1>
            </header>
            <section className="settings-section" aria-labelledby="account-heading">
                <h2 id="account-heading">Account</h2>
                <div className="settings-section-body">
                    {user && (
                        <div className="settings-row profile-row">
                            <Avatar user={user} className="settings-avatar" />
                            <div className="profile-controls">
                                <h3>Profile photo</h3>
                                <p className="settings-description">JPEG, PNG, GIF or WebP. Up to 10 MB.</p>
                                <Form
                                    action="/settings/avatar"
                                    method="post"
                                    resetOnSuccess
                                    disableWhileProcessing
                                    className="avatar-form"
                                >
                                    {({ errors, processing }) => (
                                        <>
                                            <label className="sr-only" htmlFor="avatar-upload">
                                                Choose a profile photo
                                            </label>
                                            <input
                                                id="avatar-upload"
                                                name="avatar"
                                                type="file"
                                                accept="image/jpeg,image/png,image/gif,image/webp"
                                                required
                                                aria-describedby="avatar-hint"
                                            />
                                            <span id="avatar-hint" className="sr-only">
                                                JPEG, PNG, GIF or WebP. Up to 10 MB.
                                            </span>
                                            <button type="submit" className="button primary">
                                                {processing ? 'Saving…' : 'Save photo'}
                                            </button>
                                            <FormErrors errors={errors} />
                                        </>
                                    )}
                                </Form>
                                {user.avatar_url && (
                                    <Form action="/settings/avatar" method="delete" disableWhileProcessing>
                                        <button className="settings-text-action" type="submit">
                                            Remove photo
                                        </button>
                                    </Form>
                                )}
                            </div>
                        </div>
                    )}
                    <div className="settings-row">
                        <div className="settings-row-copy">
                            <h3>{user?.name}</h3>
                            <p className="settings-description account-email">{user?.email}</p>
                        </div>
                        <SignOut />
                    </div>
                </div>
            </section>
            <AISettings ai={ai} key={`${ai.enabled}-${ai.has_key}-${ai.model}`} />
            <section className="settings-section" aria-labelledby="library-heading">
                <h2 id="library-heading">Library</h2>
                <div className="settings-section-body">
                    <div className="settings-row">
                        <div className="settings-row-copy">
                            <h3>Export library</h3>
                            <p className="settings-description">
                                Download a ZIP with your links, notes, saved text and uploaded files.
                            </p>
                        </div>
                        <a className="button secondary" href="/settings/export">
                            <Icon name="download" />
                            Export library
                        </a>
                    </div>
                    <div className="settings-row settings-import">
                        <div className="settings-row-copy">
                            <h3 id="import-title">Import library</h3>
                            <p id="import-hint" className="settings-description">
                                Choose a Stash ZIP export, up to 1.5 GB. Existing items are kept; duplicates are
                                skipped.
                            </p>
                        </div>
                        <form
                            id="import-form"
                            aria-labelledby="import-title"
                            onSubmit={(event) => {
                                void upload(event);
                            }}
                        >
                            <div className="settings-file-actions">
                                <label className="sr-only" htmlFor="import-archive">
                                    Choose a Stash export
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
                                <button className="button primary" id="import-submit" disabled={busy}>
                                    <Icon name="upload" />
                                    Import library
                                </button>
                            </div>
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
                    </div>
                </div>
            </section>
            <section className="settings-section" aria-labelledby="offline-heading">
                <h2 id="offline-heading">Offline</h2>
                <div className="settings-section-body">
                    <div className="settings-row">
                        <div className="settings-row-copy">
                            <h3>Downloaded items</h3>
                            <p className="settings-description">Read and open items saved on this device.</p>
                        </div>
                        <Link className="button secondary" href="/downloads">
                            View downloads
                            <Icon name="chevron" />
                        </Link>
                    </div>
                    <div className="settings-row">
                        <div className="settings-row-copy">
                            <h3>Clear downloads</h3>
                            <p className="settings-description">
                                Remove offline copies from this device. Items stay in your library.
                            </p>
                        </div>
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
                        <p id="offline-settings-status" className="field-hint settings-row-status" role="status">
                            {offlineStatus}
                        </p>
                    </div>
                    <div className="settings-row">
                        <div className="settings-row-copy">
                            <h3>Install &amp; sharing</h3>
                            <p className="settings-description">Add Stash to your device and save from other apps.</p>
                        </div>
                        <button
                            type="button"
                            className="button secondary"
                            onClick={() => window.dispatchEvent(new Event('stash:install'))}
                        >
                            Install &amp; sharing
                            <Icon name="arrow" />
                        </button>
                    </div>
                </div>
            </section>
        </div>
    );
}
