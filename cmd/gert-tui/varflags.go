package main

import (
	"fmt"
	"strings"

	"github.com/ormasoftchile/gert/pkg/errkit"
)

// varFlags collects repeatable "-var name=value" flags in encounter order.
// This mirrors gert/cmd/gert/run.go's own varFlags type byte-for-byte in
// behaviour so the two CLIs bind caller variables identically (AR-CE §9
// CE-U/CE-V rows require CLI/runtime parity: the same "--var name=value"
// text must produce the same accepted/rejected outcome on both surfaces).
type varFlags []string

// String implements flag.Value.
func (v *varFlags) String() string {
	return strings.Join(*v, ",")
}

// Set implements flag.Value. Called once per "-var" occurrence, so the flag
// is naturally repeatable (flag.Var never overwrites).
func (v *varFlags) Set(value string) error {
	*v = append(*v, value)
	return nil
}

// parseVarFlags parses "name=value" pairs collected by varFlags into a map,
// exactly as cmd/gert/run.go's parseVarFlags does. Malformed pairs (missing
// "=", or an empty name) are rejected here, before anything reaches the
// engine — this is client-side flag syntax validation only, not enum
// membership validation. Membership (ENUM-008) is decided exclusively by
// the engine via run.Start -> schema.CheckCallerInputBindings; this
// function never inspects a runbook or an enum declaration, so an
// enum-constrained value that is syntactically well-formed always reaches
// the engine and is never rejected here as a "UI parse error".
func parseVarFlags(vars varFlags) (map[string]string, error) {
	out := make(map[string]string, len(vars))
	for _, pair := range vars {
		parts := strings.SplitN(pair, "=", 2)
		if len(parts) != 2 || parts[0] == "" {
			return nil, fmt.Errorf("invalid -var %q: expected name=value", pair)
		}
		out[parts[0]] = parts[1]
	}
	return out, nil
}

// formatRunError renders an error for the TUI's own stderr/exit path,
// distinguishing an engine-coded error (barbara-client-enum-compatibility-
// ruling.md §4 rule 4: "A client MUST surface the engine's code and message
// ... rather than a paraphrase") from an uncoded failure (e.g. file not
// found). It never reclassifies a coded runtime/plan error (ENUM-008,
// PKG-*, PLAN-*, ...) as a generic "parse error" — the defect this ruling
// calls D-3 in internal/serve/rpc.go's mapRunbookError, which this TUI must
// not reproduce on its own error path.
func formatRunError(err error) string {
	if err == nil {
		return ""
	}
	if coder, ok := asCoder(err); ok {
		return fmt.Sprintf("%s: %s", coder.Code(), err.Error())
	}
	return err.Error()
}

// asCoder walks err's Unwrap chain looking for an errkit.Coder, mirroring
// errors.As without requiring a concrete *errkit.Error target (schema.
// CheckCallerInputBindings and internal/parser both return *errkit.Error
// values, but this stays interface-based so any future errkit.Coder
// implementation is picked up without a TUI-side change).
func asCoder(err error) (errkit.Coder, bool) {
	for err != nil {
		if c, ok := err.(errkit.Coder); ok {
			return c, true
		}
		u, ok := err.(interface{ Unwrap() error })
		if !ok {
			return nil, false
		}
		err = u.Unwrap()
	}
	return nil, false
}
