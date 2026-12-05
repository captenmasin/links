import { Link } from '@inertiajs/react';
import { useEffect, useRef, useState, type KeyboardEvent } from 'react';
import type { Shared } from '../device';
import Icon from './Icon';
import SignOut from './SignOut';
import Avatar from './Avatar';

export default function AccountMenu({ user }: { user: NonNullable<Shared['user']> }) {
    const root = useRef<HTMLDivElement>(null);
    const panel = useRef<HTMLDivElement>(null);
    const trigger = useRef<HTMLButtonElement>(null);
    const [open, setOpen] = useState(false);
    const native = typeof HTMLElement !== 'undefined' && 'popover' in HTMLElement.prototype;
    function close() {
        if (native) panel.current?.hidePopover();
        else setOpen(false);
    }
    useEffect(() => {
        if (!('focusGroup' in HTMLElement.prototype)) {
            const group = panel.current?.querySelector('[focusgroup]');
            group?.setAttribute('role', 'menu');
            group?.querySelectorAll('a,button').forEach((item) => {
                item.setAttribute('role', 'menuitem');
                item.setAttribute('tabindex', '-1');
            });
        }
        if (native) return;
        const outside = (event: PointerEvent) => {
            if (!root.current?.contains(event.target as Node)) setOpen(false);
        };
        document.addEventListener('pointerdown', outside);
        return () => document.removeEventListener('pointerdown', outside);
    }, [native]);
    function keys(event: KeyboardEvent<HTMLDivElement>) {
        if (event.target === trigger.current && !['ArrowDown', 'Escape'].includes(event.key)) return;
        const items = Array.from(panel.current?.querySelectorAll<HTMLElement>('a,button:not(:disabled)') || []);
        if (event.key === 'Escape') {
            event.preventDefault();
            event.stopPropagation();
            close();
            trigger.current?.focus();
        } else if (event.key === 'ArrowDown' && event.target === trigger.current) {
            event.preventDefault();
            if (native) panel.current?.showPopover();
            else setOpen(true);
            requestAnimationFrame(() => items[0]?.focus());
        } else if (event.key === ' ' && event.target instanceof HTMLAnchorElement) {
            event.preventDefault();
            event.target.click();
        } else if (
            event.key === 'Home' ||
            event.key === 'End' ||
            (!('focusGroup' in HTMLElement.prototype) && ['ArrowDown', 'ArrowUp'].includes(event.key))
        ) {
            event.preventDefault();
            const current = items.indexOf(document.activeElement as HTMLElement);
            const next =
                event.key === 'Home'
                    ? 0
                    : event.key === 'End'
                      ? items.length - 1
                      : (current + (event.key === 'ArrowUp' ? -1 : 1) + items.length) % items.length;
            items[next]?.focus();
        }
    }
    return (
        <div
            ref={root}
            className="account-control"
            onKeyDown={keys}
            onBlur={(event) => {
                if (event.relatedTarget && !event.currentTarget.contains(event.relatedTarget as Node)) close();
            }}
        >
            <button
                ref={trigger}
                type="button"
                className="account-trigger"
                aria-label={`Account: ${user.name}`}
                aria-haspopup="menu"
                aria-expanded={open}
                aria-controls="account-panel"
                popoverTarget={native ? 'account-panel' : undefined}
                onClick={(event) => {
                    if (!native) setOpen(!open);
                    if (event.detail === 0 && !open)
                        requestAnimationFrame(() => panel.current?.querySelector<HTMLElement>('a,button')?.focus());
                }}
            >
                <Avatar user={user} className="account-avatar" />
                <span className="account-trigger-name">{user.name}</span>
                <Icon name="chevron" />
            </button>
            <div
                ref={panel}
                id="account-panel"
                className="account-panel"
                {...(native ? { popover: 'auto' as const } : { hidden: !open })}
                onToggle={(event) => setOpen(event.newState === 'open')}
            >
                <div className="account-identity">
                    <span>{user.name}</span>
                    <span>{user.email}</span>
                </div>
                <div {...{ focusgroup: 'menu nomemory' }} aria-label="Account actions" onClick={close}>
                    <Link href="/settings" className="account-action">
                        Settings
                    </Link>
                    <SignOut className="account-action" />
                </div>
            </div>
        </div>
    );
}
