package acrylic

import (
	"runtime"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Panel is a card for a vertical stack (a page section), not for a row that
// stretches its cards to one height. It has no Grow and no MinHeight: its
// height is its content, so a long form is never clipped by a flex parent.
func Panel(p Palette, opacity float64) ui.Element {
	panel := ui.Column().Style(s.Width(s.Fill), s.NoShrink(true), s.Radius(CardRadius(runtime.GOOS)), s.Background(CardFill(p, opacity)), s.Overflow(s.Clip))
	return Raised(panel, p)
}
