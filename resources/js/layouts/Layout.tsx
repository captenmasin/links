import { Head, Link, usePage } from '@inertiajs/react';
import { useEffect, useLayoutEffect, useState, type ReactNode } from 'react';
import { clearDevice, deviceStore, onDeviceClear, prepareDevice, shareStore, useOwner, type Shared } from '../device';
import Icon from '../components/Icon';
import SignOut from '../components/SignOut';
import InstallHelp from '../components/InstallHelp';
export default function Layout({ children }: { children: ReactNode }) {
    const { props, component } = usePage<Shared>();
    const auth = component === 'Auth' || component === 'Password';
    const [toast, setToast] = useState('');
    useLayoutEffect(() => {
        document.body.dataset.user = props.user ? String(props.user.id) : '';
        document.body.dataset.auth = props.user ? '1' : '0';
        document.body.dataset.signedOut = props.signedOut ? '1' : '0';
        document.body.className = auth ? 'auth-page' : '';
        document.querySelector('meta[name="csrf-token"]')?.setAttribute('content', props.csrf);
        prepareDevice(
            (async () => {
                if (props.user) await useOwner(String(props.user.id));
                else if (await deviceStore('meta', 'get', 'owner')) await clearDevice();
                if (props.signedOut) {
                    await shareStore('clear');
                    try {
                        sessionStorage.removeItem('later-pending-share');
                    } catch {
                        /* Storage may be disabled. */
                    }
                }
            })(),
        );
    }, [props.user?.id, props.csrf, props.signedOut, auth]);
    useEffect(() => {
        if (props.status) setToast(props.status);
    }, [props.status]);
    useEffect(() => {
        if ('serviceWorker' in navigator && window.isSecureContext)
            void navigator.serviceWorker.register('/sw.js', { type: 'module' }).catch(() => {});
    }, [props.user?.id, props.signedOut]);
    useEffect(() => {
        const show = (event: Event) => setToast((event as CustomEvent<string>).detail);
        window.addEventListener('stash:toast', show);

        onDeviceClear(() => {
            window.location.replace('/login');
        });
        const shortcut = (event: KeyboardEvent) => {
            if (
                event.key === '/' &&
                !event.ctrlKey &&
                !event.metaKey &&
                !event.altKey &&
                !(event.target as Element).closest('input,textarea,select,[contenteditable]') &&
                !document.querySelector('dialog[open]')
            ) {
                const search = document.getElementById('library-search');
                if (search) {
                    event.preventDefault();
                    search.focus();
                }
            }
        };
        document.addEventListener('keydown', shortcut);
        return () => {
            window.removeEventListener('stash:toast', show);
            document.removeEventListener('keydown', shortcut);
        };
    }, []);
    useEffect(() => {
        if (toast) {
            const timer = window.setTimeout(() => setToast(''), 5500);
            return () => clearTimeout(timer);
        }
    }, [toast]);
    return (
        <>
            <Head title={`${props.title || 'Stash'} · Stash`} />
            <a className="skip-link" href="#main">
                Skip to content
            </a>
            {!auth && (
                <header className="site-header">
                    <div className="header-inner">
                        <Link className="brand" href="/" aria-label="Stash home">
                            <img src="/icon.svg?v=15" width="28" height="28" alt="" />
                            stash
                        </Link>
                        <div className="header-actions">
                            {props.user && (
                                <>
                                    <Link
                                        href="/settings"
                                        className="icon-button"
                                        aria-label="Settings"
                                        title="Settings"
                                    >
                                        <Icon name="menu" />
                                    </Link>
                                    <span className="account-name">{props.user.name}</span>
                                    <SignOut icon />
                                </>
                            )}
                        </div>
                    </div>
                </header>
            )}
            <main id="main" className={auth ? undefined : 'main-content'} tabIndex={-1}>
                {children}
            </main>
            <div className="toast" role="status" id="toast" hidden={!toast}>
                <Icon name="check" />
                <span>{toast}</span>
            </div>
            <InstallHelp />
        </>
    );
}
