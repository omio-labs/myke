package core

import (
	"os"
	"path/filepath"
	"testing"
)

func writeMykeFile(t *testing.T, dir, content string) {
	t.Helper()
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatalf("mkdir %s: %v", dir, err)
	}
	if err := os.WriteFile(filepath.Join(dir, "myke.yml"), []byte(content), 0o644); err != nil {
		t.Fatalf("write myke.yml in %s: %v", dir, err)
	}
}

func TestParseWorkspaceDeduplicatesDiscoveredConfigs(t *testing.T) {
	root := t.TempDir()
	dir0 := filepath.Join(root, "dir0")
	dir1 := filepath.Join(root, "dir1")
	dir2 := filepath.Join(root, "dir2")
	dir3 := filepath.Join(root, "dir3")

	writeMykeFile(t, dir0, "project: p0\ndiscover:\n  - ../dir1\n  - ../dir2\n  - ../dir3\n")
	writeMykeFile(t, dir1, "project: p1\ndiscover:\n  - ../dir2\n  - ../dir2/myke.yml\n")
	writeMykeFile(t, dir2, "project: p2\n")
	writeMykeFile(t, dir3, "project: p3\n")

	ws, err := ParseWorkspace(dir0)
	if err != nil {
		t.Fatalf("ParseWorkspace failed: %v", err)
	}

	if len(ws.Projects) != 4 {
		t.Fatalf("expected 4 unique projects, got %d", len(ws.Projects))
	}

	seen := make(map[string]int)
	for _, p := range ws.Projects {
		seen[p.Name]++
	}
	for _, name := range []string{"p0", "p1", "p2", "p3"} {
		if seen[name] != 1 {
			t.Errorf("expected project %q once, got %d", name, seen[name])
		}
	}
}

func TestParseWorkspaceHandlesCyclicDiscovery(t *testing.T) {
	root := t.TempDir()
	dirA := filepath.Join(root, "dirA")
	dirB := filepath.Join(root, "dirB")

	writeMykeFile(t, dirA, "project: pA\ndiscover:\n  - ../dirB\n")
	writeMykeFile(t, dirB, "project: pB\ndiscover:\n  - ../dirA\n")

	ws, err := ParseWorkspace(dirA)
	if err != nil {
		t.Fatalf("ParseWorkspace failed: %v", err)
	}

	if len(ws.Projects) != 2 {
		t.Fatalf("expected 2 unique projects, got %d", len(ws.Projects))
	}
}
