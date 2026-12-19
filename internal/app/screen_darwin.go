package app

import (
	"math"

	"github.com/ebitengine/purego/objc"
)

type viewRect struct{ X, Y, Width, Height float64 }
type viewPoint struct{ X, Y float64 }

func sel(name string) objc.SEL { return objc.RegisterName(name) }

// NSEvent and NSScreen use the same global AppKit point coordinates, including
// negative origins for displays arranged to the left or below the main display.
func screenUnderMouse() objc.ID {
	point := objc.Send[viewPoint](objc.ID(objc.GetClass("NSEvent")), sel("mouseLocation"))
	screens := objc.ID(objc.GetClass("NSScreen")).Send(sel("screens"))
	for i, n := uint64(0), objc.Send[uint64](screens, sel("count")); i < n; i++ {
		screen := screens.Send(sel("objectAtIndex:"), i)
		if pointInScreen(point, objc.Send[viewRect](screen, sel("frame"))) {
			return screen
		}
	}
	return objc.ID(objc.GetClass("NSScreen")).Send(sel("mainScreen"))
}

func pointInScreen(p viewPoint, r viewRect) bool {
	return p.X >= r.X && p.X < r.X+r.Width && p.Y >= r.Y && p.Y < r.Y+r.Height
}

func placeWindowOnScreen(window, screen objc.ID) {
	if screen == 0 {
		return
	}
	frame := objc.Send[viewRect](window, sel("frame"))
	visible := objc.Send[viewRect](screen, sel("visibleFrame"))
	next := frameOnScreen(frame, visible, window.Send(sel("screen")) != screen)
	if next != frame {
		window.Send(sel("setFrame:display:"), next, true)
	}
}

// centerWindowOnScreen centers horizontally in the upper part of the display.
// Shortcut activation uses this so a previous drag or a content-driven resize
// cannot leave the next presentation at a stale offset.
func centerWindowOnScreen(window, screen objc.ID) {
	if screen == 0 {
		return
	}
	frame := objc.Send[viewRect](window, sel("frame"))
	visible := objc.Send[viewRect](screen, sel("visibleFrame"))
	next := frameOnScreen(frame, visible, true)
	if next != frame {
		window.Send(sel("setFrame:display:"), next, true)
	}
}

// Keep a manually positioned window on its current display. When changing
// displays, center it horizontally and place it in the upper part of the screen.
func frameOnScreen(frame, visible viewRect, relocate bool) viewRect {
	if visible.Width <= 0 || visible.Height <= 0 {
		return frame
	}
	margin := math.Min(12, math.Min(visible.Width, visible.Height)/4)
	left, bottom := visible.X+margin, visible.Y+margin
	width, height := visible.Width-2*margin, visible.Height-2*margin
	frame.Width = math.Min(frame.Width, width)
	frame.Height = math.Min(frame.Height, height)
	if relocate {
		frame.X = left + (width-frame.Width)/2
		// AppKit coordinates start at the bottom. Anchor the window center
		// one quarter down the usable display, independent of input height.
		frame.Y = visible.Y + visible.Height*0.75 - frame.Height/2
	}
	frame.X = math.Max(left, math.Min(frame.X, left+width-frame.Width))
	frame.Y = math.Max(bottom, math.Min(frame.Y, bottom+height-frame.Height))
	return frame
}
