package role

import (
	"bytes"
	"fmt"
	"os"
	"regexp"
	"sort"
	"strings"

	"github.com/BurntSushi/toml"
)

const CurrentVersion = 1

var namePattern = regexp.MustCompile(`^[a-z][a-z0-9_-]*$`)

type RoleSpec struct {
	Version     int               `toml:"version" json:"version"`
	Name        string            `toml:"name" json:"name"`
	Scope       string            `toml:"scope" json:"scope"`
	Provider    string            `toml:"provider" json:"provider"`
	Description string            `toml:"description,omitempty" json:"description,omitempty"`
	Tools       []string          `toml:"tools,omitempty" json:"tools,omitempty"`
	Context     []string          `toml:"context,omitempty" json:"context,omitempty"`
	Constraints []string          `toml:"constraints,omitempty" json:"constraints,omitempty"`
	Env         map[string]string `toml:"env,omitempty" json:"env,omitempty"`
}

func Load(path string) (*RoleSpec, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("reading %s: %w", path, err)
	}
	spec, err := Parse(data)
	if err != nil {
		return nil, fmt.Errorf("parsing %s: %w", path, err)
	}
	return spec, nil
}

func Parse(data []byte) (*RoleSpec, error) {
	var raw RoleSpec
	meta, err := toml.NewDecoder(bytes.NewReader(data)).Decode(&raw)
	if err != nil {
		return nil, fmt.Errorf("decoding TOML: %w", err)
	}
	if undecoded := meta.Undecoded(); len(undecoded) > 0 {
		keys := make([]string, 0, len(undecoded))
		for _, key := range undecoded {
			keys = append(keys, key.String())
		}
		sort.Strings(keys)
		return nil, fmt.Errorf("unknown fields: %s", strings.Join(keys, ", "))
	}

	raw.Name = strings.TrimSpace(raw.Name)
	raw.Scope = strings.TrimSpace(raw.Scope)
	raw.Provider = strings.TrimSpace(raw.Provider)

	if err := validate(&raw); err != nil {
		return nil, err
	}

	if raw.Env == nil {
		raw.Env = make(map[string]string)
	}

	return &raw, nil
}

func validate(r *RoleSpec) error {
	switch r.Version {
	case 0:
		return fmt.Errorf("missing version (expected %d)", CurrentVersion)
	case CurrentVersion:
	default:
		return fmt.Errorf("unsupported version %d (expected %d)", r.Version, CurrentVersion)
	}

	if !namePattern.MatchString(r.Name) {
		return fmt.Errorf("invalid name %q: use lowercase letters, numbers, '_' or '-'", r.Name)
	}

	switch r.Scope {
	case "town", "rig":
	default:
		return fmt.Errorf("invalid scope %q: expected \"town\" or \"rig\"", r.Scope)
	}

	if strings.TrimSpace(r.Provider) == "" {
		return fmt.Errorf("provider is required")
	}

	for i, t := range r.Tools {
		if strings.TrimSpace(t) == "" {
			return fmt.Errorf("tools[%d] must not be empty", i)
		}
	}

	for i, c := range r.Context {
		if strings.TrimSpace(c) == "" {
			return fmt.Errorf("context[%d] must not be empty", i)
		}
	}

	for i, c := range r.Constraints {
		if strings.TrimSpace(c) == "" {
			return fmt.Errorf("constraints[%d] must not be empty", i)
		}
	}

	return nil
}
