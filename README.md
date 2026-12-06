# Stash

A read-later PWA built on the official Laravel Go framework (`go.laravel.com v0.2.0`, Go 1.27). It uses Inertia 3 and React for all application pages, alongside Laravel Go's session authentication, validated input, models, migrations, private storage, queued processing, and feature-test helpers.

The interface is black and white with a Journal layout, locally hosted Space Grotesk headings and DM Sans body text, and Phosphor SVGs. Build the frontend with `pnpm run build`; this also generates the cached Inertia offline shell.

## Run locally

```sh
brew install ffmpeg poppler # macOS; Linux: install ffmpeg and poppler-utils
go mod download
pnpm install --frozen-lockfile
pnpm run build
cp .env.example .env
laravel key:generate
laravel migrate
pnpm dev
```

The existing local installation is served at https://links.test through Herd's HTTPS proxy to the Go process on port 8020. Run `pnpm dev` from this directory (or start `pnpm:dev` in Solo). It starts Air on `127.0.0.1:8020` and Vite with frontend hot reloading. Air rebuilds and restarts the Go server when `.go` files, embedded HTML views, `go.mod`, `go.sum`, or `.env` change. Build errors stop the old server and appear in the terminal. The Go server also runs the queue workers; no separate worker process is needed. Stop development with Ctrl+C. To run only the Go watcher, use `pnpm dev:server`.

The current `.env` uses SQLite at `storage/database.sqlite`. Set `APP_URL` to the site's URL. A new checkout needs a generated `APP_KEY`; preserve the existing key when restarting or deploying the same app.

## Features

Private accounts; links and uploads; automatic page titles, descriptions, site names and Open Graph images; resized image, PDF and video previews; video playback and byte-range seeking; file downloads; a single list grouped by saved date; search across titles, descriptions, notes, URLs, filenames, categories, tags and extracted article text; pagination; editable titles and notes; and confirmed deletion.

Items have an optional category and up to 20 tags. Add them when saving or edit them in item details; filter the list by category and tag. Tags ignore case and duplicates. Labels stay with exports, imports and offline downloads. Automatic AI labelling is not enabled.

Images open in a full-size viewer, uploaded videos use a shared styled player with play/pause, seeking, volume, and fullscreen controls in previews, item details, and offline downloads, and files show their format with a separate download action. Plain links open the original page. Unsupported media formats keep their original download available.

The installable PWA accepts incoming shares in compatible installed browsers. Shared links and files are staged in IndexedDB for review and survive an offline connection or sign-in step. Safari on iPhone does not support incoming PWA share targets; use paste or upload instead.

Links save immediately. Four workers inside the Go server process durable SQLite jobs in the `previews` queue, with bounded fetches, cancellation, three attempts and backoff. Restarting the app resumes queued work. The list and item detail pages use Inertia live props over an authenticated server-sent event connection. SQLite revisions notify each user about saves, edits, deletes, metadata and imports; manually entered titles are preserved. Sites that block fetching stay as ordinary saved links.

Preview images are cached privately and served through authenticated routes. Page fetches reject private/reserved IP addresses, check redirects, pin DNS results and cap response sizes. Only plain article text is stored and rendered, never third-party HTML. FFmpeg and Poppler (`pdftoppm`) must be on the server's `PATH`; originals remain available if preview generation fails.

Duplicate detection is per account: normalized URLs ignore fragments and common tracking parameters; uploaded files use a streaming SHA-256 hash regardless of filename. Existing duplicate records are kept. Upload storage and downloads use streams, including byte-range support for media.

To refresh existing saves and fill their duplicate keys:

```sh
./app items:refresh
```

The server processes preview jobs, imports and queued reset emails automatically. A separate worker is unnecessary for the single-process setup; if splitting server and workers later, turn off the four worker ticks and use `./app queue:work database --queue=default,previews --concurrency=4`; keep the upload cleanup tick or schedule its action separately.

Uploads support up to 10 files, 150 MB each; incoming shares support 300 MB total. Files stay on the local private disk, with ownership checked before every preview or download.

Article details offer a reader with remembered reading position. “Save offline” explicitly downloads that item's text, thumbnail and, for an uploaded file, its original file on the current device. Text, metadata and downloaded media use IndexedDB. Media is written in 4 MiB binary chunks to keep downloading memory bounded and avoid browser Blob persistence issues. Each write checks the current account in the same transaction. The cached Inertia/React offline shell lists only downloaded items and supports text search, reading and file playback/download. Private HTML is never cached. Account changes and sign-out clear offline copies and upload references; sign-out also sends `Clear-Site-Data` and clears pending shares. Offline access uses the last signed-in device state; the next online visit verifies the current account.

JavaScript uploads use 4 MiB chunks with progress, cancellation and retry. Pending uploads and completed-chunk offsets survive server restarts; reselecting the same file resumes within 24 hours. Content-based fingerprints are computed one chunk at a time. Incomplete upload chunks expire after 24 hours. Uploads use the resumable streaming transport inside the Inertia frontend.

Settings contains profile photo upload/removal, ZIP export/import, and offline-download controls. Profile photos accept JPEG, PNG, GIF, and WebP up to 2 MB, are resized on upload, and are served only to the signed-in account. ZIP exports stream the user's links, notes, saved text and original uploaded files, plus a versioned `library.jsonl` manifest. Imports accept Stash exports (and older Later exports) up to 1.5 GiB, reject unsafe paths, oversized entries and invalid URLs, and process in the durable queue without replacing existing records. URL/content duplicates are skipped. Preview files regenerate after import. This import size cap also applies when restoring a large exported library; split oversized libraries before importing.

Item details offer preview refresh/retry, with failures shown there rather than adding list controls.

Password recovery uses Laravel Go's single-use, 60-minute reset tokens, queued mail, identical responses for unknown emails, throttled endpoints and session invalidation on reset. Reset links are redacted from application logs. The local `.env` uses the app's SMTP transport with Herd at `127.0.0.1:2525`; captured mail appears in Herd. For deployment, use the framework's Resend/SES transport or configure SMTP with STARTTLS. A production SMTP server that lacks STARTTLS is rejected.

## Checks

```sh
go test ./linkmeta ./previews ./tests/feature -run 'TestMetadata|TestFetch|TestPublic|TestURLAnd|TestImageThumbnail|TestPDFAndVideo|TestPreviewCancellation|TestItem|TestLibrary|TestSignedInUserCanOpenSavedItems|TestPasswordRecovery|TestResumableUpload|TestLibraryExportAndImport|TestImportRejects|TestReaderOffline|TestResetLinks'
go vet ./handlers/... ./models/... ./resources/... ./routes/...
go build -o app .
TZ=Europe/London node --experimental-strip-types --test tests/frontend/date-groups.test.mjs
```

## Deployment

Build frontend assets with `pnpm install --frozen-lockfile && pnpm run build`, then build with `go build -o app .`, use HTTPS, set `APP_ENV=production` and `APP_DEBUG=false`, configure `APP_URL`, and run `./app migrate --force` before starting `./app serve`. Persist and back up the database and `storage/app/private`.

Email verification is not enabled.

Android share-target payloads are staged locally until saving succeeds. Signed-in shares save automatically; signed-out shares resume after login. After a successful save, the installed app attempts to close immediately so the operating system can return to the previous app. Browsers that block closing keep the saved library open. Invalid or failed shares stay available in the save dialog for retry.
