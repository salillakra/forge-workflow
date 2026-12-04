package forge

import (
	"encoding/json"
	"fmt"
	"os"
	"strconv"
	"strings"
	"testing"
)

// minCrossSpawnVersion is the first release that fixes the Windows batch-file
// command injection described in GHSA-ghv9-86vm-4v8m (CVE-2026-137199).
const minCrossSpawnVersion = "7.1.0"

type packageLock struct {
	Packages map[string]struct {
		Version  string `json:"version"`
		Resolved string `json:"resolved"`
	} `json:"packages"`
}

func parseSemver(v string) ([3]int, error) {
	var out [3]int
	// Drop pre-release/build metadata; the advisory only concerns releases.
	if i := strings.IndexAny(v, "-+"); i >= 0 {
		v = v[:i]
	}
	parts := strings.Split(v, ".")
	if len(parts) < 3 {
		return out, fmt.Errorf("invalid semver %q", v)
	}
	for i := 0; i < 3; i++ {
		n, err := strconv.Atoi(parts[i])
		if err != nil {
			return out, fmt.Errorf("invalid semver %q: %w", v, err)
		}
		out[i] = n
	}
	return out, nil
}

func semverLess(a, b [3]int) bool {
	for i := 0; i < 3; i++ {
		if a[i] != b[i] {
			return a[i] < b[i]
		}
	}
	return false
}

// TestCrossSpawnLockedVersionIsPatched guards the security floor for the
// transitive cross-spawn dependency used by the web workspace. It reads the
// committed lockfile, so it fails while the vulnerable 7.0.6 entry is locked.
func TestCrossSpawnLockedVersionIsPatched(t *testing.T) {
	data, err := os.ReadFile("apps/web/package-lock.json")
	if err != nil {
		t.Fatalf("read apps/web/package-lock.json: %v", err)
	}

	var lock packageLock
	if err := json.Unmarshal(data, &lock); err != nil {
		t.Fatalf("parse apps/web/package-lock.json: %v", err)
	}

	entry, ok := lock.Packages["node_modules/cross-spawn"]
	if !ok {
		t.Fatal("apps/web/package-lock.json does not lock node_modules/cross-spawn")
	}

	got, err := parseSemver(entry.Version)
	if err != nil {
		t.Fatalf("parse locked cross-spawn version: %v", err)
	}
	want, err := parseSemver(minCrossSpawnVersion)
	if err != nil {
		t.Fatalf("parse minimum cross-spawn version: %v", err)
	}

	if semverLess(got, want) {
		t.Fatalf("locked cross-spawn is %s; need >= %s to fix GHSA-ghv9-86vm-4v8m", entry.Version, minCrossSpawnVersion)
	}
	if !strings.Contains(entry.Resolved, "/cross-spawn-"+entry.Version+".tgz") {
		t.Fatalf("cross-spawn resolved URL %q does not match locked version %s", entry.Resolved, entry.Version)
	}
}
