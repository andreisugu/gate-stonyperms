package stonyperms

import (
	"os"
	"testing"
)

// VERSION is the source of truth: scripts/check-version.sh compares that file across the
// three repositories, so the constant a build reports has to be its exact text, trailing
// newline included, rather than a second copy that can drift.
func TestVersionMatchesVERSIONFile(t *testing.T) {
	raw, err := os.ReadFile("VERSION")
	if err != nil {
		t.Fatalf("read VERSION: %v", err)
	}
	want := Version + "\n"
	if string(raw) != want {
		t.Fatalf("VERSION holds %q, want %q; edit VERSION and Version in version.go together", string(raw), want)
	}
}
