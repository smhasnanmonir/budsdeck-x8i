package shell

import (
	"budsdeck/internal/app"
	"budsdeck/internal/content"
	"budsdeck/internal/ui/components"
)

// statusFor maps the session phase and mode to the status pill or card label.
func statusFor(mode app.Mode, phase app.Phase) (tone components.Tone, label string, busy bool) {
	switch phase {
	case app.PhaseConnecting:
		return components.ToneAccent, content.StatusConnecting, true
	case app.PhaseReconnecting:
		return components.ToneWarning, content.StatusReconnecting, true
	case app.PhaseConnected:
		if mode == app.ModeDemo {
			return components.ToneAccent, content.StatusDemo, false
		}
		return components.ToneSuccess, content.StatusConnected, false
	default:
		return components.ToneNeutral, content.StatusOffline, false
	}
}
