package session

import (
	"strings"
	"testing"
)

func TestEmptyGraph(t *testing.T) {
	g := NewRunGraph()
	if nodes := g.Nodes(); len(nodes) != 0 {
		t.Fatalf("expected empty Nodes(), got %d", len(nodes))
	}
	if out := g.FocusedOutput(); out != "" {
		t.Fatalf("expected empty FocusedOutput(), got %q", out)
	}
	if g.Len() != 0 {
		t.Fatalf("expected Len() == 0, got %d", g.Len())
	}
}

func TestAddNodeRoundTrip(t *testing.T) {
	g := NewRunGraph()
	g.AddNode(RunNode{ID: "a", Name: "Step A", Kind: NodeKindCLI, Status: NodeStatusPending})
	node := g.Node("a")
	if node == nil {
		t.Fatal("expected node, got nil")
	}
	if node.Name != "Step A" || node.Kind != NodeKindCLI || node.Status != NodeStatusPending {
		t.Fatalf("round-trip mismatch: %+v", node)
	}
}

func TestAddNodePanicOnDuplicate(t *testing.T) {
	g := NewRunGraph()
	g.AddNode(RunNode{ID: "a"})
	defer func() {
		if r := recover(); r == nil {
			t.Fatal("expected panic on duplicate AddNode")
		}
	}()
	g.AddNode(RunNode{ID: "a"})
}

func TestApplyStatusUpdate(t *testing.T) {
	g := NewRunGraph()
	g.AddNode(RunNode{ID: "a", Status: NodeStatusPending})
	g.Apply(NodeEvent{NodeID: "a", Status: NodeStatusRunning})
	if g.Node("a").Status != NodeStatusRunning {
		t.Fatalf("expected running, got %s", g.Node("a").Status)
	}
}

func TestApplyOutputAppend(t *testing.T) {
	g := NewRunGraph()
	g.AddNode(RunNode{ID: "a"})
	g.Apply(NodeEvent{NodeID: "a", Output: "hello "})
	g.Apply(NodeEvent{NodeID: "a", Output: "world"})
	if g.Node("a").Output != "hello world" {
		t.Fatalf("expected accumulated output, got %q", g.Node("a").Output)
	}
}

func TestApplyUnknownNodeNoPanic(t *testing.T) {
	g := NewRunGraph()
	// Should not panic
	g.Apply(NodeEvent{NodeID: "nonexistent", Status: NodeStatusRunning, Output: "out"})
}

func TestApplyOutputOnlyDoesNotResetStatus(t *testing.T) {
	g := NewRunGraph()
	g.AddNode(RunNode{ID: "a", Status: NodeStatusRunning})
	g.Apply(NodeEvent{NodeID: "a", Output: "some output"}) // Status is empty
	if g.Node("a").Status != NodeStatusRunning {
		t.Fatalf("status should not change, got %s", g.Node("a").Status)
	}
}

func TestFocusAndFocused(t *testing.T) {
	g := NewRunGraph()
	g.AddNode(RunNode{ID: "a"})
	g.Focus("a")
	focused := g.Focused()
	if focused == nil || focused.ID != "a" {
		t.Fatalf("expected focused node 'a', got %v", focused)
	}
}

func TestFocusPanicOnUnknown(t *testing.T) {
	g := NewRunGraph()
	defer func() {
		if r := recover(); r == nil {
			t.Fatal("expected panic on Focus unknown ID")
		}
	}()
	g.Focus("unknown")
}

func TestFocusSameIDIsNoop(t *testing.T) {
	g := NewRunGraph()
	g.AddNode(RunNode{ID: "a"})
	g.Focus("a")
	count := 0
	g.OnChange(func(_ *RunGraph) { count++ })
	g.Focus("a") // same ID — should not fire listeners
	if count != 0 {
		t.Fatalf("expected no listener calls for same-ID focus, got %d", count)
	}
}

func TestUnfocus(t *testing.T) {
	g := NewRunGraph()
	g.AddNode(RunNode{ID: "a"})
	g.Focus("a")
	g.Unfocus()
	if g.Focused() != nil {
		t.Fatal("expected nil after Unfocus")
	}
}

