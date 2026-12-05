import { router } from '@inertiajs/react';
import { useState } from 'react';
import { clearDevice, shareStore } from '../device';
import Icon from './Icon';
export default function SignOut({ icon = false, className }: { icon?: boolean; className?: string }) {
    const [busy, setBusy] = useState(false);
    return (
        <button
            className={className ?? (icon ? 'icon-button' : 'button secondary')}
            aria-label="Sign out"
            disabled={busy}
            onClick={() => {
                setBusy(true);
                void (async () => {
                    await clearDevice().catch(() => {});
                    await shareStore('clear').catch(() => {});
                    try {
                        sessionStorage.removeItem('later-pending-share');
                    } catch {
                        /* Storage may be disabled. */
                    }
                    router.post('/logout', {}, { onFinish: () => setBusy(false) });
                })();
            }}
        >
            {icon ? <Icon name="logout" /> : 'Sign out'}
        </button>
    );
}
