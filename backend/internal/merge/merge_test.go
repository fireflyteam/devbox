package merge

import (
	"strings"
	"testing"
)

func TestThreeWayNoConflict(t *testing.T) {
	base := "line1\nline2\nline3\n"
	local := "line1\nline2 local\nline3\n"
	remote := "line1\nline2 remote\nline3\n"

	res := ThreeWay(base, local, remote)
	if !res.HasConflict {
		t.Fatal("expected conflict because both sides changed line2")
	}
	if !strings.Contains(res.Content, "<<<<<<< local") {
		t.Fatal("expected conflict markers")
	}
}

func TestThreeWayAutoMerge(t *testing.T) {
	base := "line1\nline2\nline3\n"
	local := "line1\nline2\nlocal only\nline3\n"
	remote := "line1\nremote only\nline2\nline3\n"

	res := ThreeWay(base, local, remote)
	if res.HasConflict {
		t.Fatalf("expected no conflict, got:\n%s", res.Content)
	}
	if !strings.Contains(res.Content, "local only") {
		t.Fatal("missing local insertion")
	}
	if !strings.Contains(res.Content, "remote only") {
		t.Fatal("missing remote insertion")
	}
}

func TestThreeWayRemoteDeleteLocalModify(t *testing.T) {
	base := "line1\nline2\nline3\n"
	local := "line1\nline2 modified\nline3\n"
	remote := "line1\nline3\n"

	res := ThreeWay(base, local, remote)
	if !res.HasConflict {
		t.Fatal("expected conflict")
	}
}

func TestHasConflictMarkers(t *testing.T) {
	if HasConflictMarkers("clean text") {
		t.Fatal("false positive")
	}
	if !HasConflictMarkers("<<<<<<< local\na\n=======\nb\n>>>>>>> remote") {
		t.Fatal("should detect markers")
	}
}