func TestUnfocusIdempotent(t *testing.T) {
	g := NewRunGraph()
	count := 0
	g.OnChange(func(_ *RunGraph) { count++ })
	g.Unfocus() // no focus set — should not fire
	if count != 0 {
		t.Fatalf("expected no listener call for no-op Unfocus, got %d", count)
	}
}

func TestFocusedOutputWhenFocused(t *testing.T) {
	g := NewRunGraph()
	g.AddNode(RunNode{ID: "a", Output: "node a output"})
	g.AddNode(RunNode{ID: "b", Output: "node b output"})
	g.Focus("a")
	out := g.FocusedOutput()
	if out != "node a output" {
		t.Fatalf("expected focused output, got %q", out)
	}
}

func TestFocusedOutputAggregateWhenUnfocused(t *testing.T) {
	g := NewRunGraph()
	g.AddNode(RunNode{ID: "a", Output: "alpha"})
	g.AddNode(RunNode{ID: "b", Output: ""}) // no output — should be excluded
	g.AddNode(RunNode{ID: "c", Output: "gamma"})
	out := g.FocusedOutput()
	expected := "alpha\n---\ngamma"
	if out != expected {
		t.Fatalf("expected %q, got %q", expected, out)
	}
}

func TestOnChangeFiresAfterMutations(t *testing.T) {
	g := NewRunGraph()
	var ops []string
	g.OnChange(func(_ *RunGraph) { ops = append(ops, "fired") })

	g.AddNode(RunNode{ID: "a"})                                  // fire
	g.Apply(NodeEvent{NodeID: "a", Status: NodeStatusRunning})   // fire
	g.Apply(NodeEvent{NodeID: "a", Output: "out"})               // fire
	g.Focus("a")                                                  // fire
	g.Unfocus()                                                   // fire
	g.Apply(NodeEvent{NodeID: "nonexistent", Output: "ignored"}) // no-op, no fire

	if len(ops) != 5 {
		t.Fatalf("expected 5 listener calls, got %d", len(ops))
	}
}

func TestOnChangeMultipleListenersInOrder(t *testing.T) {
	g := NewRunGraph()
	var order []int
	g.OnChange(func(_ *RunGraph) { order = append(order, 1) })
	g.OnChange(func(_ *RunGraph) { order = append(order, 2) })
	g.OnChange(func(_ *RunGraph) { order = append(order, 3) })

	g.AddNode(RunNode{ID: "a"})

	if len(order) != 3 || order[0] != 1 || order[1] != 2 || order[2] != 3 {
		t.Fatalf("expected listeners called in order [1 2 3], got %v", order)
	}
}

func TestDepthAndParentIDPreserved(t *testing.T) {
	g := NewRunGraph()
	g.AddNode(RunNode{ID: "parent", Depth: 0})
	g.AddNode(RunNode{ID: "child", Depth: 1, ParentID: "parent", ChildIDs: []string{"grandchild"}})
	child := g.Node("child")
	if child.Depth != 1 || child.ParentID != "parent" || len(child.ChildIDs) != 1 {
		t.Fatalf("depth/parent/child metadata not preserved: %+v", child)
	}
}

func TestLen(t *testing.T) {
	g := NewRunGraph()
	if g.Len() != 0 {
		t.Fatalf("expected 0, got %d", g.Len())
	}
	g.AddNode(RunNode{ID: "a"})
	g.AddNode(RunNode{ID: "b"})
	if g.Len() != 2 {
		t.Fatalf("expected 2, got %d", g.Len())
	}
}

func TestNodesInsertionOrder(t *testing.T) {
	g := NewRunGraph()
	g.AddNode(RunNode{ID: "first"})
	g.AddNode(RunNode{ID: "second"})
	g.AddNode(RunNode{ID: "third"})
	nodes := g.Nodes()
	ids := []string{nodes[0].ID, nodes[1].ID, nodes[2].ID}
	expected := []string{"first", "second", "third"}
	for i, id := range ids {
		if id != expected[i] {
			t.Fatalf("insertion order violated at index %d: got %s, want %s", i, id, expected[i])
		}
	}
}

