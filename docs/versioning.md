# Versioning

`stonyperms-gate`, `stonyperms-pumpkin` and `stonyperms-java` ship as one family: one release
names the same version in all three repositories. The tag is that number, and nothing else is:
no `VERSION` file, no constant to edit, no copy that can fall out of step. The current release
is the tag `v0.4.0`.

## The tag is the source of truth

Every build asks git what it is:

| Checkout | Version |
| :--- | :--- |
| exactly on a tag `v0.4.0` | `0.4.0` |
| 3 commits after `v0.4.0` | `0.4.0-dev.3+gabc1234` |
| no reachable tag at all | `0.0.0-dev+gabc1234` |
| any of the above with uncommitted changes | `…-dirty` |

`abc1234` is `git rev-parse --short=7 HEAD`, the leading `v` of the tag is dropped, and the
`-dev.N` form is real semver: `dev.N` is the prerelease field and `+g<sha>` is build metadata.
The last row is the honest answer for a working copy — a tree with changes to tracked files is
not the tagged code, so it does not claim to be. Untracked files do not count.

A shallow clone cannot answer, because `git describe` needs the history behind `HEAD`. That is
reported as an error rather than as `0.0.0-dev`, so a workflow that forgot `fetch-depth: 0`
fails instead of publishing the wrong number.

## How each build derives it

| Repository | Derivation |
| :--- | :--- |
| Gate (this one) | at **runtime**, from `debug.ReadBuildInfo()`: the version the consumer pinned in `go.mod`. See below — this one cannot be stamped. |
| Pumpkin | `crates/stonyperms-core/build.rs` runs `git describe` at build time and passes the result to the compiled code as `STONYPERMS_VERSION`, read with `env!`. `Cargo.toml` keeps a neutral `0.0.0` because Cargo cannot derive a version. |
| Java | `build.gradle.kts` runs `git describe` at configuration time and sets `project.version` for every subproject, so jar names, `plugin.yml` and `fabric.mod.json` all follow it. Without a git checkout it falls back to `0.0.0-dev`. |

[`scripts/git-version.sh`](../scripts/git-version.sh) is the same file in all three
repositories and implements the table above; it is what CI runs and what
`release.yml` asserts against. The three build-side derivations follow the same rules.

## Why Gate's version cannot come from ldflags

Linker flags are applied by the toolchain that produces the final binary, and this repository
does not produce one. StonyPerms Gate is a **library compiled into someone else's proxy**:
`gate-plugin-builder` fetches this module and links it into a Gate binary that the operator
builds. Our CI's `-ldflags -X` would apply to our `go test` binaries and to nothing an
operator runs, and a version baked in at our side would describe our build rather than the
code in theirs.

So the number comes from the build itself. A consumer pins this module in `go.mod`, the Go
toolchain records that pin in the binary's build info, and [`Version()`](../version.go) reads
it back with `debug.ReadBuildInfo()`:

- pinned at `github.com/andreisugu/stonyperms-gate v0.4.0` → `0.4.0`, the tag the consumer
  chose. That is exactly why this is the honest source: it reports the version of the code
  actually linked, not the version of the code we tagged.
- pinned at a commit → the Go pseudo-version for it, for example
  `0.4.1-0.20260105123000-abcdef123456`. Go does not record how many commits a pin is past the
  last tag, so that form is reported as Go spells it instead of being rewritten.
- replaced by a directory → `(devel)`, because the linked code is not the published module.
- a test binary, a working copy, or a build with `-mod=vendor` and no module info →
  `(devel)`. This is reported as it is rather than faked; `version_test.go` keeps it that way.

`-ldflags -X` is still available for a *demonstrative* build, and only as an override:

```bash
go build -ldflags \
  '-X github.com/andreisugu/stonyperms-gate.versionOverride=0.4.0-dev.3+gabc1234'
```

It is deliberately not the default, and it is not how a release is identified.

## What replaced checking the three `VERSION` files

Agreement used to be a file comparison. A file comparison can only be maintained by editing
three files per release, and it enforced nothing at the moment that matters. Two checks
replace it:

