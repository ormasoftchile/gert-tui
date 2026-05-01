package session

import "strings"

// NodeStatus matches pkg/engine/run.go StepStatus* constants exactly.
type NodeStatus string

const (
	NodeStatusPending   NodeStatus = "pending"
	NodeStatusRunning   NodeStatus = "running"
	NodeStatusWaiting   NodeStatus = "waiting"   // paused for manual/approve input
	NodeStatusCompleted NodeStatus = "completed"
	NodeStatusFailed    NodeStatus = "failed"
	NodeStatusSkipped   NodeStatus = "skipped" // branch not taken
	NodeStatusDenied    NodeStatus = "denied"  // approval rejected
)

// NodeKind identifies what type of step this node represents.
type NodeKind string

const (
	NodeKindCLI      NodeKind = "cli"
	NodeKindTool     NodeKind = "tool"
	NodeKindDisplay  NodeKind = "display"
	NodeKindManual   NodeKind = "manual"
	NodeKindApprove  NodeKind = "approve"
	NodeKindBranch   NodeKind = "branch"
	NodeKindIterate  NodeKind = "iterate"
	NodeKindParallel NodeKind = "parallel"
	NodeKindNoop     NodeKind = "noop"
	NodeKindInvoke   NodeKind = "invoke"
)

// RunbookRef stores metadata for a unique runbook file in the graph.
// Stored once per runbook to avoid duplication across nodes.
type RunbookRef struct {
	ID          string // "main" | "include:<alias>" | "include:<parent>/<alias>"
	FilePath    string // absolute or relative path to .runbook.yaml
	RunbookName string // from meta.name in YAML
	ParentRefID string // empty for root; references parent RunbookRef.ID for includes
	ImportAlias string // empty for root; the alias used in parent's include statement
}

// StepRef stores metadata for a unique (runbook, step) pair.
// Shared by all runtime nodes created from the same step specification.
type StepRef struct {
	ID        string   // "<runbook-ref-id>:<step-id>"
	RunbookID string   // FK → RunbookRef.ID
	StepID    string   // step identifier from YAML
	StepName  string   // human-readable name
	StepKind  NodeKind // cli, tool, display, manual, approve, branch, iterate, etc.
}

// RunNode is a single node in the execution graph.
type RunNode struct {
	ID        string
	Name      string
	Kind      NodeKind
	Status    NodeStatus
	Depth     int      // 0 = top-level, >0 = sub-step
	ParentID  string   // empty if top-level
	ChildIDs  []string // populated for branch/iterate/parallel
	Output    string   // accumulated output for this node
	StepRefID string   // FK → StepRef.ID; empty if provenance unknown
	Iteration int      // 0 for non-iterate; N for Nth iteration
}

// NodeEvent is a transport-agnostic event applied to the graph.
// Maps to engine events: step/started, step/completed, step/failed, step/output, etc.
type NodeEvent struct {
	NodeID string
	Status NodeStatus // empty string = output-only update
	Output string     // empty string = status-only update
}

// RunGraph is the surface-agnostic step graph for a single run.
// NOT goroutine-safe — callers must synchronize if needed.
type RunGraph struct {
	nodes     map[string]*RunNode
	order     []string
	focusedID string
	listeners []func(*RunGraph)
	runbooks  map[string]*RunbookRef // key = RunbookRef.ID
	steps     map[string]*StepRef    // key = StepRef.ID
}

// NewRunGraph creates an empty RunGraph.
func NewRunGraph() *RunGraph {
	return &RunGraph{
		nodes:    make(map[string]*RunNode),
		runbooks: make(map[string]*RunbookRef),
		steps:    make(map[string]*StepRef),
	}
}

// AddNode adds a node to the graph. Panics if a node with the same ID already exists.
func (g *RunGraph) AddNode(node RunNode) {
	if _, exists := g.nodes[node.ID]; exists {
		panic("session: RunGraph.AddNode: duplicate node ID: " + node.ID)
	}
	n := node
	g.nodes[n.ID] = &n
	g.order = append(g.order, n.ID)
	g.fireListeners()
}

// Apply updates node status and/or appends output. If the node doesn't exist yet,
// Apply is a no-op (graceful — events may arrive before AddNode during startup).
// Fires OnChange listeners after any state mutation.
func (g *RunGraph) Apply(e NodeEvent) {
	node, ok := g.nodes[e.NodeID]
	if !ok {
		return
	}
	mutated := false
	if e.Status != "" {
		node.Status = e.Status
		mutated = true
	}
	if e.Output != "" {
		node.Output += e.Output
		mutated = true
	}
	if mutated {
		g.fireListeners()
	}
}

