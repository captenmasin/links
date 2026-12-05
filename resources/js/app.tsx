import { createInertiaApp } from '@inertiajs/react';
import { libraryLive } from './live';
import Layout from './layouts/Layout';
void createInertiaApp({
    layout: () => Layout,
    live: { transport: libraryLive(), throttle: 250 },
    progress: { color: '#171717' },
});
