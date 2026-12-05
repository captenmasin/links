import { useState } from 'react';
import type { Shared } from '../device';

export default function Avatar({ user, className }: { user: NonNullable<Shared['user']>; className: string }) {
    const [failed, setFailed] = useState('');
    const initials = user.name
        .trim()
        .split(/\s+/)
        .slice(0, 2)
        .map((part) => Array.from(part)[0])
        .join('')
        .toUpperCase();
    return (
        <span className={className} aria-hidden="true">
            {user.avatar_url && failed !== user.avatar_url ? (
                <img src={user.avatar_url} alt="" onError={() => setFailed(user.avatar_url || '')} />
            ) : (
                initials || 'A'
            )}
        </span>
    );
}
