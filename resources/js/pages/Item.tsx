import Dialog from '../components/Dialog';
import { Form, Link, router, usePage } from '@inertiajs/react';
import { useEffect, useRef, useState } from 'react';
import { deviceStore, removeDownload, type Item as SavedItem, type Shared } from '../device';
import FormErrors from '../components/FormErrors';
import Icon from '../components/Icon';
import VideoPlayer from '../components/VideoPlayer';
import OfflineButton from '../components/OfflineButton';
import OrganisationFields, { splitTags, type LabelOptions } from '../components/OrganisationFields';
export default function Item({
    item,
    labels = { categories: [], tags: [] },
}: {
    item: SavedItem;
    labels?: LabelOptions;
}) {
    const { user } = usePage<Shared>().props;
    const dialog = useRef<HTMLDialogElement>(null);
    const title = useRef<HTMLInputElement>(null);
    const dirty = useRef(false);
    const [category, setCategory] = useState(item.category || '');
    const [tags, setTags] = useState((item.tags || []).join(', '));
    useEffect(() => {
        if (!dirty.current && title.current) title.current.value = item.title;
    }, [item.title]);
    useEffect(() => {
        if (!dirty.current) {
            setCategory(item.category || '');
            setTags((item.tags || []).join(', '));
        }
    }, [item.category, item.tags]);
    return (
        <>
            <Link href="/" className="back-link">
                <Icon name="back" />
                Back to saved items
            </Link>
            <div className="item-heading">
                <div>
                    <h1>{item.title}</h1>
                    <p className="item-source">
                        <Icon name={item.type} />
                        {item.source} ·{' '}
                        {new Date(item.created_at).toLocaleDateString('en-GB', {
                            day: 'numeric',
                            month: 'short',
                            year: 'numeric',
                        })}
                    </p>
                </div>
                {item.url ? (
                    <a className="button primary" href={item.url} target="_blank" rel="noopener noreferrer">
                        Open {item.type === 'video' ? 'video' : 'link'}
                        <Icon name="arrow" />
                    </a>
                ) : (
                    <a className="button primary" href={`${item.file_url}?download=1`} download>
                        Download
                        <Icon name="download" />
                    </a>
                )}
            </div>
            <div className="item-tools">
                {item.has_article && (
                    <Link className="button secondary" data-reader-link href={`${item.href}/read`}>
                        Read article
                    </Link>
                )}
                {user && <OfflineButton id={item.id} href={item.href} owner={user.id} key={item.id} />}
                <Form
                    method="post"
                    action={`${item.href}/preview`}
                    data-preview-state={item.id}
                    data-processing={item.processing ? '1' : '0'}
                    options={{ preserveScroll: true }}
                >
                    <button className="button secondary" disabled={item.processing}>
                        {item.processing
                            ? 'Refreshing preview…'
                            : item.preview_error
                              ? 'Retry preview'
                              : 'Refresh preview'}
                    </button>
                </Form>
            </div>
            {item.preview_error && (
                <p id="preview-failure" className="form-errors" role="status">
                    {item.preview_error}
                </p>
            )}
            {item.ai_error && (
                <p className="form-errors" role="status">
                    {item.ai_error} <Link href="/settings">AI settings</Link>
                </p>
            )}
            <div className="item-content">
                {item.description && <p className="item-description">{item.description}</p>}
                {item.type === 'image' && item.previewable ? (
                    <div className="item-media">
                        <img src={item.file_url} alt={item.title} />
                    </div>
                ) : item.type === 'video' && item.has_file && item.previewable ? (
                    <div className="item-media">
                        <VideoPlayer poster={item.preview_url || undefined} src={item.file_url} title={item.title} />
                    </div>
                ) : item.preview_url ? (
                    <div className="item-media">
                        <img
                            data-link-preview
                            src={item.preview_url}
                            alt=""
                            width="640"
                            loading="lazy"
                            onError={(event) => {
                                event.currentTarget.hidden = true;
                            }}
                        />
                    </div>
                ) : null}
                {item.url ? (
                    <a className="item-url" href={item.url} target="_blank" rel="noopener noreferrer">
                        {item.url}
                    </a>
                ) : (
                    !item.preview_url &&
                    !(item.type === 'image' && item.previewable) && (
                        <p className="file-description">
                            {item.original_name} · {item.readable_size}
                        </p>
                    )
                )}
                <Form
                    method="patch"
                    action={item.href}
                    className="edit-form"
                    transform={(data) => ({ ...data, tags: splitTags(String(data.tags || '')) })}
                    options={{ preserveScroll: true }}
                    onSuccess={() => {
                        dirty.current = false;
                    }}
                >
                    {({ errors }) => (
                        <>
                            <FormErrors errors={errors} />
                            <label htmlFor="item-title">Title</label>
                            <input
                                ref={title}
                                id="item-title"
                                name="title"
                                required
                                maxLength={255}
                                defaultValue={item.title}
                                onInput={() => {
                                    dirty.current = true;
                                }}
                            />
                            <label htmlFor="item-notes">Notes</label>
                            <textarea
                                id="item-notes"
                                name="notes"
                                maxLength={10000}
                                rows={4}
                                defaultValue={item.notes || ''}
                                onInput={() => {
                                    dirty.current = true;
                                }}
                            />
                            <OrganisationFields
                                prefix="item"
                                category={category}
                                tags={tags}
                                categories={labels.categories}
                                onChange={(field, value) => {
                                    dirty.current = true;
                                    if (field === 'category') setCategory(value);
                                    else setTags(value);
                                }}
                                onInput={() => {
                                    dirty.current = true;
                                }}
                            />
                            <div className="edit-actions">
                                <button className="button primary">Save changes</button>
                                <button
                                    className="button secondary delete-item"
                                    type="button"
                                    onClick={() => dialog.current?.showModal()}
                                >
                                    <Icon name="trash" />
                                    Delete item
                                </button>
                            </div>
                        </>
                    )}
                </Form>
            </div>
            <Dialog ref={dialog} id="delete-dialog" aria-labelledby="delete-title">
                <div className="dialog-heading">
                    <h1 id="delete-title">Delete this item?</h1>
                    <button className="icon-button" aria-label="Close" onClick={() => dialog.current?.close()}>
                        <Icon name="close" />
                    </button>
                </div>
                <p className="dialog-description">
                    “{item.title}” will be permanently deleted{item.has_file ? ', including the uploaded file' : ''}.
                </p>
                <div className="dialog-actions">
                    <button className="button secondary" autoFocus onClick={() => dialog.current?.close()}>
                        Keep item
                    </button>
                    <button
                        className="button destructive"
                        onClick={() =>
                            router.delete(item.href, {
                                onSuccess: () => {
                                    void removeDownload(String(item.id));
                                    void deviceStore('positions', 'delete', String(item.id));
                                },
                            })
                        }
                    >
                        Delete item
                    </button>
                </div>
            </Dialog>
        </>
    );
}
