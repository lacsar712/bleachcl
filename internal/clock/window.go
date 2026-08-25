package clock

import (
	"time"

	"github.com/lacsar712/bleachcl/internal/model"
)

type DwellWindow struct {
	clk      Clock
	duration time.Duration
}

func NewDwellWindow(clk Clock, duration time.Duration) *DwellWindow {
	if duration <= 0 {
		duration = 2 * time.Minute
	}
	return &DwellWindow{clk: clk, duration: duration}
}

func (w *DwellWindow) Active(anchor time.Time) bool {
	return WindowElapsed(w.clk, anchor, w.duration)
}

func (w *DwellWindow) Require(anchor time.Time) error {
	if w.Active(anchor) {
		return nil
	}
	return model.ErrDwellHold
}
