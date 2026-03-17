package role

import (
	"strings"
	"testing"
)

func TestParse_Minimal(t *testing.T) {
	spec, err := Parse([]byte(`
version = 1
name = "reviewer"
scope = "rig"
provider = "claude"
`))
	if err != nil {
		t.Fatalf("Parse() error = %v", err)
	}
	if spec.Name != "reviewer" {
		t.Fatalf("Name = %q, want reviewer", spec.Name)
	}
	if spec.Scope != "rig" {
		t.Fatalf("Scope = %q, want rig", spec.Scope)
	}
	if spec.Provider != "claude" {
		t.Fatalf("Provider = %q, want claude", spec.Provider)
	}
	if len(spec.Tools) != 0 {
		t.Fatalf("Tools = %v, want empty", spec.Tools)
	}
	if spec.Env == nil {
		t.Fatalf("Env should be initialized to empty map")
	}
}

func TestParse_Full(t *testing.T) {
	spec, err := Parse([]byte(`
version = 1
name = "senior-reviewer"
scope = "rig"
provider = "claude"
description = "Performs thorough code reviews with security analysis."
tools = ["read", "edit", "bash", "grep", "glob"]
context = ["CLAUDE.md", "CONTRIBUTING.md", "SECURITY.md"]
constraints = ["no-write-to-main", "max-file-size-10kb"]
[env]
GT_ROLE = "senior-reviewer"
REVIEW_DEPTH = "deep"
`))
	if err != nil {
		t.Fatalf("Parse() error = %v", err)
	}
	if spec.Description != "Performs thorough code reviews with security analysis." {
		t.Fatalf("Description = %q", spec.Description)
	}
	if len(spec.Tools) != 5 {
		t.Fatalf("Tools length = %d, want 5", len(spec.Tools))
	}
	if spec.Tools[0] != "read" {
		t.Fatalf("Tools[0] = %q, want read", spec.Tools[0])
	}
	if len(spec.Context) != 3 {
		t.Fatalf("Context length = %d, want 3", len(spec.Context))
	}
	if len(spec.Constraints) != 2 {
		t.Fatalf("Constraints length = %d, want 2", len(spec.Constraints))
	}
	if spec.Env["GT_ROLE"] != "senior-reviewer" {
		t.Fatalf("GT_ROLE = %q", spec.Env["GT_ROLE"])
	}
	if spec.Env["REVIEW_DEPTH"] != "deep" {
		t.Fatalf("REVIEW_DEPTH = %q", spec.Env["REVIEW_DEPTH"])
	}
}

func TestParse_TownScope(t *testing.T) {
	spec, err := Parse([]byte(`
version = 1
name = "operator"
scope = "town"
provider = "claude"
`))
	if err != nil {
		t.Fatalf("Parse() error = %v", err)
	}
	if spec.Scope != "town" {
		t.Fatalf("Scope = %q, want town", spec.Scope)
	}
}

func TestParse_MissingVersion(t *testing.T) {
	_, err := Parse([]byte(`
name = "reviewer"
scope = "rig"
provider = "claude"
`))
	if err == nil || !strings.Contains(err.Error(), "missing version") {
		t.Fatalf("expected missing version error, got %v", err)
	}
}

func TestParse_WrongVersion(t *testing.T) {
	_, err := Parse([]byte(`
version = 99
name = "reviewer"
scope = "rig"
provider = "claude"
`))
	if err == nil || !strings.Contains(err.Error(), "unsupported version") {
		t.Fatalf("expected unsupported version error, got %v", err)
	}
}

func TestParse_InvalidName(t *testing.T) {
	cases := []string{"UPPER", "9start", "has spaces", "", "CamelCase"}
	for _, name := range cases {
		_, err := Parse([]byte(`
version = 1
name = "` + name + `"
scope = "rig"
provider = "claude"
`))
		if err == nil || !strings.Contains(err.Error(), "invalid name") {
			t.Fatalf("name %q: expected invalid name error, got %v", name, err)
		}
	}
}

func TestParse_ValidNames(t *testing.T) {
	cases := []string{"reviewer", "senior-reviewer", "crew_member_1", "a", "ops-2b"}
	for _, name := range cases {
		spec, err := Parse([]byte(`
version = 1
name = "` + name + `"
scope = "rig"
provider = "claude"
`))
		if err != nil {
			t.Fatalf("name %q: unexpected error %v", name, err)
		}
		if spec.Name != name {
			t.Fatalf("name %q: got %q", name, spec.Name)
		}
	}
}

func TestParse_InvalidScope(t *testing.T) {
	_, err := Parse([]byte(`
version = 1
name = "reviewer"
scope = "project"
provider = "claude"
`))
	if err == nil || !strings.Contains(err.Error(), "invalid scope") {
		t.Fatalf("expected invalid scope error, got %v", err)
	}
}

func TestParse_MissingProvider(t *testing.T) {
	_, err := Parse([]byte(`
version = 1
name = "reviewer"
scope = "rig"
`))
	if err == nil || !strings.Contains(err.Error(), "provider is required") {
		t.Fatalf("expected provider required error, got %v", err)
	}
}

func TestParse_UnknownFields(t *testing.T) {
	_, err := Parse([]byte(`
version = 1
name = "reviewer"
scope = "rig"
provider = "claude"
bogus_field = true
`))
	if err == nil || !strings.Contains(err.Error(), "unknown fields") {
		t.Fatalf("expected unknown fields error, got %v", err)
	}
}

func TestParse_EmptyTool(t *testing.T) {
	_, err := Parse([]byte(`
version = 1
name = "reviewer"
scope = "rig"
provider = "claude"
tools = ["read", "", "bash"]
`))
	if err == nil || !strings.Contains(err.Error(), "tools[1]") {
		t.Fatalf("expected empty tool error, got %v", err)
	}
}

func TestParse_EmptyContext(t *testing.T) {
	_, err := Parse([]byte(`
version = 1
name = "reviewer"
scope = "rig"
provider = "claude"
context = ["CLAUDE.md", ""]
`))
	if err == nil || !strings.Contains(err.Error(), "context[1]") {
		t.Fatalf("expected empty context error, got %v", err)
	}
}

func TestParse_EmptyConstraint(t *testing.T) {
	_, err := Parse([]byte(`
version = 1
name = "reviewer"
scope = "rig"
provider = "claude"
constraints = [""]
`))
	if err == nil || !strings.Contains(err.Error(), "constraints[0]") {
		t.Fatalf("expected empty constraint error, got %v", err)
	}
}

func TestLoad_FileNotFound(t *testing.T) {
	_, err := Load("/nonexistent/role.toml")
	if err == nil {
		t.Fatal("expected error for nonexistent file")
	}
}
