package stonyperms

import (
	"runtime/debug"
	"strings"
)

// modulePath is this library's own module path: the string a consumer puts in go.mod, and the
// key the Go toolchain records in a binary's build info. It is how a running build finds out
// which version of the plugin it was compiled from.
const modulePath = "github.com/andreisugu/stonyperms-gate"

// develVersion is what the Go toolchain reports for a module no tag names: a working copy, a
// test binary, a build from a filesystem path. It is reported as it is. A made-up number here
// would claim a release the code is not.
const develVersion = "(devel)"

// versionOverride is the only way to name a build from outside this module, and it is set at
// link time rather than edited:
//
//	go build -ldflags '-X github.com/andreisugu/stonyperms-gate.versionOverride=0.4.0-dev.3+gabc1234'
//
// It exists for demonstrative builds and for a fork that wants its own name in the UI.
// Ordinary builds leave it empty and report their build info. See docs/versioning.md.
var versionOverride string

// Version reports the StonyPerms version of the code this binary was compiled from.
//
// StonyPerms Gate is a library linked into someone else's Gate binary, so this repository's
// CI cannot stamp it: -ldflags is applied by the linker that builds the consumer's binary,
// which is a toolchain we do not drive. The number therefore comes from the build itself. A
// consumer pins this module in go.mod, the Go toolchain records that pin in the binary's
// build info, and debug.ReadBuildInfo reads it back at runtime. Exactly on a tag that is the
// tag's version; on a commit pin it is the pseudo-version Go names; in a test binary or a
// working copy it is "(devel)", which is the truth about that build rather than a fake
// number.
func Version() string {
	if override := strings.TrimSpace(versionOverride); override != "" {
		return override
	}
	info, ok := debug.ReadBuildInfo()
	if !ok || info == nil {
		return develVersion
	}
	return versionFromBuildInfo(info)
}

// versionFromBuildInfo finds this module in the build's dependency list and returns the
// version the build used. The leading "v" of a module tag is dropped so that the number reads
// the same as the other two repositories' versions, which are derived from the same tags.
func versionFromBuildInfo(info *debug.BuildInfo) string {
	if info == nil {
		return develVersion
	}
	for _, dep := range info.Deps {
		if dep == nil || dep.Path != modulePath {
			continue
		}
		return versionFromModule(dep)
	}
	// A test binary, or a build of this repository itself: the module is the main module,
	// which no tag names.
	if info.Main.Path == modulePath {
		return normalizeVersion(info.Main.Version)
	}
	return develVersion
}

// versionFromModule reads the version of one dependency. A replace directive names the code
// that was actually linked, so it wins; a filesystem replacement carries no version, and a
// build from a directory is not the published module.
func versionFromModule(dep *debug.Module) string {
	if dep.Replace != nil {
		return normalizeVersion(dep.Replace.Version)
	}
	return normalizeVersion(dep.Version)
}

// normalizeVersion turns a module version into the form the family reports: no leading "v",
// and "(devel)" for the empty and untagged cases Go hands back.
func normalizeVersion(version string) string {
	version = strings.TrimPrefix(strings.TrimSpace(version), "v")
	if version == "" || version == develVersion {
		return develVersion
	}
	return version
}
