# Changelog

All notable changes to Gypsum are documented in this file.

## v0.65.2

### Changed
- **Dependencies** — `golang.org/x/net` 0.63.0 → 0.65.0, `golang.org/x/image` 0.48.0 → 0.49.0, `github.com/yuin/goldmark` 1.8.7 → 1.8.8, and `github.com/chromedp/chromedp` 0.24.3 → 0.24.8 and `github.com/chromedp/cdproto` 0.161.2 → 0.162.4 (both used by the browser tests).

## v0.65.1

### Changed
- **Dependencies** — `modernc.org/sqlite` 1.63.0 → 1.64.0, `github.com/chromedp/chromedp` 0.24.0 → 0.24.3 and `github.com/chromedp/cdproto` 0.160.12 → 0.161.2 (both used by the browser tests), and the Docker runtime image `alpine:3.24` → `alpine:3.25`.

## v0.65.0

### Added
- **Skill search hints** — when `search_skills` finds several skills, the output starts with a hint to call `get_skill` with a slug for the full text. A single match starts with `**Slug:** X` before the skill content. See [MCP](docs/mcp.md).
- **Best title match in full** — when all words of a query appear in the title of exactly one matching skill, `search_skills` returns that skill in full and lists the other matches as snippets. See [Skills](docs/skills.md).
- **Skill descriptions in `list_skills`** — each entry has a new `description` field (the first paragraph under the heading, max 300 characters).
- **Closest slugs on unknown skill** — `get_skill` with an unknown slug returns an error that lists up to 3 closest slugs.
- **Real MCP server version** — `serverInfo.version` now comes from the git tag, stamped with `-ldflags` in the Makefile, the Dockerfile (`VERSION` and `COMMIT` build args) and `release.yml` (image and binaries), instead of the fixed "0.1.0". See [Configuration](docs/configuration.md).
- **MCP tool annotations** — every tool has `openWorldHint: false`; delete tools also have `idempotentHint: true`.

### Changed
- **Delete tools moved to the `delete` section** — `delete_skill` and `delete_note` are now in the `delete` MCP section, not `skills` and `notes`. See [MCP](docs/mcp.md).
- **Clean MCP snippets** — search snippets from `search_pages`, `search_skills` and `list_files` (with a query) no longer contain the `<<`...`>>` match markers.

### Notes
- Deployments that set `GYPSUM_MCP_SECTIONS` or Helm `mcp.sections` without `delete` (for example `read,skills`) can no longer delete skills or notes over MCP. Add `delete` to the sections to keep this.

## v0.64.0

