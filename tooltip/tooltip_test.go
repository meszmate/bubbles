package tooltip

import (
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

func TestLayoutFallbackPlacement(t *testing.T) {
	m := New(
		WithContent("tip"),
		WithVisible(true),
		WithStyle(lipgloss.NewStyle()),
		WithArrow(false),
		WithPlacement(Top),
	)
	m.SetViewport(20, 5)
	m.SetAnchor(10, 0, 1, 1)

	layout, ok := m.Layout("")
	if !ok {
		t.Fatal("expected layout to be available")
	}

	if layout.Placement != Bottom {
		t.Fatalf("expected fallback placement %q, got %q", Bottom, layout.Placement)
	}
}

func TestAutoPlacementChoosesLargestSide(t *testing.T) {
	m := New(
		WithContent("tip"),
		WithVisible(true),
		WithStyle(lipgloss.NewStyle()),
		WithArrow(false),
		WithPlacement(Auto),
		WithOffset(0, 0),
	)
	m.SetViewport(40, 10)
	m.SetAnchor(1, 5, 1, 1)

	layout, ok := m.Layout("")
	if !ok {
		t.Fatal("expected layout to be available")
	}

	if layout.Placement != Right {
		t.Fatalf("expected auto placement %q, got %q", Right, layout.Placement)
	}
}

func TestShiftKeepsTooltipInViewport(t *testing.T) {
	m := New(
		WithContent("1234567890"),
		WithVisible(true),
		WithStyle(lipgloss.NewStyle()),
		WithArrow(false),
		WithPlacement(Top),
		WithOffset(0, 0),
	)
	m.SetViewport(15, 6)
	m.SetAnchor(14, 3, 1, 1)

	layout, ok := m.Layout("")
	if !ok {
		t.Fatal("expected layout to be available")
	}

	if layout.X < 0 {
		t.Fatalf("expected non-negative x, got %d", layout.X)
	}
	if layout.X > 5 {
		t.Fatalf("expected x to be shifted into viewport, got %d", layout.X)
	}
}

func TestArrowRendering(t *testing.T) {
	m := New(
		WithContent("tip"),
		WithVisible(true),
		WithStyle(lipgloss.NewStyle()),
		WithPlacement(Top),
		WithOffset(0, 0),
		WithArrowChars(ArrowChars{
			Up:    "^",
			Right: ">",
			Down:  "v",
			Left:  "<",
		}),
	)
	m.SetViewport(30, 10)
	m.SetAnchor(15, 5, 1, 1)

	layout, ok := m.Layout("")
	if !ok {
		t.Fatal("expected layout to be available")
	}

	lines := strings.Split(layout.View, "\n")
	if len(lines) != 2 {
		t.Fatalf("expected tooltip view with arrow line, got %d lines", len(lines))
	}

	if !strings.Contains(lines[len(lines)-1], "v") {
		t.Fatalf("expected bottom arrow glyph in %q", lines[len(lines)-1])
	}
}

func TestShowHideDelay(t *testing.T) {
	m := New(
		WithContent("tip"),
		WithDelays(time.Nanosecond, time.Nanosecond),
	)

	cmd := m.Show()
	if cmd == nil {
		t.Fatal("expected show command")
	}
	if m.Visible {
		t.Fatal("expected tooltip to remain hidden until show delay message")
	}

	m, _ = m.Update(cmd())
	if !m.Visible {
		t.Fatal("expected tooltip to be visible after show delay message")
	}

	cmd = m.Hide()
	if cmd == nil {
		t.Fatal("expected hide command")
	}
	if !m.Visible {
		t.Fatal("expected tooltip to remain visible until hide delay message")
	}

	m, _ = m.Update(cmd())
	if m.Visible {
		t.Fatal("expected tooltip to be hidden after hide delay message")
	}
}

func TestFollowCursor(t *testing.T) {
	m := New(WithFollowCursor(true))
	mouse := tea.MouseMotionMsg{X: 7, Y: 3}

	m, _ = m.Update(mouse)
	anchor := m.Anchor()

	if anchor.X != 7 || anchor.Y != 3 {
		t.Fatalf("unexpected anchor position: %+v", anchor)
	}
	if anchor.Width != 1 || anchor.Height != 1 {
		t.Fatalf("expected point anchor, got %+v", anchor)
	}
}

func TestRenderOverlaysTooltip(t *testing.T) {
	base := strings.Join([]string{
		"....................",
		"....................",
		"....................",
		"....................",
	}, "\n")

	m := New(
		WithContent("tip"),
		WithVisible(true),
		WithStyle(lipgloss.NewStyle()),
		WithArrow(false),
		WithPlacement(Bottom),
		WithOffset(0, 0),
	)
	m.SetViewport(20, 4)
	m.SetAnchor(5, 0, 1, 1)

	rendered := m.Render(base)
	if !strings.Contains(rendered, "tip") {
		t.Fatalf("expected rendered view to contain tooltip content; got %q", rendered)
	}
}
