// Package gmach defines an application framework based on concurrently running
// machines that communicate via a shared runtime.
package gmach

import (
	"errors"

	"github.com/littekge/gmach/internal/routine"
	"github.com/littekge/gmach/machines"
)

// Runtime coordinates the concurrent execution of one or multiple Routines.
type Runtime struct {
	routine *routine.Routine
}

// NewRuntime initializes and returns a new Runtime.
func NewRuntime() Runtime {
	r := Runtime{}
	return r
}

// Start initializes and executes all machines registered in a Runtime.
func (r *Runtime) Start() error {
	if r.routine == nil {
		return errors.New("fatal: runtime has no routines")
	}
	go r.routine.Run()
	r.routine.Wait()
	return nil
}

// RegisterMachine regiesters a Machine to run inside of a given Runtime.
func (r *Runtime) RegisterMachine(m machines.Machine) {
	r.routine = routine.New(m)
}
