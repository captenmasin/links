import { readFile, writeFile } from 'node:fs/promises';
const manifest = JSON.parse(await readFile(new URL('../public/build/manifest.json', import.meta.url), 'utf8'));
const entry = manifest['resources/js/offline.tsx'].file;
await writeFile(
    new URL('../public/offline.html', import.meta.url),
    `<!DOCTYPE html>
<html lang="en"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width, initial-scale=1, viewport-fit=cover"><meta name="theme-color" content="#ffffff"><title>Downloaded items · Stash</title><link rel="icon" href="/icon.svg?v=15"><link rel="preload" href="/fonts/InterVariable.woff2" as="font" type="font/woff2" crossorigin><link rel="stylesheet" href="/assets/app.css?v=15"><script type="module" src="/build/${entry}"></script></head><body><div id="app"></div><noscript>Reconnect and enable JavaScript to open offline downloads.</noscript></body></html>\n`,
);
