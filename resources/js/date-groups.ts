type Dated = { created_at?: string | null };

function dayKey(date: Date) {
    return `${date.getFullYear()}-${String(date.getMonth() + 1).padStart(2, '0')}-${String(date.getDate()).padStart(2, '0')}`;
}

export function groupBySavedDate<T extends Dated>(items: T[], now = new Date()) {
    const today = dayKey(now);
    const yesterday = dayKey(new Date(now.getFullYear(), now.getMonth(), now.getDate() - 1));
    const groups = new Map<string, { key: string; label: string; items: T[] }>();
    const timestamp = (item: T) => {
        const value = Date.parse(item.created_at || '');
        return Number.isFinite(value) ? value : 0;
    };
    for (const item of [...items].sort((a, b) => timestamp(b) - timestamp(a))) {
        const date = new Date(item.created_at || '');
        const key = Number.isFinite(date.getTime()) ? dayKey(date) : 'earlier';
        const label =
            key === today
                ? 'Today'
                : key === yesterday
                  ? 'Yesterday'
                  : key === 'earlier'
                    ? 'Earlier'
                    : date.toLocaleDateString('en-GB', {
                          weekday: 'long',
                          day: 'numeric',
                          month: 'long',
                          ...(date.getFullYear() !== now.getFullYear() ? { year: 'numeric' } : {}),
                      });
        if (!groups.has(key)) groups.set(key, { key, label, items: [] });
        groups.get(key)!.items.push(item);
    }
    return [...groups.values()];
}
