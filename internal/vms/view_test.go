package vms

import "testing"

// A VM's config is read again once the VM has restarted, and only then.
func TestConsoleInfoForgottenOnRestart(t *testing.T) {
	s := &Service{consoles: map[string]consoleInfo{}, uptimes: map[string]int64{}}
	for _, step := range []struct {
		name   string
		uptime int64
		forget bool
	}{
		{"first seen", 100, false},
		{"still running", 105, false},
		{"stopped", 0, true},
		{"still stopped", 0, false},
		{"started", 3, true},
		{"running on", 10, false},
		{"restarted between looks", 2, true},
		{"running on again", 5, false},
	} {
		s.consoles["vm"] = consoleInfo{}
		s.noteUptime("vm", step.uptime)
		if _, kept := s.consoles["vm"]; kept == step.forget {
			t.Errorf("%s: kept = %v", step.name, kept)
		}
	}
}