func TestFocusedOutputChangesWithFocus(t *testing.T) {
g := NewRunGraph()
g.AddNode(RunNode{ID: "a", Name: "Alpha"})
g.AddNode(RunNode{ID: "b", Name: "Beta"})
g.Apply(NodeEvent{NodeID: "a", Output: "alpha output"})
g.Apply(NodeEvent{NodeID: "b", Output: "beta output"})

// Unfocused: all outputs in aggregate
all := g.FocusedOutput()
if !strings.Contains(all, "alpha output") || !strings.Contains(all, "beta output") {
t.Fatalf("unfocused: expected both outputs, got: %q", all)
}

// Focus a: only alpha output
g.Focus("a")
focused := g.FocusedOutput()
if !strings.Contains(focused, "alpha output") {
t.Errorf("focused on a: expected alpha output, got %q", focused)
}
if strings.Contains(focused, "beta output") {
t.Errorf("focused on a: should NOT contain beta output, got %q", focused)
}

// Focus b: only beta output
g.Focus("b")
focused = g.FocusedOutput()
if !strings.Contains(focused, "beta output") {
t.Errorf("focused on b: expected beta output, got %q", focused)
}
if strings.Contains(focused, "alpha output") {
t.Errorf("focused on b: should NOT contain alpha output, got %q", focused)
}

// Unfocus: back to all
g.Unfocus()
all2 := g.FocusedOutput()
if !strings.Contains(all2, "alpha output") || !strings.Contains(all2, "beta output") {
t.Fatalf("after unfocus: expected both outputs again, got: %q", all2)
}
}

func TestFocusCycleIndexNavigation(t *testing.T) {
g := NewRunGraph()
ids := []string{"s1", "s2", "s3"}
for _, id := range ids {
g.AddNode(RunNode{ID: id, Name: id})
g.Apply(NodeEvent{NodeID: id, Output: "output of " + id})
}

// Simulate ↓ navigation: focus s1, s2, s3 in sequence
for i, id := range ids {
g.Focus(id)
if g.Focused() == nil || g.Focused().ID != id {
t.Errorf("step %d: expected focused=%s, got=%v", i, id, g.Focused())
}
out := g.FocusedOutput()
if !strings.Contains(out, "output of "+id) {
t.Errorf("step %d: focused output missing expected content, got: %q", i, out)
}
}

// Unfocus and verify aggregate
g.Unfocus()
if g.Focused() != nil {
t.Error("expected nil after Unfocus")
}
}

func TestRegisterRunbookAndGet(t *testing.T) {
	g := NewRunGraph()
	ref := RunbookRef{
		ID:          "main",
		FilePath:    "/path/to/main.runbook.yaml",
		RunbookName: "Main Runbook",
		ParentRefID: "",
		ImportAlias: "",
	}
	g.RegisterRunbook(ref)
	got := g.GetRunbookRef("main")
	if got == nil {
		t.Fatal("expected runbook, got nil")
	}
	if got.ID != "main" || got.FilePath != "/path/to/main.runbook.yaml" || got.RunbookName != "Main Runbook" {
		t.Fatalf("round-trip mismatch: %+v", got)
	}
}

func TestRegisterRunbookPanicOnDuplicate(t *testing.T) {
	g := NewRunGraph()
	ref := RunbookRef{ID: "main"}
	g.RegisterRunbook(ref)
	defer func() {
		if r := recover(); r == nil {
			t.Fatal("expected panic on duplicate RegisterRunbook")
		}
	}()
	g.RegisterRunbook(ref)
}

func TestGetRunbookRefReturnsNilIfNotFound(t *testing.T) {
	g := NewRunGraph()
	got := g.GetRunbookRef("nonexistent")
	if got != nil {
		t.Fatalf("expected nil, got %+v", got)
	}
}

