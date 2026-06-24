package merkle

import (
	"crypto/sha256"
	"encoding/hex"
	"sort"
)

// NodeType identifies whether a tree node represents a file or folder.
type NodeType string

const (
	NodeTypeFile   NodeType = "file"
	NodeTypeFolder NodeType = "folder"
)

// TreeNode is a node in a directory Merkle tree.
type TreeNode struct {
	Hash     string      `json:"hash"`
	Path     string      `json:"path"`
	Type     NodeType    `json:"type"`
	Size     int64       `json:"size,omitempty"`
	Checksum string      `json:"checksum,omitempty"`
	Children []*TreeNode `json:"children,omitempty"`
}

// Entry is a flat description of a file or folder used to build a tree.
type Entry struct {
	Path     string
	Type     NodeType
	Size     int64
	Checksum string
}

// nodeHash computes the hash for a tree node.
func nodeHash(path string, t NodeType, size int64, checksum string, childHashes []string) string {
	h := sha256.New()
	h.Write([]byte(path))
	h.Write([]byte{0})
	h.Write([]byte(t))
	h.Write([]byte{0})
	h.Write([]byte(checksum))
	h.Write([]byte{0})
	for _, ch := range childHashes {
		h.Write([]byte(ch))
		h.Write([]byte{0})
	}
	return hex.EncodeToString(h.Sum(nil))
}

// BuildTree constructs a hierarchical Merkle tree from flat entries.
// Entries must use absolute workspace-relative paths (e.g. "/README.md").
func BuildTree(entries []Entry) *TreeNode {
	root := &TreeNode{Path: "/", Type: NodeTypeFolder}
	byPath := map[string]*TreeNode{"/": root}

	// Ensure all parent folders exist, attaching them to their parents.
	for _, e := range entries {
		ensureParents(byPath, e.Path)
	}

	// Attach entries to their parent folders.
	for _, e := range entries {
		if e.Path == "/" {
			continue
		}
		node := &TreeNode{
			Path:     e.Path,
			Type:     e.Type,
			Size:     e.Size,
			Checksum: e.Checksum,
		}
		if e.Type == NodeTypeFile {
			node.Hash = leafHash(e)
		}
		byPath[e.Path] = node

		parentPath := parentOf(e.Path)
		parent := byPath[parentPath]
		parent.Children = append(parent.Children, node)
	}

	computeFolderHashes(root)
	return root
}

// RootHash returns the hash of the tree root.
func RootHash(entries []Entry) string {
	tree := BuildTree(entries)
	if tree == nil {
		return ""
	}
	return tree.Hash
}

// ChangeType describes how a path differs between client and server trees.
// The perspective is "what the server needs to do to match the client":
//   - added: client has the path, server does not (server must add)
//   - modified: both sides have the path but content differs (server must update)
//   - deleted: server has the path, client does not (server must delete)
type ChangeType string

const (
	ChangeAdded    ChangeType = "added"
	ChangeModified ChangeType = "modified"
	ChangeDeleted  ChangeType = "deleted"
)

// Diff compares a client tree against a server tree and returns paths that
// differ. Maps are keyed by absolute path.
func Diff(clientEntries, serverEntries []Entry) (changed map[string]ChangeType) {
	clientByPath := make(map[string]Entry, len(clientEntries))
	for _, e := range clientEntries {
		clientByPath[e.Path] = e
	}
	serverByPath := make(map[string]Entry, len(serverEntries))
	for _, e := range serverEntries {
		serverByPath[e.Path] = e
	}

	changed = make(map[string]ChangeType)
	for path, ce := range clientByPath {
		se, ok := serverByPath[path]
		if !ok {
			changed[path] = ChangeAdded
			continue
		}
		if ce.Type != se.Type || ce.Checksum != se.Checksum || ce.Size != se.Size {
			changed[path] = ChangeModified
		}
	}
	for path := range serverByPath {
		if _, ok := clientByPath[path]; !ok {
			changed[path] = ChangeDeleted
		}
	}
	return changed
}

func leafHash(e Entry) string {
	return nodeHash(e.Path, e.Type, e.Size, e.Checksum, nil)
}

func computeFolderHashes(n *TreeNode) string {
	if n.Type == NodeTypeFile {
		return n.Hash
	}
	childHashes := make([]string, len(n.Children))
	for i := range n.Children {
		childHashes[i] = computeFolderHashes(n.Children[i])
	}
	sort.Strings(childHashes)
	n.Hash = nodeHash(n.Path, n.Type, 0, "", childHashes)
	return n.Hash
}

func ensureParents(byPath map[string]*TreeNode, p string) {
	if p == "/" || p == "" {
		return
	}
	parent := parentOf(p)
	ensureParents(byPath, parent)
	if _, ok := byPath[p]; ok {
		return
	}
	node := &TreeNode{Path: p, Type: NodeTypeFolder, Children: []*TreeNode{}}
	byPath[p] = node
	parentNode := byPath[parent]
	parentNode.Children = append(parentNode.Children, node)
}

func parentOf(p string) string {
	if p == "/" {
		return "/"
	}
	// Trim trailing slash for folders if present.
	for len(p) > 1 && p[len(p)-1] == '/' {
		p = p[:len(p)-1]
	}
	for i := len(p) - 1; i >= 0; i-- {
		if p[i] == '/' {
			if i == 0 {
				return "/"
			}
			return p[:i]
		}
	}
	return "/"
}
