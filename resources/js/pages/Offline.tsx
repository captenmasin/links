import { router, usePage } from '@inertiajs/react';
import { useEffect, useRef, useState } from 'react';
import { clearDevice, deviceReady, deviceStore, rememberReading, removeDownload, shareStore } from '../device';
import { loadMedia, mediaCache } from '../../../public/assets/device-store.js?v=16';
import Icon from '../components/Icon';
import VideoPlayer from '../components/VideoPlayer';
import { groupBySavedDate } from '../date-groups';
type Download = {
    id: string;
    href?: string;
    owner: string;
    title: string;
    source: string;
    created_at?: string;
    category?: string | null;
    tags?: string[];
    article?: string;
    url?: string;
    mime?: string;
    name?: string;
    preview_media?: unknown;
    file_media?: unknown;
    preview_key?: string;
    file_key?: string;
    preview?: Blob;
    file?: Blob;
};
async function savedMedia(item: Download, kind: 'preview' | 'file'): Promise<Blob | null> {
    const descriptor = item[`${kind}_media`];
    if (descriptor) return loadMedia(descriptor);
    const key = item[`${kind}_key`];
    if (key) {
        const response = await (await mediaCache(item.owner)).match(key);
        if (response) return response.blob();
    }
    return item[kind] || null;
}
export default function Offline() {
    const page = usePage();
    const [items, setItems] = useState<Download[]>([]);
    const [ready, setReady] = useState(false);
    const [query, setQuery] = useState('');
    const [error, setError] = useState('');
    const [share, setShare] = useState<string | null>(null);
    const [previews, setPreviews] = useState<Record<string, string>>({});
    const [file, setFile] = useState('');
    const reader = useRef<HTMLElement>(null);
    const key = page.url.match(/^\/items\/([a-zA-Z0-9]+)(?:\/read|\/file)?(?:\?|$)/)?.[1];
    const selected = items.find((item) => item.id === key || item.href === `/items/${key}`);
    const navigate = (url: string) =>
        router.push({ component: 'Offline', url, props: page.props, preserveScroll: false });
    useEffect(() => {
        let active = true;
        const urls: string[] = [];
        void (async () => {
            const shareID = new URLSearchParams(location.search).get('share');
            if (shareID && (await shareStore('get', shareID))) {
                setShare(shareID);
                try {
                    sessionStorage.setItem('later-pending-share', shareID);
                } catch {
                    /* URL also retains it. */
                }
            }
            await deviceReady;
            let owner = await deviceStore('meta', 'get', 'owner');
            if (navigator.onLine) {
                try {
                    const response = await fetch('/device-state', {
                        headers: { Accept: 'application/json' },
                        cache: 'no-store',
                        signal: AbortSignal.timeout(5000),
                    });
                    if (
                        response.status === 401 ||
                        (response.ok && String((await response.json()).owner) !== owner?.value)
                    ) {
                        await clearDevice();
                        owner = null;
                    }
                } catch {
                    /* Downloads remain available without a connection. */
                }
            }
            const downloads: Download[] = owner
                ? (await deviceStore('items', 'getAll'))
                      .filter((item: Download) => String(item.owner) === owner.value)
                      .map((item: Download) => ({ ...item, id: String(item.id) }))
                : [];
            const images: Record<string, string> = {};
            for (const item of downloads) {
                const blob = await savedMedia(item, 'preview').catch(() => null);
                if (blob) {
                    images[item.id] = URL.createObjectURL(blob);
                    urls.push(images[item.id]);
                }
            }
            if (active) {
                setItems(downloads.sort((a, b) => Number(b.id) - Number(a.id)));
                setPreviews(images);
            }
        })()
            .catch(() => {
                if (active) setError('Device storage is unavailable. Reconnect to open your library.');
            })
            .finally(() => {
                if (active) setReady(true);
                else urls.forEach((url) => URL.revokeObjectURL(url));
            });
        return () => {
            active = false;
            urls.forEach((url) => URL.revokeObjectURL(url));
        };
    }, []);
    useEffect(() => {
        let active = true;
        let url = '';
        setFile('');
        if (selected)
            void savedMedia(selected, 'file')
                .then((blob: Blob | null) => {
                    if (blob && active) {
                        url = URL.createObjectURL(blob);
                        setFile(url);
                    }
                })
                .catch(() => setError('Could not open the downloaded file.'));
        return () => {
            active = false;
            if (url) URL.revokeObjectURL(url);
        };
    }, [selected?.id]);
    useEffect(() => {
        let cleanup: (() => void) | undefined;
        let active = true;
        if (selected?.article && reader.current)
            void rememberReading(reader.current, selected.id)
                .then((dispose: () => void) => {
                    if (active) cleanup = dispose;
                    else dispose?.();
                })
                .catch(() => {});
        return () => {
            active = false;
            cleanup?.();
        };
    }, [selected?.id]);
    useEffect(() => {
        const online = () => {
            if (share) window.location.assign('/?share=' + encodeURIComponent(share));
        };
        window.addEventListener('online', online);
        return () => window.removeEventListener('online', online);
    }, [share]);
    return (
        <>
            {share && (
                <p className="dialog-description" role="status">
                    Your shared item is kept on this device.{' '}
                    <a href={'/?share=' + encodeURIComponent(share)}>Save when connected</a>
                </p>
            )}
            {selected ? (
                <>
                    <div className="reader-toolbar">
                        <a
                            className="back-link"
                            href="/downloads"
                            onClick={(event) => {
                                event.preventDefault();
                                navigate('/downloads');
                            }}
                        >
                            <Icon name="back" />
                            Downloaded items
                        </a>
                        <button
                            className="button secondary"
                            onClick={() => {
                                void removeDownload(selected.id).then(() => {
                                    setItems((current) => current.filter((item) => item.id !== selected.id));
                                    navigate('/downloads');
                                });
                            }}
                        >
                            Remove offline copy
                        </button>
                    </div>
                    <article ref={reader} className="reader" data-reader={selected.id}>
                        <h1>{selected.title}</h1>
                        <p className="reader-source">{selected.source}</p>
                        {file && (
                            <>
                                {selected.mime?.startsWith('image/') ? (
                                    <img className="offline-media" src={file} alt={selected.title} />
                                ) : selected.mime?.startsWith('video/') ? (
                                    <VideoPlayer src={file} title={selected.title} poster={previews[selected.id]} />
                                ) : null}
                                <a className="button secondary" href={file} download={selected.name || selected.title}>
                                    Download file
                                </a>
                            </>
                        )}
                        {selected.article ? (
                            <div className="reader-text">
                                {selected.article
                                    .split(/\n\s*\n/)
                                    .map((part) => part.replace(/\s+/g, ' ').trim())
                                    .filter(Boolean)
                                    .map((part, n) => (
                                        <p key={n}>{part}</p>
                                    ))}
                            </div>
                        ) : (
                            selected.url && (
                                <a className="item-url" href={selected.url}>
                                    Open original
                                </a>
                            )
                        )}
                    </article>
                </>
            ) : (
                <>
                    <h1 className="offline-title">Downloaded items</h1>
                    {ready &&
                        (items.length ? (
                            <>
                                <search>
                                    <input
                                        className="offline-search"
                                        type="search"
                                        placeholder="Search downloads"
                                        aria-label="Search downloaded items"
                                        value={query}
                                        onChange={(event) => setQuery(event.target.value)}
                                    />
                                </search>
                                {groupBySavedDate(
                                    items.filter((item) =>
                                        `${item.title} ${item.source} ${item.article || ''} ${item.category || ''} ${(item.tags || []).join(' ')}`
                                            .toLowerCase()
                                            .includes(query.toLowerCase()),
                                    ),
                                ).map((group) => (
                                    <section
                                        className="date-group"
                                        key={group.key}
                                        aria-labelledby={`download-date-${group.key}`}
                                    >
                                        <h2 id={`download-date-${group.key}`} className="date-heading">
                                            {group.label}
                                        </h2>
                                        <ul className="saved-list" role="list">
                                            {group.items.map((item) => (
                                                <li className="saved-row" key={item.id}>
                                                    <a
                                                        className="saved-link"
                                                        href={`${item.href || `/items/${item.id}`}${item.article ? '/read' : ''}`}
                                                        onClick={(event) => {
                                                            if (
                                                                event.button !== 0 ||
                                                                event.metaKey ||
                                                                event.ctrlKey ||
                                                                event.shiftKey ||
                                                                event.altKey
                                                            )
                                                                return;
                                                            event.preventDefault();
                                                            navigate(event.currentTarget.getAttribute('href')!);
                                                        }}
                                                    >
                                                        <span className="row-preview">
                                                            {previews[item.id] ? (
                                                                <img
                                                                    src={previews[item.id]}
                                                                    alt=""
                                                                    width="144"
                                                                    height="96"
                                                                />
                                                            ) : (
                                                                <Icon name="file" />
                                                            )}
                                                        </span>
                                                        <span className="row-copy">
                                                            <span className="row-title">{item.title}</span>
                                                            <span className="row-meta">{item.source}</span>
                                                            {(item.category || item.tags?.length) && (
                                                                <span className="row-labels">
                                                                    {item.category && <span>{item.category}</span>}
                                                                    {item.tags?.map((tag) => (
                                                                        <span key={tag}>#{tag}</span>
                                                                    ))}
                                                                </span>
                                                            )}
                                                        </span>
                                                    </a>
                                                </li>
                                            ))}
                                        </ul>
                                    </section>
                                ))}
                            </>
                        ) : (
                            <>
                                <p className="dialog-description">
                                    {error || 'No offline downloads on this device. Reconnect to open your library.'}
                                </p>
                                <a href="/" className="button primary">
                                    {navigator.onLine ? 'Open library' : 'Try again'}
                                </a>
                            </>
                        ))}
                </>
            )}
        </>
    );
}
