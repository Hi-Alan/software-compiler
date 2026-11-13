package main

import (
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

// previewKeep bounds how many compiled projects stay under previewRoot. Each
// build carries its own node_modules (~60 MB), so without a bound the root grows
// by that much on every content change and never shrinks.
const previewKeep = 6

// previewIdle is the youngest age a build can be pruned at. A build that is
// still running (npm ci + vite, capped at ten minutes) or that was opened a
// moment ago must not disappear under the user.
const previewIdle = time.Hour

// prunePreviewRoot removes the least recently used builds, keeping the newest
// keep of them. It never removes protect (the build the caller just created),
// never touches anything that is not a build-* directory, and leaves recent
// trees alone so an in-flight build cannot be deleted. It reports how many trees
// it removed.
func prunePreviewRoot(root, protect string, keep int, now time.Time) int {
	entries, err := os.ReadDir(root)
	if err != nil {
		return 0
	}
	type build struct {
		path string
		mod  time.Time
	}
	var builds []build
	for _, entry := range entries {
		if !entry.IsDir() || !strings.HasPrefix(entry.Name(), "build-") {
			continue
		}
		info, err := entry.Info()
		if err != nil {
			continue
		}
		builds = append(builds, build{filepath.Join(root, entry.Name()), info.ModTime()})
	}
	sort.Slice(builds, func(i, j int) bool { return builds[i].mod.After(builds[j].mod) })
	removed := 0
	for i, b := range builds {
		if i < keep || b.path == protect || now.Sub(b.mod) < previewIdle {
			continue
		}
		if err := os.RemoveAll(b.path); err == nil {
			removed++
		}
	}
	return removed
}
