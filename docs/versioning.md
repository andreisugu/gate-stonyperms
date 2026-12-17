# Versioning

`gate-stonyperms`, `stonyperms-pumpkin` and `stonyperms-java` ship as one family: one release
names the same version in all three repositories. The current version is `0.4.0`.

## `VERSION` is the source of truth

[`VERSION`](../VERSION) at the repository root holds the version and nothing else — no
prefix, no comment, one trailing newline. Everything that needs the number follows it:

| Consumer | How it follows `VERSION` |
| :--- | :--- |
| Gate | `Version` in [`version.go`](../version.go), which the web UI reports as the plugin version; [`version_test.go`](../version_test.go) fails unless it equals the file byte for byte |
| Pumpkin | `[workspace.package].version` in its `Cargo.toml`, which both of its crates inherit; its own test fails unless that equals its `VERSION` |
| Java | the `releaseVersion` Gradle property, which defaults to its `VERSION`, so the jars are named after the file |

Gate's constant is the one copy a human edits by hand, and the test exists so that copy
cannot drift from the file the checker reads.

## Two numbers that are not this one

The **spec schema** (`spec/SPEC.md`, `schemaVersion = 1`, [`api.SchemaVersion`](../api/server.go))
and the **config schema** ([`CurrentConfigVersion`](../config.go), `4`, in `stonyperms.toml`)
are data-contract versions. They move when the wire format or the config file changes, on
their own schedule, and no build or check compares them with `VERSION`. A `0.4.0` release
still speaks schema `1` and reads config schema `4`.

## Bumping

1. Edit `VERSION` in **all three** repositories in the same change set, to the same number.
2. Update the copies each build keeps: `Version` in `version.go` here, the workspace version
   in Pumpkin's `Cargo.toml`, and nothing in Java (its default is the file).
3. Run the checker from this checkout:

   ```bash
   scripts/check-version.sh --local   # the three checkouts side by side, before pushing
   scripts/check-version.sh           # GitHub main, which is what CI runs
   ```

Remote mode reads `https://raw.githubusercontent.com/andreisugu/<repository>/main/VERSION`,
so until the bump is merged and pushed in all three it reports `not published yet` rather
than a mismatch. That is deliberate: a half-pushed bump and a wrong number are different
problems, and the script names them differently.

Both modes print all three versions and name every repository that disagrees; the `version`
job in `.github/workflows/ci.yml` runs remote mode, needs no sibling checkout and no Go
toolchain, and fails the build while the three are apart. Cut the release tag (`v0.4.0`)
only once the three agree on `main`.

## Releases

A versioned release is cut by pushing the tag the three repositories agreed on:

```bash
git tag -a v0.4.0 -m 'StonyPerms v0.4.0'
git push origin v0.4.0
```

[`release.yml`](../.github/workflows/release.yml) runs on that tag, or by dispatch against an
existing one. It re-verifies `spec/SHA256SUMS`, runs `go vet ./...` and `go test -race -count=1
./...`, and publishes one GitHub Release titled `StonyPerms Gate v0.4.0` with the tag as its only
attachment. Re-running it on the same tag replaces the notes instead of failing on the release the
previous run published.

Every StonyPerms release body has the same shape in all three repositories: the commit and its
subject, the build time in UTC, a link to the workflow run that built it, and the assets with their
SHA-256 digests. Gate's field table carries `Assets | none: the plugin is compiled into Gate` in
the row where the other two list jars or wasm components.

| Repository | Versioned tag | Versioned title | Nightly tag | Assets |
| :--- | :--- | :--- | :--- | :--- |
| `gate-stonyperms` | `v0.4.0` | `StonyPerms Gate v0.4.0` | none | none |
| `stonyperms-java` | `v0.4.0` | `StonyPerms Java v0.4.0` | `nightly` | one jar per Gradle module, plus `SHA256SUMS` |
| `stonyperms-pumpkin` | `v0.4.0` | `StonyPerms Pumpkin v0.4.0` | `nightly` | the wasm component, plus `SHA256SUMS` |

### There is no asset, and the release is complete anyway

`gate-stonyperms` is a plugin **library** for Minekube Gate, not a server and not a jar. It reaches
a server by being compiled in: `gate-plugin-builder` reads `plugins.txt`/`GATE_PLUGINS`, fetches
this module at the tag or commit named there, and links it into a custom Gate binary. The module
path and the tag are the distribution.

So this release has nothing to attach, and nothing is missing from it. If the missing file ever
looks like an unfinished step and someone attaches a zip, a jar or a compiled binary, that file is
a second copy of source no build reads, and it goes stale the moment the module moves. The release
notes say this themselves, in `### Why there is no download`; the field table says it too. Both
are there to stop the "fix".

### Why there is no nightly

Java and Pumpkin publish a rolling `nightly` prerelease rebuilt from every green `main` build,
because each of them produces a file that people install. Gate does not, because it produces no
file:

- GitHub already serves the source of any commit as an archive, so a nightly release would carry a
  copy of what `https://github.com/andreisugu/gate-stonyperms/archive/<sha>.tar.gz` already is.
- A plugin is installed by naming the module in `plugins.txt`/`GATE_PLUGINS`, where a version or a
  commit is pinned. A moving `nightly` tag gives that line nothing to pin.
- A `nightly` tag is not a version Go resolves: the toolchain reads `vMAJOR.MINOR.PATCH` tags, so a
  nightly tag could only be consumed through an explicit commit pin, which needs no release.

A nightly here would be a second name for the tip of `main`, with no artefact and no version to
name. The versioned `v*` release is the channel, and skipping main's tip is the honest choice
rather than a gap to be filled later.
