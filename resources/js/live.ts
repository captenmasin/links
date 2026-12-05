import type { LiveTransport } from '@inertiajs/core';

export function libraryLive(): LiveTransport {
    const statuses = new Set<(connected: boolean) => void>();
    return {
        subscribe(channel, event, handler) {
            if (channel.type !== 'private' || !/^library\.\d+$/.test(channel.name) || event !== 'library.changed') {
                return () => {};
            }
            let revision: number | undefined;
            let source: EventSource | null = null;
            const disconnect = () => {
                if (source) {
                    source.onerror = null;
                    source.close();
                    source = null;
                }
                statuses.forEach((callback) => callback(false));
            };
            const connect = () => {
                if (source || !navigator.onLine) return;
                const connection = new EventSource('/library/events');
                source = connection;
                connection.addEventListener(event, (message: MessageEvent<string>) => {
                    const next = Number(message.data);
                    if (Number.isSafeInteger(next) && next !== revision) {
                        revision = next;
                        handler({});
                    }
                });
                connection.onopen = () => statuses.forEach((callback) => callback(true));
                connection.onerror = () => {
                    statuses.forEach((callback) => callback(false));
                    if (!navigator.onLine || source !== connection) return;
                    // EventSource hides HTTP statuses; only an actual 401 signs out.
                    void fetch('/device-state', {
                        headers: { Accept: 'application/json' },
                        cache: 'no-store',
                        signal: AbortSignal.timeout(5000),
                    })
                        .then((response) => {
                            if (response.status === 401 && source === connection) {
                                disconnect();
                                window.location.assign('/login');
                            }
                        })
                        .catch(() => {});
                };
            };
            window.addEventListener('offline', disconnect);
            window.addEventListener('online', connect);
            window.addEventListener('pagehide', disconnect);
            window.addEventListener('pageshow', connect);
            connect();
            return () => {
                disconnect();
                window.removeEventListener('offline', disconnect);
                window.removeEventListener('online', connect);
                window.removeEventListener('pagehide', disconnect);
                window.removeEventListener('pageshow', connect);
            };
        },
        onStatusChange(callback) {
            statuses.add(callback);
            return () => statuses.delete(callback);
        },
    };
}
