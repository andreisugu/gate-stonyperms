package stonyperms

import (
	"runtime/debug"
	"testing"
)

// A consumer pins this module at a tag, and the tag is what a binary reports. This table is
// the whole contract: the version comes out of the build's dependency list, not out of a file
// this repository ships.
func TestVersionFromBuildInfo(t *testing.T) {
	cases := []struct {
		name string
		info *debug.BuildInfo
		want string
	}{
		{
			name: "pinned at a tag",
			info: &debug.BuildInfo{Deps: []*debug.Module{
				{Path: "github.com/minekube/gate/v3", Version: "v0.55.0"},
				{Path: modulePath, Version: "v0.4.0"},
			}},
			want: "0.4.0",
		},
		{
			name: "pinned at a commit",
			info: &debug.BuildInfo{Deps: []*debug.Module{
				{Path: modulePath, Version: "v0.4.1-0.20260105123000-abcdef123456"},
			}},
			want: "0.4.1-0.20260105123000-abcdef123456",
		},
		{
			name: "replaced by a directory",
			info: &debug.BuildInfo{Deps: []*debug.Module{{
				Path:    modulePath,
				Version: "v0.4.0",
				Replace: &debug.Module{Path: "../gate-stonyperms", Version: "(devel)"},
			}}},
			want: develVersion,
		},
		{
			name: "replaced by another module",
			info: &debug.BuildInfo{Deps: []*debug.Module{{
				Path:    modulePath,
				Version: "v0.4.0",
				Replace: &debug.Module{Path: "example.com/fork", Version: "v0.4.1"},
			}}},
			want: "0.4.1",
		},
		{
			name: "the main module",
			info: &debug.BuildInfo{Main: debug.Module{Path: modulePath, Version: "(devel)"}},
			want: develVersion,
		},
		{
			name: "not linked at all",
			info: &debug.BuildInfo{Deps: []*debug.Module{
				{Path: "github.com/minekube/gate/v3", Version: "v0.55.0"},
			}},
			want: develVersion,
		},
		{name: "no build info", info: nil, want: develVersion},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := versionFromBuildInfo(tc.info); got != tc.want {
				t.Fatalf("versionFromBuildInfo() = %q, want %q", got, tc.want)
			}
		})
	}
}

// A test binary is a build of this module as the main module, so nothing is pinned and the
// honest answer is Go's own "(devel)". This test exists to keep it that way: a number
// hard-coded here would be a release claim about unreleased code.
func TestVersionReportsDevelForATestBinary(t *testing.T) {
	if got := Version(); got != develVersion {
		t.Fatalf("Version() = %q, want %q for a test binary", got, develVersion)
	}
}

// -X sets this variable before any init runs, so assigning it is the same thing the linker
// does for a demonstrative build.
func TestVersionOverrideWins(t *testing.T) {
	versionOverride = "0.4.0-dev.3+gabcdef1"
	t.Cleanup(func() { versionOverride = "" })

	if got := Version(); got != "0.4.0-dev.3+gabcdef1" {
		t.Fatalf("Version() = %q, want the override", got)
	}
}
