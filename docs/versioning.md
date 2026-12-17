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
