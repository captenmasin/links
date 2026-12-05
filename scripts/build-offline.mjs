import { readFile, writeFile } from 'node:fs/promises';
const manifest = JSON.parse(await readFile(new URL('../public/build/manifest.json', import.meta.url), 'utf8'));
const entry = manifest['resources/js/offline.tsx'].file;
await writeFile(
    new URL('../public/offline.html', import.meta.url),
    `<!DOCTYPE html>
<html lang="en"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width, initial-scale=1, viewport-fit=cover"><meta name="theme-color" content="#171717"><title>Downloaded items · Stash</title><link rel="icon" href="/favicon.ico?v=21" sizes="any"><link rel="icon" type="image/svg+xml" href="/icon.svg?v=21"><link rel="preload" href="/fonts/DMSans-Variable.ttf" as="font" type="font/ttf" crossorigin><link rel="preload" href="/fonts/SpaceGrotesk-Variable.ttf" as="font" type="font/ttf" crossorigin><link rel="stylesheet" href="/assets/app.css?v=26"><script type="module" src="/build/${entry}"></script></head><body><div id="app"></div><noscript>Reconnect and enable JavaScript to open offline downloads.</noscript></body></html>\n`,
);