func TestRegisterStepAndGet(t *testing.T) {
	g := NewRunGraph()
	ref := StepRef{
		ID:        "main:deploy",
		RunbookID: "main",
		StepID:    "deploy",
		StepName:  "Deploy Application",
		StepKind:  NodeKindCLI,
	}
	g.RegisterStep(ref)
	got := g.GetStepRef("main:deploy")
	if got == nil {
		t.Fatal("expected step, got nil")
	}
	if got.ID != "main:deploy" || got.StepID != "deploy" || got.StepName != "Deploy Application" || got.StepKind != NodeKindCLI {
		t.Fatalf("round-trip mismatch: %+v", got)
	}
}

func TestRegisterStepPanicOnDuplicate(t *testing.T) {
	g := NewRunGraph()
	ref := StepRef{ID: "main:deploy"}
	g.RegisterStep(ref)
	defer func() {
		if r := recover(); r == nil {
			t.Fatal("expected panic on duplicate RegisterStep")
		}
	}()
	g.RegisterStep(ref)
}

func TestGetStepRefReturnsNilIfNotFound(t *testing.T) {
	g := NewRunGraph()
	got := g.GetStepRef("nonexistent")
	if got != nil {
		t.Fatalf("expected nil, got %+v", got)
	}
}

func TestGetNodeProvenanceNoProvenance(t *testing.T) {
	g := NewRunGraph()
	g.AddNode(RunNode{ID: "node-001", Name: "Some Node", StepRefID: ""}) // no provenance
	stepRef, runbookRef, chain := g.GetNodeProvenance("node-001")
	if stepRef != nil || runbookRef != nil || chain != nil {
		t.Fatalf("expected (nil, nil, nil) for node with no provenance, got (%v, %v, %v)", stepRef, runbookRef, chain)
	}
}

func TestGetNodeProvenanceNodeNotFound(t *testing.T) {
	g := NewRunGraph()
	stepRef, runbookRef, chain := g.GetNodeProvenance("nonexistent")
	if stepRef != nil || runbookRef != nil || chain != nil {
		t.Fatalf("expected (nil, nil, nil) for nonexistent node, got (%v, %v, %v)", stepRef, runbookRef, chain)
	}
}

func TestGetNodeProvenanceRootStep(t *testing.T) {
	g := NewRunGraph()
	// Register root runbook
	g.RegisterRunbook(RunbookRef{
		ID:          "main",
		FilePath:    "/path/to/main.runbook.yaml",
		RunbookName: "Main Runbook",
		ParentRefID: "",
		ImportAlias: "",
	})
	// Register step
	g.RegisterStep(StepRef{
		ID:        "main:deploy",
		RunbookID: "main",
		StepID:    "deploy",
		StepName:  "Deploy Application",
		StepKind:  NodeKindCLI,
	})
	// Add node
	g.AddNode(RunNode{
		ID:        "node-001",
		Name:      "Deploy Application",
		StepRefID: "main:deploy",
		Iteration: 0,
	})

	stepRef, runbookRef, chain := g.GetNodeProvenance("node-001")
	if stepRef == nil || stepRef.ID != "main:deploy" {
		t.Fatalf("expected stepRef with ID 'main:deploy', got %v", stepRef)
	}
	if runbookRef == nil || runbookRef.ID != "main" {
		t.Fatalf("expected runbookRef with ID 'main', got %v", runbookRef)
	}
	if len(chain) != 1 || chain[0].ID != "main" {
		t.Fatalf("expected chain of length 1 with 'main', got %v", chain)
	}
}

