// Package errors represents gomodoro errors
package errors

import (
	"errors"
)

var (
	// ErrCancel cancel error.
	ErrCancel = errors.New("cancel")
	// ErrReset is returned when another client resets the pomodoro.
	ErrReset = errors.New("pomodoro was reset")
	// ErrScreenSmall screen is small error.
	ErrScreenSmall = errors.New("screen is small")
)
