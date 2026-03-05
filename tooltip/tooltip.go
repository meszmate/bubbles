// Package tooltip provides a highly customizable tooltip component for Bubble
// Tea applications.
package tooltip

import (
	"sort"
	"strings"
	"sync/atomic"
	"time"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
)

// Internal ID management. Used to ensure delayed show/hide messages are routed
// only to the tooltip that emitted them.
var lastID int64

func nextID() int {
	return int(atomic.AddInt64(&lastID, 1))
}

// Placement controls where a tooltip should be placed relative to its anchor.
type Placement int

// Available tooltip placements.
const (
	Top Placement = iota
	TopStart
	TopEnd
	Right
	RightStart
	RightEnd
	Bottom
	BottomStart
	BottomEnd
	Left
	LeftStart
	LeftEnd
	Auto
	AutoStart
	AutoEnd
)

// String returns a string representation of a placement.
func (p Placement) String() string {
	switch p {
	case Top:
		return "top"
	case TopStart:
		return "top-start"
	case TopEnd:
		return "top-end"
	case Right:
		return "right"
	case RightStart:
		return "right-start"
	case RightEnd:
		return "right-end"
	case Bottom:
		return "bottom"
	case BottomStart:
		return "bottom-start"
	case BottomEnd:
		return "bottom-end"
	case Left:
		return "left"
	case LeftStart:
		return "left-start"
	case LeftEnd:
		return "left-end"
	case Auto:
		return "auto"
	case AutoStart:
		return "auto-start"
	case AutoEnd:
		return "auto-end"
	default:
		return "unknown"
	}
}

type side int

const (
	sideTop side = iota
	sideRight
	sideBottom
	sideLeft
)

type align int

const (
	alignCenter align = iota
	alignStart
	alignEnd
)

// Anchor is the rectangle to which the tooltip is attached.
type Anchor struct {
	X      int
	Y      int
	Width  int
	Height int
}

func (a Anchor) normalized() Anchor {
	if a.Width < 1 {
		a.Width = 1
	}
	if a.Height < 1 {
		a.Height = 1
	}
	return a
}

func (a Anchor) centerX() int {
	return a.X + (a.Width / 2)
}

func (a Anchor) centerY() int {
	return a.Y + (a.Height / 2)
}

// ArrowChars defines the arrow glyphs used for each pointing direction.
type ArrowChars struct {
	Up    string
	Right string
	Down  string
	Left  string
}

// DefaultArrowChars are the default arrow glyphs.
var DefaultArrowChars = ArrowChars{
	Up:    "▲",
	Right: "▶",
	Down:  "▼",
	Left:  "◀",
}

// Layout describes a tooltip rendering layout.
type Layout struct {
	X         int
	Y         int
	View      string
	Placement Placement
}

// Model is the tooltip component model.
type Model struct {
	// Content is the tooltip body text.
	Content string

	// Style is the style used to render the tooltip body.
	Style lipgloss.Style

	// ArrowStyle is the style used to render the arrow glyph.
	ArrowStyle lipgloss.Style

	// ArrowChars controls which glyphs are rendered for arrows.
	ArrowChars ArrowChars

	// Visible controls whether the tooltip should be shown.
	Visible bool

	// Placement controls the preferred placement relative to the anchor.
	Placement Placement

	// FallbackPlacements controls placement fallback order when Flip is enabled.
	// Auto-like values are allowed and will be expanded.
	FallbackPlacements []Placement

	// Flip enables trying fallback placements when the preferred placement
	// doesn't fit.
	Flip bool

	// Shift enables clamping the tooltip inside the viewport.
	Shift bool

	// CollisionPadding is the minimum distance kept from viewport edges.
	CollisionPadding int

	// MainAxisOffset pushes the tooltip away from the anchor along the placement
	// axis.
	MainAxisOffset int

	// CrossAxisOffset offsets the tooltip along the axis perpendicular to
	// placement.
	CrossAxisOffset int

	// OffsetX and OffsetY apply absolute offsets after placement math.
	OffsetX int
	OffsetY int

	// MaxWidth and MaxHeight bound the tooltip body dimensions when > 0.
	MaxWidth  int
	MaxHeight int

	// ShowDelay and HideDelay delay visibility changes.
	ShowDelay time.Duration
	HideDelay time.Duration

	// HideOnEsc closes the tooltip when Esc is pressed.
	HideOnEsc bool

	// FollowCursor continuously tracks mouse coordinates as the anchor point.
	FollowCursor bool

	// ShowArrow controls whether an arrow is rendered.
	ShowArrow bool

	// ArrowPadding keeps arrows away from tooltip corners.
	ArrowPadding int

	anchor         Anchor
	viewportWidth  int
	viewportHeight int
	id             int
	showTag        int
	hideTag        int
}

