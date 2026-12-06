import Dialog from './Dialog';
import { router, useForm } from '@inertiajs/react';
import { useEffect, useRef, useState, type RefObject } from 'react';
import { announce, deviceReady, deviceStore, requestJSON, shareStore, uploadFile } from '../device';
import Icon from './Icon';
import OrganisationFields, { splitTags, type LabelOptions } from './OrganisationFields';
import '../../css/save-dialog.css';
const ACCEPT =
    '.jpg,.jpeg,.png,.gif,.webp,.avif,.heic,.mp4,.mov,.webm,.m4v,.ogv,.mp3,.m4a,.wav,.ogg,.pdf,.txt,.md,.csv,.json,.zip,.doc,.docx,.xls,.xlsx,.ppt,.pptx,.epub';
type Incoming = { id: string; title: string; text: string; url: string; files: File[] };

function FilePreview({ file }: { file: File }) {
    const [preview, setPreview] = useState('');
    useEffect(() => {
        if (!file.type.startsWith('image/')) return;
        const url = URL.createObjectURL(file);
        setPreview(url);
        return () => URL.revokeObjectURL(url);
    }, [file]);
    return (
        <span className="save-file-preview">
            <Icon name="file" />
            {preview && <img src={preview} alt="" onError={() => setPreview('')} />}
        </span>
    );
}