// Focus sets the focused node by ID. Panics if ID is unknown.
// Fires OnChange listeners.
func (g *RunGraph) Focus(nodeID string) {
	if _, ok := g.nodes[nodeID]; !ok {
		panic("session: RunGraph.Focus: unknown node ID: " + nodeID)
	}
	if g.focusedID == nodeID {
		return
	}
	g.focusedID = nodeID
	g.fireListeners()
}

// Unfocus clears the focused node.
// Fires OnChange listeners.
func (g *RunGraph) Unfocus() {
	if g.focusedID == "" {
		return
	}
	g.focusedID = ""
	g.fireListeners()
}

// Focused returns the currently focused RunNode, or nil if none is focused.
func (g *RunGraph) Focused() *RunNode {
	if g.focusedID == "" {
		return nil
	}
	return g.nodes[g.focusedID]
}

// Node returns the RunNode for the given ID, or nil if not found.
func (g *RunGraph) Node(id string) *RunNode {
	return g.nodes[id]
}

// Nodes returns all nodes in insertion order.
func (g *RunGraph) Nodes() []*RunNode {
	if len(g.order) == 0 {
		return nil
	}
	result := make([]*RunNode, len(g.order))
	for i, id := range g.order {
		result[i] = g.nodes[id]
	}
	return result
}

// Len returns the count of nodes in the graph.
func (g *RunGraph) Len() int {
	return len(g.order)
}

// FocusedOutput returns the output for the focused node.
// If no node is focused, returns the aggregate output of all nodes in insertion order,
// separated by "\n---\n" (blank separator between nodes with output).
func (g *RunGraph) FocusedOutput() string {
	if g.focusedID != "" {
		return g.nodes[g.focusedID].Output
	}
	var parts []string
	for _, id := range g.order {
		if out := g.nodes[id].Output; out != "" {
			parts = append(parts, out)
		}
	}
	return strings.Join(parts, "\n---\n")
}

// OnChange registers a function to call after any state mutation (AddNode, Apply, Focus, Unfocus).
// Listeners are called synchronously and must be fast (no blocking I/O).
// Multiple listeners are supported; they are called in registration order.
func (g *RunGraph) OnChange(fn func(*RunGraph)) {
	g.listeners = append(g.listeners, fn)
}

func (g *RunGraph) fireListeners() {
	for _, fn := range g.listeners {
		fn(g)
	}
}

// RegisterRunbook adds a runbook to the provenance table.
// Panics if a runbook with the same ID already exists.
func (g *RunGraph) RegisterRunbook(ref RunbookRef) {
	if _, exists := g.runbooks[ref.ID]; exists {
		panic("session: RunGraph.RegisterRunbook: duplicate runbook ID: " + ref.ID)
	}
	r := ref
	g.runbooks[r.ID] = &r
}

// RegisterStep adds a step reference to the provenance table.
// Panics if a step with the same ID already exists.
func (g *RunGraph) RegisterStep(ref StepRef) {
	if _, exists := g.steps[ref.ID]; exists {
		panic("session: RunGraph.RegisterStep: duplicate step ID: " + ref.ID)
	}
	s := ref
	g.steps[s.ID] = &s
}

// GetRunbookRef returns the runbook metadata for a given RunbookRef.ID.
// Returns nil if not found.
func (g *RunGraph) GetRunbookRef(runbookID string) *RunbookRef {
	return g.runbooks[runbookID]
}

// GetStepRef returns the step metadata for a given StepRef.ID.
// Returns nil if not found.
func (g *RunGraph) GetStepRef(stepRefID string) *StepRef {
	return g.steps[stepRefID]
}

// GetNodeProvenance returns the full provenance chain for a given runtime node.
// Returns (stepRef, runbookRef, includeChain) or (nil, nil, nil) if node not found
// or has no provenance.
//
// includeChain is ordered from root → leaf (e.g., ["main", "include:check", "include:check/nested"]).
func (g *RunGraph) GetNodeProvenance(nodeID string) (stepRef *StepRef, runbookRef *RunbookRef, includeChain []*RunbookRef) {
	node := g.nodes[nodeID]
	if node == nil || node.StepRefID == "" {
		return nil, nil, nil
	}

	stepRef = g.steps[node.StepRefID]
	if stepRef == nil {
		return nil, nil, nil
	}

	runbookRef = g.runbooks[stepRef.RunbookID]
	if runbookRef == nil {
		return stepRef, nil, nil
	}

	// Walk up the include chain
	includeChain = []*RunbookRef{runbookRef}
	current := runbookRef
	for current.ParentRefID != "" {
		parent := g.runbooks[current.ParentRefID]
		if parent == nil {
			break // orphaned reference (shouldn't happen)
		}
		includeChain = append([]*RunbookRef{parent}, includeChain...)
		current = parent
	}

	return stepRef, runbookRef, includeChain
}
