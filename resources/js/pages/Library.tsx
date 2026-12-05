import { Form, Link } from '@inertiajs/react';
import Icon from '../components/Icon';
import SaveDialog from '../components/SaveDialog';
import { useRef } from 'react';

type Item = {
    id: number;
    title: string;
    description: string | null;
    type: 'link' | 'image' | 'video' | 'file';
    open_url: string;
    external: boolean;
    href: string;
    preview_url: string;
    meta: string;
    created_at: string;
    processing: boolean;
};

type Props = {
    search: string;
    library: { items: Item[]; previous: string; next: string; page: number; pages: number };
};

function relativeDate(value: string) {
    const days = Math.max(0, Math.floor((Date.now() - Date.parse(value)) / 86400000));
    if (days === 0) return 'Today';
    if (days === 1) return 'Yesterday';
    if (days < 7) return `${days} days ago`;
    return new Date(value).toLocaleDateString('en-GB', { day: 'numeric', month: 'short' });
}

export default function Library({ library, search }: Props) {
    const dialog = useRef<HTMLDialogElement>(null);
    return (
        <>
            <h1 className="sr-only">Saved items</h1>
            <div className="list-toolbar">
                <search className="search-container">
                    <Form
                        action="/"
                        method="get"
                        className="search-field"
                        options={{ preserveState: true, preserveScroll: true }}
                    >
                        <label htmlFor="library-search" className="sr-only">
                            Search saved items
                        </label>
                        <Icon name="search" />
                        <input
                            id="library-search"
                            type="search"
                            name="q"
                            defaultValue={search}
                            placeholder="Search"
                            maxLength={200}
                        />
                        <button type="submit" className="icon-button" aria-label="Search">
                            <Icon name="chevron" />
                        </button>
                    </Form>
                </search>
                <button
                    type="button"
                    className="button primary"
                    data-open="save-dialog"
                    onClick={() => dialog.current?.showModal()}
                >
                    <Icon name="plus" />
                    Save item
                </button>
            </div>
            {search && (
                <div className="search-summary">
                    <span>Results for “{search}”</span>
                    <Link href="/">
                        Clear search <Icon name="close" />
                    </Link>
                </div>
            )}
            {library.items.length > 0 ? (
                <ul className="saved-list" role="list">
                    {library.items.map((item) => (
                        <li
                            className="saved-row"
                            data-item={item.id}
                            data-processing={item.processing ? '1' : '0'}
                            key={item.id}
                        >
                            <a
                                className="saved-link"
                                href={item.open_url}
                                {...(item.external ? { target: '_blank', rel: 'noopener noreferrer' } : {})}
                            >
                                <span className="row-preview">
                                    <Icon name={item.type} />
                                    {item.preview_url && (
                                        <img
                                            key={item.preview_url}
                                            data-link-preview
                                            src={item.preview_url}
                                            alt=""
                                            loading="lazy"
                                            decoding="async"
                                            width="144"
                                            height="96"
                                            onError={(event) => {
                                                event.currentTarget.hidden = true;
                                            }}
                                        />
                                    )}
                                </span>
                                <span className="row-copy">
                                    <span className="row-title">{item.title}</span>
                                    {item.description && <span className="row-description">{item.description}</span>}
                                    <span className="row-meta">{item.meta}</span>
                                </span>
                            </a>
                            <time className="row-date" dateTime={item.created_at}>
                                {relativeDate(item.created_at)}
                            </time>

                            <Link
                                className="icon-button row-details"
                                href={item.href}
                                aria-label={`Details for ${item.title}`}
                            >
                                <Icon name="chevron" />
                            </Link>
                        </li>
                    ))}
                </ul>
            ) : (
                <p className="empty-state">{search ? 'No matching items.' : 'No saved items yet.'}</p>
            )}
            {(library.previous || library.next) && (
                <nav className="pagination" aria-label="Pages">
                    {library.previous && (
                        <Link className="button secondary" href={library.previous}>
                            Previous
                        </Link>
                    )}
                    <span>
                        Page {library.page} of {library.pages}
                    </span>
                    {library.next && (
                        <Link className="button secondary" href={library.next}>
                            Next
                        </Link>
                    )}
                </nav>
            )}
            <SaveDialog dialog={dialog} />
        </>
    );
}