func TestGetNodeProvenanceIncludedStep(t *testing.T) {
	g := NewRunGraph()
	// Register root runbook
	g.RegisterRunbook(RunbookRef{
		ID:          "main",
		FilePath:    "/path/to/main.runbook.yaml",
		RunbookName: "Main Runbook",
		ParentRefID: "",
		ImportAlias: "",
	})
	// Register included runbook
	g.RegisterRunbook(RunbookRef{
		ID:          "include:check",
		FilePath:    "/path/to/check.runbook.yaml",
		RunbookName: "Check Service",
		ParentRefID: "main",
		ImportAlias: "check",
	})
	// Register step in included runbook
	g.RegisterStep(StepRef{
		ID:        "include:check:ping",
		RunbookID: "include:check",
		StepID:    "ping",
		StepName:  "Ping Host",
		StepKind:  NodeKindCLI,
	})
	// Add node
	g.AddNode(RunNode{
		ID:        "node-002",
		Name:      "Ping Host",
		StepRefID: "include:check:ping",
		Iteration: 0,
	})

	stepRef, runbookRef, chain := g.GetNodeProvenance("node-002")
	if stepRef == nil || stepRef.ID != "include:check:ping" {
		t.Fatalf("expected stepRef with ID 'include:check:ping', got %v", stepRef)
	}
	if runbookRef == nil || runbookRef.ID != "include:check" {
		t.Fatalf("expected runbookRef with ID 'include:check', got %v", runbookRef)
	}
	if len(chain) != 2 {
		t.Fatalf("expected chain of length 2, got %d", len(chain))
	}
	if chain[0].ID != "main" || chain[1].ID != "include:check" {
		t.Fatalf("expected chain ['main', 'include:check'], got %v", []string{chain[0].ID, chain[1].ID})
	}
}

func TestGetNodeProvenanceNestedInclude(t *testing.T) {
	g := NewRunGraph()
	// Register root runbook
	g.RegisterRunbook(RunbookRef{ID: "main", FilePath: "/main.yaml", RunbookName: "Main", ParentRefID: "", ImportAlias: ""})
	// Register first-level include
	g.RegisterRunbook(RunbookRef{ID: "include:check", FilePath: "/check.yaml", RunbookName: "Check", ParentRefID: "main", ImportAlias: "check"})
	// Register second-level include
	g.RegisterRunbook(RunbookRef{ID: "include:check/nested", FilePath: "/nested.yaml", RunbookName: "Nested", ParentRefID: "include:check", ImportAlias: "nested"})
	// Register step in doubly-nested runbook
	g.RegisterStep(StepRef{ID: "include:check/nested:ping", RunbookID: "include:check/nested", StepID: "ping", StepName: "Ping", StepKind: NodeKindCLI})
	// Add node
	g.AddNode(RunNode{ID: "node-003", StepRefID: "include:check/nested:ping"})

	stepRef, runbookRef, chain := g.GetNodeProvenance("node-003")
	if stepRef == nil || stepRef.ID != "include:check/nested:ping" {
		t.Fatalf("expected stepRef 'include:check/nested:ping', got %v", stepRef)
	}
	if runbookRef == nil || runbookRef.ID != "include:check/nested" {
		t.Fatalf("expected runbookRef 'include:check/nested', got %v", runbookRef)
	}
	if len(chain) != 3 {
		t.Fatalf("expected chain of length 3, got %d", len(chain))
	}
	expectedIDs := []string{"main", "include:check", "include:check/nested"}
	for i, ref := range chain {
		if ref.ID != expectedIDs[i] {
			t.Fatalf("chain[%d]: expected %s, got %s", i, expectedIDs[i], ref.ID)
		}
	}
}

func TestIterationFieldPreserved(t *testing.T) {
	g := NewRunGraph()
	g.AddNode(RunNode{ID: "node-iter-0", Iteration: 0})
	g.AddNode(RunNode{ID: "node-iter-1", Iteration: 1})
	g.AddNode(RunNode{ID: "node-iter-5", Iteration: 5})
	if g.Node("node-iter-0").Iteration != 0 {
		t.Errorf("expected Iteration=0, got %d", g.Node("node-iter-0").Iteration)
	}
	if g.Node("node-iter-1").Iteration != 1 {
		t.Errorf("expected Iteration=1, got %d", g.Node("node-iter-1").Iteration)
	}
	if g.Node("node-iter-5").Iteration != 5 {
		t.Errorf("expected Iteration=5, got %d", g.Node("node-iter-5").Iteration)
	}
}
