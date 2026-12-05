import { createInertiaApp, Head } from '@inertiajs/react';
import { useEffect, type ReactNode } from 'react';
import Offline from './pages/Offline';
import { onDeviceClear } from './device';
function OfflineLayout({ children }: { children: ReactNode }) {
    useEffect(() => {
        onDeviceClear(() => window.location.replace('/login'));
    }, []);
    return (
        <>
            <Head title="Downloaded items · Stash" />
            <a className="skip-link" href="#main">
                Skip to content
            </a>
            <header className="site-header">
                <div className="header-inner">
                    <a className="brand" href="/" aria-label="Stash home">
                        <img src="/icon.svg?v=15" width="28" height="28" alt="" />
                        stash
                    </a>
                    <a className="text-link" href="/">
                        Open library
                    </a>
                </div>
            </header>
            <main id="main" className="main-content" tabIndex={-1}>
                {children}
            </main>
        </>
    );
}
void createInertiaApp({
    page: {
        component: 'Offline',
        props: { errors: {} },
        url: location.pathname + location.search,
        version: '',
        rescuedProps: [],
        flash: {},
        rememberedState: {},
        clearHistory: false,
        encryptHistory: false,
    },
    resolve: () => Offline,
    layout: () => OfflineLayout,
    progress: false,
});
