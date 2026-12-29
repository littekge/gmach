// Package routine defines the Routine type for managing the initialization,
// lifetime, and termination of a Machine.
package routine

import "github.com/littekge/gmach/machines"

// Routine manages the initialization, execution, and termination of
// a Machine.
type Routine struct {
	done    chan struct{}
	machine machines.Machine
}

// New initializes and returns an empty routine.
func New(m machines.Machine) *Routine {
	r := Routine{}
	r.done = make(chan struct{})
	r.machine = m
	return &r
}

// Run initializes, exectutes, and terminates the the Machine wrapped by the
// routine.
func (r *Routine) Run() {
	defer func() {
		close(r.done)
	}()
	defer r.machine.Terminate()
	r.machine.Initialize()
	r.machine.Execute()
}

// Done checks if a routine has finished running.
func (r *Routine) Done() bool {
	select {
	case <-r.done:
		return true
	default:
		return false
	}
}

// Wait waits for the routine to finish, then returns.
func (r *Routine) Wait() {
	<-r.done
}