// Option sets a value in New.
type Option func(*Model)

// New returns a tooltip model with defaults.
func New(opts ...Option) Model {
	m := Model{
		Placement:        Top,
		Flip:             true,
		Shift:            true,
		CollisionPadding: 0,
		MainAxisOffset:   1,
		CrossAxisOffset:  0,
		ShowDelay:        0,
		HideDelay:        0,
		HideOnEsc:        true,
		ShowArrow:        true,
		ArrowPadding:     1,
		ArrowChars:       DefaultArrowChars,
		Style: lipgloss.NewStyle().
			Padding(0, 1).
			Border(lipgloss.RoundedBorder()),
		id: nextID(),
	}

	for _, opt := range opts {
		opt(&m)
	}

	return m
}

// Init exists to satisfy the tea.Model interface.
func (m Model) Init() tea.Cmd {
	return nil
}

// Update handles delayed visibility events and optional escape/mouse behavior.
func (m Model) Update(msg tea.Msg) (Model, tea.Cmd) {
	switch msg := msg.(type) {
	case showTimeoutMsg:
		if msg.id != m.id || msg.tag != m.showTag {
			return m, nil
		}
		m.Visible = true
	case hideTimeoutMsg:
		if msg.id != m.id || msg.tag != m.hideTag {
			return m, nil
		}
		m.Visible = false
	case tea.KeyPressMsg:
		if m.HideOnEsc && msg.String() == "esc" {
			m.Visible = false
			m.showTag++
			m.hideTag++
		}
	case tea.MouseMsg:
		if m.FollowCursor {
			mouse := msg.Mouse()
			m.SetAnchorPoint(mouse.X, mouse.Y)
		}
	}

	return m, nil
}

// View returns the body view only. Use Render to position and overlay the
// tooltip over existing content.
func (m Model) View() string {
	if !m.Visible {
		return ""
	}
	return m.bodyView()
}

// SetViewport sets the tooltip viewport bounds.
func (m *Model) SetViewport(width, height int) {
	m.viewportWidth = max(width, 0)
	m.viewportHeight = max(height, 0)
}

// Viewport returns the tooltip viewport bounds.
func (m Model) Viewport() (width, height int) {
	return m.viewportWidth, m.viewportHeight
}

// SetAnchor sets the anchor rectangle.
func (m *Model) SetAnchor(x, y, width, height int) {
	m.anchor = Anchor{
		X:      x,
		Y:      y,
		Width:  width,
		Height: height,
	}.normalized()
}

// SetAnchorPoint sets a single-cell anchor.
func (m *Model) SetAnchorPoint(x, y int) {
	m.SetAnchor(x, y, 1, 1)
}

// Anchor returns the current anchor.
func (m Model) Anchor() Anchor {
	return m.anchor
}

// Show opens the tooltip, optionally after ShowDelay.
func (m *Model) Show() tea.Cmd {
	m.hideTag++
	if m.ShowDelay <= 0 {
		m.Visible = true
		return nil
	}

	m.showTag++
	return m.deferShow(m.id, m.showTag)
}

// Open is an alias for Show.
func (m *Model) Open() tea.Cmd {
	return m.Show()
}

