package components

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"budsdeck/internal/ui/icons"
)

func newTester(t *testing.T, view func(), w, h float32) *ui.Tester {
	t.Helper()
	tt := ui.NewTester(view, w, h)
	t.Cleanup(tt.Close)
	return tt
}

func TestToggleKeyboardAccessibilityAndDisabled(t *testing.T) {
	on := ui.NewSignal(false)
	disabled := ui.NewSignal(false)
	tt := newTester(t, func() {
		Toggle(
			func() bool { return on.Get() },
			"Demo switch",
			func() bool { return disabled.Get() },
			func() { on.Set(!on.Peek()) },
		)
	}, 260, 120)

	if err := tt.Focus("Demo switch"); err != nil {
		t.Fatalf("focus toggle: %v", err)
	}
	if !tt.Focused("Demo switch") {
		t.Fatal("toggle did not take keyboard focus")
	}
	info, ok := tt.AccessByRole(ui.RoleSwitch, "Demo switch")
	if !ok || info.Checked || info.Disabled {
		t.Fatalf("initial access info = %+v ok=%v", info, ok)
	}

	// Space flips it on, Enter flips it off.
	tt.Key(0, ui.KeySpace)
	tt.Frame()
	if !on.Peek() {
		t.Fatal("Space did not toggle the switch on")
	}
	if info, _ := tt.AccessByRole(ui.RoleSwitch, "Demo switch"); !info.Checked {
		t.Fatal("switch not announced as checked")
	}
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if on.Peek() {
		t.Fatal("Enter did not toggle the switch off")
	}

	// Disabled switches ignore clicks and keyboard and read as disabled.
	disabled.Set(true)
	tt.Frame()
	info, _ = tt.AccessByRole(ui.RoleSwitch, "Demo switch")
	if !info.Disabled {
		t.Fatal("switch should read disabled")
	}
	_ = tt.Click("Demo switch") // disabled elements take no input
	tt.Frame()
	if on.Peek() {
		t.Fatal("disabled switch click changed state")
	}
	tt.Key(0, ui.KeySpace)
	tt.Frame()
	if on.Peek() {
		t.Fatal("disabled switch changed state")
	}
	if u := tt.Untracked(); len(u) > 0 {
		t.Errorf("untracked reads: %v", u)
	}
}

func TestUnderlineTabsArrowKeys(t *testing.T) {
	selected := ui.NewSignal(0)
	tt := newTester(t, func() {
		UnderlineTabs(selected, []string{"Tap", "Press and hold"})
	}, 420, 120)

	if err := tt.Focus("Tap"); err != nil {
		t.Fatalf("focus first tab: %v", err)
	}
	tt.Key(0, ui.KeyRight)
	tt.Frame()
	if selected.Peek() != 1 {
		t.Fatalf("Right arrow selected %d, want 1", selected.Peek())
	}
	info, ok := tt.AccessByRole(ui.RoleTab, "Press and hold")
	if !ok || !info.Selected {
		t.Fatalf("second tab access = %+v ok=%v, want selected", info, ok)
	}
	// Clicking selects back; Home key selects the first tab.
	if err := tt.Click("Tap"); err != nil {
		t.Fatalf("click Tap: %v", err)
	}
	tt.Frame()
	if selected.Peek() != 0 {
		t.Fatalf("click selected %d, want 0", selected.Peek())
	}
	if err := tt.Focus("Tap"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyEnd)
	tt.Frame()
	if selected.Peek() != 1 {
		t.Fatalf("End selected %d, want 1", selected.Peek())
	}
}

