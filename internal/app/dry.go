package app

import (
	"context"
	"time"

	"github.com/lacsar712/bleachcl/internal/clock"
)

type BleachRamp struct {
	clk   clock.Clock
	tick  time.Duration
	steps int
}

func NewBleachRamp(clk clock.Clock, tick time.Duration, steps int) *BleachRamp {
	if steps <= 0 {
		steps = 40
	}
	return &BleachRamp{clk: clk, tick: tick, steps: steps}
}

func (r *BleachRamp) Ramp(ctx context.Context, target float64, apply func(float64)) error {
	step := target / float64(r.steps)
	if step <= 0 {
		step = 0.5
	}
	cur := 0.0
	for cur < target {
		select {
		case <-ctx.Done():
			return context.Cause(ctx)
		default:
		}
		cur += step
		if cur > target {
			cur = target
		}
		apply(cur)
		if pc, ok := r.clk.(*clock.ProcessClock); ok {
			pc.Step()
		}
		time.Sleep(2 * time.Millisecond)
	}
	return nil
}

func (a *App) RunBleachRamp(ctx context.Context, target float64) error {
	return a.dryRamp.Ramp(ctx, target, func(v float64) { _ = v })
}