// Hide closes the tooltip, optionally after HideDelay.
func (m *Model) Hide() tea.Cmd {
	m.showTag++
	if m.HideDelay <= 0 {
		m.Visible = false
		return nil
	}

	m.hideTag++
	return m.deferHide(m.id, m.hideTag)
}

// Close is an alias for Hide.
func (m *Model) Close() tea.Cmd {
	return m.Hide()
}

// Toggle toggles tooltip visibility while honoring delays.
func (m *Model) Toggle() tea.Cmd {
	if m.Visible {
		return m.Hide()
	}
	return m.Show()
}

// Layout computes the tooltip layout for the given base content.
func (m Model) Layout(base string) (Layout, bool) {
	if !m.Visible || m.Content == "" {
		return Layout{}, false
	}

	viewportWidth, viewportHeight := m.viewportSize(base)
	if viewportWidth <= 0 || viewportHeight <= 0 {
		return Layout{}, false
	}

	anchor := m.anchor.normalized()
	body := m.bodyView()
	if body == "" {
		return Layout{}, false
	}

	placements := m.candidatePlacements(anchor, viewportWidth, viewportHeight)
	if len(placements) == 0 {
		return Layout{}, false
	}

	padding := max(m.CollisionPadding, 0)
	var (
		chosen placementLayout
		found  bool
	)

	for _, p := range placements {
		fullW, fullH := m.tooltipSize(body, p)
		x, y := m.positionForPlacement(anchor, p, fullW, fullH)
		x, y = m.applyOffsets(p, x, y)

		candidate := placementLayout{
			placement: p,
			x:         x,
			y:         y,
			width:     fullW,
			height:    fullH,
			area:      visibleArea(x, y, fullW, fullH, viewportWidth, viewportHeight, padding),
			fits:      fitsViewport(x, y, fullW, fullH, viewportWidth, viewportHeight, padding),
		}

		if !found || (!chosen.fits && candidate.fits) || (!chosen.fits && !candidate.fits && candidate.area > chosen.area) {
			chosen = candidate
			found = true
		}

		if candidate.fits {
			break
		}
	}

	if !found {
		return Layout{}, false
	}

	if m.Shift {
		chosen.x, chosen.y = shiftIntoViewport(
			chosen.x,
			chosen.y,
			chosen.width,
			chosen.height,
			viewportWidth,
			viewportHeight,
			padding,
		)
	}

	view := m.composeTooltip(body, chosen.placement, chosen.x, chosen.y)
	if view == "" {
		return Layout{}, false
	}

	return Layout{
		X:         chosen.x,
		Y:         chosen.y,
		View:      view,
		Placement: chosen.placement,
	}, true
}

// Render overlays the tooltip onto base content and returns the resulting
// string.
func (m Model) Render(base string) string {
	layout, ok := m.Layout(base)
	if !ok {
		return base
	}

	root := lipgloss.NewLayer(base)
	root.AddLayers(
		lipgloss.NewLayer(layout.View).
			X(layout.X).
			Y(layout.Y),
	)

	return lipgloss.NewCompositor(root).Render()
}

// WithContent sets the tooltip content.
func WithContent(content string) Option {
	return func(m *Model) {
		m.Content = content
	}
}

// WithVisible sets the initial visibility.
func WithVisible(visible bool) Option {
	return func(m *Model) {
		m.Visible = visible
	}
}

// WithStyle sets the body style.
func WithStyle(style lipgloss.Style) Option {
	return func(m *Model) {
		m.Style = style
	}
}

// WithArrowStyle sets the arrow style.
func WithArrowStyle(style lipgloss.Style) Option {
	return func(m *Model) {
		m.ArrowStyle = style
	}
}

// WithArrow sets whether the tooltip arrow should be rendered.
func WithArrow(show bool) Option {
	return func(m *Model) {
		m.ShowArrow = show
	}
}

// WithArrowChars sets arrow glyphs.
func WithArrowChars(chars ArrowChars) Option {
	return func(m *Model) {
		m.ArrowChars = chars
	}
}

// WithArrowPadding sets arrow corner padding.
func WithArrowPadding(padding int) Option {
	return func(m *Model) {
		m.ArrowPadding = max(padding, 0)
	}
}

