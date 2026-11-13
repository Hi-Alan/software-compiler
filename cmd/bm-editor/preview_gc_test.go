package main

import (
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func makeBuild(t *testing.T, root, id string, mod time.Time) string {
	t.Helper()
	dir := filepath.Join(root, id)
	if err := os.MkdirAll(filepath.Join(dir, "frontend", "dist"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "frontend", "dist", "index.html"), []byte("<!doctype html>ok"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Chtimes(dir, mod, mod); err != nil {
		t.Fatal(err)
	}
	return dir
}

// Pruning keeps the newest builds, protects the one just compiled, and refuses
// to delete a tree that is still young enough to be mid-build.
func TestPrunePreviewRootKeepsNewestAndProtectsActive(t *testing.T) {
	root := t.TempDir()
	now := time.Now()
	old := now.Add(-48 * time.Hour)

	makeBuild(t, root, "build-old-1", old)
	makeBuild(t, root, "build-old-2", old.Add(time.Hour))
	makeBuild(t, root, "build-old-3", old.Add(2*time.Hour))
	protected := makeBuild(t, root, "build-protected", old.Add(3*time.Hour))
	newest := makeBuild(t, root, "build-newest", now.Add(-time.Second))
	young := makeBuild(t, root, "build-young", now.Add(-time.Minute))
	stray := filepath.Join(root, "not-a-build")
	if err := os.MkdirAll(stray, 0o755); err != nil {
		t.Fatal(err)
	}

	// keep=2 keeps build-newest and build-young by age; protected survives only
	// because it is passed in as the build the caller just created.
	if removed := prunePreviewRoot(root, protected, 2, now); removed != 3 {
		t.Fatalf("removed %d trees, want 3", removed)
	}
	for _, keep := range []string{newest, protected, young, stray} {
		if _, err := os.Stat(keep); err != nil {
			t.Fatalf("%s was pruned: %v", keep, err)
		}
	}
	for _, gone := range []string{"build-old-1", "build-old-2", "build-old-3"} {
		if _, err := os.Stat(filepath.Join(root, gone)); err == nil {
			t.Fatalf("%s survived", gone)
		}
	}
}

// A build that is still running must not be removed even when it ranks beyond
// the keep count: npm ci plus vite can take minutes.
func TestPrunePreviewRootLeavesRecentBuildsAlone(t *testing.T) {
	root := t.TempDir()
	now := time.Now()
	for i, age := range []time.Duration{48 * time.Hour, 30 * time.Minute, 20 * time.Minute, 10 * time.Minute} {
		makeBuild(t, root, "build-"+string(rune('a'+i)), now.Add(-age))
	}
	if removed := prunePreviewRoot(root, "", 1, now); removed != 1 {
		t.Fatalf("removed %d, want 1 (only the 48h tree is idle)", removed)
	}
	if _, err := os.Stat(filepath.Join(root, "build-a")); err == nil {
		t.Fatal("the idle tree survived")
	}
}

// Opening a preview is an access: it must update the tree's mtime so the LRU
// order follows real use rather than the last recompile.
func TestPreviewRequestRefreshesBuildAccessTime(t *testing.T) {
	s, srv := newPreviewServer(t)
	defer srv.Close()
	frontend := stagePreviewBuild(t, s.previewRoot, "build-hash-7", true)
	buildDir := filepath.Dir(frontend)
	stale := time.Now().Add(-72 * time.Hour)
	if err := os.Chtimes(buildDir, stale, stale); err != nil {
		t.Fatal(err)
	}

	resp := get(t, srv, "/preview/build-hash-7/", nil)
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want 200", resp.StatusCode)
	}
	info, err := os.Stat(buildDir)
	if err != nil {
		t.Fatal(err)
	}
	if time.Since(info.ModTime()) > time.Minute {
		t.Fatalf("mtime still %s old; the request did not mark the build used", time.Since(info.ModTime()))
	}
}

// A compile must leave the preview root bounded: stale builds go, the build it
// just produced stays.
func TestCompilePrunesStalePreviews(t *testing.T) {
	first, second := testWorkspaces(t)
	s, srv := newTestServer(t, first, second)
	defer srv.Close()
	now := time.Now()
	for i := 0; i < previewKeep+4; i++ {
		makeBuild(t, s.previewRoot, fmt.Sprintf("build-stale-%02d", i), now.Add(-72*time.Hour+time.Duration(i)*time.Minute))
	}

	resp := apiRequest(t, srv, http.MethodPost, "/api/compile", "test-token-fixed", "test-csrf-fixed", map[string]any{
		"dir": first, "preview": true,
	})
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("compile status = %d, want 200", resp.StatusCode)
	}
	body := decodeResponse(t, resp)
	buildID, _ := body["build_id"].(string)
	if buildID == "" {
		t.Fatalf("compile returned no build id: %#v", body)
	}
	if _, err := os.Stat(filepath.Join(s.previewRoot, buildID)); err != nil {
		t.Fatalf("the freshly built tree was pruned: %v", err)
	}
	entries, err := os.ReadDir(s.previewRoot)
	if err != nil {
		t.Fatal(err)
	}
	remaining := 0
	for _, entry := range entries {
		if strings.HasPrefix(entry.Name(), "build-") {
			remaining++
		}
	}
	if remaining > previewKeep {
		t.Fatalf("%d builds remain, want at most %d", remaining, previewKeep)
	}
	if _, err := os.Stat(filepath.Join(s.previewRoot, "build-stale-00")); err == nil {
		t.Fatal("the oldest stale build survived the compile")
	}
}