export default function SaveDialog({
    dialog,
    labels,
}: {
    dialog: RefObject<HTMLDialogElement | null>;
    labels: LabelOptions;
}) {
    const form = useForm({ url: '', title: '', notes: '', category: '', tags: '' });
    const [files, setFiles] = useState<File[]>([]);
    const [busy, setBusy] = useState(false);
    const [error, setError] = useState('');
    const [progress, setProgress] = useState(0);
    const [progressLabel, setProgressLabel] = useState('');
    const [dragging, setDragging] = useState(false);
    const controller = useRef<AbortController | null>(null);
    const pendingShare = useRef<string | null>(null);
    const fileInput = useRef<HTMLInputElement>(null);
    const startedShare = useRef(false);
    const details = useRef<HTMLDetailsElement>(null);
    const itemCount = files.length + Number(!!form.data.url.trim());
    function selectFiles(incoming: File[]) {
        const selected = [...files, ...incoming].filter(
            (file, index, all) =>
                all.findIndex(
                    (other) =>
                        other.name === file.name &&
                        other.size === file.size &&
                        other.lastModified === file.lastModified,
                ) === index,
        );
        if (selected.length > 10 || selected.some((file) => !file.size || file.size > 150 * 1048576)) {
            setError('Choose up to 10 files, between 1 byte and 150 MB each.');
            return;
        }
        setError('');
        setFiles(selected);
    }
    async function save(data: typeof form.data, selected: File[]) {
        if (controller.current) return;
        setError('');
        if (selected.length > 10 || selected.some((file) => !file.size || file.size > 150 * 1048576)) {
            setError('Choose up to 10 files, between 1 byte and 150 MB each.');
            dialog.current?.showModal();
            return;
        }
        if (!data.url.trim() && !selected.length) {
            setError('Add a link or choose a file to save.');
            dialog.current?.showModal();
            return;
        }
        const transfer = new AbortController();
        controller.current = transfer;
        setBusy(true);
        setProgress(0);
        const references: string[] = [];
        const total = selected.reduce((size, file) => size + file.size, 0);
        let sent = 0;
        if (selected.length) {
            if (!dialog.current?.open) dialog.current?.showModal();
        } else if (pendingShare.current) announce('Saving…');
        try {
            await deviceReady;
            for (const file of selected) {
                setProgressLabel(`Preparing ${file.name}…`);
                const result = await uploadFile(
                    file,
                    {
                        notes: data.notes || null,
                        category: data.category || null,
                        tags: splitTags(data.tags),
                        ...(!data.url && selected.length === 1 && data.title ? { title: data.title } : {}),
                    },
                    transfer.signal,
                    (loaded: number) => {
                        const percent = Math.min(100, Math.round(((sent + loaded) / total) * 100));
                        setProgress(percent);
                        setProgressLabel(`Uploading ${file.name} · ${percent}%`);
                    },
                );
                references.push(result.reference);
                sent += file.size;
            }
            let message = selected.length > 1 ? `${selected.length} items saved.` : 'Saved.';
            if (data.url) {
                const result = await requestJSON('/items', {
                    method: 'POST',
                    headers: { 'Content-Type': 'application/json' },
                    body: JSON.stringify({
                        url: data.url,
                        title: data.title || null,
                        notes: data.notes || null,
                        category: data.category || null,
                        tags: splitTags(data.tags),
                    }),
                    signal: transfer.signal,
                });
                message = result.message;
            }
            for (const reference of references) await deviceStore('uploads', 'delete', reference).catch(() => {});
            const wasShared = pendingShare.current !== null;
            if (pendingShare.current) {
                await shareStore('delete', pendingShare.current).catch(() => {});
                try {
                    sessionStorage.removeItem('later-pending-share');
                } catch {
                    /* URL is also cleared below. */
                }
                pendingShare.current = null;
            }
            form.reset();
            setFiles([]);
            if (details.current) details.current.open = false;
            if (fileInput.current) fileInput.current.value = '';
            controller.current = null;
            dialog.current?.close();
            announce(message);
            // Browsers may block closing; the saved library remains the fallback.
            if (wasShared && window.matchMedia('(display-mode: standalone)').matches) window.close();
            const url = new URL(location.href);
            url.searchParams.delete('share');
            router.get(
                url.pathname + url.search,
                {},
                { only: ['library'], preserveState: true, preserveScroll: true, replace: true },
            );
        } catch (failure) {
            setError(
                failure instanceof Error && failure.name === 'AbortError'
                    ? 'Upload paused. Retry to continue.'
                    : failure instanceof TypeError
                      ? 'Connection lost. Retry to continue uploading.'
                      : failure instanceof Error
                        ? failure.message
                        : 'Could not save. Retry when ready.',
            );
            if (!dialog.current?.open) dialog.current?.showModal();
        } finally {
            controller.current = null;
            setBusy(false);
        }
    }
    useEffect(() => {
        if (startedShare.current) return;
        startedShare.current = true;
        if (new URLSearchParams(location.search).has('share-error')) {
            setError('The share could not be received. Share up to 10 files, 150 MB each, or paste a link.');
            dialog.current?.showModal();
        }
        void (async () => {
            let id = new URLSearchParams(location.search).get('share');
            try {
                id ||= sessionStorage.getItem('later-pending-share');
            } catch {
                /* Query still works. */
            }
            if (!id) return;
            try {
                const incoming: Incoming | undefined = await shareStore('get', id);
                if (!incoming) return;
                pendingShare.current = id;
                try {
                    sessionStorage.setItem('later-pending-share', id);
                } catch {
                    /* Query is retained until success. */
                }
                const text = incoming.text || '';
                const candidate =
                    [incoming.url, text, incoming.title]
                        .map((value) => String(value || '').match(/https?:\/\/[^\s<>]+/i)?.[0])
                        .find(Boolean) || '';
                let url = '';
                try {
                    const parsed = new URL(candidate);
                    if (parsed.protocol === 'http:' || parsed.protocol === 'https:') url = parsed.href;
                } catch {
                    /* Leave the staged share editable. */
                }
                const data = {
                    url,
                    category: '',
                    tags: '',
                    title: (incoming.title || '').slice(0, 255),
                    notes: text.trim() === candidate ? '' : text.slice(0, 10000),
                };
                const selected = incoming.files || [];
                form.setData(data);
                setFiles(selected);
                if (url || selected.length) await save(data, selected);
                else {
                    setError('No link or file was received. Paste the link to save it.');
                    dialog.current?.showModal();
                }
            } catch {
                announce('Could not open the shared item. Try sharing it again.');
            }
        })();
        return () => {
            controller.current?.abort();
        };
    }, []);
    return (
        <Dialog
            ref={dialog}
            id="save-dialog"
            className="save-dialog"
            aria-labelledby="save-title"
            onClose={() => {
                controller.current?.abort();
                setDragging(false);
            }}
        >
            <div className="dialog-heading">
                <h1 id="save-title">Save to Stash</h1>
                <button className="icon-button" aria-label="Close" onClick={() => dialog.current?.close()}>
                    <Icon name="close" />
                </button>
            </div>
            {/* Resumable uploads use the streaming transport rather than a multipart Inertia visit. */}
            <form
                id="save-form"
                onSubmit={(event) => {
                    event.preventDefault();
                    void save(form.data, files);
                }}
            >
                <label htmlFor="save-url">Paste a link</label>
                <div className="save-link-input">
                    <Icon name="link" />
                    <input
                        type="url"
                        name="url"
                        id="save-url"
                        placeholder="https://example.com"
                        maxLength={8192}
                        autoFocus
                        ref={(input) => {
                            if (input) input.autofocus = true;
                        }}
                        value={form.data.url}
                        onChange={(event) => form.setData('url', event.target.value)}
                        disabled={busy}
                    />
                </div>
                <button
                    type="button"
                    className={`save-upload${dragging ? ' is-dragging' : ''}`}
                    id="upload-zone"
                    disabled={busy}
                    onClick={() => fileInput.current?.click()}
                    onDragOver={(event) => {
                        event.preventDefault();
                        if (!busy) setDragging(true);
                    }}
                    onDragLeave={(event) => {
                        if (!event.currentTarget.contains(event.relatedTarget as Node | null)) setDragging(false);
                    }}
                    onDrop={(event) => {
                        event.preventDefault();
                        setDragging(false);
                        if (!busy) selectFiles(Array.from(event.dataTransfer.files));
                    }}
                >
                    <Icon name="upload" />
                    <span className="save-upload-copy">
                        <strong>
                            Choose files <span>or drop here</span>
                        </strong>
                        <small>Up to 10 files · 150 MB each</small>
                    </span>
                    <Icon name="plus" />
                </button>
                <input
                    ref={fileInput}
                    type="file"
                    name="files[]"
                    id="save-files"
                    className="sr-only"
                    tabIndex={-1}
                    aria-label="Choose files"
                    multiple
                    accept={ACCEPT}
                    disabled={busy}
                    onChange={(event) => {
                        selectFiles(Array.from(event.target.files || []));
                        event.target.value = '';
                    }}
                />
                {files.length > 0 && (
                    <ul id="file-selection" className="save-files" aria-label="Selected files" aria-live="polite">
                        {files.map((file, index) => (
                            <li key={`${file.name}-${file.size}-${file.lastModified}`}>
                                <FilePreview file={file} />
                                <span className="save-file-copy">
                                    <strong>{file.name}</strong>
                                    <small>
                                        {file.size < 1048576
                                            ? `${Math.max(1, Math.round(file.size / 1024))} KB`
                                            : `${(file.size / 1048576).toFixed(1)} MB`}
                                    </small>
                                </span>
                                <button
                                    type="button"
                                    className="icon-button"
                                    aria-label={`Remove ${file.name}`}
                                    disabled={busy}
                                    onClick={() => {
                                        setFiles(files.filter((_, position) => position !== index));
                                        setError('');
                                    }}
                                >
                                    <Icon name="close" />
                                </button>
                            </li>
                        ))}
                    </ul>
                )}
                <details ref={details} className="save-details">
                    <summary>
                        Add details <span>Title, notes, category &amp; tags</span>
                    </summary>
                    <div className="save-details-content">
                        <label htmlFor="save-name">
                            Title <span className="optional">(optional)</span>
                        </label>
                        <input
                            type="text"
                            name="title"
                            id="save-name"
                            placeholder="Use the original title"
                            maxLength={255}
                            value={form.data.title}
                            onChange={(event) => form.setData('title', event.target.value)}
                            disabled={busy}
                        />
                        <label htmlFor="save-notes">
                            Notes <span className="optional">(optional)</span>
                        </label>
                        <textarea
                            name="notes"
                            id="save-notes"
                            placeholder="Add a note…"
                            maxLength={10000}
                            rows={3}
                            value={form.data.notes}
                            onChange={(event) => form.setData('notes', event.target.value)}
                            disabled={busy}
                        />
                        <OrganisationFields
                            prefix="save"
                            category={form.data.category}
                            tags={form.data.tags}
                            categories={labels.categories}
                            disabled={busy}
                            onChange={(field, value) => form.setData(field, value)}
                        />
                    </div>
                </details>
                <p id="save-error" className="form-errors" role="alert" hidden={!error}>
                    {error}
                </p>
                <div className="dialog-actions">
                    {itemCount > 1 && <span className="save-count">{itemCount} items</span>}
                    <button type="button" className="button save-cancel" onClick={() => dialog.current?.close()}>
                        Cancel
                    </button>
                    <button className="button primary" id="save-submit" disabled={busy}>
                        <Icon name="plus" />
                        {busy
                            ? 'Saving…'
                            : error
                              ? files.length
                                  ? 'Retry upload'
                                  : 'Retry save'
                              : itemCount > 1
                                ? `Save ${itemCount} items`
                                : 'Save item'}
                    </button>
                </div>
                <div className="transfer-progress" id="save-progress" hidden={!busy || !files.length}>
                    <label id="save-progress-label" htmlFor="save-progress-bar">
                        {progressLabel}
                    </label>
                    <progress id="save-progress-bar" max="100" value={progress} />
                    <button
                        type="button"
                        className="text-link"
                        id="save-cancel"
                        onClick={() => controller.current?.abort()}
                    >
                        Cancel upload
                    </button>
                </div>
            </form>
        </Dialog>
    );
}