// WithPlacement sets the preferred tooltip placement.
func WithPlacement(placement Placement) Option {
	return func(m *Model) {
		m.Placement = placement
	}
}

// WithFallbackPlacements sets the fallback placement order.
func WithFallbackPlacements(placements ...Placement) Option {
	return func(m *Model) {
		m.FallbackPlacements = placements
	}
}

// WithFlip sets placement fallback behavior.
func WithFlip(enabled bool) Option {
	return func(m *Model) {
		m.Flip = enabled
	}
}

// WithShift sets viewport clamping behavior.
func WithShift(enabled bool) Option {
	return func(m *Model) {
		m.Shift = enabled
	}
}

// WithCollisionPadding sets viewport edge padding.
func WithCollisionPadding(padding int) Option {
	return func(m *Model) {
		m.CollisionPadding = max(padding, 0)
	}
}

// WithOffset sets main-axis and cross-axis offsets.
func WithOffset(mainAxis, crossAxis int) Option {
	return func(m *Model) {
		m.MainAxisOffset = mainAxis
		m.CrossAxisOffset = crossAxis
	}
}

// WithPositionOffset sets absolute X/Y offsets.
func WithPositionOffset(x, y int) Option {
	return func(m *Model) {
		m.OffsetX = x
		m.OffsetY = y
	}
}

// WithMaxWidth sets the tooltip max body width.
func WithMaxWidth(width int) Option {
	return func(m *Model) {
		m.MaxWidth = max(width, 0)
	}
}

// WithMaxHeight sets the tooltip max body height.
func WithMaxHeight(height int) Option {
	return func(m *Model) {
		m.MaxHeight = max(height, 0)
	}
}

// WithDelays sets show/hide delays.
func WithDelays(show, hide time.Duration) Option {
	return func(m *Model) {
		m.ShowDelay = max(show, 0)
		m.HideDelay = max(hide, 0)
	}
}

// WithHideOnEsc sets whether the tooltip closes on Esc.
func WithHideOnEsc(enabled bool) Option {
	return func(m *Model) {
		m.HideOnEsc = enabled
	}
}

// WithFollowCursor sets whether the tooltip tracks mouse coordinates.
func WithFollowCursor(enabled bool) Option {
	return func(m *Model) {
		m.FollowCursor = enabled
	}
}

type showTimeoutMsg struct {
	id  int
	tag int
}

type hideTimeoutMsg struct {
	id  int
	tag int
}

func (m Model) deferShow(id, tag int) tea.Cmd {
	return tea.Tick(m.ShowDelay, func(time.Time) tea.Msg {
		return showTimeoutMsg{
			id:  id,
			tag: tag,
		}
	})
}

func (m Model) deferHide(id, tag int) tea.Cmd {
	return tea.Tick(m.HideDelay, func(time.Time) tea.Msg {
		return hideTimeoutMsg{
			id:  id,
			tag: tag,
		}
	})
}

func (m Model) viewportSize(base string) (w, h int) {
	w, h = m.viewportWidth, m.viewportHeight
	baseW, baseH := lipgloss.Size(base)

	if w <= 0 {
		w = baseW
	}
	if h <= 0 {
		h = baseH
	}

	return w, h
}

func (m Model) bodyView() string {
	if m.Content == "" {
		return ""
	}

	style := m.Style
	if m.MaxWidth > 0 {
		style = style.MaxWidth(m.MaxWidth)
	}
	if m.MaxHeight > 0 {
		style = style.MaxHeight(m.MaxHeight)
	}

	return style.Render(m.Content)
}

func (m Model) candidatePlacements(anchor Anchor, viewportWidth, viewportHeight int) []Placement {
	var ordered []Placement

	ordered = append(ordered, m.expandPlacement(m.Placement, anchor, viewportWidth, viewportHeight)...)

	if m.Flip {
		if len(m.FallbackPlacements) > 0 {
			for _, p := range m.FallbackPlacements {
				ordered = append(ordered, m.expandPlacement(p, anchor, viewportWidth, viewportHeight)...)
			}
		} else {
			for _, p := range defaultFallbacks(m.Placement) {
				ordered = append(ordered, m.expandPlacement(p, anchor, viewportWidth, viewportHeight)...)
			}
		}
	}

	return dedupePlacements(ordered)
}