1. **The `version` job in [`.github/workflows/ci.yml`](../.github/workflows/ci.yml)** derives
   the version, prints it, and validates it against the version grammar on every push to
   `main`, every pull request and every `v*` tag. On a tag build it additionally asserts that
   the derived version *is* the tag's version, so a tag and the number its build reports
   cannot disagree. [`release.yml`](../.github/workflows/release.yml) makes the same assertion
   before it publishes.
2. **[`scripts/check-release-parity.sh`](../scripts/check-release-parity.sh) `<tag>`** asks the
   GitHub API whether all three repositories carry that tag, and names the ones that do not.
   `--local` does the same against the sibling checkouts, without a network. This is the
   family check now, and it runs when the answer is meaningful: after the three tags are
   pushed, not from inside one repository's release workflow, because the three pushes are
   sequential and the first would fail waiting for the other two.

## Releasing

The version is not bumped; it is tagged, in all three repositories, identically:

```bash
# in each of stonyperms-gate, stonyperms-pumpkin, stonyperms-java
git tag -a v0.4.0 -m 'StonyPerms v0.4.0'
git push origin v0.4.0
```

Then verify the family agrees:

```bash
scripts/check-release-parity.sh --local v0.4.0   # before the pushes, from any of the three
scripts/check-release-parity.sh v0.4.0           # after them, against GitHub
```

A missing tag exits non-zero and names the repository. An unreachable GitHub API is skipped
with exit 0, so an offline workstation is not a failed release.

Nothing is committed to change the version, so there is no window in which two repositories
announce `0.4.0` and the third still says `0.3.0`: either the three tags exist or the release
is not cut. If a tag is pushed by mistake, delete it and delete its release before cutting the
next one — a tag is now the only record of a version.

[`release.yml`](../.github/workflows/release.yml) runs on the tag, or by dispatch against an
existing one. It re-verifies `spec/SHA256SUMS`, asserts the tag against the derived version,
runs `go vet ./...` and `go test -race -count=1 ./...`, and publishes one GitHub Release titled
`StonyPerms Gate v0.4.0`. Re-running it on the same tag replaces the notes instead of failing on
the release the previous run published.

Every StonyPerms release body has the same shape in all three repositories: the commit and its
subject, the build time in UTC, a link to the workflow run that built it, the assets with their
SHA-256 digests, and a **Full changelog** link to the compare view between the previous tag and
this one, which is the change history `--generate-notes` used to supply. A first release has no
previous tag, and the line is omitted rather than left empty. Gate's field table carries
`Assets | none: the plugin is compiled into Gate` in the row where the other two list jars or
wasm components.

| Repository | Versioned tag | Versioned title | Nightly tag | Assets |
| :--- | :--- | :--- | :--- | :--- |
| `stonyperms-gate` | `v0.4.0` | `StonyPerms Gate v0.4.0` | none | none |
| `stonyperms-java` | `v0.4.0` | `StonyPerms Java v0.4.0` | `nightly` | one jar per Gradle module, plus `SHA256SUMS` |
| `stonyperms-pumpkin` | `v0.4.0` | `StonyPerms Pumpkin v0.4.0` | `nightly` | the wasm component, plus `SHA256SUMS` |

## Two numbers that are not this one

The **spec schema** (`spec/SPEC.md`, `schemaVersion = 1`, [`api.SchemaVersion`](../api/server.go))
and the **config schema** ([`CurrentConfigVersion`](../config.go), `4`, in `stonyperms.toml`)
are data-contract versions. They move when the wire format or the config file changes, on
their own schedule, and no build or check compares them with the product version. A `0.4.0`
release still speaks schema `1` and reads config schema `4`.

### There is no asset, and the release is complete anyway

`stonyperms-gate` is a plugin **library** for Minekube Gate, not a server and not a jar. It reaches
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
  copy of what `https://github.com/andreisugu/stonyperms-gate/archive/<sha>.tar.gz` already is.
- A plugin is installed by naming the module in `plugins.txt`/`GATE_PLUGINS`, where a version or a
  commit is pinned. A moving `nightly` tag gives that line nothing to pin.
- A `nightly` tag is not a version Go resolves: the toolchain reads `vMAJOR.MINOR.PATCH` tags, so a
  nightly tag could only be consumed through an explicit commit pin, which needs no release.

A nightly here would be a second name for the tip of `main`, with no artefact and no version to
name. The versioned `v*` release is the channel, and skipping main's tip is the honest choice
rather than a gap to be filled later.
