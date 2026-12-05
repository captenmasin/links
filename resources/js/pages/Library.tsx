import { Form, Link, router } from '@inertiajs/react';
import { type ComponentRef, useEffect, useRef, useState } from 'react';
import { createPortal } from 'react-dom';
import Icon from '../components/Icon';
import SaveDialog from '../components/SaveDialog';
import MediaViewer, { type Viewable } from '../components/MediaViewer';
import { type LabelOptions } from '../components/OrganisationFields';
import { groupBySavedDate } from '../date-groups';
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '../components/ui/select';
import {
    Combobox,
    ComboboxContent,
    ComboboxEmpty,
    ComboboxInput,
    ComboboxItem,
    ComboboxList,
    ComboboxTrigger,
    ComboboxValue,
} from '../components/ui/combobox';

type Item = Viewable & {
    description: string | null;
    type: 'link' | 'image' | 'video' | 'file';
    open_url: string;
    external: boolean;
    has_file: boolean;
    extension: string;
    meta: string;
    created_at: string;
    processing: boolean;
    category: string | null;
    tags: string[];
};
type Props = {
    search: string;
    category?: string;
    tag?: string;
    library: { items: Item[]; previous: string; next: string; page: number; pages: number; labels: LabelOptions };
};
function searchURL(search: string, category = '', tag = '') {
    const query = new URLSearchParams();
    if (search) query.set('q', search);
    if (category) query.set('category', category);
    if (tag) query.set('tag', tag);
    return '/' + (query.size ? '?' + query.toString() : '');
}
export default function Library({ library, search, category = '', tag = '' }: Props) {
    const labels = library.labels || { categories: [], tags: [] };
    const items = library.items.map((item) => ({ ...item, tags: item.tags || [] }));
    const dialog = useRef<HTMLDialogElement>(null);
    const searchForm = useRef<ComponentRef<typeof Form>>(null);
    function applyFilter(field: 'category' | 'tag', value: string | null) {
        router.get(
            '/',
            { ...searchForm.current?.getData(), [field]: value ?? '' },
            {
                preserveState: true,
                preserveScroll: true,
            },
        );
    }
    const [preview, setPreview] = useState<Item | null>(null);
    const [actions, setActions] = useState<HTMLElement | null>(null);
    useEffect(() => setActions(document.getElementById('library-actions')), []);
    const saveButton = (
        <button
            type="button"
            className="button primary"
            data-open="save-dialog"
            onClick={() => dialog.current?.showModal()}
        >
            <Icon name="plus" />
            Save item
        </button>
    );
    return (
        <>
            {actions && createPortal(saveButton, actions)}
            <div className="list-toolbar">
                <h1 className="library-title">Your library</h1>
                <search className="search-container">
                    <Form
                        ref={searchForm}
                        key={search}
                        action="/"
                        method="get"
                        id="library-search-form"
                        className="library-search-form"
                        options={{ preserveState: true, preserveScroll: true }}
                        aria-label="Search and filter saved items"
                    >
                        <div className="search-field">
                            <label htmlFor="library-search" className="sr-only">
                                Search saved items
                            </label>
                            <Icon name="search" />
                            <input
                                id="library-search"
                                type="search"
                                name="q"
                                defaultValue={search}
                                placeholder="Search your library"
                                maxLength={200}
                            />
                            <button type="submit" className="icon-button" aria-label="Search">
                                <Icon name="chevron" />
                            </button>
                        </div>
                        {(labels.categories.length > 0 || labels.tags.length > 0 || category || tag) && (
                            <div className="library-filters">
                                <div>
                                    <label htmlFor="category-filter" className="sr-only">
                                        Filter by category
                                    </label>
                                    <Select
                                        name="category"
                                        value={category}
                                        items={[{ value: '', label: 'All categories' }, ...labels.categories]}
                                        onValueChange={(value) => applyFilter('category', value)}
                                    >
                                        <SelectTrigger id="category-filter">
                                            <SelectValue />
                                        </SelectTrigger>
                                        <SelectContent>
                                            <SelectItem value="">All categories</SelectItem>
                                            {labels.categories.map((option) => (
                                                <SelectItem value={option.value} key={option.value}>
                                                    {option.label}
                                                </SelectItem>
                                            ))}
                                        </SelectContent>
                                    </Select>
                                </div>
                                <div>
                                    <label htmlFor="tag-filter" className="sr-only">
                                        Filter by tag
                                    </label>
                                    <Combobox
                                        name="tag"
                                        value={tag}
                                        items={['', ...labels.tags]}
                                        itemToStringLabel={(value) => (value ? `#${value}` : 'All tags')}
                                        autoHighlight
                                        onValueChange={(value) => applyFilter('tag', value)}
                                    >
                                        <ComboboxTrigger id="tag-filter">
                                            <ComboboxValue />
                                        </ComboboxTrigger>
                                        <ComboboxContent aria-label="Filter by tag">
                                            <div className="combobox-search">
                                                <Icon name="search" />
                                                <ComboboxInput
                                                    type="search"
                                                    aria-label="Search tags"
                                                    placeholder="Search tags"
                                                    autoCapitalize="none"
                                                    autoCorrect="off"
                                                    spellCheck={false}
                                                />
                                            </div>
                                            <ComboboxEmpty className="combobox-empty">No tags found</ComboboxEmpty>
                                            <ComboboxList className="combobox-list">
                                                {(value: string) => (
                                                    <ComboboxItem value={value} key={value}>
                                                        {value ? `#${value}` : 'All tags'}
                                                    </ComboboxItem>
                                                )}
                                            </ComboboxList>
                                        </ComboboxContent>
                                    </Combobox>
                                </div>
                                {(category || tag) && (
                                    <Link className="text-link" href={searchURL(search)}>
                                        Clear filters
                                    </Link>
                                )}
                            </div>
                        )}
                    </Form>
                </search>
                {!actions && saveButton}
            </div>
            {search && (
                <div className="search-summary">
                    <span>Results for “{search}”</span>
                    <Link href={searchURL('', category, tag)}>
                        Clear search <Icon name="close" />
                    </Link>
                </div>
            )}
            {items.length > 0 ? (
                groupBySavedDate(items).map((group) => (
                    <section className="date-group" key={group.key} aria-labelledby={`date-${group.key}`}>
                        <h2 id={`date-${group.key}`} className="date-heading">
                            {group.key === 'earlier' ? group.label : <time dateTime={group.key}>{group.label}</time>}
                        </h2>
                        <ul className="saved-list" role="list">
                            {group.items.map((item) => {
                                const media = item.has_file && (item.type === 'image' || item.type === 'video');
                                const content = (
                                    <>
                                        <span
                                            className={`row-preview row-preview-${item.has_file ? item.type : 'link'}`}
                                        >
                                            {item.has_file && item.type === 'file' ? (
                                                <span
                                                    className={
                                                        item.preview_url ? 'file-tile file-tile-overlay' : 'file-tile'
                                                    }
                                                >
                                                    <Icon name="file" />
                                                    <span>{item.extension}</span>
                                                </span>
                                            ) : (
                                                <Icon name={item.type} />
                                            )}
                                            {item.preview_url && (
                                                <img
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
                                            {item.type === 'video' && (!item.has_file || item.previewable) && (
                                                <span className="video-play">
                                                    <Icon name="play" />
                                                </span>
                                            )}
                                        </span>
                                        <span className="row-copy">
                                            <span className="row-title">{item.title}</span>
                                            {!item.has_file && item.description && (
                                                <span className="row-description">{item.description}</span>
                                            )}
                                            <span className="row-meta">
                                                {item.has_file
                                                    ? [
                                                          item.type === 'image'
                                                              ? 'Image'
                                                              : item.type === 'video'
                                                                ? 'Video'
                                                                : '',
                                                          item.extension,
                                                          item.meta,
                                                      ]
                                                          .filter(Boolean)
                                                          .join(' · ')
                                                    : item.meta}
                                            </span>
                                            {(item.category || item.tags.length > 0) && (
                                                <span className="row-labels">
                                                    {item.category && <span>{item.category}</span>}
                                                    {item.tags.map((value) => (
                                                        <span key={value}>#{value}</span>
                                                    ))}
                                                </span>
                                            )}
                                        </span>
                                    </>
                                );
                                return (
                                    <li
                                        className={`saved-row saved-row-${item.type}`}
                                        data-item={item.id}
                                        data-processing={item.processing ? '1' : '0'}
                                        key={item.id}
                                    >
                                        {media ? (
                                            <button
                                                type="button"
                                                className="saved-link media-trigger"
                                                aria-label={`${item.type === 'video' ? (item.previewable ? 'Play video' : 'Preview video') : 'View image'}: ${item.title}`}
                                                onClick={() => setPreview(item)}
                                            >
                                                {content}
                                            </button>
                                        ) : item.has_file ? (
                                            <Link className="saved-link" href={item.href}>
                                                {content}
                                            </Link>
                                        ) : (
                                            <a
                                                className="saved-link"
                                                href={item.open_url}
                                                target="_blank"
                                                rel="noopener noreferrer"
                                            >
                                                {content}
                                            </a>
                                        )}
                                        {item.has_file && item.type === 'file' && (
                                            <a
                                                className="icon-button row-download"
                                                download
                                                href={`${item.file_url}?download=1`}
                                                aria-label={`Download ${item.title}`}
                                            >
                                                <Icon name="download" />
                                            </a>
                                        )}
                                        <Link
                                            className="icon-button row-details"
                                            href={item.href}
                                            aria-label={`Details for ${item.title}`}
                                        >
                                            <Icon name="chevron" />
                                        </Link>
                                    </li>
                                );
                            })}
                        </ul>
                    </section>
                ))
            ) : (
                <p className="empty-state">
                    {search || category || tag ? 'No matching items.' : 'No saved items yet.'}
                </p>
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
            <SaveDialog dialog={dialog} labels={labels} />
            <MediaViewer item={preview} onClose={() => setPreview(null)} />
        </>
    );
}
