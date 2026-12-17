# Security policy

## Supported versions

StonyPerms is released as one family: [`gate-stonyperms`](https://github.com/andreisugu/gate-stonyperms)
(this repository), [`stonyperms-pumpkin`](https://github.com/andreisugu/stonyperms-pumpkin) and
[`stonyperms-java`](https://github.com/andreisugu/stonyperms-java). A release names the same
version in all three, and only the newest line is supported: currently **0.4.x**.

The version is derived from git and nothing stores it, so ask the build what it is:

```bash
./scripts/git-version.sh
```

On a running proxy, Gate lists the plugin version it was compiled with. A build reporting
`0.0.0-dev+g<sha>` was compiled from a commit no tag names, which means it is not a release:
there is no fixed version to upgrade to, so reinstall from a tagged release first. See
[`docs/versioning.md`](docs/versioning.md).

## How to report a vulnerability

Report it privately through GitHub. Do not open a public issue, and do not post it in the
Discord.

- **Security** → **Report a vulnerability** on this repository, or open
  <https://github.com/andreisugu/gate-stonyperms/security/advisories/new> directly.

Private vulnerability reporting is enabled on all three repositories, so the same form exists
on [`stonyperms-pumpkin`](https://github.com/andreisugu/stonyperms-pumpkin/security/advisories/new)
and [`stonyperms-java`](https://github.com/andreisugu/stonyperms-java/security/advisories/new).
Use the repository whose code is at fault; if you are not sure, report it here and it will be
moved.

A report is easier to act on with:

- the version from above, and how the proxy was built — pinned in `plugins.txt` for
  `gate-plugin-builder`, or a proxy you compile yourself;
- the smallest configuration and sequence of requests or commands that shows the problem;
- what you expected and what happened instead, with the log lines that name the plugin.

Redact tokens, addresses and player data. Never send a working write token.

## What to expect

This is a small project, so the timing is best-effort rather than a service level. The order
is:

1. An acknowledgement that the report arrived.
2. An assessment of whether it is in scope, how severe it is, and which versions carry it.
3. A fix on `main`. Because the three repositories are released in lockstep, a fix here is
   usually tagged together with the two siblings, since the wire format they share is what
   changed.
4. An advisory published with the fix. The report stays private until then, so there is a
   window where the fix exists on `main` and the issue is not public yet; that is deliberate.

You are credited in the advisory unless you would rather not be.

## Out of scope

These are real problems, but this repository is not the place to fix them, and a report about
one will be closed with a pointer.

- **A token pasted into a config, committed, or shared.** The plugin accepts API tokens in
  config files and token files by design. A token in a public repository, a screenshot or a
  pasted log is a leaked credential: rotate it, do not report it. The same applies to a token
  the plugin wrote into an error message you then pasted — rotate it and say so, since that
  leak would be ours to fix.
- **A misconfigured proxy.** Port `8737` reachable from the internet, `api_allow_remote` turned
  on for convenience, a write token handed to a backend that only needs to read: all of these
  are configuration, and [`docs/http-api.md`](docs/http-api.md) and the README describe the
  safe form. A finding that begins "with writes enabled and the port exposed" is a deployment
  choice, not a vulnerability in this code.
- **Vulnerabilities in Gate itself.** This is a plugin library that runs inside Minekube Gate;
  a flaw in the proxy, in Java's networking, or in how Gate loads plugins belongs to
  [Minekube Gate](https://github.com/minekube/gate). Report it there.
- **Vulnerabilities in Pumpkin, Paper, Fabric or Minecraft.** The siblings run on those
  platforms, and a flaw in a host cannot be patched from an adapter. Report it to the platform.
- **Third-party dependencies.** Anything coming from a module in `go.mod` is the upstream
  project's to fix: report it there, and open an issue here only when this repository needs to
  bump past a version that is still vulnerable.
