package merkle

import (
	"testing"
)

func TestBuildTreeAndRootHash(t *testing.T) {
	entries := []Entry{
		{Path: "/README.md", Type: NodeTypeFile, Size: 12, Checksum: "abc"},
		{Path: "/src/main.go", Type: NodeTypeFile, Size: 34, Checksum: "def"},
		{Path: "/src/util.go", Type: NodeTypeFile, Size: 56, Checksum: "ghi"},
	}

	tree := BuildTree(entries)
	if tree == nil {
		t.Fatal("expected tree")
	}
	if tree.Path != "/" {
		t.Fatalf("expected root path /, got %s", tree.Path)
	}
	if tree.Type != NodeTypeFolder {
		t.Fatalf("expected root folder")
	}
	if tree.Hash == "" {
		t.Fatal("expected root hash")
	}

	root := RootHash(entries)
	if root != tree.Hash {
		t.Fatalf("RootHash mismatch")
	}

	// Modifying an entry must change the root hash.
	entries2 := []Entry{
		{Path: "/README.md", Type: NodeTypeFile, Size: 12, Checksum: "abc"},
		{Path: "/src/main.go", Type: NodeTypeFile, Size: 34, Checksum: "xyz"},
		{Path: "/src/util.go", Type: NodeTypeFile, Size: 56, Checksum: "ghi"},
	}
	root2 := RootHash(entries2)
	if root2 == root {
		t.Fatal("expected root hash to change after modification")
	}
}

func TestDiff(t *testing.T) {
	server := []Entry{
		{Path: "/README.md", Type: NodeTypeFile, Size: 12, Checksum: "abc"},
		{Path: "/src/main.go", Type: NodeTypeFile, Size: 34, Checksum: "def"},
	}

	client := []Entry{
		{Path: "/README.md", Type: NodeTypeFile, Size: 12, Checksum: "abc"},
		{Path: "/src/main.go", Type: NodeTypeFile, Size: 34, Checksum: "xyz"},
		{Path: "/src/util.go", Type: NodeTypeFile, Size: 56, Checksum: "ghi"},
	}

	changed := Diff(client, server)
	if len(changed) != 2 {
		t.Fatalf("expected 2 changes, got %d", len(changed))
	}
	if changed["/src/main.go"] != ChangeModified {
		t.Fatalf("expected main.go modified, got %s", changed["/src/main.go"])
	}
	if changed["/src/util.go"] != ChangeAdded {
		t.Fatalf("expected util.go added, got %s", changed["/src/util.go"])
	}

	// Reverse diff should show deletion.
	changed2 := Diff(server, client)
	if changed2["/src/util.go"] != ChangeDeleted {
		t.Fatalf("expected util.go deleted, got %s", changed2["/src/util.go"])
	}
}
