package earbuds

import (
	"testing"

	"budsdeck/internal/profile"
)

func validState() State {
	return State{
		Battery:  Battery{Left: 50, Right: 60, Case: 80},
		Noise:    profile.NoiseState{Mode: profile.NoiseCancelling, Level: profile.LevelUltra},
		Switches: profile.SwitchStates{AdaptiveANC: true},
		Dual:     true,
		Gestures: profile.GestureStates{Tap2Left: 1, Tap2Right: 1, Tap3Left: 1, Tap3Right: 0, Hold: 0},
		Hold:     profile.HoldAll,
		Find:     Find{},
	}
}

func TestStateValid(t *testing.T) {
	if err := validState().Valid(); err != nil {
		t.Fatalf("valid state rejected: %v", err)
	}
	cases := map[string]func(*State){
		"battery > 100": func(s *State) { s.Battery.Right = 101 },
		"noise mode":    func(s *State) { s.Noise.Mode = 7 },
		"anc level":     func(s *State) { s.Noise.Level = 9 },
		"hold cycle":    func(s *State) { s.Hold = profile.HoldANC },
		"gesture value": func(s *State) { s.Gestures.Tap3Left = 3 },
		"hold option":   func(s *State) { s.Gestures.Hold = 2 },
	}
	for name, mutate := range cases {
		t.Run(name, func(t *testing.T) {
			s := validState()
			mutate(&s)
			if err := s.Valid(); err == nil {
				t.Fatalf("%s: Valid accepted state %+v", name, s)
			}
		})
	}
	// Zero battery slots are valid: the earbuds report 0 for a bud in the case.
	s := validState()
	s.Battery.Left = 0
	if err := s.Valid(); err != nil {
		t.Fatalf("zero battery rejected: %v", err)
	}
}
