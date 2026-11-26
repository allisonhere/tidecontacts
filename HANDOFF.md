# TideContacts handoff

Use [STATUS.md](STATUS.md) for the current feature inventory and [README.md](README.md) for setup. Earlier handoff entries below are historical.

## Phase 4C: graphical clients

Committed on `feat/phase3d-automation-host`. Community `main` was last pushed at
`e279df6`; the commits after it (desktop reopen, pipeline moves, palette, dark
theme, Professional views, accessibility fixes, curated Pulse and Forecast, the
launcher fix) are local only. Build with `make web`, `make build-web` and
`make desktop` (Node and Qt 6 Quick required; `bin/` is ignored). `make desktop-test`
runs the Node tests for the desktop's Professional layouts and colour contrast.
Try both clients with `scripts/demo.sh tui|web|desktop|all` (fictional data only).

- `internal/webapp`: loopback API. Token, Host and Origin checks, 64 KiB bodies,
  revision-bound writes (`MoveItemRevision`, `CompleteTaskRevision`), and
  `GET /api/v1/pro/{operation}[/{id}]` for Professional reads. Responses use
  `schema_version: 1`; Professional paging is `meta.possibly_truncated`.
- `internal/ext/manager_graphical.go`: the `graphical.read` method. A fixed
  operation table maps a route to one CLI resource and action. The extension must
  be approved with `cli.register` and `storage.sql`, provide `pro.graphical-read`
  and the operation's capability, and be entitled on every call. The session may
  call only record reads. Private `graphicalRead` re-checks the same allow-list.
- `web/`: Svelte 5 client (`App.svelte` shell, `Professional.svelte`, shared
  record components). `desktop/`: Qt Quick client with Community records, a `:`
  command palette, light and dark themes, and read-only Professional views (keys
  7, 8, 9). Pulse and Forecast have curated layouts in `desktop/src/Pro.js` and
  `ProView.qml`; every other Professional operation uses the generic renderer.
- Launch: `tidecontacts-web --profile demo|local [--api-only] [--assets DIR]
  [--exit-with-parent]` prints exactly one line, `http://127.0.0.1:PORT/#session=TOKEN`.
  `--exit-with-parent` ends the server when its launcher dies, even on SIGKILL;
  `scripts/demo.sh` uses it.
- Verified: race tests for `webapp` and `ext`, the paired real-binary API with
  Professional enabled, real browser runs at 1440x900 and 390x844 (light and dark),
  and offscreen desktop capture. The desktop record editor and the web write
  forms were exercised by unit or API tests, not by a human or a screen reader.
- Audit: axe-core (WCAG 2.0-2.2 A/AA and best-practice rules) reported no
  violations on People, Organizations, Activities, Tasks, Projects, pipelines,
  Settings and the three Professional workspaces, in light and dark, and with the
  command palette and an edit form open. Tab order, visible focus and focus return
  after a dialog were checked by script. No screen reader was used.
- Desktop audit (offscreen Qt, in-process accessibility tree and real key events,
  light theme): every button, field, list and dialog has an accessible name; the
  tab order reaches every control in People, Tasks, pipelines, the Professional
  views, the palette, the editor and the shortcuts dialog; modal dialogs keep focus
  inside and return it to the control that opened them. Fixes: named the scroll
  bars, gave the record pane and Professional list a visible focus outline, made
  each "View deal" button name its deal, and raised control-border contrast above
  3:1 (`make desktop-test` checks text at 4.5:1 and borders and focus at 3:1 in both
  schemes). Open: Qt's own combo box exposes one disabled unnamed text item; a
  50-deal list is 50 tab stops; the command list in the palette is reached with
  arrow keys, not Tab; no screen reader (Orca) was run, so announcements and the
  AT-SPI bridge are unverified; the dark scheme was contrast-checked by calculation
  for its default accent, and other Omarchy accents are adjusted to 4.5:1 in code.
- Measured (`go test ./internal/webapp -bench WebLargeProfile`, 10,000 contacts,
  10,000 tasks, 10,000 activities, one request each through the handler, Ryzen AI
  Max+ 392): people page 35 ms, people search 46 ms, person dossier with 10,000
  linked tasks and activities 52 ms, tasks 2-4 ms, activities 1 ms. Browser
  rendering time was not measured.
- Not done: writes to Professional data; curated desktop layouts beyond Pulse and
  Forecast and links from Professional results into Community records; a relationship
  map and quick capture on the desktop; browser Inbox/Radar, transfer and import
  screens, saved views, onboarding; a screen-reader pass on either client. See
  FEATURE-PARITY.md. Commercial licensing and distribution are unchanged.

## Phase 3D: Business Automation Studio host

Branch `feat/phase3d-automation-host`; pair with the private `feat/phase3d`
branch. Host **0.7.0**, wire protocol **v1**, Community schema **6**. The
Community app can be used without either installing or enabling Professional.

