package fsm

import (
	"context"
	"fmt"

	"github.com/lacsar712/bleachcl/internal/model"
)

var ErrIllegalDryTransition = fmt.Errorf("illegal dry transition")

type BleachFSM struct {
	id    model.TowerID
	state model.DryState
	hooks *DryHookChain
}

func NewBleachFSM(id model.TowerID, effect func(context.Context, model.TowerID, model.DryState, model.DryState) error) *BleachFSM {
	_ = effect
	return &BleachFSM{id: id, state: model.DryIdle, hooks: NewDryHookChain()}
}

func (f *BleachFSM) Hooks() *DryHookChain { return f.hooks }

func (f *BleachFSM) State() model.DryState { return f.state }

func (f *BleachFSM) Dispatch(ctx context.Context, event string) (model.DryState, error) {
	next, ok := allowedDry(f.state, event)
	if !ok {
		// Illegal transition: the state must not change and the execution
		// chain (after-hooks / DryHeatPulse) must not fire. Running the
		// after-hook here would let an unauthorized event drive the feed
		// servo even while the tower sits in standby.
		return f.state, fmt.Errorf("%s from %s: %w", event, f.state, ErrIllegalDryTransition)
	}
	from := f.state
	if f.hooks != nil {
		if err := f.hooks.RunBefore(ctx, from, next, event); err != nil {
			return f.state, err
		}
	}
	f.state = next
	if f.hooks != nil {
		if err := f.hooks.RunAfter(ctx, from, next, event); err != nil {
			return f.state, err
		}
	}
	return f.state, nil
}

func allowedDry(from model.DryState, event string) (model.DryState, bool) {
	switch from {
	case model.DryIdle:
		if event == "arm_heat" {
			return model.DryHeating, true
		}
	case model.DryHeating:
		if event == "hold" {
			return model.DryHold, true
		}
	case model.DryHold:
		if event == "cool" {
			return model.DryCool, true
		}
	case model.DryCool:
		if event == "done" {
			return model.DryIdle, true
		}
	}
	return from, false
}
