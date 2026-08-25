package model

import (
	"errors"
	"fmt"
)

var (
	ErrInvalidID       = errors.New("bleachcl: invalid identifier")
	ErrNotFound        = errors.New("bleachcl: entity not found")
	ErrConflict        = errors.New("bleachcl: state conflict")
	ErrInterlock       = errors.New("bleachcl: interlock denied")
	ErrMoistureHold    = errors.New("bleachcl: moisture hold active")
	ErrAirflowSetpoint = errors.New("bleachcl: airflow setpoint violation")
	ErrFanFault        = errors.New("bleachcl: fan fault")
	ErrScheduleEmpty   = errors.New("bleachcl: schedule empty")
	ErrGradient        = errors.New("bleachcl: moisture gradient violation")
	ErrCloDrift   = errors.New("bleachcl: moisture drift exceeded")
	ErrCloTrip    = errors.New("bleachcl: heat overtemperature")
	ErrDwellHold    = errors.New("bleachcl: gradient hold not satisfied")
	ErrContextCanceled = errors.New("bleachcl: operation canceled")
)

type DomainError struct {
	Op   string
	Code string
	Err  error
}

func (e *DomainError) Error() string {
	if e == nil {
		return "<nil>"
	}
	if e.Err != nil {
		return fmt.Sprintf("bleachcl %s [%s]: %v", e.Op, e.Code, e.Err)
	}
	return fmt.Sprintf("bleachcl %s [%s]", e.Op, e.Code)
}

func (e *DomainError) Unwrap() error { return e.Err }

func Wrap(op, code string, err error) error {
	if err == nil {
		return nil
	}
	return &DomainError{Op: op, Code: code, Err: err}
}

func Is(err, target error) bool   { return errors.Is(err, target) }
func As(err error, target any) bool { return errors.As(err, target) }
