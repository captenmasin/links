# Later

A read-later PWA built on the official Laravel Go framework (`go.laravel.com v0.2.0`, Go 1.27). It uses Laravel Go's server-rendered HTML templates, session authentication, validated input, models, migrations, private storage, and feature-test helpers.

The interface is black and white, with locally hosted Inter and Phosphor SVGs. No frontend build is required for these template pages.

## Run locally

```sh
brew install ffmpeg poppler # macOS; Linux: install ffmpeg and poppler-utils
go mod download
cp .env.example .env
laravel key:generate
laravel migrate
laravel serve --host 127.0.0.1 --port 8020
```

The existing local installation is served at https://links.test through Herd's HTTPS proxy to the Go process on port 8020. Run the serve command above from this directory if the Go process is stopped.

The current `.env` uses SQLite at `storage/database.sqlite`. Set `APP_URL` to the site's URL. A new checkout needs a generated `APP_KEY`; preserve the existing key when restarting or deploying the same app.

## Features

Private accounts; links and uploads; automatic page titles, descriptions, site names and Open Graph images; resized image, PDF and video previews; video playback and byte-range seeking; file downloads; a single list ordered by newest first; search across titles, descriptions, notes, URLs, filenames and extracted article text; pagination; editable titles and notes; and confirmed deletion.

The installable PWA accepts incoming shares in compatible installed browsers. Shared links and files are staged in IndexedDB for review and survive an offline connection or sign-in step. Safari on iPhone does not support incoming PWA share targets; use paste or upload instead.

Links save immediately. Four workers inside the Go server process durable SQLite jobs in the `previews` queue, with bounded fetches, cancellation, three attempts and backoff. Restarting the app resumes queued work. The list polls pending items and updates titles and thumbnails in place; manually entered titles are preserved. Sites that block fetching stay as ordinary saved links.

Preview images are cached privately and served through authenticated routes. Page fetches reject private/reserved IP addresses, check redirects, pin DNS results and cap response sizes. Only plain article text is stored and rendered, never third-party HTML. FFmpeg and Poppler (`pdftoppm`) must be on the server's `PATH`; originals remain available if preview generation fails.

Duplicate detection is per account: normalized URLs ignore fragments and common tracking parameters; uploaded files use a streaming SHA-256 hash regardless of filename. Existing duplicate records are kept. Upload storage and downloads use streams, including byte-range support for media.

To refresh existing saves and fill their duplicate keys:

```sh
./app items:refresh
```

The server processes these jobs automatically. A separate worker is unnecessary for the single-process setup; if splitting server and workers later, turn off `jobs.Ticks()` and use `./app queue:work database --queue=previews --concurrency=4`.

Uploads support up to 10 files, 150 MB each; incoming shares support 300 MB total. Files stay on the local private disk, with ownership checked before every preview or download.

Offline support caches the shell and Inter font, and retains incoming shares. Reading the library and saved content requires a connection. Private pages and uploaded files are never cached by the service worker. Signing out clears pending shares on the device.

## Checks

```sh
go test ./linkmeta ./previews ./tests/feature -run 'TestMetadata|TestFetch|TestPublic|TestURLAnd|TestImageThumbnail|TestPDFAndVideo|TestPreviewCancellation|TestItem|TestLibrary|TestSignedInUserCanOpenSavedItems'
go vet ./handlers/... ./models/... ./resources/... ./routes/...
go build -o app .
```

## Deployment

Build with `go build -o app .`, use HTTPS, set `APP_ENV=production` and `APP_DEBUG=false`, configure `APP_URL`, and run `./app migrate --force` before starting `./app serve`. Persist and back up the database and `storage/app/private`.

This version does not include password recovery, email verification or offline copies of the library.
