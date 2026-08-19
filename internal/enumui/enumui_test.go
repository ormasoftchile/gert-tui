package enumui

import (
	"testing"

	"github.com/ormasoftchile/gert/pkg/engine"
	"github.com/ormasoftchile/gert/pkg/schema"
)

// TestBuildEnumField_DeclaredOrderPreserved verifies AR-CE-2/AR-CE-5: the
// rendered Options list matches in.Enum's declared order exactly — no
// sorting, no dedup, no relabelling.
func TestBuildEnumField_DeclaredOrderPreserved(t *testing.T) {
	in := &schema.Input{
		Type: "string",
		Enum: schema.EnumConstraint{"staging", "prod", "dev"},
	}
	field := BuildEnumField("env_name", in, nil, "")

	if field.Type != "select" {
		t.Fatalf("Type = %q, want select", field.Type)
	}
	want := []string{"staging", "prod", "dev"}
	if len(field.Options) != len(want) {
		t.Fatalf("len(Options) = %d, want %d", len(field.Options), len(want))
	}
	for i, w := range want {
		if field.Options[i].Value != w || field.Options[i].Label != w {
			t.Errorf("Options[%d] = %+v, want Value=Label=%q", i, field.Options[i], w)
		}
	}
}

// TestBuildEnumField_CaseOnlyDistinctMembersPreserved covers AR-ENUM-4 /
// AR-CE-5 rule 5: case-only-distinct members are legal and must remain
// distinguishable — no case-insensitive dedupe.
func TestBuildEnumField_CaseOnlyDistinctMembersPreserved(t *testing.T) {
	in := &schema.Input{
		Type: "string",
		Enum: schema.EnumConstraint{"Prod", "prod"},
	}
	field := BuildEnumField("env_name", in, nil, "")
	if len(field.Options) != 2 {
		t.Fatalf("len(Options) = %d, want 2 (no case-insensitive dedupe)", len(field.Options))
	}
	if field.Options[0].Value != "Prod" || field.Options[1].Value != "prod" {
		t.Errorf("Options = %+v, want [Prod, prod] verbatim in declared order", field.Options)
	}
}

// TestBuildEnumField_NonEnumInputIsFreeText covers AR-CE-3 rule 3: absence
// of enum means a mandatory free-text fallback.
func TestBuildEnumField_NonEnumInputIsFreeText(t *testing.T) {
	in := &schema.Input{Type: "string"}
	field := BuildEnumField("hostname", in, nil, "")
	if field.Type == "select" {
		t.Errorf("Type = %q, want a free-text type for a non-enum input", field.Type)
	}
	if len(field.Options) != 0 {
		t.Errorf("Options = %+v, want empty for a non-enum input", field.Options)
	}
}

// TestBuildEnumField_RedactedNeverCarriesMembers is the regression test for
// AR-CE-6 §4 / C1: enumRedacted MUST fall back to free text and MUST NOT
// expose any member anywhere, including in the hint.
func TestBuildEnumField_RedactedNeverCarriesMembers(t *testing.T) {
	in := &schema.Input{
		Type: "string",
		Enum: schema.EnumConstraint{"secret-a", "secret-b", "secret-c"},
	}
	meta := &engine.EnumMeta{Redacted: true, MemberCount: 3}
	field := BuildEnumField("token", in, meta, "")

	if field.Type == "select" {
		t.Fatal("redacted enum must not render as a select")
	}
	if len(field.Options) != 0 {
		t.Fatalf("Options = %+v, want empty for a redacted declaration", field.Options)
	}
	if !field.EnumRedacted {
		t.Error("EnumRedacted = false, want true")
	}
	for _, member := range in.Enum {
		if containsSubstring(field.Hint, member) {
			t.Errorf("Hint %q leaks member %q", field.Hint, member)
		}
	}
	if containsSubstring(field.Hint, "<redacted>") {
		t.Errorf("Hint %q must not render the literal <redacted> marker as a member", field.Hint)
	}
	if !containsSubstring(field.Hint, "3") {
		t.Errorf("Hint %q should mention the member count (3)", field.Hint)
	}
}

// TestBuildEnumField_NoAutoSelectionWithoutDefault is the regression test
// for AR-CE-3 rule 5: a required input with no default must not auto-select
// the first member.
func TestBuildEnumField_NoAutoSelectionWithoutDefault(t *testing.T) {
	in := &schema.Input{
		Type:     "string",
		Required: true,
		Enum:     schema.EnumConstraint{"prod", "staging"},
	}
	field := BuildEnumField("env_name", in, nil, "")
	if !field.NoAutoSelect {
		t.Error("NoAutoSelect = false, want true for a required enum input with no default")
	}
	if field.InitialValue != "" {
		t.Errorf("InitialValue = %q, want empty", field.InitialValue)
	}
}

// TestBuildEnumField_DefaultPreselectsOnlyWhenMember covers AR-CE-6 rule 2:
// default preselects, and only if it is a member.
func TestBuildEnumField_DefaultPreselectsOnlyWhenMember(t *testing.T) {
	in := &schema.Input{
		Type: "string",
		Enum: schema.EnumConstraint{"prod", "staging"},
	}

	field := BuildEnumField("env_name", in, nil, "staging")
	if field.InitialValue != "staging" {
		t.Errorf("InitialValue = %q, want staging", field.InitialValue)
	}

	// A non-member default (should never happen post-ENUM-006, but the
	// client must not repair it into a preselection either).
	field2 := BuildEnumField("env_name", in, nil, "not-a-member")
	if field2.InitialValue != "" {
		t.Errorf("InitialValue = %q, want empty for a non-member default", field2.InitialValue)
	}
}

// TestBuildEnumField_NonASCIIMembersIntact covers CE-U-05: non-ASCII
// members must be rendered and carried intact.
func TestBuildEnumField_NonASCIIMembersIntact(t *testing.T) {
	in := &schema.Input{
		Type: "string",
		Enum: schema.EnumConstraint{"café", "北京", "naïve"},
	}
	field := BuildEnumField("locale", in, nil, "")
	for i, want := range []string{"café", "北京", "naïve"} {
		if field.Options[i].Value != want {
			t.Errorf("Options[%d].Value = %q, want %q", i, field.Options[i].Value, want)
		}
	}
}

// TestBuildEnumField_RequiredCarriedThrough ensures the Required flag
// mirrors the declaration so the TUI form's own required-field rule (not an
// enum-specific rule) governs blocking submission of an absent value
// (AR-CE-6 rule 3).
func TestBuildEnumField_RequiredCarriedThrough(t *testing.T) {
	in := &schema.Input{Type: "string", Required: true, Enum: schema.EnumConstraint{"a", "b"}}
	field := BuildEnumField("x", in, nil, "")
	if !field.Required {
		t.Error("Required = false, want true")
	}

	in2 := &schema.Input{Type: "string", Required: false, Enum: schema.EnumConstraint{"a", "b"}}
	field2 := BuildEnumField("x", in2, nil, "")
	if field2.Required {
		t.Error("Required = true, want false")
	}
}

func containsSubstring(s, substr string) bool {
	if substr == "" {
		return true
	}
	for i := 0; i+len(substr) <= len(s); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}

