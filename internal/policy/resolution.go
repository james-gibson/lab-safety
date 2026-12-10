package policy

import "fmt"

// Resolution classes, lowest to highest authority. They mirror the guard's
// classes; a resolution action never widens a claim into a class the action did
// not declare.
const (
	ResolutionRead      = "read"
	ResolutionResolve   = "resolve"
	ResolutionLifecycle = "lifecycle"
)

// Resolution is the resolution-authority block of the manifest. It declares
// which resolution actions exist, what class each one is, which capability
// atoms it requires, and which rung a claim must hold.
//
// It is policy, not a served surface: a resolver service gets its own sheet when
// it is deployed. Until then the block is part of the declared manifest the
// guard reads, and the manifest status stays "declared".
type Resolution struct {
	Enabled bool                        `yaml:"enabled" json:"enabled"`
	Actions map[string]ResolutionAction `yaml:"actions" json:"actions"`
}

// ResolutionAction is one declared action. AlarmRequired and RequestRequired
// default to true for resolve and lifecycle actions; AutoAllowed defaults to
// false, so a known problem is never auto-fixed.
type ResolutionAction struct {
	Class           string   `yaml:"class" json:"class"`
	MinRung         int      `yaml:"min_rung" json:"min_rung"`
	Capabilities    []string `yaml:"capabilities" json:"capabilities"`
	Targets         []string `yaml:"targets,omitempty" json:"targets,omitempty"`
	AutoAllowed     bool     `yaml:"auto_allowed,omitempty" json:"auto_allowed,omitempty"`
	AlarmRequired   *bool    `yaml:"alarm_required,omitempty" json:"alarm_required,omitempty"`
	RequestRequired *bool    `yaml:"request_required,omitempty" json:"request_required,omitempty"`
}

func (r *Resolution) validate() error {
	if r == nil {
		return nil
	}
	if !r.Enabled {
		if len(r.Actions) > 0 {
			return fmt.Errorf("resolution: actions are declared while resolution is disabled")
		}
		return nil
	}
	if len(r.Actions) == 0 {
		return fmt.Errorf("resolution: enabled with no actions")
	}
	for name, a := range r.Actions {
		switch a.Class {
		case ResolutionRead, ResolutionResolve, ResolutionLifecycle:
		default:
			return fmt.Errorf("resolution action %q: class must be %q, %q, or %q, got %q",
				name, ResolutionRead, ResolutionResolve, ResolutionLifecycle, a.Class)
		}
		if a.MinRung < 0 {
			return fmt.Errorf("resolution action %q: min_rung cannot be negative", name)
		}
		if len(a.Capabilities) == 0 {
			return fmt.Errorf("resolution action %q: at least one capability atom is required", name)
		}
		for _, c := range a.Capabilities {
			if c == "" {
				return fmt.Errorf("resolution action %q: empty capability atom", name)
			}
		}
	}
	return nil
}