- `internal/storage/sqlite/eventlog.go`: transactional outbox, per-topic
  checkpoints, retry, dead letters, replay and explicitly confirmed cleanup.
- `internal/ext/host_eventlog.go`: session-owned consumer and current topic
  read grants. Durable envelope schema 2; legacy transient push is unchanged.
- `internal/ext/host_rule_records.go`: scoped permissions, note-free pages,
  tag revision checks and causal metadata on supported CRM writes.
- `internal/ext/ui.go` and `internal/tui/extview.go`: bounded declarative
  editor state and keyboard drill-down; no Professional rules or runner in
  Community. [Extension protocol](docs/extensions/specification.md#11-durable-event-journal-host-050-api-v1).
- `internal/mcpserver` and `internal/cli/mcp.go`: official SDK over stdio,
  local grants, bounded record tools, setup/diagnostics and redacted audit.
  `scripts/mcp_smoke.py` runs Community-only or with the paired extension.

Relevant extension, SQLite, CLI and TUI race tests use only isolated fixtures.
The private checkout has paired CLI/PTY tests, measured benchmarks and the
Phase 4A application API handoff. Licensing is unchanged; nothing is authorized
for distribution by this work.

## Phase 3C: Command Center host

Branch `feat/phase3c-command-center`, stacked on Phase 3B; not merged or published. Extension host **0.4.0**, wire protocol **v1**, Community schema **4**. The Professional implementation, its demo, captures and performance record belong to the separate private checkout.

- `internal/viz`: bounded terminal-cell chart geometry with Unicode and reduced glyphs; `internal/tui/extpanels.go` assigns theme tones, column layouts and keyboard selection.
- `internal/ext/ui_panels.go`, `internal/tui/extview.go`: panel documents, actions, forms and drill-down. Esc restores context across extension workspaces or Community record links. Resizing across the compact breakpoint cancels and replaces the old render.
- `internal/ext/host_attention.go`: permission-checked reuse of the People Inbox, contact engagement and task completion. Do not add a competing reminder store.
- `internal/cli/extensions.go`: versioned extension CLI with explicit opt-in raw output. The host allows 16 CLI resources and a matching manifest must advertise host 0.4.0. See [extension specification §10](docs/extensions/specification.md#10-panel-views-and-shared-attention-host-040-api-v1).

Verify host panels with the `TestPanels`, `TestWorkspace` and extension CLI tests, including three terminal goldens. The private checkout has the paired CLI/PTY smoke script. No license or contributor clearance was changed.

## Phase 3B: host contributions for a Professional extension (November 25, 2026)

Branch `feat/phase3b-host-extension-points`, stacked on the 3A branch; not merged or pushed. Adds, in separate commits: UI documents (`internal/ext/ui.go`), manifest contributions, new permissions (`cli.register`, `signals.provide`, `events.publish`, `storage.sql`, `projects.write` enforced), host calls (`records.resolve`, `entitlement.check`, `events.publish`, `projects.save`), per-capability and development entitlements, CLI resource routing (`internal/cli/extensions.go`), the TUI workspace (`internal/tui/extview.go`) and Inbox signals (`internal/tui/extensions.go`). Spec: `docs/extensions/specification.md` §9; decisions ADR-9 to ADR-11; readiness analysis and its resolution: `docs/extensions/phase3b-readiness.md`. Professional business logic lives only in the private `tidecontacts-pro` repository.

Verify: `make check`, `make smoke-extensions`, `make smoke`. Seven Phase 3A commits (`git log origin/main..`) still carry a Claude `Co-Authored-By` trailer that the user asked not to add; strip with an interactive rebase before pushing if wanted.

## Phase 3A: extension architecture (November 25, 2026)

Branch `feat/phase3a-extension-architecture`; not merged, no release. Licensing is unchanged and still pending ([COMMERCIAL-LICENSING.md](COMMERCIAL-LICENSING.md), [checklist](docs/licensing-checklist.md)); [docs/extensions/licensing-boundary.md](docs/extensions/licensing-boundary.md) lists the open questions for counsel. Nothing commercial was implemented.

Code map:

- `internal/ext`: `manifest.go` (strict TOML + validation), `permissions.go`, `capability.go` (registry), `entitlement.go` (interface + Community provider), `events.go` (typed events, bounded bus), `host.go` (`Session`: permission-checked host API, the only door extensions get), `process.go` (+`process_unix/windows.go`: subprocess runner, limits, group kill), `storage.go`, `state.go`, `manager.go` (discovery, approval, lifecycle, health, event routing), `sanitize.go`.
- `internal/ext/observe`: wraps `*sqlite.Store`; publishes events after successful writes only. `cmd/tidecontacts/main.go` wires store → observe → manager and closes the manager before the store.
- `internal/cli/extensions.go`: `extensions …`, `capabilities list`, exit code 6.
- `internal/tui/extensions.go`: management modal, palette entries (`paletteMatches`), dossier panel rows. Only hooks in existing files: `Update` (first line), `dispatch`, `overlayPanel`, `loadDossier`, palette matching.
- `examples/extensions/relationship-digest`: demonstration extension. `make extension-demo`, `make smoke-extensions`.
- Docs: `docs/extensions/*`, `docs/adr/phase3a-extensions.md`.

Behavior to remember: schema is unchanged (4); no extension → no process, no files. Extension programs live in `<config>/tidecontacts/extensions/<id>/`, approvals in `<data>/tidecontacts/extensions.json`, private data in `<data>/tidecontacts/extension-data/<id>/` (deliberately a different name than the program directory). `TIDECONTACTS_EXTENSIONS_DIR` overrides the program directory.

Remaining (Phase 3B candidates): optional OS sandbox launcher and CPU/memory limits; durable event outbox and events for folder/Google refresh and TideMail sync; `project.status_changed`, `followup.due`, `reminder.due`; write permissions for relationships/projects/pipelines; more UI slots (navigation, dashboard, settings, search providers) once the host renders them; long-lived extension mode if call latency matters; migration runner for extension data; extension install/verify/update flow and signing; a local API server reusing `ext.Session`; counsel's answers on the licensing boundary. The existing `internal/tui` suite takes ~100 s on `main` too (pre-existing).

## Delivered

TideContacts has eight CRM workspaces, the TideMail activity connector, a shared TideMail contacts plugin, a JSON scripting CLI, read-only aerc/NeoMutt recipient output, and the import modal. The merged import sources are CSV, vCard, CRM JSON, Mutt/NeoMutt aliases and khard/vdirsyncer folders. Enabled sources automatically sort above the nine dimmed planned providers.

Connected folders keep stable contact identities by UID, refresh at startup or explicitly, and refresh through TideMail’s contacts.list/search path while TideContacts is stopped. Complete scans apply atomically; failed scans preserve the cache. Directory contacts are read-only at the storage boundary. Disconnect hides the records and retains mappings for reconnect. Folder connections read local vCards. The working tree also includes a direct Google Contacts connector. [Full behavior](docs/vcard-directories.md).

## Code map

- `internal/transfer/{transfer,mutt,directory}.go`: contact file parsing, alias parsing and complete directory snapshots.
- `internal/connector/vcarddir`: revision-aware prepare/sync/refresh orchestration.
- `internal/app/directories.go`, `internal/domain/directory.go`: connection boundary and data types.
- `internal/storage/sqlite/directories.go`: schema migration 4, ownership mappings, atomic refresh/disconnect. `contacts.go` enforces read-only ownership for ordinary writes.
- `internal/tui/{transfer,import_browser,directories}.go`: source chooser, file browser, modal workflows, startup and manual folder refresh.
- `internal/mailbridge`: TideMail protocol, automatic folder refresh, warning/read-only projections and multi-email lookup.
- `internal/cli`: versioned JSON scripting and read-only recipient output. Directory management currently has no dedicated CLI resource.

## TideMail integration

The sibling repo is `../tidemail`. Its working checkout must contain the TideContacts integration when the user starts it with `go run .`; installing a compatible executable elsewhere is insufficient. The earlier red-plugin error was a missing `contacts_write` permission in that checkout’s host code. Integration changes were restored without discarding notification work.

People marks folder contacts read-only, supports `r` refresh and shows last-good-cache warnings. Advanced CRM is the bundled matching executable. TideMail native contacts remain a separate book. Do not alter or commit the sibling’s unrelated untracked HANDOFF.md.

## Build and verification

- `make check`: formatting, build, vet and short race suite.
- `make smoke`: terminal lifecycle, contact and CRM flows.
- `make smoke-directories`: real modal folder connection, then plugin-only update, UID rename, failed-scan recovery and deletion with the TUI stopped.
- `make smoke-cli` and `make smoke-mail-clients`: executable protocol checks.
- The sibling TideMail repo has focused Contacts/TideContacts/PluginSettings and SimpleContacts tests.

Golden frames were updated for the Import/Refresh menu entries. Current builds are installed in `~/.local/bin` and the matching TideContacts plugin bundle in `~/.config/tidemail/plugins/tidecontacts`. Tests use temporary profiles. On November 20, the user reported successfully syncing a live Google Contacts account.

## Pending / limits

TideContacts PR #1 merged as `811391a`, and TideMail PR #141 merged as `e1c53ae`. The contact display and selection updates are in local commit `30b8fc5`. The Google Contacts changes are still in the working tree. Next, run `make check`, `make smoke`, and `make smoke-directories` against those changes and commit them separately.

Direct server sync for other providers, calling khard as a query command, the remaining provider-specific importers, iCalendar import, durable CRM undo, ASCII-only glyph mode and AI remain deferred. [Migration and backup](docs/migration-backup.md) covers schema 4 and shared-database precautions. The GitHub wiki repository was unavailable when checked; no wiki update was published.