func TestSelectRowPopoverFlow(t *testing.T) {
	value := ui.NewSignal(uint32(1))
	var chosen uint32
	pending := ui.NewSignal(false)
	choices := []Choice{{Value: 1, Label: "Play / Pause"}, {Value: 2, Label: "Next track"}, {Value: 4, Label: "None"}}
	tt := newTester(t, func() {
		SelectRow(SelectRowProps{
			Label:    "Choose action",
			Choices:  choices,
			Value:    func() uint32 { return value.Get() },
			Pending:  func() bool { return pending.Get() },
			OnChoose: func(v uint32) { chosen = v },
		})
	}, 380, 300)

	if !tt.HasText("Play / Pause") {
		t.Fatal("trigger does not show the confirmed value")
	}
	if err := tt.Focus("Choose action"); err != nil {
		t.Fatalf("focus trigger: %v", err)
	}
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	for _, label := range []string{"Play / Pause", "Next track", "None"} {
		if !tt.HasText(label) {
			t.Errorf("popup missing option %q", label)
		}
	}
	// Choosing reports the value but does not optimistically change the trigger.
	if err := tt.Click("Next track"); err != nil {
		t.Fatalf("choose Next track: %v", err)
	}
	tt.Frame()
	if chosen != 2 {
		t.Fatalf("OnChoose got %d, want 2", chosen)
	}
	if tt.HasText("Next track") {
		t.Fatal("trigger changed before the caller confirmed the value")
	}
	// Applying the confirmed value updates the trigger.
	value.Set(2)
	tt.Frame()
	if !tt.HasText("Next track") {
		t.Fatal("trigger did not follow the confirmed value")
	}

	// Escape closes the popup.
	if err := tt.Click("Choose action"); err != nil {
		t.Fatalf("reopen popover: %v", err)
	}
	tt.Frame()
	if !tt.HasText("None") {
		t.Fatal("popup did not reopen")
	}
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if tt.HasText("None") {
		t.Fatal("Escape did not close the popup")
	}

	// Pending shows a confirming label and disables the trigger.
	pending.Set(true)
	tt.Frame()
	if !tt.HasText("Confirming…") {
		t.Fatal("pending state did not show Confirming…")
	}
	_ = tt.Click("Choose action")
	tt.Frame()
	if tt.HasText("None") {
		t.Fatal("pending trigger opened the popup")
	}
	if u := tt.Untracked(); len(u) > 0 {
		t.Errorf("untracked reads: %v", u)
	}
}

func TestOptionTileAndCheckRow(t *testing.T) {
	selected := ui.NewSignal(0)
	checked := ui.NewSignal(true)
	disabledCheck := ui.NewSignal(false)
	tt := newTester(t, func() {
		ui.Column().Style(sWidthFill, sGap10, sPadding16).Children(func() {
			OptionTile(OptionTileProps{
				Icon: icons.NoiseOff, Title: "Off", Hint: "Block background noise out.",
				Selected: func() bool { return selected.Get() == 0 },
				OnSelect: func() { selected.Set(0) },
			})
			OptionTile(OptionTileProps{
				Icon: icons.NoiseANC, Title: "Noise cancelling", Hint: "Quiet.",
				Selected: func() bool { return selected.Get() == 1 },
				Pending:  func() bool { return false },
				OnSelect: func() { selected.Set(1) },
			})
			CheckRow(CheckRowProps{
				Title: "Awareness", Description: "Ambient sound mode",
				Checked:        func() bool { return checked.Get() },
				Disabled:       func() bool { return disabledCheck.Get() },
				DisabledReason: "Keep at least two modes.",
				OnToggle:       func() { checked.Set(!checked.Peek()) },
			})
		})
	}, 420, 420)

	info, ok := tt.AccessByRole(ui.RoleRadio, "Off")
	if !ok || !info.Checked {
		t.Fatalf("Off tile access = %+v ok=%v", info, ok)
	}
	if err := tt.Click("Noise cancelling"); err != nil {
		t.Fatalf("click Noise cancelling: %v", err)
	}
	tt.Frame()
	if selected.Peek() != 1 {
		t.Fatalf("selected = %d, want 1", selected.Peek())
	}
	info, _ = tt.AccessByRole(ui.RoleRadio, "Noise cancelling")
	if !info.Checked {
		t.Fatal("Noise cancelling tile not reported checked")
	}

	// Keyboard activation on the focused tile.
	if err := tt.Focus("Off"); err != nil {
		t.Fatalf("focus Off: %v", err)
	}
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if selected.Peek() != 0 {
		t.Fatalf("Enter on Off selected %d, want 0", selected.Peek())
	}

	// Check row toggles while enabled and refuses while disabled.
	if err := tt.Click("Awareness"); err != nil {
		t.Fatalf("click Awareness: %v", err)
	}
	tt.Frame()
	if checked.Peek() {
		t.Fatal("check row did not uncheck")
	}
	disabledCheck.Set(true)
	tt.Frame()
	info, _ = tt.AccessByRole(ui.RoleCheckBox, "Awareness")
	if !info.Disabled || info.Checked {
		t.Fatalf("check row access = %+v, want disabled and unchecked", info)
	}
	_ = tt.Click("Awareness")
	tt.Frame()
	if checked.Peek() {
		t.Fatal("disabled check row click changed state")
	}
	if checked.Peek() {
		t.Fatal("disabled check row changed state")
	}
}

// Style shorthands for the test view above.
var (
	sWidthFill = s.Width(s.Fill)
	sGap10     = s.Gap(10)
	sPadding16 = s.Padding(16)
)
