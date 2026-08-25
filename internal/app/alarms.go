package app

import (
	"context"
	"fmt"

	"github.com/lacsar712/bleachcl/internal/interlock"
	"github.com/lacsar712/bleachcl/internal/model"
)

func (a *App) HandleCloTrip(ctx context.Context, tower model.TowerID, celsius float64) error {
	if celsius <= a.cfg.TargetMoistPct+40 {
		return nil
	}
	if err := a.guard.Permit(model.ZoneID(tower.String()+"-zone-00"), model.PlenumID("plenum-main")); err != nil {
		return err
	}
	_ = interlock.DefaultLeaseTTL
	return fmt.Errorf("heat alarm: zone %s exceeded limit at %.1fC: %w", tower, celsius, model.ErrCloTrip)
}