### Added
- **Feature modules** — the optional sidebar sections (`notes`, `files`, `secrets`, `graph`, `skills`, `scan`), page sharing (`sharing`) and the MCP endpoint (`mcp`) can be turned on and off with `GYPSUM_MODULES` or Helm `modules.*`. A module that is off is hidden from the sidebar and bottom bar, its routes return 404 and its MCP tools are not listed. Modules apply on top of `GYPSUM_MCP_SECTIONS`. Unknown names stop the server at start. See [Configuration](docs/configuration.md#feature-modules).

### Changed
- **Quick notes deprecated** — the notes module is off by default and the server logs a deprecation warning when it is on. On phones the bottom-bar Notes slot becomes Search when notes is off. See [Quick Notes](docs/notes.md).

### Notes
- Notes are now off unless enabled. Deployments that use quick notes must add `notes` to `GYPSUM_MODULES` or set Helm `modules.notes: true`. Existing notes stay in the database. The default MCP tool list loses the 6 notes tools.

## v0.63.1

### Fixed
- **mcp-proxy hang on failed requests** — when a forwarded request fails (network error, a 401 or 5xx reply that is not a JSON-RPC error, an unreadable reply body, or a request that cannot be built), the proxy now answers with a JSON-RPC error (code -32603, same id, for example "server returned 401: unauthorized") instead of only logging to stderr. Before, the MCP host waited for a reply and hung until its own timeout. Notifications still get no reply. Fixes #64.

## v0.63.0

### Added
- **Skill sharing** — a Share tab on skills creates a secret public link, the same way as for pages. Settings are at `/share-skill/<slug>`, the link is `/public/<token>`. See [Skills](docs/skills.md).
- **Link previews** — public pages have Open Graph tags (title, first 200 characters of text, first non-SVG image), so chat apps such as Discord show a preview. See [Usage](docs/usage.md).
- **Images on public pages** — images a shared page shows load without login at `/public/<token>/<image>`; other images under `/images/` still need login. See [Usage](docs/usage.md).

### Changed
- **Deleting removes the share link** — `delete_page` and `delete_skill` over MCP now remove the public share link, so reusing a slug does not bring an old link back. See [MCP](docs/mcp.md).

### Fixed
- **Skill history screen** — it now shows the skill tabs rather than page tabs.

### Notes
- The `shares` table gets a `kind` column, migrated automatically at startup; existing links keep working. Older binaries cannot read the new table correctly, so a rollback could serve the wrong document when a page and a skill share a slug.

## v0.62.0

### Added
- **Secret tags** — a secret can have tags: a `tags:` header line in the secret file and a comma-separated field in the edit dialog. Tags are stored lowercase, sorted and without duplicates, with spaces turned into `-`. A tag bar above the cards and the tag chips on each card toggle a filter; when several tags are selected, a secret must have all of them. The text filter also searches tags. See [Secrets](docs/secrets.md).

### Changed
- **Compact vault layout** — the Secrets page now shows two columns of smaller cards, with the masked value on one line and the tags and description on one line. See [Secrets](docs/secrets.md).

## v0.61.1

### Changed
- **Page URL from `create_page` and `edit_page`** — the result now ends with the full page URL (`<GYPSUM_EXTERNAL_URL>/wiki/<slug>`), so a client can link to the page it just wrote. See [MCP](docs/mcp.md).
- **Dependencies** — anthropic-sdk-go 1.84.0, modernc.org/sqlite 1.61.0, chromedp/cdproto 0.158.1, newer ledongthuc/pdf and indirect modules.
- **Container image** — runtime base is now Alpine 3.24, and `brotli-libs` must be at least 1.2.1-r0.

## v0.61.0

### Added
- **Preview before saving a scan** — a scan now stops at a preview of the page as it would be saved (the new page, the part to be added, or the rewritten page, with the cut-out pictures). **Save page** stores and commits it; **Discard and scan again** drops it, so retaking a photo no longer leaves saved and deleted pages and images in the git history. **Use the photo as it is** works from the preview too. Several scans of the same page can wait for review at once; a rewrite is not saved over edits made after the photo was read. See [Usage → Photo scans](docs/usage.md#photo-scans).

## v0.60.2

### Fixed
- **Pages photographed at a low angle** — when a page ran off the edge of the photo, the corner model put the hidden corner on the photo's border, partway along an edge, so the straightened page came out as a bent, triangle-like shape. The model now also traces the visible outline of the page, including where its edges cross the photo's border, and hidden corners are rebuilt where the extended edges meet. Parts of the page outside the photo come out white instead of smeared, and an outline with a nearly flat corner is not used. On generated low-angle photos (62–78° tilt) Haiku's worst corner went from 7–29% of the page diagonal to under 1% for most pages.

## v0.60.1

### Fixed
- **Figure styles on unevenly lit paper** — `palette`, `bw` and `gray` figures from a whiteboard or a page in uneven light came out wrong: shaded paper was matched to an ink color (a whiteboard turned lime green), and pale marker strokes vanished into the paper or turned black. The light is now evened out first, so the paper is white everywhere; in `palette` and `bw` any clearly colored stroke counts as ink, pale strokes keep their hue, and stray single-pixel dots are cleaned up.

## v0.60.0

### Added
- **Straighten documents in photo scans** — before a photo is read, a small, fast model (Claude Haiku 5.5 by default, `GYPSUM_SCAN_CORNER_MODEL` / Helm `scan.cornerModel`, `off` to skip) finds the document's four corners in reading order. The page is cut out of the full-resolution photo, its perspective corrected (true proportions recovered from the perspective), and the straightened page is what Claude reads and crops figures from. Photos without a document, or with a page that already fills the frame, are left as they are. In tests on generated photos of pages, letters and receipts at up to 60° tilt and 60° rotation on wood, desk and cloth backgrounds, Haiku and Opus placed every page within 1.3% of its diagonal (median about 0.25%); a small local CPU model (Qwen2.5-VL-3B) could not locate tilted corners. See [Usage → Photo scans](docs/usage.md#photo-scans).

- **Outline preview** — while a straightened page is read, the progress screen shows the photo with the found outline; **Use the photo as it is** stops the scan and starts it again without straightening. The result screen shows the outline too.

### Changed
- **Figure styles in photo scans** — Claude picks one of four styles for each figure (or the whole photo), and the image is processed to match: `bw` (pure black and white), `gray` (reduced to 4 gray levels, was full grayscale), `palette` (posterized to 2-8 colors Claude names) or `photo` (full-color JPEG).

### Notes
- Each scan now makes two Claude calls; the corner call sends a 1568 px copy of the photo and costs a fraction of a cent with Haiku.

## v0.59.0

### Changed
- **Choose where a scanned page is linked** — a new page from a photo scan is no longer linked automatically. The result screen lists the pages that best match its title and keywords, plus Home; tap one to link the page from there, type another page name, or leave it unlinked. See [Usage → Photo scans](docs/usage.md#photo-scans).
- **Parent suggestions rank by relevance** — `suggest_page_location` (and the scan suggestions) scored pages by relevance plus their number of outgoing links, so a big index page such as Home won almost every time. Relevance from search (full text, blended with semantic search when enabled) now decides; link counts only break ties, and hub pages only fill up the list when few pages match.

## v0.58.1

### Fixed
- **Dialogs on phones** — the secret and encryption dialogs could not scroll, so a tall form hid its Save and Cancel buttons. Their form now scrolls inside the dialog with the buttons pinned to the bottom; the table editor and MediaWiki import footers wrap on narrow screens. The secret dialog's Secret field no longer collapses and its fields are spaced evenly.
- **Hidden buttons showing** — elements with the `hidden` attribute (for example **Lock & forget** in the encryption dialog) were shown anyway because button styles set a display value; `hidden` now always wins.
- **Old-style buttons** — secret actions, quick-note actions, file delete and dialog close buttons use icons instead of emoji, text or "×"; **New secret**, the share page buttons (Revoke is red again) and the editor dialogs' Apply / Convert buttons use the current button styles.
- **Card actions on phones** — note and secret actions were only shown on mouse hover, so they did not show on phones; they are always visible on touch and small screens.

## v0.58.0

### Added
- **Restore from history** — each older revision on a page's History tab has a **Restore** button, and the comparison page has **Restore older version**. After a confirmation the page is set back to that revision and saved as a new revision (`wiki: restore page <slug> to <hash>`), so nothing is lost and a restore can be undone the same way. See [Usage → Page History](docs/usage.md#page-history).

### Changed
- **Helm chart on every tag** — the Helm Chart workflow no longer carries a `charts/**` path filter on tag pushes, making explicit that every release tag publishes a chart whose `version` and `appVersion` match the tag, so a deployment that follows the newest chart always gets the matching image.

### Fixed
- **Stale styles after an upgrade** — static files were served without cache headers or versions, so a browser (Safari and Home Screen apps in particular) could keep an old `style.css` with the new page markup and show a broken layout. CSS, JavaScript and icon URLs now carry a content hash (`?v=…`, cached for a year), and unversioned static requests get an ETag and are revalidated.
- **Heading sizes** — headings inside page text (`# Heading`) were larger than the page title; they are now smaller.

## v0.57.1

### Added
- **GitHub releases** — every tag now gets a GitHub Release with the CHANGELOG section as notes, `gypsum` binaries for Linux and macOS (amd64, arm64), `mcp-proxy` binaries for Linux, macOS and Windows, and `checksums.txt`. The release workflow also runs `go vet` and `go test -race` before it builds the image or the release.

### Changed
- **Docs and README** — the README screenshot shows the new UI on desktop and phone; the README configuration table lists the upload and photo-scan variables; usage and skills docs describe the new buttons and icons instead of the old sidebar links and emoji.

### Fixed
- **`mcp-proxy auth <url> --password=…`** — the documented form ignored the password flag because it came after the URL, and then asked for the password on stdin. Flags are now accepted before or after the URL.

## v0.57.0

### Added
- **App-like UI** — desktop has a top app bar (logo, pill search field, sync dot, scan, lock, theme toggle) and a left sidebar with icon navigation, New page / New skill buttons, Favorites, Recently edited and a collapsible Documentation group. On phones (up to 768px) the sidebar is a slide-in drawer (closes with Escape or a tap outside, has a Dark/Light switch) and a bottom tab bar gives Home, Pages, a round centre button (Scan when scanning is enabled, otherwise New page), Notes and More. Content runs edge to edge and dialogs open as bottom sheets. Page tabs are a pill-style segmented control, and the current page is highlighted in the sidebar and bottom bar. See [Usage → Layout and navigation](docs/usage.md#layout-and-navigation).
- **Installable app** — web app manifest (`/static/manifest.json`), SVG and PNG icons, standalone display, start URL `/wiki/Home`.
- **Lucide icons** — the Lucide icon set (ISC) is bundled as `web/static/icons.svg`. `make vendor-icons` rebuilds it from `LUCIDE_VERSION` and the `ICONS` list in the Makefile.
- **UI tests** — `make ui-test` runs browser tests in headless Chrome (chromedp, build tag `uitest`, package `internal/uitest`). They load every main page at 360, 390, 768 and 1280 px and fail on sideways overflow or JavaScript errors, and cover the phone drawer and bottom bar, the theme toggle, page tabs on new pages, the history compare button and live search. `UI_SCREENSHOTS=dir` saves full-page screenshots (light, and dark at 390 and 1280 px). CI runs them after `go test` and uploads the screenshots as the `ui-screenshots` artifact. Locally the tests are skipped when Chrome is missing; in CI they fail.

### Changed
- **Theme** — follows the system light/dark setting until you pick one with the toggle; the choice is remembered in `localStorage`. Also applies to the public share page and the upload-link page.
- **Recent edits on phones** — the table hides revision and author instead of author and summary.

### Fixed
- **Long words on phones** — long words and URLs (for example in search results) no longer make the page wider than the screen.

### Notes
- New test-only dependency: `github.com/chromedp/chromedp` (behind the `uitest` build tag).

## v0.56.1

### Fixed
- **Phone layout** — on narrow screens the top bar no longer runs off the right edge: the search field takes the space that is left, its Search button is hidden (Enter searches) and the icon buttons are smaller. The search field's desktop `min-width: 240px` no longer overrides the phone width.
- **Wide content on phones** — wide tables and code blocks scroll sideways inside the page instead of widening the whole layout; table headers stay on one line, long links wrap, and page tabs stay on one line.
- **History on phones** — the date and author move under the summary instead of being their own columns, so the table fits the screen.
- **iOS zoom on input** — text fields and the editor use a 16px font on phones, so iOS Safari no longer zooms in when one gets focus.
- **Share tab on new pages** — a page that does not exist yet no longer shows Share and History tabs, which led to "page not found".

## v0.56.0

### Added
- **Photo scan to page** — with `ANTHROPIC_API_KEY` set, a camera button in the top bar (`/scan`) and an **Add scan** tab on each page (`/scan?page=Slug`) turn a photo into wiki content. Claude transcribes the text as Markdown, turns grids into tables and flows into Mermaid diagrams, links mentions of existing pages as `[[Title]]`, finds the figures, and each figure is cropped from the full-resolution photo, stored as an image and embedded where it sat. Per figure it picks a style: black and white (1-bit PNG), grayscale (PNG for diagrams, JPEG for photos), a 2-8 color palette (indexed PNG) or color (JPEG). A new scan gets a title from Claude and is linked from the best parent page (Home as fallback); a scan from a page tab is appended to that page, or the page is rewritten so all items share one layout (existing image and file links are always kept; long pages and pages with encrypted fields are only appended to). Runs in the background with a progress page at `/scan/{id}`. JPEG, PNG and WebP are accepted, HEIC is rejected, the limit is `GYPSUM_UPLOAD_MAX_MB`. A photo that is not a document (a car, a bird, a person) is stored on the page, cropped to its subject, with a description. Otherwise the original photo is not kept. See [Usage → Photo scans](docs/usage.md#photo-scans).
- **Config** — `ANTHROPIC_API_KEY` (turns scanning on) and `GYPSUM_SCAN_MODEL` (default `claude-opus-5-5`). Helm values `scan.apiKeySecret` and `scan.model`. See [Configuration](docs/configuration.md).

### Notes
- The photo is sent to Anthropic. Each scan is one Claude API call billed to the key.
- Scan jobs are kept in memory for 1 hour; a restart loses running jobs.
- New dependency: `github.com/anthropics/anthropic-sdk-go`.

## v0.55.0

### Added
- **File uploads** — non-image files (PDF, TXT, MD, CSV, JSON, DOCX, XLSX, PPTX, ODT, ODS, ODP) are stored in `files/` next to `images/` and committed to git (`wiki: upload file <name>`). The content is sniffed and must match the extension; HEIC is rejected with a hint to convert to JPEG. Names are made unique as `{name}-{YYYYMMDD}-{8hex}{ext}`. Served at `/files/<name>`: PDFs inline, txt/md/csv/json as plain text, Office files as a download. In the editor, dropping a non-image file uploads it and inserts a `[name](/files/...)` link. The **Images** page is now **Files** and has a **Documents** table with delete. See [Usage → Files and photos](docs/usage.md#files-and-photos).
- **File search** — the text layer of PDFs (no OCR) and text files is extracted into a SQLite FTS index, synced at startup and after a git pull, and re-extracted only when size or mtime changes. Web search shows a **Files** section.
- **Upload links** — new MCP tool `create_upload_link` returns `<GYPSUM_EXTERNAL_URL>/upload/<token>`, a phone-friendly page (camera input, optional caption) valid once for 30 minutes and kept in memory. It exists because an image attached in a Claude chat cannot be passed to a tool. See [MCP Server → Uploading files](docs/mcp.md#uploading-files).
- **MCP file tools** — `list_files` (newest first; optional `query` searches file names and extracted text, with snippets), `get_file` (images as image content scaled to 1568 px; PDFs and text as text, `max_chars` default 50000; others as metadata) and `delete_file`. The MCP surface is now 29 tools.
- **Config** — `GYPSUM_UPLOAD_MAX_MB` (default 20, per file, max 10 files per request) and `GYPSUM_IMAGE_MAX_PX` (default 2048). Helm values `uploads.maxMb` and `uploads.imageMaxPx`.

### Changed
- **Photo processing** — JPEG uploads are always re-encoded (EXIF orientation applied, EXIF including GPS dropped) and JPEG/PNG are scaled to a longest side of `GYPSUM_IMAGE_MAX_PX`. Set it to `0` to store images unchanged. Other formats are untouched.
- The upload size limit for images is now `GYPSUM_UPLOAD_MAX_MB` (20 MB) instead of a fixed 10 MB.
- The MCP formatting guide (in `create_page` and `edit_page`) mentions `[label](/files/x.pdf)` links and `create_upload_link`.

### Notes
- Authelia or any auth proxy: bypassing `^/upload/.*$` is optional. Without it, upload links work when the browser that opens them is logged in. See [Authentication](docs/authentication.md).
- A reverse proxy must allow request bodies of at least `GYPSUM_UPLOAD_MAX_MB`; on ingress-nginx set `nginx.ingress.kubernetes.io/proxy-body-size`.
- New dependencies: `github.com/ledongthuc/pdf` (PDF text) and `golang.org/x/image` (scaling, WebP decode).

## v0.54.1

### Changed
- **Embedding task prefixes** — semantic search now adds the prefix each embedding model was trained for, picked by a case-insensitive match on `GYPSUM_EMBED_MODEL`: `embeddinggemma` (query `task: search result | query: `), `qwen3-embedding` (query `Instruct: ...` retrieval instruction) and `nomic-embed-text` (`search_query: ` for queries, `search_document: ` for pages). Other models get no prefix. On the gypsum docs with 28 English and Swedish queries, the right section ranked first more often: embeddinggemma 18 to 21, qwen3-embedding-0.6B 12 to 14, nomic-embed-text 11 to 14. See [Configuration → Semantic Search](docs/configuration.md#semantic-search).

### Notes
- `nomic-embed-text` users: the document prefix changes the stored hash, so all pages are re-embedded once after the upgrade. Gemma and Qwen only change the query side and do not re-embed.

## v0.54.0

### Added
- **Semantic search** — optional search by meaning, next to full-text search. Pages and skills are chunked at headings and embedded through any OpenAI-compatible `/embeddings` API (Ollama, OpenAI, llama.cpp, ...); vectors are stored in `gypsum.db`, never in git. Configured with `GYPSUM_EMBED_URL`, `GYPSUM_EMBED_MODEL`, `GYPSUM_EMBED_API_KEY`. The web search box, and the `search_pages`, `search_skills` and `suggest_page_location` MCP tools, blend full-text (FTS5/BM25) ranking with the top 20 vector hits via Reciprocal Rank Fusion. Indexing runs in the background at startup (the server comes online immediately), on save/delete, and after a git pull; unchanged documents are skipped and changing the model re-embeds everything. If the embeddings endpoint is down, search falls back to full-text only and indexing retries with a growing delay (30s up to 10 minutes). `{{secure...}}` blocks are stripped before embedding, and notes and secrets are never embedded. Multilingual models work across languages. See [Configuration → Semantic Search](docs/configuration.md#semantic-search).
- **Embeddings server in the Helm chart** — `embed.server.enabled=true` deploys a CPU-only llama.cpp server (`ghcr.io/ggml-org/llama.cpp:server-v0.5.0`) as its own Deployment and Service (`<release>-gypsum-embed`) and points gypsum at it. `embed.server.model` picks the Hugging Face GGUF model to download, defaulting to the multilingual `ggml-org/embeddinggemma-300M-GGUF:Q8_0`. `embed.url`/`embed.model`/`embed.existingSecret` wire gypsum to an external embeddings API instead. README and [Helm → Choosing a model](docs/helm.md#choosing-a-model) have measured size/RAM/speed for small, medium and large models. See [Helm → Semantic search](docs/helm.md#semantic-search).
- **MCP commit authors** — every MCP write is now committed to git under the calling client's name, taken from `clientInfo` (legacy clients: from `initialize`, stored per session; modern clients: per-request `_meta`), e.g. `claude-code (MCP)`. A client that sends no name is committed as `MCP`. Shows up in page history. See [MCP Server → Commit Authors](docs/mcp.md#commit-authors).

### Changed
- **`search_skills`** still returns the full skill when exactly one match is found, but now only counts full-text matches for that check — semantic-only hits are excluded.
- The `search_pages` and `search_skills` MCP tool descriptions now mention semantic search.

### Notes
- Semantic search is off by default; opt in with `GYPSUM_EMBED_URL`/`GYPSUM_EMBED_MODEL` or `embed.server.enabled=true` in the Helm chart.
- The chart's embeddings server downloads its model from Hugging Face on every pod start, so it needs outbound HTTPS.
- Page and skill text is sent to the embeddings endpoint — use a self-hosted one (Ollama, llama.cpp) if that content is private.
- `nomic-embed-text` (v1.5) is English-only; see the model tables in the README and docs/helm.md for multilingual alternatives.

## v0.53.1

### Changed
- **Dependency updates** — `golang.org/x/net` 0.58.0 → 0.59.0, `modernc.org/sqlite` 1.58.0 → 1.59.0.

## v0.53.0

### Added
- **Lightbox for images and diagrams** — clicking an image or a rendered Mermaid diagram inside a wiki page, a public shared page, or these docs shows it full screen; click anywhere or press Escape to close. An image that is also a link is left alone so the link still works. Diagrams are cloned with Mermaid's inline size removed and shown on a panel in the page surface colour so they read in dark mode. `web/static/lightbox.js`, loaded from `base.html` and `public.html`. See [Usage → Images](docs/usage.md).

### Changed
- **Public page width** — `/public/<token>` pages are wider: max-width 1200px, up from 820px.

## v0.52.1

### Changed
- **MCP diagram guidance** — the `create_page`/`edit_page` tool descriptions and the `server/discover` server instructions now mention Mermaid diagrams (added in v0.52.0), so an MCP client knows to fence a `mermaid` block instead of drawing ASCII art.

## v0.52.0

### Added
- **Mermaid diagrams** — a fenced code block tagged `mermaid` renders as a diagram instead of highlighted code, on wiki pages, public shared pages (`/public/<token>`), and in these docs. `internal/wiki/markdown.go` extracts the block before goldmark runs (tracking fence delimiter and length, so wrapping an example in a longer fence shows `mermaid` syntax literally) and emits `<pre class="mermaid">` with the source HTML-escaped; `web/static/mermaid-init.js` renders it client-side. All Mermaid diagram types work (flowchart, sequenceDiagram, classDiagram, stateDiagram-v2, erDiagram, gantt, and more) — this is stock Mermaid 11.12.0. Diagrams follow the light/dark toggle and re-render when it is switched. The 2.7 MB bundle is vendored at `web/static/mermaid.min.js` and embedded in the binary like htmx and Alpine, but loaded lazily — only pages that actually contain a diagram fetch it. Mermaid runs with `securityLevel: "strict"`, so scripts and click handlers in labels are blocked; because rendering happens in the browser, the SVG never passes through the server's bluemonday sanitizer, so the public-page policy needed no SVG allowlist. A malformed diagram shows Mermaid's own error box in place without affecting other diagrams or the rest of the page. `make vendor-js` now also downloads Mermaid, pinned by `MERMAID_VERSION` in the Makefile. See [Usage → Diagrams](docs/usage.md).

### Changed
- **Dependencies** — `github.com/yuin/goldmark` 1.8.5 → 1.8.6, `modernc.org/sqlite` 1.55.0 → 1.58.0, `golang.org/x/net` 0.55.0 → 0.58.0, and the Docker builder image `golang:1.25-alpine` → `golang:1.27-alpine`.

## v0.51.0

### Added
- **Secrets vault** — a new opinionated view at `/secrets` for credentials: a list of cards, each with a title, a preformatted secret, and optional description, link and picture. The filter box narrows the list as you type (in the browser — no query leaves the page); the eye reveals a secret in place for 60 seconds, the same hold as a secure field on a page, and the clipboard button copies it without showing it. Encryption is the existing browser-side AES-256-GCM/PBKDF2 used by `{{secure:...}}` blocks, so the server stores only ciphertext and never holds the key. Each card's tile is the image you name, else the picture the linked site nominates for itself (`og:image` → `twitter:image` → `apple-touch-icon` → its icon → `/favicon.ico`, fetched by the server and stored in the image library), else a two-letter mnemonic from the title on a title-hashed background. Secrets are plain markdown files in `data/repo/secrets/` (headers plus one encrypted block, mode `0600`) committed to git like any other content, and are deliberately not exposed over MCP. See [Secrets](docs/secrets.md).

## v0.50.0

### Added
- **MCP protocol revision 2026-07-28** — Gypsum now implements the current, stateless revision of the Model Context Protocol alongside the older handshake-based ones, on the same endpoint. Modern clients send their protocol version and capabilities in per-request `_meta` (no `initialize`, no session); the mandatory `server/discover` RPC reports supported versions and capabilities in one call; results carry `resultType`, a server-identifying `_meta` block, and `ttlMs`/`cacheScope` caching hints on `server/discover` and `tools/list`. The `MCP-Protocol-Version`, `Mcp-Method` and `Mcp-Name` request headers are validated against the request body (including the `=?base64?…?=` sentinel encoding), and modern protocol errors are returned with the required HTTP status and error codes — `-32020` header mismatch, `-32022` unsupported version, `-32601` unknown method on 404. See [MCP Server → Protocol Versions](docs/mcp.md).
- **Tool titles** — every MCP tool now advertises a human-readable `title` alongside its programmatic `name`, so connector UIs can display "Search Pages" rather than `search_pages`.
- **`GYPSUM_MCP_ALLOWED_ORIGINS`** — additional browser origins permitted to call `/mcp`. See [Configuration → Origin validation](docs/configuration.md).
- **Helm chart MCP settings** — a new `mcp` values block exposes `mcp.sections` (`GYPSUM_MCP_SECTIONS`, previously not settable through the chart at all, so restricting the tool surface required a manual env override) and `mcp.allowedOrigins` (`GYPSUM_MCP_ALLOWED_ORIGINS`). Both accept a YAML list or a comma-separated string, and both default to unset, preserving current behavior. See [Helm Chart → MCP](docs/helm.md).

### Changed
- **Origin validation on `/mcp`** — the endpoint no longer answers every origin with `Access-Control-Allow-Origin: *`. Requests carrying a disallowed `Origin` header are rejected with HTTP 403, as the MCP transport spec requires to prevent DNS rebinding; permitted cross-origin requests get their own origin echoed back. `GYPSUM_EXTERNAL_URL` and loopback are allowed by default, and requests without an `Origin` header — Claude's remote connector, `mcp-proxy`, curl — are unaffected. Browser-based clients served from another origin must now be listed in `GYPSUM_MCP_ALLOWED_ORIGINS`, or set it to `*` to restore the previous behavior.
- **Legacy protocol version negotiation** — `initialize` now echoes back the revision the client requested when it is one Gypsum supports (`2025-11-25`, `2025-06-18`, `2025-03-26`, `2024-11-05`) instead of always answering `2025-03-26`.
- **Parameterless tool schemas** — tools that take no arguments now declare `{"type":"object","additionalProperties":false}`, the form the spec recommends, so stray arguments are rejected rather than silently ignored.
- **`mcp-proxy`** — derives and sends the request metadata headers required by the 2026-07-28 transport from each JSON-RPC message, sends the required `Accept` header, and relays JSON-RPC error responses that arrive with a 4xx status to the client instead of dropping them to stderr, so stdio clients can negotiate protocol versions through the proxy.
- **Git subprocess deadlines are per-committer** — the fetch/push, local-command and pipe-close timeouts introduced in v0.49.3 moved from mutable package-level variables onto `GitAutoCommitter`, so a test shrinking them can no longer race another committer. No change to the timeout values or to runtime behavior.
- **Dependencies** — `github.com/yuin/goldmark` 1.8.4 → 1.8.5, `modernc.org/sqlite` 1.53.0 → 1.55.0, and `actions/setup-go` 6 → 7 in CI.

### Fixed
- **Stale MCP section documentation** — the tool-section table in [Configuration](docs/configuration.md) still listed the tools consolidated away in v0.47.0 (`get_recent_pages`, `get_favorites`, `what_links_here`, `create_page_from_mediawiki`, `edit_page_from_mediawiki`) and omitted the `notes` section entirely.

## v0.49.3

### Fixed
- **Git processes accumulating until `cannot fork()`** — three remaining leaks after v0.41.1. (1) When a git command hit its timeout, only the `git` process itself was killed; the helpers it forked (`git-remote-https`, `ssh`, credential helpers) kept running, were reparented to PID 1, and never exited. Git commands now run in their own process group and the whole group is killed on timeout and swept after every run. (2) The server runs as PID 1 in the container image and, being a plain Go binary, never reaped those orphans — so each one lingered as a zombie forever. The image now runs [tini](https://github.com/krallin/tini) as PID 1. (3) Read-only git commands behind the history, diff and revision endpoints (HTTP and MCP) had no timeout and no concurrency limit, so a burst of requests forked an unbounded number of `git log` / `git show` processes; they are now capped at 4 concurrent processes with a 30s timeout. Git is additionally forced non-interactive (`GIT_TERMINAL_PROMPT=0`, no askpass, batch-mode SSH, HTTP low-speed abort) so it fails fast instead of hanging until a timeout kills it. See [Configuration → Git Execution](docs/configuration.md) and [Docker → Process Model](docs/docker.md).

## v0.49.2

### Fixed
- **Git sync banner shown on every page** — the red "Git sync is failing" banner introduced in v0.49.0 had a CSS specificity bug (`.git-status-banner { display: flex }` overrode its `hidden` attribute), so it appeared under the top bar at all times, not just on sync failure. The banner is removed; the git sync status (including the sanitized error message on failure, or the last-synced time when healthy) is now conveyed entirely by the top-bar status dot's hover text. See [Usage → Git Sync Status](docs/usage.md).

## v0.49.1

### Changed
- **Debug tooling in the runtime container image** — the Docker image now installs `bash`, `curl`, and `nano` alongside the existing `git` and `ca-certificates`, so you can `docker exec -it <container> bash` into a running container for basic troubleshooting (shell, HTTP client, editor). See [Docker → Debugging](docs/docker.md).

## v0.49.0

### Added
- **Git sync status indicator** — when a git remote is configured, the top bar now shows a colored status dot next to the 🔒 icon: **green** when the last fetch/push succeeded, **amber (pulsing)** while a sync is in flight, and **red** when a fetch or push is failing. On failure a red warning banner also drops under the top bar with the error message, so unreachable-remote / bad-credential problems (e.g. `git fetch failed`) are visible in the UI instead of only the logs. The indicator is hidden when no remote is configured. Backed by a new `GET /git-status` JSON endpoint the page polls every 15s; error messages are credential-sanitized. See [Usage → Git Sync Status](docs/usage.md).

## v0.48.0

### Added
- **Quick Notes board** — a new whiteboard-style `/notes` view of short, sticky-note jottings (a middle ground between a wiki page and a to-do). Every note is always editable: open the page and start typing. Notes flow into a responsive card grid, and each card's color is derived by hashing its title so a note keeps a stable color. Linked from the sidebar as **Quick Notes**. See [Quick Notes](docs/notes.md).
- **Autosave with git history** — note edits save automatically ~2s after you stop typing (and immediately on blur / tab switch), each committed to git as `wiki: update note <id>`. Notes are stored as plain markdown under `notes/` (active) and `notes/archive/` (archived), so they stay readable and diffable in the repo. The first line of a note is its title; the id is a creation timestamp, so autosave never renames a file.
- **Archive lifecycle** — notes can be archived (moved off the board but kept in git and searchable) and restored, in addition to permanent delete.
- **`notes` MCP section (6 tools)** — `list_notes` (with optional full-text `query` and `include_archived`), `get_note`, `create_note`, `edit_note` (same edit modes as `edit_page`), `archive_note` (with `restore`), and `delete_note`. Notes are full-text indexed via FTS5 alongside pages and skills.

### Notes
- The MCP tool surface grows from 19 to 25 tools with the new `notes` section. Existing tools are unchanged. The `notes` section is enabled by default; add or omit it via `GYPSUM_MCP_SECTIONS` (default is now `read,edit,delete,skills,notes`).

## v0.47.1

### Changed
- **Documentation synced with the v0.47.0 MCP surface** — the built-in `docs/mcp.md` tool reference now lists the actual 19 tools (grouped by section, with the new parameters), drops the five removed tools, and adds `suggest_page_location`. `README.md` gets the same fix.
- **Docs-maintenance rule** — `CLAUDE.md` now requires updating the built-in `docs/` whenever the API/tool surface changes or for any change that isn't a straight patch.

## v0.47.0

### Added
- **`suggest_page_location` MCP tool** — given a working title (and optional keywords), returns a ranked list of existing pages that would make good parents to link a new page from, combining full-text relevance with link-graph position (hub/index pages are favored). Each suggestion includes the outgoing/backlink counts, the headings that already contain links (good insertion points), and a few sample links — so an agent can decide where a page belongs without listing and reading candidate pages.
- **`create_page` gains `link_from` (+ `link_section`)** — atomically add a `[[link]]` to the new page from a parent page (optionally under a named heading), so the "every page must be linked from a parent" convention is enforced in one call instead of a follow-up `edit_page`. A missing parent is reported as a note rather than failing the create.
- **`get_page` gains `include_links`** — append the page's outgoing links and backlinks after the content, so you can understand where a page sits in the wiki in a single read.
- **`link_graph` scoped modes** — `format: tree` renders an indented outline from favorites/Home; `slug` (+ `depth`) returns just the neighborhood subgraph around a page; `orphans_only` lists pages with no backlinks. Prefer these over fetching the full map on large wikis.

### Changed
- **`list_pages` absorbs `get_recent_pages` and `get_favorites`** — pass `sort: recent` (results include a `modified` timestamp), `favorites_only: true`, or `limit`. The two standalone tools are removed.
- **`page_links` absorbs `what_links_here`** — one tool with `direction: out | in | both` (default `both`) returns outgoing links and/or backlinks. `what_links_here` is removed.
- **MediaWiki import folded into `create_page`/`edit_page`** — pass `format: mediawiki` with wikitext in `content`. The standalone `create_page_from_mediawiki` and `edit_page_from_mediawiki` tools are removed.
- **`search_pages` is leaner and more informative** — results are de-duplicated across multiple queries, capped by a new `limit` (default 10), and annotated with each page's outgoing/backlink counts so hub pages stand out. `search_skills` also accepts `limit`.

### Notes
- The MCP tool surface drops from 23 to 19 tools. This is a breaking change for connectors that call the removed tool names (`get_recent_pages`, `get_favorites`, `what_links_here`, `create_page_from_mediawiki`, `edit_page_from_mediawiki`) — use the consolidated equivalents above. The section-based enable/disable model (read/edit/delete/skills) is unchanged.

## v0.46.0

### Added
- **PBKDF2 key derivation for secure fields** — new `{{secure_aes2:...}}` blocks derive their AES-256-GCM key with PBKDF2-HMAC-SHA256 (600,000 iterations) over the passphrase and a per-deployment salt, replacing the unsalted single-SHA-256 KDF. Encryption and decryption still happen entirely in the browser. Legacy `{{secure_aes:...}}` blocks (including pages from ≤ 0.42.x that used `GYPSUM_SECRET_KEY`) keep decrypting with the same passphrase — no migration required — and editing a page upgrades all of its secure blocks to `secure_aes2`.
- **`GYPSUM_SECURE_SALT`** — base64 PBKDF2 salt served to the browser. If unset, a random salt is generated on first run and persisted in `gypsum.db` so it stays stable across restarts. The salt is not secret; it ensures two deployments derive different keys from the same passphrase.
- **Helm salt generation** — the pre-install hook now also generates a random salt into a `<release>-gypsum-secure` Secret when neither `secureSalt.value` nor `secureSalt.existingSecret` is set, and wires `GYPSUM_SECURE_SALT` into the deployment.

### Changed
- **`gypsum re-encrypt` is salt-aware** — it now decrypts both legacy `secure_aes` (with `-old-key`) and `secure_aes2` (with `-old-key` + `-old-salt`) and re-encrypts everything to `secure_aes2` under `-new-key` and the now-required `-new-salt`. This is the bulk migration path from the old KDF to PBKDF2.

### Notes
- After upgrading, returning users re-enter their passphrase once: the new salt means the cached SHA-256 key cannot derive the PBKDF2 key. Existing encrypted blocks remain readable immediately; the next save or new secret prompts a one-time unlock, then the derived keys are cached again.

## v0.45.3

### Security
- **Public share pages are HTML-sanitized** — `/public/{token}` (and `/docs/`) output now passes through a bluemonday sanitizer, so author-supplied raw HTML/JS in a shared page can no longer execute for anonymous visitors. Authenticated pages still render raw HTML as before. Sized images, syntax-highlighting classes, heading anchors, and task-list checkboxes are preserved.
- **Image-size macro escapes its attributes** — `![alt|500](url)` no longer allows breaking out of the generated `<img>` tag via quotes in the alt text, and `javascript:`/`data:` URLs leave the macro unexpanded.
- **`/docs/{slug}` rejects path separators and `..`** — defense-in-depth guard on top of the ServeMux path cleaning.
- **Baseline security headers** — every response now carries `X-Content-Type-Options: nosniff`, `X-Frame-Options: SAMEORIGIN`, and `Referrer-Policy: strict-origin-when-cross-origin`. HSTS and CSP remain the reverse proxy's responsibility.

## v0.45.2

### Fixed
- **Stale git lock recovery** — if a git process was killed mid-write (timeout, OOM, SIGTERM) and left `.git/index.lock` behind, every subsequent auto-commit would fail. The committer now detects the lock-contention error, removes the stale lock, and retries the command once. Safe because Gypsum is the sole git user of the data repo and index-mutating operations are serialised internally.

## v0.45.1

### Changed
- **Smaller binaries** — the Makefile and Dockerfile now build with `-trimpath -ldflags="-s -w"`, stripping DWARF debug info and the symbol table. The `gypsum` binary drops from ~24 MB to ~17 MB (-29 %). Panic stack traces are unaffected (Go's `.gopclntab` still resolves function names); only `dlv`/`gdb` source-level debugging needs an unstripped build.

## v0.45.0

### Changed
- **`rekey` renamed to `re-encrypt`** — the passphrase-rotation CLI is now `gypsum re-encrypt -dir <pages-dir> -old-key <old> -new-key <new> [-dry-run]`. The function name (`RunReencrypt`), file (`internal/wiki/reencrypt.go`), and flag-set name follow the same rename. Behaviour and flags are unchanged.

### Removed
- **Standalone `rekey` binary and Docker symlink** — `cmd/rekey/` is gone, the Makefile no longer builds `bin/rekey[.exe]`, and the Docker image no longer ships the `rekey → gypsum` symlink. Use `gypsum re-encrypt ...` instead; in containers, `docker exec <ctr> gypsum re-encrypt ...`.

## v0.44.0

### Changed
- **Web assets embedded in the binary** — HTML templates and static JS/CSS (`web/templates/`, `web/static/`) are now compiled into the `gypsum` binary via `//go:embed`. The server no longer reads them from disk at runtime, so the `web/` directory is not needed alongside the binary. The Docker image drops `COPY web /app/web`; deployments that bind-mount or override `web/` will need to be adjusted.

## v0.43.2

### Fixed
- **Editor save with secure blocks** — saving a page with `{{secure:...}}` blocks could land on the diff-preview page instead of saving when the "Show diff" preference was set, because the post-encryption resubmit re-fired listener chains in unintended order. The encryption path now calls `form.submit()` directly (bypassing listeners) and replicates the showdiff hidden-input logic inline, so a save click always saves whether or not the diff toggle is on.

## v0.43.1

### Changed
- **`rekey` is now a subcommand of the gypsum binary** — the rekey CLI logic moved into `internal/wiki/rekey.go` and the gypsum binary dispatches when invoked as `rekey` (via symlink) or as `gypsum rekey ...`. The Docker image now ships a single binary plus a `rekey → gypsum` symlink, dropping ~16 MB. `go run ./cmd/rekey` still works locally; existing usage (`rekey -dir ... -old-key ... -new-key ...`) is unchanged.
- **Binaries live in `/usr/local/bin/`** — both `gypsum` and `rekey` are now on the default `$PATH` inside the container. `docker exec <ctr> rekey ...` works without an absolute path.

## v0.43.0

### Changed
- **Client-side encryption for secure fields** — `{{secure:...}}` blocks are now encrypted and decrypted entirely in the browser using WebCrypto AES-256-GCM. The server no longer holds the encryption passphrase, never sees plaintext, and stores only ciphertext. A new top-bar 🔒 button opens an unlock dialog where the passphrase is entered; tick "Remember on this device" to persist the SHA-256-derived key in `localStorage`. The wire format and key-derivation function are unchanged, so existing pages decrypt with the same passphrase you previously set in `GYPSUM_SECRET_KEY`.
- **Logged template parse errors** — `parseTemplates` now logs html/template parse failures instead of silently dropping the template. A new regression test (`TestRealTemplatesParse`) walks every page template against the real `web/templates/` directory so stray `{{` in script blocks fail at test time rather than at render time.

### Removed
- **`GYPSUM_SECRET_KEY` env var** — no longer read or required. Drop it from your `docker-compose.yaml`, Helm values, and any other deployment manifests after upgrading. The corresponding Helm chart values (`gypsum.secretKey`, `gypsum.existingSecret`), the auto-generated encryption Secret, and the `secret.yaml` template are gone; the `secret-generate-hook` Job now only generates an OAuth password when needed.
- **`/secure-inline/unlock` endpoint** — the server-side decrypt route is gone. Inline reveal and copy actions in the page view now decrypt locally via the unlocked browser key.

### Migration
1. Upgrade to v0.43.0.
2. Open the wiki, click the 🔒 button in the top bar, paste your old `GYPSUM_SECRET_KEY` value, tick "Remember on this device", and Unlock.
3. Drop `GYPSUM_SECRET_KEY` from your env / compose file / Helm values.

The `rekey` CLI tool is unchanged and still available if you need to rotate the passphrase across stored pages.

## v0.42.0

### Added
- **Debounced git push** — bursts of MCP edits now coalesce into a single push after the burst settles, instead of one push per commit. Configurable via `GYPSUM_GIT_PUSH_DELAY` (default `30s`; set to `0` to restore immediate push). Local commits remain per-edit so git history stays granular. On shutdown any pending push is flushed synchronously so no commits are lost.

### Changed
- **Periodic pull folds pending pushes** — when the periodic pull ticker fires while a debounced push is queued, the two are combined into a single locked pull+push cycle so they never duplicate git work back-to-back.

## v0.41.1

### Fixed
- **Defunct git processes when remote is unreachable** — git subprocesses (e.g. `ssh`, `git-remote-https`) that outlive their parent `git fetch`/`git push` process kept the stdout/stderr pipe open, preventing Go from calling `Wait()` and leaving the parent as a zombie. Fixed by adding a 2-minute timeout to all git operations and setting `WaitDelay` so Go force-closes the pipe and reaps the process if a grandchild lingers after the git process exits.
- **Sync goroutine accumulation under write bursts** — each page save spawned a new goroutine that queued up waiting for the git mutex. Many pending saves produced a backlog of goroutines, each eventually doing a redundant pull+push cycle. Replaced with a single long-lived sync worker goroutine and a buffered channel so concurrent saves coalesce into at most one queued sync.

## v0.41.0

### Added
- **Interactive task-list checkboxes** — clicking a checkbox on any wiki page toggles it immediately, writing the change back to the page source without a full page edit.

### Fixed
- **Backslash escape inside code spans** — `\[[Page]]`, `\{{secure_aes:…}}`, and `\{{secure:…}}` inside backtick code spans and fenced blocks now render without the leading backslash, consistent with the escape behaviour outside code.
- **`\{{secure:…}}` escape was not preserved across saves** — the backslash was previously stripped from storage on first save, causing the content to be encrypted on the next save. It is now kept in storage so re-saving the page is idempotent.

## v0.40.0

### Added
- **Backslash escaping** — prefix any Gypsum-specific syntax with `\` to render it literally: `\[[Page]]` displays as `[[Page]]` without creating a wiki link, `\{{secure:…}}` is stored as plain text without encrypting, and `\{{secure_aes:…}}` is displayed as-is without expanding the secure widget.
- **Seed skill** — fresh installs now include an example skill ("Writing Good Wiki Pages") loaded into `skills/` automatically, demonstrating the skill format and available features.

### Fixed
- **Code spans and fenced blocks suppress Gypsum processing** — wiki links and secure macros inside backtick code spans (`` `[[link]]` ``) and fenced code blocks are no longer resolved or expanded; they render as literal code as CommonMark requires.

## v0.39.0

### Added
- **Multi-level section support** — `get_page`, `get_skill`, `edit_page`, and `edit_skill` now recognise `##`, `###`, and deeper headings as section boundaries, not just `# `. Heading level is preserved on write. `sections_only` returns headings with their `#` prefix so the caller can see the structure.

### Fixed
- **Ambiguous section names** — if a section heading appears more than once in a page (e.g. two `## Budget` sections under different `#` headings), section-edit and section-get now return a clear error instead of silently affecting all matching sections. Use search-and-replace mode (`old_text`/`new_text`) to target a specific occurrence.

## v0.38.2

### Fixed
- **MCP tool annotations** — tools now include `readOnlyHint`/`destructiveHint` annotations so the Claude connector UI categorizes them correctly instead of showing everything under "Other Tools".

## v0.38.1

### Fixed
- **Header auth bypass for `/mcp`** — the header auth middleware now correctly excludes `/mcp` and all `/mcp/*` subpaths from enforcement (previously only `/mcp/external` was excluded). Updated Authelia example config accordingly.

## v0.38.0

### Added
- **Token-efficient MCP editing** — `edit_page` and `edit_skill` now support search-and-replace (`old_text`/`new_text`), section editing (`section`), and append mode (`append`) in addition to full page replacement. Small edits no longer require sending the entire page content.
- **Section-scoped reads** — `get_page` and `get_skill` accept an optional `section` parameter to return only a named `# heading` section, or `sections_only: true` to list section headings without content.

## v0.37.1

### Changed
- **MCP tool descriptions** — `get_page`, `get_skill`, `edit_page`, and `edit_skill` now explicitly instruct models to use `search_pages`/`search_skills` first when the exact slug is not known, instead of guessing.

## v0.37.0

### Added
- **`mcp-proxy auth` subcommand** — performs the PKCE OAuth flow non-interactively (no browser) and prints the access token to stdout. Use with `GYPSUM_TOKEN` in Claude Desktop's MCP JSON config or shell scripts: `mcp-proxy auth https://wiki.example.com --password=pass`.

### Changed
- **MCP requires OAuth** — `/mcp` and `/mcp/external` now both require OAuth authentication when OAuth is configured. If OAuth is not configured, the MCP endpoints are not registered at all.
- **Secure field pass-through** — `{{secure_aes:...}}` ciphertext is no longer redacted by the MCP layer. AI assistants receive the raw ciphertext and can round-trip pages with encrypted fields without corrupting them.
- **`/mcp/external` is an alias** — identical behaviour to `/mcp`; kept for backwards compatibility only.

## v0.36.5

### Changed
- **Internal refactoring** — split large source files into focused modules: `handlers.go` (1334 lines) split into six handler files, `mcp.go` (1181 lines) split into protocol/tools/implementations, and `store.go` search logic extracted to `store_search.go`. No behaviour changes.

## v0.36.4

### Changed
- **`search_skills` MCP description** — updated to document that full skill content is returned when exactly one match is found.

## v0.36.3

### Changed
- **`search_skills`** — when only one skill matches, returns the full skill content instead of a snippet summary.

## v0.36.2

### Fixed
- **New skill slug** — creating a new skill now derives the slug from the H1 heading in the content instead of always using "New_Skill".
- **New page slug** — creating a new page now derives the slug from the H1 heading in the content instead of keeping the placeholder slug.
- **New page dialog removed** — the title dialog before editing a new page is skipped; go directly to the editor and set the title via the H1 heading.

## v0.36.1

### Added
- **Skills documentation page** — dedicated `docs/skills.md` covering skill structure, MCP tools, automatic lookup with Claude Code, and tips.

### Changed
- **Sidebar** — skills section now shows only "All Skills" and "+ New Skill" instead of listing every individual skill.
- **MCP docs** — moved skills documentation out of `docs/mcp.md` into the new dedicated page to avoid duplication.

## v0.36.0

### Added
- **htmx + Alpine.js frontend** — vendored htmx 2.0.4 and Alpine.js 3.14.9 for declarative server interactions and client-side reactivity, replacing hand-rolled vanilla JS.
- **Live search** — search input now fetches results as you type (300ms debounce) via htmx partial responses.
- **Inline image delete** — deleting an image on the images page removes the table row without a full page reload.
- **`go vet` Makefile target** — `make vet` runs Go static analysis.
- **`make vendor-js`** — downloads pinned versions of htmx and Alpine.js into `web/static/`.

### Changed
- **Sidebar and theme toggle** — migrated from vanilla JS event listeners to Alpine.js directives.
- **Image picker modal** — open/close state managed by Alpine.js, image grid loaded via htmx HTML fragment instead of JSON fetch + DOM construction.
- **Encrypted field reveal** — click-to-reveal on secure fields now uses htmx (`hx-post`/`hx-swap`) instead of fetch + manual DOM manipulation; auto-relocks after 60 seconds.
- **Delete confirmations** — page, skill, and image delete buttons use `hx-confirm` and `hx-post` instead of hidden forms with `confirm()` + JS `submit()`.

## v0.35.0

### Added
- **Prometheus metrics server** — a dedicated metrics server (default `:9090`, configurable via `GYPSUM_METRICS_PORT`) exposes per-tool MCP usage metrics in Prometheus exposition format at `GET /metrics`: call counts, error counts, sent characters, and received characters.
- **Helm metrics support** — new `metrics` section in `values.yaml` (disabled by default) to expose the metrics port and optionally create a Prometheus `ServiceMonitor` for automatic scrape discovery.

## v0.34.1

### Removed
- **MCP duplicate-check on create** — removed the optional `query` parameter from `create_page` and `create_skill`. Multi-query search on `search_pages`/`search_skills` is unchanged.

## v0.34.0

### Added
- **MCP multi-query search** — `search_pages` and `search_skills` now accept an array of queries, returning results for multiple topics in a single call with per-query section headers.
- **MCP duplicate-check on create** — `create_page` and `create_skill` now accept an optional `query` parameter. If the search finds existing pages/skills, results are returned instead of creating — call again without `query` to force creation.

### Changed
- **MCP tool descriptions** — `list_pages` and `list_skills` now recommend using `search_pages`/`search_skills` instead of listing all items to find a specific one. `create_page` and `create_skill` guide AI assistants to use the `query` parameter before creating.

## v0.33.1

### Fixed
- **Skills directory auto-created** — `Save` now calls `MkdirAll` before writing, so the `skills/` folder is always created on first use even on pre-existing Docker volumes that predate the skills feature.
- **MCP tool descriptions** — clarified when to use page tools vs skill tools: `create_page`/`edit_page` now mention "document on my wiki" / "add a note to my wiki" as triggers; `create_skill`/`edit_skill`/`delete_skill` now say to only use them when the user explicitly says "skill".

## v0.33.0

### Added
- **MCP tool sections** — MCP tools are now categorized into `read`, `edit`, `delete`, and `skills` sections. Set `GYPSUM_MCP_SECTIONS` to a comma-separated list (e.g. `read,skills`) to control which tools are exposed to AI assistants. Defaults to all sections enabled.

## v0.32.0

### Added
- **Skills system** — new skill pages for storing procedural knowledge (build instructions, testing conventions, deployment steps). Skills live in a separate `skills/` directory, have tag-based discoverability, and are optimized for AI retrieval via MCP.
- **6 new MCP tools** — `list_skills`, `get_skill`, `create_skill`, `edit_skill`, `delete_skill`, `search_skills` with FTS5 tag-boosted search (tags weighted 15x over content).
- **Skills web UI** — skills section in sidebar, dedicated list/view/edit pages, tag display, and inclusion in the All Pages view.
- **Skills documentation** — added skills guide to the MCP docs page, including recommended structure and Claude Code auto-lookup instructions.

### Changed
- **Unified document storage** — pages and skills now share a single set of `Load`/`Save`/`Delete`/`List`/`Search` methods parameterized by `DocKind`, replacing duplicate implementations. Git commit/history methods similarly unified.

## v0.31.0

### Added
- **FTS5 full-text search** — search is now powered by a SQLite FTS5 index with BM25 ranking, replacing the previous filesystem scan. Results include highlighted context snippets showing where terms matched. The index is built on startup and updated incrementally on page save/delete.
- **Incremental reindex after git pull** — periodic pulls diff changed files and reindex only affected pages instead of rescanning the entire wiki.
- **MCP search context** — the `search_pages` MCP tool now returns context snippets around matched terms, giving AI assistants better visibility into where keywords appear on a page.

## v0.30.2

### Fixed
- **Docker build** — added `docs/` to `.dockerignore` allowlist so the built-in documentation section is included in container images.

## v0.30.1

### Added
- **Rekey CLI tool** — `rekey` command re-encrypts all `{{secure_aes:...}}` fields when rotating `GYPSUM_SECRET_KEY`. Supports `-dry-run` to preview changes.

## v0.30.0

### Added
- **Built-in documentation section** — markdown files in `docs/` are served read-only at `/docs/` with the same wiki styling. A "Documentation" section appears in the sidebar when docs are present. Secure fields are stripped from rendered output.

## v0.29.0

### Added
- **Print-friendly pages** — browser print renders only the page title and content, hiding the topbar, sidebar, tabs, and encrypted fields.
- **Documentation** — moved detailed docs (usage, authentication, MCP, Docker, Helm, configuration) into a `docs/` folder; README trimmed to a concise overview.

## v0.28.3

### Fixed
- **Checkbox rendering** — task list checkboxes (`- [x]` / `- [ ]`) no longer stretch to full width; the global `input { width: 100% }` rule now excludes checkboxes, and task list items get proper inline styling.

## v0.28.2

### Changed
- **Dependency updates** — bumped Alpine base image from 3.21 to 3.23, goldmark from 1.7.8 to 1.8.1, and GitHub Actions (`actions/checkout` v6, `docker/login-action` v4, `docker/metadata-action` v6, `docker/setup-buildx-action` v4, `azure/setup-helm` v5).

## v0.28.1

### Fixed
- **Build compatibility** — upgrade to Go 1.25 for modernc.org/sqlite compatibility.
- **Public page static assets** — bypass authentication for CSS/JS on public shared pages so they render correctly for anonymous visitors.

## v0.28.0

### Added
- **Public page sharing** — share any page publicly via a secret link. A new **Share** tab on every page lets you enable/disable sharing, copy the link, regenerate it, or revoke access. Public pages are rendered in a minimal read-only layout without sidebars, editing capabilities, or navigation links. Wiki links appear as plain text and encrypted `{{secure_aes:...}}` fields are stripped entirely.
- **SQLite database** — a `gypsum.db` SQLite database in `data/` stores share links and OAuth tokens. Replaces the previous `oauth_tokens.json` file (existing tokens are automatically migrated on first startup).

### Changed
- **OAuth token storage** — tokens are now persisted in SQLite instead of a JSON file. The migration is automatic and transparent.

## v0.27.0

### Changed
- **Data directory restructure** — the git repository now lives in `data/repo/` instead of directly in `data/`. Pages and images are stored under `data/repo/pages/` and `data/repo/images/`, while `oauth_tokens.json` remains in `data/` outside the git working tree. This fixes a bug where `git stash --include-untracked` during remote sync could remove or corrupt the OAuth tokens file, causing authenticated sessions to be lost.

### Fixed
- **OAuth tokens lost after git sync** — `oauth_tokens.json` was inside the git working directory and could be stashed/removed during `pullRebase()` operations. Moving it outside the repo directory prevents git from interfering with token persistence.

### Migration
- The Helm chart includes an init container that automatically migrates existing installations from the flat `data/` layout to the new `data/repo/` layout. No manual steps required.

## v0.26.0

### Added
- **Dedicated health-probe server** — a separate HTTP server on port 9091 (configurable via `GYPSUM_PROBE_PORT`) serves `/healthz` and `/readyz` endpoints without authentication middleware. Kubernetes liveness and readiness probes now work correctly when header-based authentication is enabled.

## v0.25.0

### Added
- **Header-based authentication** — optional reverse proxy auth via `GYPSUM_AUTH_USER_HEADER` (e.g. `Remote-User`). When enabled, all requests except OAuth endpoints require the header to be present. An optional `GYPSUM_AUTH_REQUIRED_GROUP` enforces group membership via a configurable group header. The authenticated username is used as the git commit author.

## v0.24.0

### Changed
- **Removed MCP `upload_image` tool** — MCP's JSON-only transport makes image upload impractical for AI assistants (Claude can't produce base64 data, and URL fetching is unreliable). Use the wiki UI for image uploads instead.

## v0.23.0

### Changed
- **MCP `upload_image` supports URL download** — the tool now accepts a `url` parameter as an alternative to `data` (base64). When given a URL, the server downloads the image directly, which is more reliable for AI assistants like Claude that struggle with large base64 payloads.

## v0.22.1

### Added
- **Helm: `git.existingSecret`** — reference a pre-existing Kubernetes Secret for git credentials instead of putting passwords/tokens in values. Keys in the secret (`password`, `token`) are optional when using `existingSecret`.

## v0.22.0

### Added
- **MCP tool: `upload_image`** — upload images to the wiki via MCP by providing base64-encoded data and a filename. Validates file extension and MIME type, generates unique filenames, and returns the markdown reference for use in pages. Supports PNG, JPG, JPEG, GIF, WEBP, and SVG (max 10 MB).

## v0.21.0

### Added
- **Recent Edits page** — new `/recent-edits` route showing all wiki edits in reverse chronological order, sourced from git history. Displays page name, revision, date, author, and commit message. Paginated at 50 entries per page. Accessible from the sidebar navigation.

## v0.20.0

### Added
- **Graceful shutdown** — the server now handles SIGINT/SIGTERM signals, drains in-flight requests (10 s timeout), and stops background goroutines (periodic git pull) before exiting.
- **Rate limiting** — per-IP token-bucket rate limiting on MCP endpoints (30 req/s) and OAuth endpoints (5 req/s) to prevent brute-force and abuse.
- **Access logging** — every HTTP request is logged with method, path, status code, and duration.
- **Image upload MIME validation** — uploaded files are now verified with `http.DetectContentType` in addition to the file-extension check, preventing non-image files from being stored with image extensions.

### Fixed
- **Empty `handlers_test.go`** — removed the placeholder file.
- **MediaWiki regex recompilation** — all 24 regexes in `ConvertMediaWikiToMarkdown` are now compiled once at package level instead of on every call.
- **Duplicate `secureAesMacro` regex** — `markdown.go` now shares the single regex defined in `secure.go`.
- **Git credential URL encoding** — `injectAuth` now URL-encodes tokens and passwords so special characters (`@`, `/`, etc.) don't break the remote URL.
- **Dead code in `ValidateContent`** — removed unused `unknownTagRe`, `anyDoubleBraceClose` regexes and a no-op code block.

## v0.19.2

### Fixed
- **Markdown table styling** — tables in wiki content now render with borders, left-aligned headers, and proper padding instead of the browser's unstyled default.

## v0.19.1

### Fixed
- **OAuth token persistence** — access tokens are now persisted to `data/oauth_tokens.json` so they survive server restarts. Previously all tokens were in-memory only, causing MCP clients like Claude to lose their connection on restart and fail to reconnect.

## v0.19.0

### Added
- **Relevance-ranked search** — search queries are split into individual terms (stripping punctuation like `&`), each matched independently against page titles and content. Prefix matching works, so "lösen" finds "lösenord" and "kube" finds "kubernetes". Results are scored by relevance: title matches rank higher than content matches, and pages matching all terms get a bonus. Results are sorted by score instead of alphabetically.

### Fixed
- **Git rebase with unstaged changes** — `pullRebase` now stashes uncommitted changes before rebasing and restores them after, preventing the "cannot rebase: You have unstaged changes" error during periodic pulls or sync.

## v0.18.4

### Added
- **Dynamic Client Registration** — added `POST /oauth/register` endpoint (RFC 7591) so MCP clients like Claude can register automatically during the OAuth discovery flow.

### Changed
- **Removed `client_id` validation** — the authorize and token endpoints no longer validate `client_id`. Since all access is gated by the password login and PKCE, the static `GYPSUM_OAUTH_CLIENT_ID` env var and Helm `oauth.clientId` value have been removed.

### Fixed
- **OAuth flow with Claude** — Claude's MCP connector requires Dynamic Client Registration to complete the OAuth handshake. Without `/oauth/register`, the flow failed before reaching the login page.

## v0.18.2

### Added
- **Auto-generated OAuth password** — when `oauth.enabled` is true and no `oauth.password` or `oauth.existingSecret` is set, the pre-install hook generates a random 32-character password automatically (same pattern as the encryption key).

## v0.18.1

### Added
- **Helm chart OAuth support** — added `oauth.*` values for configuring the OAuth-protected `/mcp/external` endpoint via the Helm chart (`oauth.enabled`, `oauth.password`, `oauth.externalUrl`, `oauth.clientId`, `oauth.tokenTtl`, `oauth.existingSecret`). OAuth password is stored in a Kubernetes Secret.

### Changed
- **Helm chart appVersion** — updated from `0.1.1` to `0.18.0` to match the current application version; chart version bumped to `0.2.0`.

## v0.18.0

### Added
- **External MCP endpoint with OAuth** — new `/mcp/external` route protected by a built-in OAuth 2.0 Authorization Server (Authorization Code + PKCE, S256). Enables secure internet-facing access from Claude's remote MCP connector without relying solely on a reverse proxy like Authelia. Enabled via `GYPSUM_OAUTH_ENABLED=true` with `GYPSUM_OAUTH_PASSWORD` and `GYPSUM_EXTERNAL_URL`.
- **Secure field redaction on external endpoint** — `{{secure_aes:...}}` encrypted fields are replaced with `[encrypted field]` in all read results (`get_page`, `get_page_revision`, `search_pages`) from `/mcp/external`. Pages that contain encrypted fields cannot be edited via the external endpoint; edits must go through the local wiki UI or the internal `/mcp` endpoint.
- **OAuth discovery documents** — `GET /.well-known/oauth-protected-resource` and `GET /.well-known/oauth-authorization-server` served when OAuth is enabled, following RFC 8414 and the MCP 2025-03-26 spec.

## v0.17.2

### Changed
- **Secure field copy button** — the clipboard copy button now appears permanently next to encrypted fields, allowing copying the plaintext without revealing it visually.

## v0.17.1

### Added
- **Delete page button** — edit page now has a "Delete" button (with confirmation prompt) to delete pages from the web UI.

### Fixed
- **Page deletion not committed to git** — deleting a page (via MCP or web UI) now properly commits the removal to git, keeping the repository in sync.

## v0.17.0

### Added
- **MediaWiki import** — paste MediaWiki wikitext into the editor via the "Import MediaWiki" button; converts headings, bold/italic, `<syntaxhighlight>`/`<source>`/`<pre>`/`<nowiki>`/`<code>` tags, lists, tables, wiki links, external links, and space-prefixed preformatted lines to Markdown automatically.
- **MCP tool: `create_page_from_mediawiki`** — create a wiki page from MediaWiki wikitext via MCP (for bulk import workflows).
- **MCP tool: `edit_page_from_mediawiki`** — update an existing page from MediaWiki wikitext via MCP.

## v0.16.1

### Fixed
- **Link graph empty page** — fixed null JSON arrays for pages without links, added loading indicator, CDN error fallback, and empty-state message.

## v0.16.0

### Added
- **Link graph page** — interactive force-directed graph visualization at `/graph` (sidebar link: "Link Graph") showing how all wiki pages connect via `[[wiki links]]`. Uses vis-network. Missing pages shown in red; double-click a node to navigate.
- **MCP tool: `page_links`** — get all outgoing wiki links from a page.
- **MCP tool: `what_links_here`** — find all pages that link to a given page (backlinks). Flags orphaned pages with no parents.
- **MCP tool: `link_graph`** — get the full wiki link graph as a page→links map.

### Changed
- **MCP descriptions** — `create_page` now instructs to always link new pages from a parent page; `edit_page` reminds to ensure linked pages exist.

## v0.15.1

### Fixed
- **MCP proxy double newline** — fixed duplicate trailing newline in proxied responses that caused "Unexpected end of JSON input" errors in Claude Desktop.

## v0.15.0

### Added
- **MCP proxy binary** — standalone `mcp-proxy` executable that bridges stdio to a remote Gypsum `/mcp` endpoint, enabling Claude Desktop integration via the `command` connector. Windows binary built by default.

### Changed
- **Windows build** — `make build` now also produces `gypsum.exe` and `mcp-proxy.exe` for Windows/amd64.
- **Removed embedded stdio MCP** — the `mcp-stdio` subcommand is replaced by the separate `mcp-proxy` binary.

## v0.14.1

### Fixed
- **MCP CORS headers** — added CORS support and OPTIONS preflight handling so Claude's remote MCP connector can connect successfully.

## v0.14.0

### Added
- **MCP server** — built-in MCP (Model Context Protocol) endpoint at `/mcp` using Streamable HTTP transport, allowing AI assistants like Claude to list, read, create, edit, delete, and search pages, manage images, browse favorites, and view page history. Connect from Claude using a remote MCP custom connector pointed at your wiki URL.

## v0.13.0

### Added
- **Revision comparison** — the History tab now has "Old" and "New" radio buttons for selecting two revisions; click **Compare Selected** to view a colorized unified diff between them, using the same diff viewer as the editor preview.

## v0.12.0

### Added
- **H1 title as page title** — if a page's content begins with a level-1 heading (`# My Title`), that heading is used as the browser tab title and the page-title area instead of the slug-derived name. The heading is not rendered a second time in the page body.
- **New pages pre-populated with H1 heading** — when a new page is created (either from a `[[wiki link]]` or the **+ New Page** form), the editor is pre-populated with a `# Proper Title` heading that preserves characters stripped from the URL slug (e.g. `# Tokens & Lösenord` for a link written as `[[ Tokens & Lösenord ]]`).

## v0.11.0

### Added
- **Table editor** — a new **Insert Table** / **Edit Table** button in the editor toolbar opens a visual table editor modal. When the cursor is inside an existing GFM table the button reads "Edit Table" and pre-populates the editor with the current table; otherwise it inserts a new table. Columns support left/center/right alignment, and rows/columns can be added or deleted. Applying serializes the table with aligned columns back into the editor.

## v0.10.0

### Added
- **Image picker** — a new **Images** button in the editor toolbar opens a modal showing all uploaded images as thumbnails; click any image to insert it at the cursor position. The modal also has an "Upload new…" button for uploading directly from the picker.
- **Drag-and-drop image upload** — drag an image file onto the editor textarea to upload and insert it. A dashed-border highlight appears while dragging.
- **Filename-aware image names** — uploaded images are stored with a slug derived from the original filename (e.g. `freddie-mercury-20260228-a1b2c3d4.jpg`); screenshots and generic pastes fall back to a date-only name. The markdown alt text is also derived from the original filename.

## v0.9.0

### Added
- **Dark/light theme** — a toggle button in the top bar switches between dark and light mode; the preference is persisted in `localStorage`.
- **Dark-mode code highlighting** — syntax highlighting now uses the github (light) and github-dark themes via CSS classes, switching automatically with the theme toggle. Previously hardcoded inline styles caused code blocks to always render with a white background.

### Changed
- **Compact topbar** — the search field and theme toggle are grouped together on the right side of the navigation bar, and the bar height has been reduced for a tighter look.

## v0.8.0

### Added
- **Image auto-scaling** — images in wiki pages now automatically scale down to fit the content width (`max-width: 100%`) so large images never overflow the layout.
- **Image size hints** — an optional size specifier can be added to the alt text of any image tag: `![alt|500](/images/foo.png)` (max-width in px), `![alt|50%](/images/foo.png)` (max-width in %), or `![alt|800x400](/images/foo.png)` (explicit width × height). Standard `![alt](url)` syntax continues to work unchanged.

## v0.7.2

### Changed
- **Async git sync** — git pull and push are now performed in a background goroutine after each commit, so page saves and image uploads return instantly without waiting for network I/O.

## v0.7.1

### Fixed
- **Cancel button sizing** — the Cancel link in the editor now renders at the same size as the Save and Help buttons, fixing a mismatch caused by anchors not inheriting button font and line-height styles.

## v0.7.0

### Changed
- **Diff shows on-disk content** — the diff preview now compares the raw on-disk files (with `{{secure_aes:...}}` tags) instead of decrypted plaintext, so encrypted fields are never exposed in the diff.
- **Stable ciphertext for unchanged blocks** — secure blocks whose plaintext hasn't changed keep their original ciphertext in the diff, preventing spurious noise from AES-GCM's random nonces.
- **Diff checkbox remembers preference** — the "Show diff" checkbox state is persisted in `localStorage` so it survives page navigations and browser restarts.
- **Editor button layout** — the diff checkbox now renders inline with the action buttons on a single line, and the label is shortened to "Show diff".

## v0.6.0

### Added
- **Diff preview** — a "Show diff before saving" checkbox in the editor lets you review a colorized unified diff of your changes before committing. Added lines are highlighted green and removed lines red, with surrounding context. Click "Confirm Save" to proceed or "Back to Editor" to keep editing.
- **Git remote sync in Go** — remote configuration, periodic pull, and push-after-commit are now handled entirely by the Go `GitAutoCommitter`, replacing the shell-based setup in `docker-entrypoint.sh`. Features include:
  - Automatic remote configuration on startup
  - Rebase-based pull before every commit
  - Background push after every commit
  - Periodic pull on a configurable interval (`GYPSUM_GIT_PULL_INTERVAL`, default 5 m)
  - "Ours wins" conflict resolution — if a rebase fails, the local state is force-pushed
  - Mutex-serialised git operations to prevent concurrent conflicts
  - Configurable commit author via `GYPSUM_GIT_COMMIT_NAME` / `GYPSUM_GIT_COMMIT_EMAIL`
  - Credential-sanitised URL logging

### Changed
- **Simplified `docker-entrypoint.sh`** — the entrypoint now only handles `git init` and `safe.directory` configuration. All remote setup, pulling, and pushing logic has moved to Go.

## v0.5.0

### Changed
- **Image URL path** — image URLs changed from `/uploads/filename.png` to `/images/filename.png`, matching the storage directory and management page. Pasted images now produce cleaner markdown tags.
- **Multi-arch Docker build** — the builder stage now uses `--platform=$BUILDPLATFORM` with Go cross-compilation (`TARGETOS`/`TARGETARCH`), avoiding slow QEMU emulation during builds.

## v0.4.0

### Changed
- **Tag rename** — the editor tag for sensitive fields is now `{{secure:...}}` (was `{{plain:...}}`). The on-disk encrypted tag is now `{{secure_aes:...}}` (was `{{secure:...}}`). This makes the naming more intuitive: what you mark as "secure" in the editor is stored with the algorithm-specific `secure_aes` tag.

### Fixed
- **CRLF line endings** — multiline `{{secure:...}}` blocks no longer accumulate extra blank lines on each save. Browser-submitted `\r\n` line endings are now normalised to `\n` before processing.

## v0.3.0

### Fixed
- **Git safe.directory in Kubernetes** — git operations no longer fail with "not in a git directory" when the data volume is owned by a different user (e.g. PVC mounts). Both the Go auto-committer and the Docker entrypoint now configure `safe.directory` before any git operations.
- **Dockerfile user UID** — the `app` user is now created with explicit UID/GID 1000 to match the Helm chart's `securityContext`.
- **Legacy secure directory removed** — the unused `data/secure` directory is no longer created by the Dockerfile or entrypoint.

## v0.2.0

### Added
- **Helm chart** — full Kubernetes Helm chart in `charts/gypsum/` with Deployment, Service, PVC, Ingress, and ServiceAccount templates.
- **Auto-generated encryption secret** — a pre-install/pre-upgrade Helm hook generates a random `GYPSUM_SECRET_KEY` and stores it in a Kubernetes Secret when no key or existing secret is provided.
- **Helm chart CI** — GitHub Actions workflow (`.github/workflows/helm.yml`) that lints the chart on PRs and packages/pushes it to the GHCR OCI registry on version tags.

### Fixed
- **Favorites git commit** — `_favorites.md` is now force-added during git commits (`git add -f`) so it is tracked even when matched by `.gitignore` patterns.

## v0.1.1

### Fixed
- **Multiline secure block linebreaks** — multiline `{{secure:\n...\n}}` blocks now strip the leading and trailing linebreaks before encrypting, so the stored content matches what the user typed. `DecryptForEdit` re-wraps multiline content with the surrounding linebreaks for correct round-tripping.
- **Unlocked secure field styling** — revealed secure fields now render as `inline-block` with padding so the grey background forms a continuous area instead of breaking across lines.

## v0.1.0

### Added
- **Responsive layout** — mobile-friendly design with media queries at 768px and 480px breakpoints. On small screens the sidebar becomes a slide-out drawer toggled by a hamburger menu button, with a semi-transparent overlay.
- **Editor help panel** — an expandable reference panel to the right of the editor with a quick-reference table for markdown syntax, wiki links, secure field syntax (single-line and multiline), and image usage.
- **Page history** — `/history/{slug}` shows the git commit log for a page (hash, date, author, message). Accessible via the "History" tab on every page.
- **Page/Edit/History tabs** — every page now has MediaWiki-style tabs below the title for quick navigation between view, edit, and history.
- **MediaWiki-style topbar** — brand and search bar with red and blue horizontal rulers underneath, inspired by MediaWiki.
- **Blue title ruler** — a blue horizontal rule appears under every page title.
- **New Page flow** — the "+ New Page" sidebar link now opens a title input form. The title must be unique; duplicate names are rejected with an error message.
- **Content validation** — on save, the editor validates custom tags: unknown `{{tag:...}}` patterns are rejected, unclosed `{{secure:` blocks are caught, and multiline blocks require `{{secure:` and `}}` each on their own line.
- **Multiline secure blocks** — `{{secure:` blocks can span multiple lines. The opening `{{secure:` and closing `}}` must each be on their own line.
- **Multiline decrypted display** — decrypted secure fields with line breaks now render with `<br>` tags instead of collapsing to a single line.
- **Image support** — paste images directly into the editor to upload. Images are stored in `data/images/` and referenced as standard markdown images. An image index page (`/images`) lists all uploaded images with thumbnails, file sizes, page usage, and a delete button for cleanup.
- **Image git integration** — image uploads and deletions are auto-committed to the data repo.
- **Secure field auto-hide** — decrypted secure fields automatically revert to `🔒****` after 60 seconds.
- **Secure field copy button** — a clipboard copy button appears next to revealed secure values.
- **Secure field monospace rendering** — secure fields always render in a monospace font for readability.
- **All Pages index** — `/pages` route lists every wiki page in a two-column layout.
- **Favorites sidebar** — pin pages by editing `_favorites.md`; favorites appear in the sidebar.
- **Recently Edited sidebar** — the 5 most recently modified pages are shown in the sidebar.
- **Full-text search** — search bar in the top navigation searches page titles and content.
- **Unicode slug support** — wiki links like `[[Lösenord]]` correctly preserve non-ASCII characters in slugs.
- **Inline encrypted fields** — `{{secure:...}}` syntax in the editor is encrypted with AES-256-GCM on save using a server-side key (`GYPSUM_SECRET_KEY`). Encrypted fields are stored inline in `.md` files as `{{secure_aes:BASE64}}`.
- **Modern UI** — clean layout with sidebar navigation, system font stack, rounded corners, and subtle styling.
- **Docker support** — Dockerfile with multi-stage build and entrypoint script supporting git remote configuration.
- **Auto git commits** — page saves are automatically committed to a git repo inside `data/`.
- **Wiki links** — `[[Page Title]]` syntax for inter-page linking.
- **Markdown rendering** — goldmark with GFM extensions and syntax highlighting.
- **Seed pages** — `Home` and `Scratch Pad` pages are created on first run.