func (m Model) expandPlacement(p Placement, anchor Anchor, viewportWidth, viewportHeight int) []Placement {
	switch p {
	case Auto:
		return autoPlacements(anchor, viewportWidth, viewportHeight, alignCenter)
	case AutoStart:
		return autoPlacements(anchor, viewportWidth, viewportHeight, alignStart)
	case AutoEnd:
		return autoPlacements(anchor, viewportWidth, viewportHeight, alignEnd)
	default:
		return []Placement{p}
	}
}

func (m Model) tooltipSize(body string, placement Placement) (width, height int) {
	bodyWidth, bodyHeight := lipgloss.Size(body)
	if bodyWidth <= 0 || bodyHeight <= 0 {
		return 0, 0
	}

	s, _ := decomposePlacement(placement)
	arrow := m.arrowForPlacement(placement)
	arrow = firstLine(arrow)
	arrowWidth := ansi.StringWidth(arrow)
	if !m.ShowArrow || arrowWidth == 0 {
		return bodyWidth, bodyHeight
	}

	switch s {
	case sideTop, sideBottom:
		return max(bodyWidth, arrowWidth), bodyHeight + 1
	default:
		return bodyWidth + arrowWidth, bodyHeight
	}
}

func (m Model) composeTooltip(body string, placement Placement, x, y int) string {
	bodyWidth, bodyHeight := lipgloss.Size(body)
	if bodyWidth <= 0 || bodyHeight <= 0 {
		return ""
	}

	s, _ := decomposePlacement(placement)

	if !m.ShowArrow {
		return body
	}

	arrow := firstLine(m.ArrowStyle.Render(m.arrowForPlacement(placement)))
	arrowWidth := ansi.StringWidth(arrow)
	if arrowWidth == 0 {
		return body
	}

	switch s {
	case sideTop, sideBottom:
		fullWidth := max(bodyWidth, arrowWidth)
		lines := padLines(strings.Split(body, "\n"), fullWidth, bodyHeight)

		anchorX := m.anchor.normalized().centerX() - x - (arrowWidth / 2)
		arrowX := clampArrowOffset(anchorX, fullWidth, arrowWidth, m.ArrowPadding)
		arrowLine := padRight(strings.Repeat(" ", max(arrowX, 0))+arrow, fullWidth)

		if s == sideTop {
			lines = append(lines, arrowLine)
		} else {
			lines = append([]string{arrowLine}, lines...)
		}

		return strings.Join(lines, "\n")

	case sideLeft, sideRight:
		lines := strings.Split(body, "\n")
		lines = padLines(lines, bodyWidth, bodyHeight)

		anchorY := m.anchor.normalized().centerY() - y
		arrowY := clampArrowLine(anchorY, len(lines), m.ArrowPadding)
		spaceArrow := strings.Repeat(" ", arrowWidth)

		for i, line := range lines {
			glyph := spaceArrow
			if i == arrowY {
				glyph = arrow
			}

			if s == sideLeft {
				lines[i] = line + glyph
			} else {
				lines[i] = glyph + line
			}
		}

		return strings.Join(lines, "\n")
	default:
		return body
	}
}

func (m Model) positionForPlacement(anchor Anchor, placement Placement, tooltipWidth, tooltipHeight int) (x, y int) {
	s, a := decomposePlacement(placement)
	anchor = anchor.normalized()

	switch s {
	case sideTop:
		y = anchor.Y - tooltipHeight
		x = alignX(anchor, tooltipWidth, a)
	case sideRight:
		x = anchor.X + anchor.Width
		y = alignY(anchor, tooltipHeight, a)
	case sideBottom:
		y = anchor.Y + anchor.Height
		x = alignX(anchor, tooltipWidth, a)
	case sideLeft:
		x = anchor.X - tooltipWidth
		y = alignY(anchor, tooltipHeight, a)
	}

	return x, y
}

