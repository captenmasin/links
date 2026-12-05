import { Link, usePage } from '@inertiajs/react';
import { useEffect, useRef } from 'react';
import { deviceReady, rememberReading, type Item, type Shared } from '../device';
import Icon from '../components/Icon';
import OfflineButton from '../components/OfflineButton';
export default function Reader({ item, article }: { item: Item; article: string }) {
    const { user } = usePage<Shared>().props;
    const reader = useRef<HTMLElement>(null);
    useEffect(() => {
        let cleanup: (() => void) | undefined;
        let active = true;
        void deviceReady
            .then(() => {
                if (active && reader.current) return rememberReading(reader.current, String(item.id));
            })
            .then((dispose) => {
                if (active) cleanup = dispose;
                else dispose?.();
            })
            .catch(() => {});
        return () => {
            active = false;
            cleanup?.();
        };
    }, [item.id]);
    return (
        <>
            <div className="reader-toolbar">
                <Link href={item.href} className="back-link">
                    <Icon name="back" />
                    Details
                </Link>
                {user && <OfflineButton id={item.id} href={item.href} owner={user.id} />}
            </div>
            <article ref={reader} className="reader" data-reader={item.id}>
                <h1>{item.title}</h1>
                <p className="reader-source">
                    {item.source}
                    {item.url && (
                        <>
                            {' '}
                            ·{' '}
                            <a href={item.url} target="_blank" rel="noopener noreferrer">
                                Original
                                <Icon name="arrow" />
                            </a>
                        </>
                    )}
                </p>
                <div className="reader-text">
                    {article
                        .split(/\n\s*\n/)
                        .map((paragraph) => paragraph.replace(/\s+/g, ' ').trim())
                        .filter(Boolean)
                        .map((paragraph, n) => (
                            <p key={n}>{paragraph}</p>
                        ))}
                </div>
            </article>
        </>
    );
}
