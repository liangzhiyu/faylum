package app

import "testing"

func TestScreenCoordinates(t *testing.T) {
	screens := []viewRect{{0, 0, 1440, 900}, {-1920, -180, 1920, 1080}, {0, 900, 1200, 800}}
	for _, tc := range []struct {
		point viewPoint
		want  int
	}{{viewPoint{200, 300}, 0}, {viewPoint{-100, -100}, 1}, {viewPoint{100, 1200}, 2}, {viewPoint{0, 900}, 2}, {viewPoint{1440, 100}, -1}} {
		got := -1
		for i, r := range screens {
			if pointInScreen(tc.point, r) {
				got = i
				break
			}
		}
		if got != tc.want {
			t.Fatalf("point %+v: screen %d, want %d", tc.point, got, tc.want)
		}
	}
}
func TestWindowPlacement(t *testing.T) {
	for _, visible := range []viewRect{{0, 25, 1440, 850}, {-1920, -150, 1920, 1000}, {0, 900, 1000, 650}} {
		frame := frameOnScreen(viewRect{300, 500, 480, 64}, visible, true)
		if frame.X != visible.X+(visible.Width-frame.Width)/2 {
			t.Fatalf("not centered: %+v", frame)
		}
		if frame.Y+frame.Height/2 != visible.Y+visible.Height*0.75 {
			t.Fatalf("expected center one quarter down display: %+v", frame)
		}
		multiline := frameOnScreen(viewRect{300, 500, 480, 128}, visible, true)
		if multiline.Y+multiline.Height/2 != frame.Y+frame.Height/2 {
			t.Fatalf("input height changed activation anchor: %+v", multiline)
		}
		if frame.X < visible.X || frame.Y < visible.Y || frame.X+frame.Width > visible.X+visible.Width || frame.Y+frame.Height > visible.Y+visible.Height {
			t.Fatalf("outside display: %+v", frame)
		}
	}
	dragged := viewRect{110, 190, 480, 350}
	visible := viewRect{0, 25, 1440, 850}
	if got := frameOnScreen(dragged, visible, false); got != dragged {
		t.Fatalf("manual position changed: %+v", got)
	}
	small := viewRect{-800, 0, 800, 600}
	got := frameOnScreen(viewRect{200, 200, 1200, 900}, small, true)
	if got.Width > small.Width || got.Height > small.Height || got.X < small.X || got.Y < small.Y {
		t.Fatalf("oversized window not fitted: %+v", got)
	}
}

func TestLauncherPlacementAfterPanelShrinks(t *testing.T) {
	for _, visible := range []viewRect{{0, 25, 1440, 850}, {-1920, -150, 1920, 1000}, {0, 900, 1000, 650}} {
		want := frameOnScreen(viewRect{0, 0, 480, 64}, visible, true)
		for _, oldHeight := range []float64{460, 620} {
			frame := frameOnScreen(viewRect{0, 0, 480, oldHeight}, visible, true)
			// setContentSize keeps the previous top edge when reducing height.
			frame.Y += frame.Height - 64
			frame.Height = 64
			if got := frameOnScreen(frame, visible, true); got != want {
				t.Fatalf("launcher retained old panel offset: got %+v, want %+v", got, want)
			}
		}
	}
}