func (m Model) applyOffsets(placement Placement, x, y int) (int, int) {
	s, _ := decomposePlacement(placement)

	switch s {
	case sideTop:
		y -= m.MainAxisOffset
		x += m.CrossAxisOffset
	case sideRight:
		x += m.MainAxisOffset
		y += m.CrossAxisOffset
	case sideBottom:
		y += m.MainAxisOffset
		x += m.CrossAxisOffset
	case sideLeft:
		x -= m.MainAxisOffset
		y += m.CrossAxisOffset
	}

	return x + m.OffsetX, y + m.OffsetY
}

func (m Model) arrowForPlacement(placement Placement) string {
	s, _ := decomposePlacement(placement)

	switch s {
	case sideTop:
		return m.ArrowChars.Down
	case sideRight:
		return m.ArrowChars.Left
	case sideBottom:
		return m.ArrowChars.Up
	default:
		return m.ArrowChars.Right
	}
}

func decomposePlacement(p Placement) (side, align) {
	switch p {
	case TopStart:
		return sideTop, alignStart
	case TopEnd:
		return sideTop, alignEnd
	case Top:
		return sideTop, alignCenter
	case RightStart:
		return sideRight, alignStart
	case RightEnd:
		return sideRight, alignEnd
	case Right:
		return sideRight, alignCenter
	case BottomStart:
		return sideBottom, alignStart
	case BottomEnd:
		return sideBottom, alignEnd
	case Bottom:
		return sideBottom, alignCenter
	case LeftStart:
		return sideLeft, alignStart
	case LeftEnd:
		return sideLeft, alignEnd
	default:
		return sideLeft, alignCenter
	}
}

func makePlacement(s side, a align) Placement {
	switch s {
	case sideTop:
		switch a {
		case alignStart:
			return TopStart
		case alignEnd:
			return TopEnd
		default:
			return Top
		}
	case sideRight:
		switch a {
		case alignStart:
			return RightStart
		case alignEnd:
			return RightEnd
		default:
			return Right
		}
	case sideBottom:
		switch a {
		case alignStart:
			return BottomStart
		case alignEnd:
			return BottomEnd
		default:
			return Bottom
		}
	default:
		switch a {
		case alignStart:
			return LeftStart
		case alignEnd:
			return LeftEnd
		default:
			return Left
		}
	}
}

func autoPlacements(anchor Anchor, viewportWidth, viewportHeight int, a align) []Placement {
	anchor = anchor.normalized()

	topSpace := anchor.Y
	rightSpace := viewportWidth - (anchor.X + anchor.Width)
	bottomSpace := viewportHeight - (anchor.Y + anchor.Height)
	leftSpace := anchor.X

	entries := []struct {
		side  side
		space int
	}{
		{side: sideTop, space: topSpace},
		{side: sideRight, space: rightSpace},
		{side: sideBottom, space: bottomSpace},
		{side: sideLeft, space: leftSpace},
	}

	sort.SliceStable(entries, func(i, j int) bool {
		return entries[i].space > entries[j].space
	})

	out := make([]Placement, 0, len(entries))
	for _, entry := range entries {
		out = append(out, makePlacement(entry.side, a))
	}
	return out
}

func defaultFallbacks(preferred Placement) []Placement {
	s, a := decomposePlacement(preferred)

	switch s {
	case sideTop:
		return []Placement{
			makePlacement(sideBottom, a),
			makePlacement(sideRight, a),
			makePlacement(sideLeft, a),
		}
	case sideRight:
		return []Placement{
			makePlacement(sideLeft, a),
			makePlacement(sideTop, a),
			makePlacement(sideBottom, a),
		}
	case sideBottom:
		return []Placement{
			makePlacement(sideTop, a),
			makePlacement(sideRight, a),
			makePlacement(sideLeft, a),
		}
	default:
		return []Placement{
			makePlacement(sideRight, a),
			makePlacement(sideTop, a),
			makePlacement(sideBottom, a),
		}
	}
}

