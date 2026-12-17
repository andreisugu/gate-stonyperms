# Changelog

All notable changes to `gate-stonyperms`. The format follows
[Keep a Changelog](https://keepachangelog.com/en/1.1.0/), and the version is the tag:
`0.4.0` on `v0.4.0`, `0.4.0-dev.N+g<sha>` after it. The three StonyPerms repositories are
released together, so a version here names the same release in
[`stonyperms-pumpkin`](https://github.com/andreisugu/stonyperms-pumpkin) and
[`stonyperms-java`](https://github.com/andreisugu/stonyperms-java). See
[`docs/versioning.md`](docs/versioning.md).

Entries carry no dates: the tag is the release, and `git log` has the dates.

## [0.4.0]

History begins here. The earlier history of this repository was rewritten and no reliable
record of what came before survives, so nothing above this line is reconstructed, dated or
guessed at. Everything below comes from the commits in the tree that carries this entry, and
some of it had already shipped as `v0.3.0` before the rewrite.

### Added

- Scoped read/write HTTP API, with SSE events, rate limiting and idempotency keys, on top of
  the read-only permission bridge that came before it.
- SQLite, MariaDB/MySQL and PostgreSQL storage backends alongside the JSON store.
- Canonical conformance spec under `spec/`, shared byte for byte with the other two
  repositories, and deterministic tie-breaking in evaluation so the same inputs always resolve
  the same way.
- Permission engine second pass: shorthand and regex nodes, specificity ordering, primary group
  calculation, and the metadata the API and the editor read.
- Temporary permission nodes and metadata, group stacking, bulk updates, export/import, and
  search.
- StonyPermsWeb: the editor, verbose viewer, tree viewer, wiki, and its HTTP and CLI
  integration.
- Editor diffs, the backend catalog, compact apply codes, and config migration.
- Granular per-command permissions with denial enforcement.
- `AvailableCommands` packets are resent live to connected players when a permission update
  lands, instead of waiting for their next join.
- `/sp` help pages and multi-level suggestions, with clickable commands and page navigation.

### Changed

- The version is derived from git and `Version()` reports the one the binary around it was
  compiled with, read from the build info. There is no `VERSION` file any more.
- `api_editor_public_url` is exposed in config and validated.
- The primary group's affixes are prioritised, and synthetic group permissions are exposed.
- A `v*` tag publishes release notes with no attached asset, because there is no artefact to
  attach: this is a library compiled into someone else's proxy.
- Permission suggestions grew to include the extension nodes this plugin answers for.

### Removed

- SimpleBlacklist permission nodes are no longer suggested.
- The web editor no longer offers a backend command that the rename removed.
- Third-party references are gone from the StonyPermsWeb UI.

### Fixed

- Infinite recursion in command graph cloning on `PlayerAvailableCommandsEvent`.
- Group permissions are evaluated strictly in weight-descending order, so a higher-weight
  group's wildcard is no longer overridden by a lower-weight group's negation.
- The user UUID reaches `GatePermissionFunc`, so a check resolves the player's current state
  rather than a stale one.
- Headers fit the standard 320px Minecraft chat width without wrapping.
- Suggestion replacement computes the exact word range, so earlier arguments survive.
- The idempotency request digest covers canonicalised query parameters.
- `/spb applyedits` is hidden for short codes only gate-stonyperms has.
