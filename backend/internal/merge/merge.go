package merge

import (
	"bytes"
	"strings"
)

// OpKind is the kind of diff operation.
type OpKind int

const (
	// OpEqual means the line is unchanged.
	OpEqual OpKind = iota
	// OpDelete means the line was removed.
	OpDelete
	// OpInsert means the line was added.
	OpInsert
)

// Op is a single diff operation.
type Op struct {
	Kind OpKind
	Text string
}

// Result is the output of a three-way merge.
type Result struct {
	Content    string
	HasConflict bool
}

// ThreeWay performs a line-based three-way merge of base, local, and remote.
// Non-overlapping changes are applied automatically. Overlapping changes produce
// Git-style conflict markers.
func ThreeWay(base, local, remote string) Result {
	baseLines := splitLines(base)
	localLines := splitLines(local)
	remoteLines := splitLines(remote)

	localDiff := diffLines(baseLines, localLines)
	remoteDiff := diffLines(baseLines, remoteLines)

	merged, hasConflict := applyThreeWay(localDiff, remoteDiff)
	return Result{
		Content:     strings.Join(merged, ""),
		HasConflict: hasConflict,
	}
}

func splitLines(s string) []string {
	if s == "" {
		return []string{}
	}
	return strings.SplitAfter(s, "\n")
}

// diffLines computes the difference between two slices of lines as a sequence
// of operations relative to a.
func diffLines(a, b []string) []Op {
	// Compute LCS table.
	table := make([][]int, len(a)+1)
	for i := range table {
		table[i] = make([]int, len(b)+1)
	}
	for i := 1; i <= len(a); i++ {
		for j := 1; j <= len(b); j++ {
			if a[i-1] == b[j-1] {
				table[i][j] = table[i-1][j-1] + 1
			} else if table[i-1][j] > table[i][j-1] {
				table[i][j] = table[i-1][j]
			} else {
				table[i][j] = table[i][j-1]
			}
		}
	}

	// Backtrack to produce operations.
	var ops []Op
	i, j := len(a), len(b)
	for i > 0 || j > 0 {
		if i > 0 && j > 0 && a[i-1] == b[j-1] {
			ops = append([]Op{{Kind: OpEqual, Text: a[i-1]}}, ops...)
			i--
			j--
		} else if j > 0 && (i == 0 || table[i][j-1] >= table[i-1][j]) {
			ops = append([]Op{{Kind: OpInsert, Text: b[j-1]}}, ops...)
			j--
		} else if i > 0 && (j == 0 || table[i][j-1] < table[i-1][j]) {
			ops = append([]Op{{Kind: OpDelete, Text: a[i-1]}}, ops...)
			i--
		}
	}
	return ops
}

// applyThreeWay merges two diffs that share a common base.
func applyThreeWay(localDiff, remoteDiff []Op) ([]string, bool) {
	var out []string
	hasConflict := false
	li, ri := 0, 0

	for li < len(localDiff) || ri < len(remoteDiff) {
		lOp := Op{Kind: OpEqual}
		if li < len(localDiff) {
			lOp = localDiff[li]
		}
		rOp := Op{Kind: OpEqual}
		if ri < len(remoteDiff) {
			rOp = remoteDiff[ri]
		}

		switch {
		case lOp.Kind == OpEqual && rOp.Kind == OpEqual:
			out = append(out, lOp.Text)
			li++
			ri++

		case lOp.Kind == OpEqual && rOp.Kind != OpEqual:
			// Only remote changed; apply remote operation relative to base.
			applyRemoteOp(&out, rOp)
			ri++

		case lOp.Kind != OpEqual && rOp.Kind == OpEqual:
			// Only local changed; apply local operation.
			applyLocalOp(&out, lOp)
			li++

		default:
			// Both changed. Walk through the conflicting block.
			localBlock, lNext := collectBlock(localDiff, li)
			remoteBlock, rNext := collectBlock(remoteDiff, ri)

			if blocksCompatible(localBlock, remoteBlock) {
				// Both inserted different lines at the same place; keep both.
				for _, op := range localBlock {
					if op.Kind == OpInsert {
						out = append(out, op.Text)
					}
				}
				for _, op := range remoteBlock {
					if op.Kind == OpInsert {
						out = append(out, op.Text)
					}
				}
			} else {
				hasConflict = true
				out = append(out, "<<<<<<< local\n")
				for _, op := range localBlock {
					if op.Kind == OpInsert {
						out = append(out, op.Text)
					}
				}
				out = append(out, "=======\n")
				for _, op := range remoteBlock {
					if op.Kind == OpInsert {
						out = append(out, op.Text)
					}
				}
				out = append(out, ">>>>>>> remote\n")
			}
			li = lNext
			ri = rNext
		}
	}

	return out, hasConflict
}

func applyLocalOp(out *[]string, op Op) {
	if op.Kind == OpInsert {
		*out = append(*out, op.Text)
	}
	// OpDelete means base line was removed; emit nothing.
}

func applyRemoteOp(out *[]string, op Op) {
	if op.Kind == OpInsert {
		*out = append(*out, op.Text)
	}
}

// collectBlock gathers a contiguous run of non-equal ops starting at idx.
// It returns the block and the index of the next equal/base line.
func collectBlock(diff []Op, idx int) ([]Op, int) {
	var block []Op
	i := idx
	for i < len(diff) && diff[i].Kind != OpEqual {
		block = append(block, diff[i])
		i++
	}
	return block, i
}

// blocksCompatible reports whether two non-equal blocks can be safely merged.
// Currently only two pure insertions at the same position are compatible.
func blocksCompatible(a, b []Op) bool {
	for _, op := range a {
		if op.Kind != OpInsert {
			return false
		}
	}
	for _, op := range b {
		if op.Kind != OpInsert {
			return false
		}
	}
	return true
}

// HasConflictMarkers reports whether the given content contains unresolved
// conflict markers.
func HasConflictMarkers(content string) bool {
	return bytes.Contains([]byte(content), []byte("<<<<<<<")) &&
		bytes.Contains([]byte(content), []byte("=======")) &&
		bytes.Contains([]byte(content), []byte(">>>>>>>"))
}