func dedupePlacements(in []Placement) []Placement {
	seen := make(map[Placement]struct{}, len(in))
	out := make([]Placement, 0, len(in))
	for _, p := range in {
		if _, ok := seen[p]; ok {
			continue
		}
		seen[p] = struct{}{}
		out = append(out, p)
	}
	return out
}

func alignX(anchor Anchor, tooltipWidth int, a align) int {
	switch a {
	case alignStart:
		return anchor.X
	case alignEnd:
		return anchor.X + anchor.Width - tooltipWidth
	default:
		return anchor.X + ((anchor.Width - tooltipWidth) / 2)
	}
}

func alignY(anchor Anchor, tooltipHeight int, a align) int {
	switch a {
	case alignStart:
		return anchor.Y
	case alignEnd:
		return anchor.Y + anchor.Height - tooltipHeight
	default:
		return anchor.Y + ((anchor.Height - tooltipHeight) / 2)
	}
}

type placementLayout struct {
	placement Placement
	x         int
	y         int
	width     int
	height    int
	area      int
	fits      bool
}

func fitsViewport(x, y, width, height, viewportWidth, viewportHeight, padding int) bool {
	if width <= 0 || height <= 0 {
		return false
	}

	minX := padding
	minY := padding
	maxX := viewportWidth - padding
	maxY := viewportHeight - padding

	return x >= minX && y >= minY && x+width <= maxX && y+height <= maxY
}

func visibleArea(x, y, width, height, viewportWidth, viewportHeight, padding int) int {
	minX := padding
	minY := padding
	maxX := viewportWidth - padding
	maxY := viewportHeight - padding

	left := max(x, minX)
	top := max(y, minY)
	right := min(x+width, maxX)
	bottom := min(y+height, maxY)

	if right <= left || bottom <= top {
		return 0
	}

	return (right - left) * (bottom - top)
}

func shiftIntoViewport(x, y, width, height, viewportWidth, viewportHeight, padding int) (int, int) {
	minX := padding
	minY := padding
	maxX := viewportWidth - padding
	maxY := viewportHeight - padding

	if width <= maxX-minX {
		x = clamp(x, minX, maxX-width)
	} else {
		x = minX
	}

	if height <= maxY-minY {
		y = clamp(y, minY, maxY-height)
	} else {
		y = minY
	}

	return x, y
}

func clampArrowOffset(desired, fullWidth, arrowWidth, padding int) int {
	if fullWidth <= arrowWidth {
		return 0
	}

	padding = max(padding, 0)
	minOffset := min(padding, fullWidth-arrowWidth)
	maxOffset := max(fullWidth-arrowWidth-padding, minOffset)

	return clamp(desired, minOffset, maxOffset)
}

func clampArrowLine(desired, lines, padding int) int {
	if lines <= 1 {
		return 0
	}

	padding = max(padding, 0)
	minLine := min(padding, lines-1)
	maxLine := max(lines-1-padding, minLine)

	return clamp(desired, minLine, maxLine)
}

func firstLine(s string) string {
	if s == "" {
		return ""
	}
	return strings.SplitN(s, "\n", 2)[0]
}

func padLines(lines []string, width, height int) []string {
	if len(lines) == 0 {
		lines = []string{""}
	}

	out := make([]string, 0, max(len(lines), height))
	for i := range max(len(lines), height) {
		var line string
		if i < len(lines) {
			line = lines[i]
		}
		out = append(out, padRight(line, width))
	}
	return out
}

func padRight(s string, width int) string {
	if width <= 0 {
		return ""
	}

	current := ansi.StringWidth(s)
	if current >= width {
		return s
	}

	return s + strings.Repeat(" ", width-current)
}

func clamp(v, minVal, maxVal int) int {
	if minVal > maxVal {
		return minVal
	}
	if v < minVal {
		return minVal
	}
	if v > maxVal {
		return maxVal
	}
	return v
}
