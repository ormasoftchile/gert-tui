// Package enumui renders runbook input declarations (pkg/schema.Input,
// pkg/engine.EnumMeta) as session.FormField values for the TUI's existing
// multi-field form widget (internal/interaction.MultiFieldFormModel).
//
// This package implements the TUI side of AR-CE-2/AR-CE-3/AR-CE-6
// (.squad/decisions/inbox/barbara-client-enum-compatibility-ruling.md),
// scoped to runtime types that already exist and are public:
//
//   - pkg/schema.Input.Enum (pkg/schema.EnumConstraint, a declared-order
//     []string) carries S3 runbook-input enum members. It is the real,
//     shared DTO for member values — this package copies no schema and
//     defines no competing Input/Output struct (AR-CE-1 rule 2, CE-C-01).
//   - pkg/engine.EnumMeta (via pkg/engine.ValidatedPlan.EnumConstraints,
//     reachable from engine.RunHandle.State().Plan.Validation) carries the
//     C1 redaction verdict and member count.
//
// Barbara's ruling also calls for a preview-document-level "input
// declaration DTO" (§2, ticket T-CLIENT-ENUM-DTO). That DTO now exists as
// pkg/preview/graphdoc.InputDecl (carried on graphdoc.Document.Inputs and
// on the graphjson renderer's Document.Inputs, F-1/F-2,
// barbara-client-enum-parity-gate-review.md). BuildFieldFromDecl renders it
// directly, without building a client-owned duplicate. BuildEnumField
// remains for callers holding the runtime schema.Input/engine.EnumMeta
// pair directly (e.g. from an already-built engine.ValidatedPlan); neither
// function invents an ordering source of its own -- both take the caller's
// already-ordered declaration and render it unchanged.
package enumui

import (
	"github.com/ormasoftchile/gert-tui/internal/session"
	"github.com/ormasoftchile/gert/pkg/engine"
	"github.com/ormasoftchile/gert/pkg/preview/graphdoc"
	"github.com/ormasoftchile/gert/pkg/schema"
)

// BuildEnumField renders one runbook input declaration as a session.FormField
// suitable for interaction.NewMultiFieldFormModelWithValues.
//
//   - name is the declared input key.
//   - in is the input's declaration (must be non-nil).
//   - meta is the corresponding engine.EnumMeta (ValidatedPlan.EnumConstraints
//     keyed "inputs."+name), or nil when no plan-time enum metadata exists
//     for this input (i.e. it is not enum-constrained).
//
// Behaviour (AR-CE-3, AR-CE-6):
//   - No enum (in.Enum empty and meta nil/not redacted with zero members):
//     a plain free-text field. The value reaches the engine unchanged
//     (mandatory free-text fallback, AR-CE-3 rule 3).
//   - meta != nil && meta.Redacted (C1): a free-text field. No member is
//     ever placed in Options, Hint, or any other field. Hint states the
//     permitted count using meta.MemberCount only, never the literal
//     "<redacted>" as a member (AR-CE-6 §4).
//   - Otherwise, a closed "select" field whose Options are in.Enum's
//     declared order, verbatim (AR-CE-2, AR-CE-5): Value and Label are both
//     the exact member string — this package never relabels, sorts,
//     dedupes, or case-folds members.
//
// No auto-selection: unless defaultValue names a declared member, the
// returned field has NoAutoSelect set so the TUI form does not preselect
// the first option (AR-CE-3 rule 5). defaultValue should be in.Default
// rendered as a string when in.Default is a member; pass "" when the input
// has no plan-time-validated default.
func BuildEnumField(name string, in *schema.Input, meta *engine.EnumMeta, defaultValue string) session.FormField {
	field := session.FormField{
		Name:     name,
		Label:    name,
		Required: in != nil && in.Required,
	}
	if in != nil && in.Description != "" {
		field.Hint = in.Description
	}

	if meta != nil && meta.Redacted {
		field.EnumRedacted = true
		field.Type = "text"
		field.Hint = redactedHint(meta.MemberCount, field.Hint)
		return field
	}

	if in == nil || len(in.Enum) == 0 {
		field.Type = "text"
		return field
	}

	field.Type = "select"
	field.NoAutoSelect = true
	field.Options = make([]session.ChoiceOption, len(in.Enum))
	for i, member := range in.Enum {
		// Verbatim: Value and Label are both the exact declared string.
		// No trimming, case-folding, or NFC normalisation (AR-CE-5).
		field.Options[i] = session.ChoiceOption{Label: member, Value: member}
	}
	if defaultValue != "" && isMember(in.Enum, defaultValue) {
		field.InitialValue = defaultValue
	}
	return field
}

// BuildFieldFromDecl renders one preview-document input declaration
// (pkg/preview/graphdoc.InputDecl, the real T-CLIENT-ENUM-DTO/AR-CE-2 shape
// this package's doc comment anticipated) as a session.FormField, using the
// same rendering rules as BuildEnumField: declared order verbatim, no
// auto-selection (AR-CE-3 rule 5), redaction-safe free text with a
// member-count-only hint (AR-CE-6 §4), and mandatory free text for
// unconstrained inputs.
//
// This is the entry point used when only the parsed preview document is
// available -- e.g. cmd/gert-tui prompting for declared top-level enum
// inputs before a run starts (F-6,
// barbara-client-enum-parity-gate-review.md B-4), when no
// engine.ValidatedPlan/EnumMeta exists yet because planning has not run.
func BuildFieldFromDecl(d graphdoc.InputDecl) session.FormField {
	field := session.FormField{
		Name:     d.Name,
		Label:    d.Name,
		Required: d.Required,
	}
	if d.Description != "" {
		field.Hint = d.Description
	}

	if d.EnumRedacted {
		field.EnumRedacted = true
		field.Type = "text"
		field.Hint = redactedHint(d.EnumMemberCount, field.Hint)
		return field
	}

	if len(d.Enum) == 0 {
		field.Type = "text"
		return field
	}

	field.Type = "select"
	field.NoAutoSelect = true
	field.Options = make([]session.ChoiceOption, len(d.Enum))
	for i, member := range d.Enum {
		// Verbatim: Value and Label are both the exact declared string.
		field.Options[i] = session.ChoiceOption{Label: member, Value: member}
	}
	if def, ok := d.Default.(string); ok && def != "" && isMember(d.Enum, def) {
		field.InitialValue = def
	}
	return field
}

// redactedHint appends a "one of N permitted values" note (AR-CE-6 §4) to an
// existing hint, or returns it standalone when there is no description.
func redactedHint(memberCount int, existing string) string {
	note := memberCountNote(memberCount)
	if existing == "" {
		return note
	}
	return existing + " (" + note + ")"
}

func memberCountNote(memberCount int) string {
	if memberCount == 1 {
		return "one of 1 permitted value"
	}
	return "one of " + itoa(memberCount) + " permitted values"
}

// isMember reports whether candidate is exactly (byte-for-byte) present in
// members. Declared defaults are already ENUM-006-validated at plan time, so
// this is a membership confirmation, not a normalising comparison.
func isMember(members schema.EnumConstraint, candidate string) bool {
	for _, m := range members {
		if m == candidate {
			return true
		}
	}
	return false
}

// itoa avoids importing strconv for a single non-negative int formatting
// need.
func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	digits := [20]byte{}
	i := len(digits)
	for n > 0 {
		i--
		digits[i] = byte('0' + n%10)
		n /= 10
	}
	return string(digits[i:])
}
