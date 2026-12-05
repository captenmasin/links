import Dialog from './Dialog';
import { Link } from '@inertiajs/react';
import { useEffect, useRef, useState } from 'react';
import Icon from './Icon';
import VideoPlayer from './VideoPlayer';
export type Viewable = {
    id: number;
    title: string;
    type: string;
    file_url: string;
    preview_url: string;
    previewable: boolean;
    href: string;
};
export default function MediaViewer({ item, onClose }: { item: Viewable | null; onClose: () => void }) {
    const dialog = useRef<HTMLDialogElement>(null);
    const [failed, setFailed] = useState(false);
    useEffect(() => {
        setFailed(false);
        if (item && !dialog.current?.open) dialog.current?.showModal();
    }, [item?.id]);
    return (
        <Dialog className="media-viewer" ref={dialog} aria-labelledby="media-viewer-title" onClose={onClose}>
            <div className="dialog-heading">
                <h1 id="media-viewer-title">{item?.title}</h1>
                <button
                    className="icon-button"
                    aria-label="Close preview"
                    autoFocus
                    onClick={() => dialog.current?.close()}
                >
                    <Icon name="close" />
                </button>
            </div>
            {item && (
                <>
                    <div className="media-stage">
                        {failed || (!item.previewable && !item.preview_url) ? (
                            <p role="status">Preview unavailable. Download the original file.</p>
                        ) : item.type === 'video' && item.previewable ? (
                            <VideoPlayer
                                key={item.id}
                                autoPlay
                                poster={item.preview_url || undefined}
                                src={item.file_url}
                                title={item.title}
                                onError={() => setFailed(true)}
                            />
                        ) : (
                            <img
                                key={item.id}
                                src={item.previewable ? item.file_url : item.preview_url}
                                alt={item.title}
                                onError={() => setFailed(true)}
                            />
                        )}
                    </div>
                    <div className="media-actions">
                        {item.type === 'video' && !item.previewable && (
                            <p>Download the original to play this video format.</p>
                        )}
                        <Link className="button secondary" href={item.href}>
                            Details
                        </Link>
                        <a className="button secondary" href={`${item.file_url}?download=1`} download>
                            <Icon name="download" />
                            Download original
                        </a>
                    </div>
                </>
            )}
        </Dialog>
    );
}
